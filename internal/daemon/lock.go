package daemon

import (
	"errors"
	"fmt"
	"os"
	"tsukiue/internal/paths"

	"github.com/charmbracelet/log"
	"github.com/gofrs/flock"
)

type Lock struct {
	fileLock *flock.Flock
}

// TryLock 以非阻塞方式尝试获取默认路径的 daemon 文件锁。
// 获取成功时返回 (lock, true, nil)；若锁已被其他进程持有则返回 (nil, false, nil)。
func TryLock() (*Lock, bool, error) {
	lockPath, err := paths.LockPath()
	if err != nil {
		log.Error("Failed to get lock file path", "err", err)
		return nil, false, fmt.Errorf("failed to get lock file path: %w", err)
	}

	return TryLockPath(lockPath)
}

// TryLockPath 以非阻塞方式尝试在指定路径获取独占文件锁。
// 获取成功时返回 (lock, true, nil)；若锁已被其他进程持有则返回 (nil, false, nil)。
func TryLockPath(lockPath string) (*Lock, bool, error) {
	log.Debug("Lock file path", "path", lockPath)

	fileLock := flock.New(lockPath)
	log.Debug("A new flock instance created")

	locked, err := fileLock.TryLock()
	if err != nil {
		log.Error("Failed to get file lock", "err", err)
		return nil, false, fmt.Errorf("failed to acquire daemon lock: %w", err)
	}

	if !locked {
		log.Debug("Daemon lock is already held", "locked", locked)
		return nil, false, nil
	}

	return &Lock{fileLock: fileLock}, true, nil
}

// Unlock 释放当前持有的文件锁。
func (l *Lock) Unlock() error {
	if l == nil || l.fileLock == nil {
		return nil
	}

	log.Debug("Unlocking flock...")

	if err := l.fileLock.Unlock(); err != nil {
		log.Error("Failed to unlock daemon file lock", "err", err)
		return fmt.Errorf("failed to unlock daemon.lock: %w", err)
	}

	log.Debug("flock Unlocked")
	return nil
}

// IsLocked 检查默认路径的 daemon 文件锁当前是否已被持有。
func IsLocked() (bool, error) {
	lockPath, err := paths.LockPath()
	if err != nil {
		log.Error("Failed to get lock file path", "err", err)
		return false, fmt.Errorf("failed to get lock file path: %w", err)
	}

	return IsLockHeld(lockPath)
}

// IsLockHeld 检查指定路径的文件锁当前是否已被持有。
func IsLockHeld(flockPath string) (bool, error) {
	if _, err := os.Stat(flockPath); errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("failed to stat lock file: %w", err)
	}

	lock, locked, err := TryLockPath(flockPath)
	if err != nil {
		return false, fmt.Errorf("failed to check daemon lock: %w", err)
	}

	if !locked {
		return true, nil
	}

	if err := lock.Unlock(); err != nil {
		return false, fmt.Errorf("failed to unlock probed daemon lock: %w", err)
	}

	return false, nil
}
