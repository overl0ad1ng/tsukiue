package ipc

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"
)

const defaultCallTimeout = 5 * time.Second

// Call 向 daemon 发起一次 IPC RPC 调用，并将返回的 Result 反序列化到 result。
// 若调用方不关心返回值，result 可传 nil；若服务端返回结构化业务错误，将直接返回 *RPCError。
func Call(
	ctx context.Context,
	method string,
	params any,
	result any,
) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}

	if err := validateMethod(method); err != nil {
		return err
	}

	var rawParams json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("marshal params: %w", err)
		}
		rawParams = data
	}

	if result != nil {
		v := reflect.ValueOf(result)

		if v.Kind() != reflect.Pointer || v.IsNil() {
			return errors.New("result must be a non-nil pointer")
		}
	}

	req := Request{
		ID:     rand.Text(),
		Method: method,
		Params: rawParams,
	}

	ctx, cancel := context.WithTimeout(ctx, defaultCallTimeout)
	defer cancel()

	conn, err := Dial(ctx)
	if err != nil {
		return fmt.Errorf("dial daemon: %w", err)
	}
	defer conn.Close()

	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stop()

	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			if ctx.Err() != nil {
				return fmt.Errorf("set deadline: %w", ctx.Err())
			}

			return fmt.Errorf("set deadline: %w", err)
		}
	}

	codec := NewCodec(conn, conn)

	if err := codec.Encode(req); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("encode request: %w", ctx.Err())
		}

		return fmt.Errorf("encode request: %w", err)
	}

	var resp Response
	if err := codec.Decode(&resp); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("decode response: %w", ctx.Err())
		}

		return fmt.Errorf("decode response: %w", err)
	}

	if err := validateResponse(req.ID, resp); err != nil {
		return err
	}

	if resp.Error != nil {
		return resp.Error
	}

	if result != nil {
		if err := json.Unmarshal(resp.Result, result); err != nil {
			return fmt.Errorf("unmarshal result: %w", err)
		}
	}

	return nil
}

func Ping(ctx context.Context) error {
	var pong string

	if err := Call(ctx, "daemon.ping", nil, &pong); err != nil {
		return err
	}

	if pong != "pong" {
		return fmt.Errorf("unexpected ping response: %q", pong)
	}

	return nil
}
