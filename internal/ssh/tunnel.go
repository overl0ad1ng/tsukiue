package ssh

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"

	"golang.org/x/crypto/ssh"
)

// 启动一个 Tunnel 服务
// 每次运行只会启动一个服务直到出现错误
func StartLocalTunnel(
	ctx context.Context,
	client *ssh.Client,
	localPort, remotePort int,
	slots chan struct{},
	dialWG *sync.WaitGroup,
) error {
	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(ctx) // tunnelCtx

	// 必须先 cancel 再 Wait
	// goroutine 要靠 ctx 退出，反过来会死锁
	defer func() {
		cancel()
		wg.Wait()
	}()

	localAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort))
	remoteAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(remotePort))

	localListener, err := net.Listen("tcp", localAddr)

	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", localAddr, err)
	}

	fmt.Printf("Local listening on %s\n", localListener.Addr())

	// Accept 不感知 ctx，只能通过关闭 Listener 来打断它
	wg.Go(func() {
		<-ctx.Done()
		localListener.Close()
	})

	for {
		localConn, err := localListener.Accept()

		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			return fmt.Errorf("failed to accept a connection in local listener: %w", err)
		}

		wg.Go(func() {
			err := handleConnection(ctx, client, localConn, remoteAddr, slots, dialWG)

			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		})
	}
}
