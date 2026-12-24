package daemon

import (
	"context"
	"encoding/json"
	"os"
	"runtime"
	"time"
	"tsukiue/internal/buildinfo"
	"tsukiue/internal/ipc"
)

// DaemonStatus 描述后台守护进程当前运行状态的快照信息。
type DaemonStatus struct {
	PID             int           `json:"pid"`
	Version         string        `json:"version"`
	Codename        string        `json:"codename,omitempty"`
	ProtocolVersion int           `json:"protocol_version"`
	StartedAt       time.Time     `json:"started_at"`
	Uptime          time.Duration `json:"uptime"`
	OS              string        `json:"os"`
	Arch            string        `json:"arch"`
	GoVersion       string        `json:"go_version"`
}

// Status 根据当前实际运行情况构造并返回 Daemon 状态快照。
func (d *Daemon) Status() DaemonStatus {
	var startedAt time.Time
	var uptime time.Duration

	if d != nil && !d.startedAt.IsZero() {
		startedAt = d.startedAt
		uptime = max(time.Since(d.startedAt), 0)
	}

	return DaemonStatus{
		PID:             os.Getpid(),
		Version:         buildinfo.Version,
		Codename:        buildinfo.Codename,
		ProtocolVersion: ipc.ProtocolVersion,
		StartedAt:       startedAt,
		Uptime:          uptime,
		OS:              runtime.GOOS,
		Arch:            runtime.GOARCH,
		GoVersion:       runtime.Version(),
	}
}

// HandleStatus 处理 daemon.status 状态查询请求。
func (d *Daemon) HandleStatus(
	ctx context.Context,
	params json.RawMessage,
) (any, *ipc.RPCError) {
	if d == nil {
		return nil, &ipc.RPCError{
			Code:    ipc.ErrCodeInternal,
			Message: "daemon is not initialized",
		}
	}

	return d.Status(), nil
}
