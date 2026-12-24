//go:build linux || darwin

package ipc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"time"
	"tsukiue/internal/paths"
)

// Listen creates the daemon IPC listener.
// The caller must hold the daemon instance lock.
func Listen() (net.Listener, error) {
	sockPath, err := paths.SockPath()

	if err != nil {
		return nil, fmt.Errorf("failed to get daemon.sock: %w", err)
	}

	info, err := os.Lstat(sockPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		// 路径不存在，直接监听
	case err != nil:
		return nil, fmt.Errorf("lstat socket: %w", err)
	case info.Mode()&os.ModeSocket == 0:
		// 已存在但不是 socket（例如普通文件、目录或符号链接），拒绝覆盖
		return nil, fmt.Errorf("socket path %s exists and is not a unix socket (mode: %s)", sockPath, info.Mode())
	default:
		// 前置已持有 flock，此处清理上次崩溃残留的 socket
		if err := os.Remove(sockPath); err != nil {
			return nil, fmt.Errorf("remove stale socket: %w", err)
		}
	}

	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, fmt.Errorf("listen unix socket: %w", err)
	}

	return listener, nil
}

func Dial(ctx context.Context) (net.Conn, error) {
	sockPath, err := paths.SockPath()
	if err != nil {
		return nil, fmt.Errorf("get sock path: %w", err)
	}

	d := net.Dialer{
		Timeout: 2 * time.Second,
	}

	conn, err := d.DialContext(ctx, "unix", sockPath)
	if err != nil {
		return nil, fmt.Errorf("dial daemon socket: %w", err)
	}

	return conn, nil
}
