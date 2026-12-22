package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

type dialResult struct {
	conn          ssh.Channel
	channelClosed <-chan struct{}
	err           error
}

// CloseWrite interface
type cW interface {
	CloseWrite() error
}

type directTCPIPPayload struct {
	HostToConnect  string
	PortToConnect  uint32
	OriginatorIP   string
	OriginatorPort uint32
}

type copyResult struct {
	fromRemote    bool
	copyErr       error
	closeWriteErr error
}

// 处理单次的 Tunnel 连接
func handleConnection(
	ctx context.Context,
	client *ssh.Client,
	localConn net.Conn,
	remoteAddr string,
	slots chan struct{},
	channelWG *sync.WaitGroup,
) error {
	ctx, cancel := context.WithCancel(ctx) // connectionCtx

	defer cancel()
	defer localConn.Close()

	remoteConn, channelClosed, err := dialWithContext(ctx, client, localConn, remoteAddr, slots, channelWG)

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

	defer remoteConn.Close()

	done := make(chan copyResult, 2)

	// 两个方向的数据复制任务是否已经报告完成
	localCopyDone := false
	remoteCopyDone := false

	// 远端 SSH Channel 是否已经完整关闭
	// 与读取到 EOF（单向数据流结束）不同
	sshChannelClosed := false

	// 是否因为远端完整关闭且剩余数据已转发完毕
	// 而主动关闭了本地 TCP 连接
	localClosedByRemote := false

	var localCopyErr error
	var remoteCopyErr error

	// 两个方向的 io.Copy 并发执行，互不阻塞
	// 正常读到 EOF 时半关闭写端，把 EOF 传给对端
	go func() {
		_, copyErr := io.Copy(localConn, remoteConn)

		var closeWriteErr error

		if copyErr == nil {
			closeWriteErr = closeWrite(localConn)
		}

		done <- copyResult{
			copyErr:       copyErr,
			closeWriteErr: closeWriteErr,
			fromRemote:    true,
		}
	}()

	go func() {
		_, copyErr := io.Copy(remoteConn, localConn)

		var closeWriteErr error

		if copyErr == nil {
			closeWriteErr = remoteConn.CloseWrite()
		}

		done <- copyResult{
			copyErr:       copyErr,
			closeWriteErr: closeWriteErr,
			fromRemote:    false,
		}
	}()

	ctxDone := ctx.Done()

	// 只有两个方向的数据复制任务都报告完成，才能退出事件循环
	// 即使 Context 已取消或 SSH Channel 已关闭，也不能提前返回，
	// 否则无法确认两个复制任务是否已经完成资源清理
	for !localCopyDone || !remoteCopyDone {
		select {
		case res := <-done:
			// 收到某个方向的数据复制完成通知
			// 在记录错误和决定是否强制关闭连接之前，
			// 需要先过滤正常关闭过程中产生的预期错误
			if !res.fromRemote {
				// 如果本地连接是因为远端 SSH Channel 完整关闭，
				// 并且远端剩余数据已经转发完成而被我们主动关闭的，
				// 那么 local → remote 方向收到 net.ErrClosed
				// 属于预期行为，不视为异常
				if localClosedByRemote &&
					errors.Is(res.copyErr, net.ErrClosed) {
					res.copyErr = nil
				}

				// io.Copy 已经成功完成，但在向 SSH Channel
				// 发送半关闭通知时收到了 EOF
				// 这不代表此前的数据复制失败，因此不作为异常处理。
				if errors.Is(res.closeWriteErr, io.EOF) {
					res.closeWriteErr = nil
				}
			}

			// 判断复制错误是否需要立即中止双向转发。
			//
			// io.Copy 在读取到正常 EOF 时会返回 nil
			// 因此 local → remote 方向返回 io.EOF，
			// 可能意味着 SSH Channel 已经无法继续接收数据。
			//
			// 但此时 remote → local 方向可能仍有缓冲数据尚未转发
			// 如果立即关闭 localConn，这些数据就可能丢失
			// 所以保留错误，但暂时不强制关闭连接，
			// 等待 SSH Channel 完整关闭以及剩余数据转发结束
			//
			// 其他复制错误则触发异常关闭，防止另一方向无限阻塞
			copyFailed := res.copyErr != nil &&
				(res.fromRemote || !errors.Is(res.copyErr, io.EOF))

			// 经过过滤后仍然存在的半关闭错误，
			// 当前视为需要中止转发的异常
			closeWriteFailed := res.closeWriteErr != nil

			err := errors.Join(res.copyErr, res.closeWriteErr)

			// 记录对应方向的复制完成状态及最终错误。
			// 所有状态都由当前 Goroutine 统一维护，
			// 其他 Goroutine 只通过 Channel 发送结果
			if res.fromRemote {
				remoteCopyDone = true
				remoteCopyErr = err
			} else {
				localCopyDone = true
				localCopyErr = err
			}

			// 某个方向发生需要中止转发的异常时，
			// 关闭两端连接，解除另一方向可能存在的 Read 或 Write 阻塞
			// 这里不直接 return，仍然需要等待另一个复制任务报告完成
			if copyFailed || closeWriteFailed {
				localConn.Close()
				remoteConn.Close()
			}
		case <-channelClosed:
			// Request 监听任务已经收到 SSH Channel 完整关闭的通知
			// ⚠️ 这不等同于 EOF，也不代表缓冲数据已经全部转发完成
			sshChannelClosed = true

			// 已关闭的 Channel 始终可以立即接收
			// 将局部 Channel 变量设置为 nil，禁用此 select 分支
			// 防止事件循环反复接收关闭信号而产生 CPU 空转
			channelClosed = nil
		case <-ctxDone:
			// Context 取消代表整个连接需要停止，
			// 例如用户按下 Ctrl+C 或 SSH Transport 意外断开
			//
			// 与 channelClosed 相同，取消信号只需要处理一次
			ctxDone = nil

			// 主动关闭两端连接，解除两个复制任务的阻塞
			// 继续等待复制结果，而不是立即退出事件循环
			localConn.Close()
			remoteConn.Close()
		}

		// IDI5：处理 SSH Channel 完整关闭后本地连接滞留的问题。
		//
		// 必须同时满足：
		// 1. SSH Channel 已经完整关闭，无法继续接收数据
		// 2. remote → local 方向已经结束，远端剩余数据已完成转发
		//    或因错误而停止
		// 3. local → remote 方向尚未结束，可能仍阻塞在 localConn.Read。
		// 4. 尚未执行过此次主动关闭
		//
		// 此时完整关闭本地连接，解除剩余复制任务的阻塞
		// 如果仅收到远端 EOF 而未收到完整关闭通知，
		// 则必须保留 TCP 半关闭机制，允许本地继续向远端发送数据
		if remoteCopyDone && sshChannelClosed &&
			!localCopyDone && !localClosedByRemote {

			// 必须先记录关闭原因，再实际关闭连接，
			// 以便后续识别由此次主动关闭产生的 net.ErrClosed
			localClosedByRemote = true
			localConn.Close()
		}
	}

	// Context 取消引起的复制错误属于预期退出行为
	// SSH 意外断开的全局错误由 Connect 层负责传播
	if ctx.Err() != nil {
		return nil
	}

	// 两个方向均已完成，合并经过过滤后的错误并返回
	return errors.Join(localCopyErr, remoteCopyErr)
}

