package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"
	"tsukiue/internal/address"
	tsukiuessh "tsukiue/internal/ssh"
)

func Connect(args []string) error {
	argCmd := flag.NewFlagSet("connect", flag.ContinueOnError)

	portPtr := argCmd.Int("port", 22, "ssh connection port")
	localPortPtr := argCmd.Int("local-port", 3000, "")
	remotePortPtr := argCmd.Int("remote-port", 3000, "")
	identityPtr := argCmd.String("identity", "", "ssh private key path")

	if parseErr := argCmd.Parse(args); parseErr != nil {
		return parseErr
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

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// 用 WithCancelCause 记录取消原因，最后区分用户中断和 SSH 异常断开
	sshCtx, cancel := context.WithCancelCause(signalCtx)
	defer cancel(nil)

	// doneWatcher 用于确认监听 SSH 状态的 goroutine 已经退出
	doneWatcher := make(chan struct{})
	// 缓冲 1：即使没人接收结果，发送方也不会阻塞
	tunnelDone := make(chan error, 1)

	go func() {
		defer close(doneWatcher)

		err := client.Wait()

		if err != nil {
			cancel(fmt.Errorf("ssh connection lost: %w", err))
		} else {
			cancel(errors.New("ssh connection closed unexpectedly"))
		}
	}()

	// semaphore 信号量，用来处理 SSH Tunnel 超时但无法断开导致的 Goroutine 数量可能持续增加的问题
	// 只有 slots 存在容量时，才会处理新的 SSH Tunnel Connection，否则这个 goroutine 会持续等待
	// 直到某一个 dial 成功，slots 会空出新的容量，挂起的 goroutine 才会开始执行
	slots := make(chan struct{}, 16)
	var channelWG sync.WaitGroup

	defer func() {
		client.Close()
		channelWG.Wait()
		<-doneWatcher
	}()

	go func() {
		err := tsukiuessh.StartLocalTunnel(
			sshCtx,
			client,
			*localPortPtr,
			*remotePortPtr,
			slots,
			&channelWG,
		)

		tunnelDone <- err
	}()

	var tunnelErr error

	// 等待 Tunnel 退出或上下文被取消
	select {
	case tunnelErr = <-tunnelDone:
	case <-sshCtx.Done():
		// 取消后还要等 Tunnel 清理完；超时则直接关闭客户端
		// 让阻塞在底层连接上的操作返回，从而让 Tunnel 退出
		select {
		case tunnelErr = <-tunnelDone:
			if tunnelErr == nil {
				fmt.Println("Cleaned Up!")
			}
		case <-time.After(5 * time.Second):
			fmt.Println("Clean up timeout")
			client.Close()
			tunnelErr = <-tunnelDone
			tunnelErr = errors.Join(tunnelErr, errors.New("client clean up timeout"))
		}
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
