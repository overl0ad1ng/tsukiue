package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"tsukiue/internal/address"
	tsukiuessh "tsukiue/internal/ssh"
)

type ShutdownPolicy string

const (
	ShutdownImmediate ShutdownPolicy = "immediate"
	ShutdownGraceful  ShutdownPolicy = "graceful"
	ShutdownTimeout   ShutdownPolicy = "timeout"
)

type ShutdownRequest struct {
	Policy ShutdownPolicy
	Timed  time.Duration
}

func (request *ShutdownRequest) Normalize() error {
	switch request.Policy {
	case ShutdownTimeout:
		if request.Timed == 0 {
			request.Timed = 30 * time.Second
		}

		if request.Timed < 0 {
			return fmt.Errorf("negative shutdown time is not valid")
		}
	case ShutdownImmediate, ShutdownGraceful:
		request.Timed = 0
	default:
		return fmt.Errorf("invalid shutdown policy: %v", request.Policy)
	}

	return nil
}

func Connect(args []string) (retErr error) {
	argCmd := flag.NewFlagSet("connect", flag.ContinueOnError)

	portPtr := argCmd.Int("port", 22, "ssh connection port")
	localPortPtr := argCmd.Int("local-port", 3000, "")
	remotePortPtr := argCmd.Int("remote-port", 3000, "")
	identityPtr := argCmd.String("identity", "", "ssh private key path")
	shutdownPolicyPtr := argCmd.String("shutdown-policy", string(ShutdownGraceful), "shutdown policy: immediate | graceful | timeout")
	shutdownTimeoutPtr := argCmd.Int("shutdown-timeout", 0, "shutdown timeout in seconds, used with timeout policy (default 30)")

	if parseErr := argCmd.Parse(args); parseErr != nil {
		return parseErr
	}

	shutdownTimeoutSeconds := *shutdownTimeoutPtr

	if shutdownTimeoutSeconds < 0 {
		return fmt.Errorf("negative shutdown time is not valid")
	}

	// 先校验秒数范围，再转换为 time.Duration，避免乘法溢出
	const maxShutdownTimeoutSeconds = int64(math.MaxInt64 / int64(time.Second))
	if int64(shutdownTimeoutSeconds) > maxShutdownTimeoutSeconds {
		return fmt.Errorf("shutdown timeout is too large")
	}

	shutdown := ShutdownRequest{
		Policy: ShutdownPolicy(*shutdownPolicyPtr),
		Timed:  time.Duration(shutdownTimeoutSeconds) * time.Second,
	}

	if err := shutdown.Normalize(); err != nil {
		return err
	}

	// 处理 port 端口
	port := *portPtr

	if err := address.ValidatePort(port); err != nil {
		return fmt.Errorf("invalid ssh port: %w", err)
	}

	if err := address.ValidatePort(*localPortPtr); err != nil {
		return fmt.Errorf("invalid local port: %w", err)
	}

	if err := address.ValidatePort(*remotePortPtr); err != nil {
		return fmt.Errorf("invalid remote port: %w", err)
	}

	// 校验主机名
	if argCmd.NArg() != 1 {
		return fmt.Errorf("expected 1 arguments, got %v", argCmd.NArg())
	}

	targetAddress := argCmd.Arg(0)

	user, host, addressErr := address.ParseTarget(targetAddress)

	if addressErr != nil {
		return addressErr
	}

	client, err := tsukiuessh.CreateClient(*identityPtr, user, host, port)

	if err != nil {
		return fmt.Errorf("SSH connection failed: %w", err)
	}

	fmt.Println("SSH connection established successfully")

	signalCh := make(chan os.Signal, 2)
	signal.Notify(signalCh, os.Interrupt)
	defer signal.Stop(signalCh)

	// 用 WithCancelCause 记录取消原因，最后区分用户中断和 SSH 异常断开
	sshCtx, cancel := context.WithCancelCause(context.Background())

	var signalWG sync.WaitGroup

	// doneWatcher 用于确认监听 SSH 状态的 goroutine 已经退出，并传递 client.Wait 的原始错误
	doneWatcher := make(chan error, 1)
	// 缓冲 1：即使没人接收结果，发送方也不会阻塞
	tunnelDone := make(chan error, 1)

	go func() {
		err := client.Wait()

		defer func() {
			doneWatcher <- err
		}()

		switch {
		case err == nil:
			cancel(errors.New("ssh connection closed unexpectedly"))
		case errors.Is(err, io.EOF), errors.Is(err, net.ErrClosed), errors.Is(err, syscall.ECONNRESET):
			// 主动关闭或对端正常断开时，client.Wait 通常返回这些错误；
			// 如果上层尚未取消，仍然按连接意外关闭处理
			cancel(fmt.Errorf("ssh connection closed unexpectedly: %w", err))
		default:
			cancel(fmt.Errorf("ssh connection lost: %w", err))
		}
	}()

	// semaphore 信号量，用来处理 SSH Tunnel 超时但无法断开导致的 Goroutine 数量可能持续增加的问题
	// 只有 slots 存在容量时，才会处理新的 SSH Tunnel Connection，否则这个 goroutine 会持续等待
	// 直到某一个 dial 成功，slots 会空出新的容量，挂起的 goroutine 才会开始执行
	slots := make(chan struct{}, 16)
	var channelWG sync.WaitGroup

	drain := make(chan struct{})

	// 第一次 Ctrl+C 时按 shutdown-policy 决定何时 drain、何时强制取消连接
	// 第二次 Ctrl+C 会直接强制取消，避免优雅退出无限阻塞
	signalWG.Go(func() {
		select {
		case <-signalCh:
		case <-sshCtx.Done():
			return
		}

		switch shutdown.Policy {
		case ShutdownImmediate:
			close(drain)
			cancel(nil)
			return
		case ShutdownGraceful:
			close(drain)
		case ShutdownTimeout:
			close(drain)

			timer := time.NewTimer(shutdown.Timed)
			defer timer.Stop()

			select {
			case <-timer.C:
				cancel(nil)
				return
			case <-signalCh:
				cancel(nil)
				return
			case <-sshCtx.Done():
				return
			}
		}

		// graceful 等待期间再次 Ctrl+C 时强制结束
		select {
		case <-signalCh:
			cancel(nil)
		case <-sshCtx.Done():
		}
	})

	defer func() {
		// 先 cancel 唤醒可能还在等待的信号 goroutine，再等它确定退出
		cancel(nil)
		signalWG.Wait()

		channelWG.Wait()

		sshErr := <-doneWatcher
		if sshErr == nil {
			return
		}

		// 主动调用 client.Close() 时底层 Read 通常返回 net.ErrClosed，属于预期关闭错误
		if errors.Is(context.Cause(sshCtx), context.Canceled) &&
			errors.Is(sshErr, net.ErrClosed) {
			return
		}

		// 原始错误已经被包装进返回错误时，避免重复拼接
		if retErr != nil && errors.Is(retErr, sshErr) {
			return
		}

		retErr = errors.Join(retErr, sshErr)
	}()

	go func() {
		err := tsukiuessh.StartLocalTunnel(
			sshCtx,
			client,
			*localPortPtr,
			*remotePortPtr,
			slots,
			&channelWG,
			drain,
		)

		tunnelDone <- err
	}()

	var tunnelErr error
	var waitTunnelAfterClose bool

	// 等待 Tunnel 退出或上下文被取消
	select {
	case tunnelErr = <-tunnelDone:
	case <-sshCtx.Done():
		// 取消后还要等 Tunnel 清理完；超时则由后面的统一关闭让 Tunnel 退出
		select {
		case tunnelErr = <-tunnelDone:
			if tunnelErr == nil {
				fmt.Println("Cleaned Up!")
			}
		case <-time.After(5 * time.Second):
			fmt.Println("Clean up timeout")
			waitTunnelAfterClose = true
		}
	}

	// select 完成后统一关闭客户端，确保等待 Tunnel 的路径也能通过关闭解除阻塞
	// 先取消 sshCtx，避免下面 client.Close() 唤醒的 watcher 把主动关闭误判为 SSH 断线
	cancel(nil)
	client.Close()

	if waitTunnelAfterClose {
		tunnelErr = errors.Join(<-tunnelDone, errors.New("client clean up timeout"))
	}

	if tunnelErr != nil {
		return tunnelErr
	}

	cause := context.Cause(sshCtx)

	// context.Canceled 为用户主动中断，属于正常退出
	if errors.Is(cause, context.Canceled) {
		return nil
	}

	return cause
}
