//go:build windows

package ipc

import (
	"context"
	"fmt"
	"net"
)

func Listen() (net.Listener, error) {
	return nil, fmt.Errorf("windows ipc listen is work in progress")
}

func Dial(ctx context.Context) (net.Conn, error) {
	return nil, fmt.Errorf("windows ipc dial is work in progress")
}
