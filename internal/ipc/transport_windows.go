//go:build windows

package ipc

import (
	"context"
	"fmt"
	"net"
	"time"
	"tsukiue/internal/paths"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

const (
	winPipeBufferSize = 64 * 1024 // 64 KiB 建议缓冲区大小（字节流模式下可传输最大至 MaxMessageSize 的消息）
	winDialTimeout    = 2 * time.Second
)

// Listen creates the daemon IPC listener on a Windows named pipe.
// The caller must hold the daemon instance lock (flock via LockFileEx).
// Unlike Unix domain sockets, named pipes are kernel objects destroyed automatically
// when the owning process exits, so no stale pipe file cleanup is needed.
func Listen() (net.Listener, error) {
	pipePath, err := paths.PipePath()
	if err != nil {
		return nil, fmt.Errorf("get named pipe path: %w", err)
	}

	sddl, err := currentUserOnlySDDL()
	if err != nil {
		return nil, fmt.Errorf("build named pipe security descriptor: %w", err)
	}

	cfg := &winio.PipeConfig{
		SecurityDescriptor: sddl,
		MessageMode:        false, // 字节流模式，与 NDJSON 编解码层保持一致
		InputBufferSize:    winPipeBufferSize,
		OutputBufferSize:   winPipeBufferSize,
	}

	listener, err := winio.ListenPipe(pipePath, cfg)
	if err != nil {
		return nil, fmt.Errorf("listen named pipe %s: %w", pipePath, err)
	}

	return listener, nil
}

// Dial connects to the daemon IPC Windows named pipe.
func Dial(ctx context.Context) (net.Conn, error) {
	pipePath, err := paths.PipePath()
	if err != nil {
		return nil, fmt.Errorf("get named pipe path: %w", err)
	}

	dialCtx, cancel := context.WithTimeout(ctx, winDialTimeout)
	defer cancel()

	conn, err := winio.DialPipeContext(dialCtx, pipePath)
	if err != nil {
		return nil, fmt.Errorf("dial daemon named pipe: %w", err)
	}

	return conn, nil
}

// currentUserOnlySDDL 生成仅允许当前用户访问的 Windows SDDL 安全描述符。
// D:P 表示受保护的 DACL（阻止继承）；(A;;GA;;;<SID>) 仅授予当前用户完全访问权限，
// 配合 go-winio 默认设置的 FILE_PIPE_REJECT_REMOTE_CLIENTS 拒绝其他本地用户和远程客户端连接。
func currentUserOnlySDDL() (string, error) {
	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("get current process user SID: %w", err)
	}

	return fmt.Sprintf("D:P(A;;GA;;;%s)", tokenUser.User.Sid.String()), nil
}
