package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"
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

	if err := validatePort(port); err != nil {
		return err
	}

	// 校验主机名
	if argCmd.NArg() != 1 {
		return fmt.Errorf("expected 1 arguments, got %v", argCmd.NArg())
	}

	targetAddress := argCmd.Arg(0)

	user, host, addressErr := parseAddress(targetAddress)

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

	sshCtx, cancel := context.WithCancelCause(signalCtx)
	defer cancel(nil)

	doneWatcher := make(chan struct{})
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

	defer func() {
		client.Close()
		<-doneWatcher
	}()

	go func() {
		err := tsukiuessh.StartLocalTunnel(
			sshCtx,
			client,
			*localPortPtr,
			*remotePortPtr,
		)

		tunnelDone <- err
	}()

	var tunnelErr error

	select {
	case tunnelErr = <-tunnelDone:
	case <-sshCtx.Done():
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

	if errors.Is(cause, context.Canceled) {
		return nil
	}

	return cause
}
