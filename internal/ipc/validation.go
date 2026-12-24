package ipc

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

func validateIdentifier(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s must not be empty", name)
	}

	if strings.ContainsFunc(value, unicode.IsSpace) {
		return fmt.Errorf("%s must not contain whitespace", name)
	}

	return nil
}

// validateMethod 校验 IPC 方法名是否合法：不能为空且不能包含任何空白字符。
func validateMethod(method string) error {
	return validateIdentifier("method", method)
}

// validateRequestID 校验请求 ID 是否合法：不能为空且不能包含任何空白字符。
func validateRequestID(id string) error {
	return validateIdentifier("request id", id)
}

// validateErrorCode 校验 RPC 错误码是否合法：不能为空且不能包含任何空白字符。
func validateErrorCode(code RPCErrorCode) error {
	return validateIdentifier("error code", string(code))
}

// validateRequest 校验单条 IPC Request 的基础协议字段（ID 与 Method）。
func validateRequest(req Request) error {
	if err := validateRequestID(req.ID); err != nil {
		return err
	}

	if err := validateMethod(req.Method); err != nil {
		return err
	}

	return nil
}

// validateResponse 按以下顺序校验服务端返回的 Response：
//  1. 校验 Result 与 Error 互斥且必有其一；
//  2. 若存在 Error，校验 Error.Code 是否有效；
//  3. 校验 Response ID 是否与请求 ID 匹配；
//  4. 单独处理没有 ID 的协议错误响应（服务端解析请求失败时无法回填 ID）。
func validateResponse(expectedID string, resp Response) error {
	hasResult := len(bytes.TrimSpace(resp.Result)) > 0
	hasError := resp.Error != nil

	// 1. 校验 Result 和 Error 互斥且必有其一
	if hasResult && hasError {
		return errors.New("invalid response: both result and error are present")
	}

	if !hasResult && !hasError {
		return errors.New("invalid response: neither result nor error is present")
	}

	// 2. 校验 Error Code 是否有效
	if hasError {
		if err := validateErrorCode(resp.Error.Code); err != nil {
			return fmt.Errorf("invalid response: %w", err)
		}
	}

	// 3. 校验 Response ID 是否匹配
	if resp.ID == expectedID {
		return nil
	}

	// 4. 单独处理没有 ID 的协议错误响应（如服务端在解析 Request 阶段返回 INVALID_REQUEST）
	if resp.ID == "" && hasError && resp.Error.Code == ErrCodeInvalidRequest {
		return nil
	}

	return fmt.Errorf("response id mismatch: got %q, want %q", resp.ID, expectedID)
}
