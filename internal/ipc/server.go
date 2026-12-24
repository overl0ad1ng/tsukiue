package ipc

import (
	"bufio"
	"context"
	"net"
	"strings"
	"time"

	"charm.land/log/v2"
)

func Serve(ctx context.Context, listener net.Listener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		<-ctx.Done()
		listener.Close()
	}()

	for {
		conn, err := listener.Accept()

		if err != nil {
			// 如果链接被关闭并且是 ctx 关闭的，属于正常退出
			if ctx.Err() != nil {
				return nil
			}

			log.Error("Failed to accept connection", "err", err)
			continue
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		log.Error("Failed to set connection deadline", "err", err)
		return
	}

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')

	if err != nil {
		log.Error("Failed to read from connection", "err", err)
		return
	}

	if strings.TrimSpace(line) == "ping" {
		if _, err := conn.Write([]byte("pong\n")); err != nil {
			log.Error("Failed to write pong", "err", err)
		}
	}
}
