package ssh

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"

	"golang.org/x/crypto/ssh"
)

func StartLocalTunnel(client *ssh.Client, localPort, remotePort int) error {
	localAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort))
	remoteAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(remotePort))

	localListener, err := net.Listen("tcp", localAddr)

	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", localAddr, err)
	}

	defer localListener.Close()

	fmt.Printf("Local listening on %s\n", localListener.Addr())

	for {
		localConn, err := localListener.Accept()

		if err != nil {
			return fmt.Errorf("failed to accept a connection in local listener: %w", err)
		}

		go func() {
			err := handleConnection(client, localConn, remoteAddr)

			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}()
	}
}

func handleConnection(client *ssh.Client, localConn net.Conn, remoteAddr string) error {
	defer localConn.Close()

	remoteConn, err := client.Dial("tcp", remoteAddr)

	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", remoteAddr, err)
	}

	defer remoteConn.Close()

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
