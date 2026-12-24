package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"tsukiue/internal/ipc"
)

// Daemon 维护后台守护进程的运行时状态，并提供对应的 IPC 业务处理方法。
type Daemon struct {
	startedAt time.Time
	cancel    context.CancelFunc
}

// New 创建一个新的 Daemon 实例，记录启动时间并保存用于触发优雅退出的 cancel 函数。
func New(cancel context.CancelFunc) *Daemon {
	return &Daemon{
		startedAt: time.Now(),
		cancel:    cancel,
	}
}

// Shutdown 取消 daemon 运行上下文，触发后台服务优雅退出与资源清理。
func (d *Daemon) Shutdown() {
	if d == nil || d.cancel == nil {
		return
	}

	d.cancel()
}

// NewRouter 初始化 IPC Router 并注册所有 daemon 方法路由。
func (d *Daemon) NewRouter() (*ipc.Router, error) {
	if d == nil {
		return nil, errors.New("daemon is nil")
	}

	router := ipc.NewRouter()

	routes := []struct {
		method        string
		handler       ipc.Handler
		afterResponse func()
	}{
		{method: "daemon.ping", handler: d.HandlePing},
		{method: "daemon.status", handler: d.HandleStatus},
		{method: "daemon.stop", handler: d.HandleStop, afterResponse: d.Shutdown},
	}

	for _, route := range routes {
		if err := router.Register(route.method, route.handler, route.afterResponse); err != nil {
			return nil, fmt.Errorf("register %s handler: %w", route.method, err)
		}
	}

	return router, nil
}

// HandlePing 处理 daemon.ping 健康检查请求。
func (d *Daemon) HandlePing(
	ctx context.Context,
	params json.RawMessage,
) (any, *ipc.RPCError) {
	return "pong", nil
}

// HandleStop 处理 daemon.stop 停止请求。
// 实际的 Shutdown 由路由的 AfterResponse 回调在响应写回客户端后执行。
func (d *Daemon) HandleStop(
	ctx context.Context,
	params json.RawMessage,
) (any, *ipc.RPCError) {
	if d == nil || d.cancel == nil {
		return nil, &ipc.RPCError{
			Code:    ipc.ErrCodeInternal,
			Message: "daemon shutdown is not configured",
		}
	}

	return "stopping", nil
}
