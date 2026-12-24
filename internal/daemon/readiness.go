package daemon

import (
	"context"
	"fmt"
	"time"
	"tsukiue/internal/ipc"
)

func WaitReady(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	ping := func() error {
		pingCtx, pingCancel := context.WithTimeout(ctx, 200*time.Millisecond)
		defer pingCancel()

		return ipc.Ping(pingCtx)
	}

	lastErr := ping()
	if lastErr == nil {
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for daemon readiness: %w (last ping error: %w)", ctx.Err(), lastErr)
		case <-ticker.C:
			err := ping()
			if err == nil {
				return nil
			}

			// 避免外层超时时，最后一次 ping 把之前更有价值的错误覆盖成 context 错误
			if ctx.Err() == nil {
				lastErr = err
			}
		}
	}
}

// WaitStopped 轮询检查 daemon 实例锁状态，
// 直到锁不再被持有、Context 被取消或等待超时。
func WaitStopped(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	held, err := IsLocked()
	if err != nil {
		return fmt.Errorf("check daemon lock: %w", err)
	}
	if !held {
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for daemon stop: %w", ctx.Err())
		case <-ticker.C:
			held, err := IsLocked()
			if err != nil {
				return fmt.Errorf("check daemon lock: %w", err)
			}

			if !held {
				return nil
			}
		}
	}
}
