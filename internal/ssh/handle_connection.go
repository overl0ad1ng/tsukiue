package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

type dialResult struct {
	conn net.Conn
	err  error
}

// 处理单次的 Tunnel 连接
func handleConnection(
	ctx context.Context,
	client *ssh.Client,
	localConn net.Conn,
	remoteAddr string,
	slots chan struct{},
	dialWG *sync.WaitGroup,
) error {
	ctx, cancel := context.WithCancel(ctx) // connectionCtx

	defer cancel()
	defer localConn.Close()

	remoteConn, err := dialWithContext(ctx, client, remoteAddr, slots, dialWG)

	if err != nil {
		// 父 context 取消说明是主动关闭，不算错误
		if ctx.Err() != nil {
			return nil
		}

		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("connection to %s timed out: %w", remoteAddr, err)
		}

		return fmt.Errorf("failed to connect to %s: %w", remoteAddr, err)
	}

	// doneWatcher 用于确认下面的 watcher goroutine 已经退出
	doneWatcher := make(chan struct{})

	defer remoteConn.Close()

	// 先 cancel 再等 watcher 退出，避免返回时它还在操作连接
	defer func() {
		cancel()
		<-doneWatcher
	}()

	// io.Copy 阻塞在 Read 上不会感知 ctx，只能关闭连接来打断它
	go func() {
		defer close(doneWatcher)

		<-ctx.Done()
		localConn.Close()
		remoteConn.Close()
	}()

	done := make(chan error)

	// 两个方向的 io.Copy 并发执行，互不阻塞
	// 正常读到 EOF 时半关闭写端，把 EOF 传给对端
	go func() {
		_, err := io.Copy(localConn, remoteConn)

		if err == nil {
			err = closeWrite(localConn)
		}

		done <- err
	}()

	go func() {
		_, err := io.Copy(remoteConn, localConn)

		if err == nil {
			err = closeWrite(remoteConn)
		}

		done <- err
	}()

	// 某一方向出错时关闭两端连接，否则另一方向可能永远阻塞在 Read 上
	firstErr := <-done
	if firstErr != nil {
		localConn.Close()
		remoteConn.Close()
	}

	secondErr := <-done

	// Context 取消导致的连接关闭属于预期行为
	if ctx.Err() != nil {
		return nil
	}

	return errors.Join(firstErr, secondErr)
}

// dialWithContext 在超时和取消控制下，经由 SSH 客户端拨号到 remoteAddr。
//
// 因为 ssh.Client.Dial 不支持 Context，这里把真正的拨号放进由 dialWG 追踪的
// goroutine 中执行，再通过 result channel 把连接所有权移交给调用方；
// 若 dialCtx 先结束，则不再接收结果，由拨号 goroutine 自行关闭已建立的连接，
// 避免连接泄漏。slots 作为信号量限制并发拨号数：送入占位，取出释放名额。
func dialWithContext(
	ctx context.Context,
	client *ssh.Client,
	remoteAddr string,
	slots chan struct{},
	dialWG *sync.WaitGroup,
) (net.Conn, error) {
	// 拨号单独设置超时，避免远程目标无响应时一直阻塞
	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)

	defer dialCancel()

	select {
	case slots <- struct{}{}:
	case <-dialCtx.Done():
		return nil, dialCtx.Err()
	}

	// 在获取名额之后，再通过 dialCtx.Err() 检查一次是否已经取消
	// 如果取消了，就释放刚刚获取的名额并返回错误，避免不必要的拨号
	if err := dialCtx.Err(); err != nil {
		<-slots
		return nil, err
	}

	result := make(chan dialResult)

	dialWG.Go(func() {
		defer func() {
			<-slots
		}()

		// 在这里执行 client.Dial()
		// 在这里通过 select 移交结果或清理连接
		conn, err := client.Dial("tcp", remoteAddr)

		select {
		// 调用者已接收拨号结果，移交连接所有权
		case result <- dialResult{conn, err}:
		// 连接失败，dialCtx.Done 就算是超时
		// 不过并不代表 client.Dial 被关闭
		case <-dialCtx.Done():
			// 如果 conn 不为 nil，就需要手动关闭它
			if conn != nil {
				conn.Close()
			}
		}
	})

	select {
	case res := <-result:
		return res.conn, res.err
	case <-dialCtx.Done():
		return nil, dialCtx.Err()
	}
}

// closeWrite 半关闭写端，用于把 EOF 传给对端，同时继续读取对端数据。
func closeWrite(conn net.Conn) error {
	cw, ok := conn.(interface {
		CloseWrite() error
	})

	if ok {
		return cw.CloseWrite()
	}

	return errors.New("connection does not support CloseWrite")
}
