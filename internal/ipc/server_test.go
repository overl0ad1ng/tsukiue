package ipc

import (
	"context"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"testing/synctest"
)

func TestStopAfterResponse(t *testing.T) {
	for _, tt := range []struct {
		name       string
		disconnect bool
		oversized  bool
	}{
		{name: "successful write"},
		{name: "client disconnects during write", disconnect: true},
		{name: "only fallback error is delivered", oversized: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, shutdown := context.WithCancel(t.Context())
				defer shutdown()
				router := NewRouter()
				handled := false
				if err := router.Register("daemon.stop", func(context.Context, json.RawMessage) (any, *RPCError) {
					handled = true
					if tt.oversized {
						return strings.Repeat("x", MaxMessageSize), nil
					}
					return "stopping", nil
				}, shutdown); err != nil {
					t.Fatal(err)
				}

				server, client := net.Pipe()
				defer client.Close()
				go handleConn(ctx, server, router)
				codec := NewCodec(client, client)
				req := Request{ID: "stop-1", Method: "daemon.stop"}
				if err := codec.Encode(req); err != nil {
					t.Fatal(err)
				}

				// net.Pipe 的写入会阻塞到对端读取，此时 Handler 已返回，响应还未送达。
				synctest.Wait()
				if !handled || ctx.Err() != nil {
					t.Fatalf("before reading response: handled=%v, context error=%v", handled, ctx.Err())
				}
				if tt.disconnect {
					client.Close()
				} else {
					var resp Response
					if err := codec.Decode(&resp); err != nil {
						t.Fatal(err)
					}
					if resp.ID != req.ID {
						t.Fatalf("response ID = %q, want %q", resp.ID, req.ID)
					}
					if tt.oversized {
						if resp.Error == nil || resp.Error.Code != ErrCodeInternal || resp.Result != nil {
							t.Fatalf("expected fallback error, got %+v", resp)
						}
					} else if resp.Error != nil || string(resp.Result) != `"stopping"` {
						t.Fatalf("unexpected Stop response: %+v", resp)
					}
				}

				synctest.Wait()
				wantShutdown := !tt.disconnect && !tt.oversized
				if (ctx.Err() != nil) != wantShutdown {
					t.Errorf("shutdown = %v, want %v", ctx.Err() != nil, wantShutdown)
				}
			})
		})
	}
}
