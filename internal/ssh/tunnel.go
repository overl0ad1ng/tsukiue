package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"sync"

	"golang.org/x/crypto/ssh"
)

func StartLocalTunnel(
	ctx context.Context,
	client *ssh.Client,
	localPort, remotePort int,
) error {
	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(ctx)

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
			err := handleConnection(ctx, client, localConn, remoteAddr)

			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		})
	}
}

func handleConnection(
	ctx context.Context,
	client *ssh.Client,
	localConn net.Conn,
	remoteAddr string,
) error {
	ctx, cancel := context.WithCancel(ctx)

	defer cancel()
	defer localConn.Close()

	remoteConn, err := client.DialContext(ctx, "tcp", remoteAddr)

	if err != nil {
		if ctx.Err() != nil {
			return nil
		}

		return fmt.Errorf("failed to connect to %s: %w", remoteAddr, err)
	}

	doneWatcher := make(chan struct{})

	defer remoteConn.Close()

	defer func() {
		cancel()
		<-doneWatcher
	}()

	go func() {
		defer close(doneWatcher)

		<-ctx.Done()
		localConn.Close()
		remoteConn.Close()
	}()

	done := make(chan error)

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

	firstErr := <-done
	if firstErr != nil {
		localConn.Close()
		remoteConn.Close()
	}

	secondErr := <-done

	if ctx.Err() != nil {
		return nil
	}

	return errors.Join(firstErr, secondErr)
}

func closeWrite(conn net.Conn) error {
	cw, ok := conn.(interface {
		CloseWrite() error
	})

	if ok {
		return cw.CloseWrite()
	}

	return errors.New("connection does not support CloseWrite")
}
