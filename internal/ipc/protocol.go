package ipc

import (
	"encoding/json"
	"fmt"
)

type Request struct {
	ID     string          `json:id`
	Method string          `json:method`
	Params json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	ID     string          `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *RPCError       `json:"error,omitempty"`
}

type RPCErrorCode string

const (
	ErrCodeInvalidRequest RPCErrorCode = "INVALID_REQUEST"
	ErrCodeMethodNotFound RPCErrorCode = "METHOD_NOT_FOUND"
	ErrCodeInvalidParams  RPCErrorCode = "INVALID_PARAMS"
	ErrCodeInternal       RPCErrorCode = "INTERNAL_ERROR"
)

type RPCError struct {
	Code    RPCErrorCode `json:"code"`
	Message string       `json:"message"`
}

const ProtocolVersion = 1

func (e *RPCError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
