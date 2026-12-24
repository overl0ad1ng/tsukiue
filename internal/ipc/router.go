package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Handler 处理单个 IPC 方法请求，返回 JSON 序列化的结果或结构化 RPCError。
type Handler func(
	ctx context.Context,
	params json.RawMessage,
) (any, *RPCError)

type route struct {
	handler       Handler
	afterResponse func()
}

// Router 维护 IPC 方法名到路由项（Handler 与可选的 AfterResponse 回调）的映射，
// 并负责将 Request 分发到对应的 Handler。
// 调用方应在启动阶段完成全部 Register 注册；注册完成后并发调用 Dispatch 是安全的。
type Router struct {
	routes map[string]route
}

// NewRouter 创建一个已初始化内部路由表的 Router。
func NewRouter() *Router {
	return &Router{
		routes: make(map[string]route),
	}
}

// Register 注册 method 与 handler 的映射关系，并可选择指定在响应写回客户端后执行的 afterResponse 回调。
// method 不能为空且不能包含空白字符，handler 不能为 nil，且不允许重复注册同名 method；
// 普通方法无需后置回调时，afterResponse 传入 nil 即可。
func (r *Router) Register(method string, handler Handler, afterResponse func()) error {
	if r == nil {
		return errors.New("router is nil")
	}

	if err := validateMethod(method); err != nil {
		return err
	}

	if handler == nil {
		return fmt.Errorf("handler for method %q must not be nil", method)
	}

	if r.routes == nil {
		r.routes = make(map[string]route)
	}

	if _, exists := r.routes[method]; exists {
		return fmt.Errorf("method %q is already registered", method)
	}

	r.routes[method] = route{
		handler:       handler,
		afterResponse: afterResponse,
	}
	return nil
}

// Dispatch 校验请求中的 ID 和 Method，查找并执行对应的 Handler，
// 将执行结果或错误封装为保留原始 Request ID 的 Response 返回。
// 仅当 Handler 执行成功且结果序列化成功时，才一并返回该路由注册的 afterResponse 回调。
func (r *Router) Dispatch(ctx context.Context, req Request) (Response, func()) {
	if r == nil {
		return Response{
			ID: req.ID,
			Error: &RPCError{
				Code:    ErrCodeInternal,
				Message: "router is not initialized",
			},
		}, nil
	}

	if err := validateRequest(req); err != nil {
		return Response{
			ID: req.ID,
			Error: &RPCError{
				Code:    ErrCodeInvalidRequest,
				Message: err.Error(),
			},
		}, nil
	}

	entry, exists := r.routes[req.Method]
	if !exists {
		return Response{
			ID: req.ID,
			Error: &RPCError{
				Code:    ErrCodeMethodNotFound,
				Message: fmt.Sprintf("method %q not found", req.Method),
			},
		}, nil
	}

	result, rpcErr := entry.handler(ctx, req.Params)
	if rpcErr != nil {
		errCopy := *rpcErr
		if validateErrorCode(errCopy.Code) != nil {
			errCopy.Code = ErrCodeInternal
		}

		return Response{
			ID:    req.ID,
			Error: &errCopy,
		}, nil
	}

	rawResult, err := json.Marshal(result)
	if err != nil {
		return Response{
			ID: req.ID,
			Error: &RPCError{
				Code:    ErrCodeInternal,
				Message: fmt.Sprintf("marshal result: %v", err),
			},
		}, nil
	}

	return Response{
		ID:     req.ID,
		Result: rawResult,
	}, entry.afterResponse
}
