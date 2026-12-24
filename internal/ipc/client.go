package ipc

import (
	"bufio"
	"context"
	"fmt"
	"strings"
	"time"
)

func Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	conn, err := Dial(ctx)
	if err != nil {
		return fmt.Errorf("dial daemon: %w", err)
	}
	defer conn.Close()

	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stop()

	deadline, _ := ctx.Deadline()

	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set deadline: %w", err)
	}

	if _, err := conn.Write([]byte("ping\n")); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("write ping: %w", ctx.Err())
		}

		return fmt.Errorf("write ping: %w", err)
	}

	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("read pong: %w", ctx.Err())
		}

		return fmt.Errorf("read pong: %w", err)
	}

	if strings.TrimSpace(reply) != "pong" {
		return fmt.Errorf("unexpected pong reply: %q", strings.TrimSpace(reply))
	}

	return nil
}