// dialWithContext 在超时和取消控制下，经由 SSH 客户端拨号到 remoteAddr。
//
// 因为 ssh.Client.Dial 不支持 Context，这里把真正的拨号放进由 channelWG 追踪的
// goroutine 中执行，再通过 result channel 把连接所有权移交给调用方；
// 若 dialCtx 先结束，则不再接收结果，由拨号 goroutine 自行关闭已建立的连接，
// 避免连接泄漏。slots 作为信号量限制并发拨号数：送入占位，取出释放名额。
func dialWithContext(
	ctx context.Context,
	client *ssh.Client,
	localConn net.Conn,
	remoteAddr string,
	slots chan struct{},
	channelWG *sync.WaitGroup,
) (ssh.Channel, <-chan struct{}, error) {
	// 拨号单独设置超时，避免远程目标无响应时一直阻塞
	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)

	defer dialCancel()

	select {
	case slots <- struct{}{}:
	case <-dialCtx.Done():
		return nil, nil, dialCtx.Err()
	}

	// 在获取名额之后，再通过 dialCtx.Err() 检查一次是否已经取消
	// 如果取消了，就释放刚刚获取的名额并返回错误，避免不必要的拨号
	if err := dialCtx.Err(); err != nil {
		<-slots
		return nil, nil, err
	}

	result := make(chan dialResult)
	// 如果拨号失败，这个 channelClosed 就是 nil，就不需要消费 requests

	channelWG.Go(func() {
		var channelClosed chan struct{}

		defer func() {
			<-slots
		}()

		// 在这里执行 client.Dial()
		// 在这里通过 select 移交结果或清理连接
		ch, req, err := openDirectTCPIP(client, localConn, remoteAddr)

		// 如果拨号成功了，就需要开始消费 requests
		if err == nil {
			channelClosed = make(chan struct{})

			channelWG.Go(func() {
				watchChannelRequests(req, channelClosed)
			})
		}

		select {
		// 调用者已接收拨号结果或10秒内返回了错误，移交连接所有权
		case result <- dialResult{ch, channelClosed, err}:
		// 超时或父 context 取消，放弃移交
		// 不过并不代表 client.Dial 被关闭
		case <-dialCtx.Done():
			// 如果 conn 不为 nil，就需要手动关闭它
			if ch != nil {
				ch.Close()
				// 超时连接，需要在成功连接后等待 channelClose 关闭（等待消费 requests）
				<-channelClosed
			}
		}
	})

	select {
	case res := <-result:
		return res.conn, res.channelClosed, res.err
	case <-dialCtx.Done():
		return nil, nil, dialCtx.Err()
	}
}

