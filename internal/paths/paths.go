package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

func SockPath() (string, error) {
	dir, err := RuntimeDir()

	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "daemon.sock"), nil
}

func LockPath() (string, error) {
	dir, err := RuntimeDir()

	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "daemon.lock"), nil
}

func RuntimeDir() (string, error) {
	userDir, err := os.UserCacheDir()

	if err != nil {
		return "", fmt.Errorf("failed to get user cache dir: %w", err)
	}

	path := filepath.Join(userDir, "tsukiue")

	if err := os.MkdirAll(path, 0700); err != nil {
		return "", fmt.Errorf("failed to create tsukiue dir: %w", err)
	}

	return path, nil
}
