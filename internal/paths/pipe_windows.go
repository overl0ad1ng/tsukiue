//go:build windows

package paths

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// PipePath 返回当前用户与当前 RuntimeDir 对应的 Windows Named Pipe 路径。
// Named Pipe 位于机器级全局命名空间 \\.\pipe\ 下，因此将当前用户 SID 与
// RuntimeDir 摘要编入管道名，既保证多用户隔离，也与 LockPath 保持一一对应。
func PipePath() (string, error) {
	dir, err := RuntimeDir()
	if err != nil {
		return "", err
	}

	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("failed to get current user SID: %w", err)
	}

	normalizedDir := strings.ToLower(filepath.Clean(dir))
	sum := sha256.Sum256([]byte(normalizedDir))
	dirHash := hex.EncodeToString(sum[:8])

	return fmt.Sprintf(`\\.\pipe\tsukiue-daemon-%s-%s`, tokenUser.User.Sid.String(), dirHash), nil
}