func openDirectTCPIP(client *ssh.Client, localConn net.Conn, remoteAddr string) (ssh.Channel, <-chan *ssh.Request, error) {
	originatorIP, originatorPortStr, err := net.SplitHostPort(localConn.RemoteAddr().String())

	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse originator ip and port: %w", err)
	}

	originatorPort, err := strconv.ParseUint(originatorPortStr, 10, 16)

	if err != nil {
		return nil, nil, fmt.Errorf("failed to convert originator port string to uint64: %w", err)
	}

	hostToConnection, portToConnectionStr, err := net.SplitHostPort(remoteAddr)

	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse connection host and port: %w", err)
	}

	portToConnection, err := strconv.ParseUint(portToConnectionStr, 10, 16)

	if err != nil {
		return nil, nil, fmt.Errorf("failed to convert connection port string to uint64: %w", err)
	}

	ch, rq, err := client.OpenChannel("direct-tcpip", ssh.Marshal(directTCPIPPayload{
		HostToConnect:  hostToConnection,
		PortToConnect:  uint32(portToConnection),
		OriginatorIP:   originatorIP,
		OriginatorPort: uint32(originatorPort),
	}))

	return ch, rq, err
}

func watchChannelRequests(
	requests <-chan *ssh.Request,
	channelClosed chan<- struct{},
) {
	for req := range requests {
		req.Reply(false, nil)
	}

	defer close(channelClosed)
}

// closeWrite 半关闭写端，用于把 EOF 传给对端，同时继续读取对端数据。
func closeWrite(conn net.Conn) error {
	if cw, ok := conn.(cW); ok {
		return cw.CloseWrite()
	}

	return errors.New("connection does not support CloseWrite")
}
