package daemon

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"tsukiue/internal/ipc"
)

func TestStopDefersShutdownUntilAfterResponse(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	router, err := New(cancel).NewRouter()
	if err != nil {
		t.Fatal(err)
	}
	resp, afterResponse := router.Dispatch(ctx, ipc.Request{ID: "1", Method: "daemon.stop"})
	if resp.Error != nil || string(resp.Result) != `"stopping"` {
		t.Fatalf("unexpected Stop response: %+v", resp)
	}
	if ctx.Err() != nil || afterResponse == nil {
		t.Fatal("Stop must defer shutdown until after the response is written")
	}
	afterResponse()
	if ctx.Err() != context.Canceled {
		t.Fatal("Stop callback did not shut down the daemon")
	}
}

func TestStopHandlerErrorSkipsShutdown(t *testing.T) {
	// 缺少 cancel 会让真实的 HandleStop 返回错误。单独观察回调，避免 nil cancel 掩盖误调用。
	ctx, shutdown := context.WithCancel(t.Context())
	defer shutdown()
	router := ipc.NewRouter()
	if err := router.Register("daemon.stop", New(nil).HandleStop, shutdown); err != nil {
		t.Fatal(err)
	}
	resp, afterResponse := router.Dispatch(ctx, ipc.Request{ID: "1", Method: "daemon.stop"})
	if resp.Error == nil || resp.Error.Code != ipc.ErrCodeInternal || resp.Result != nil {
		t.Fatalf("expected internal error, got %+v", resp)
	}
	if afterResponse != nil || ctx.Err() != nil {
		t.Fatal("failed Stop must neither schedule nor trigger shutdown")
	}
}

func TestWaitStoppedTimeout(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("LocalAppData", dir)
	// 模拟关闭过程中清理尚未完成，daemon 一直持有实例锁。
	lock, acquired, err := TryLock()
	if err != nil || !acquired {
		t.Fatalf("TryLock: acquired=%v, err=%v", acquired, err)
	}
	defer lock.Unlock()

	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		if err := WaitStopped(t.Context()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("WaitStopped = %v, want deadline exceeded", err)
		}
		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Errorf("WaitStopped took %v, want 5s", elapsed)
		}
	})
}
