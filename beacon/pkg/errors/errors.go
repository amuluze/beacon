// Package errors
// Date       : 2024/8/27 10:20
// Author     : Amu
// Description:
package errors

import (
	"context"
	stderrors "errors"
	"net/http"

	"beacon/pkg/contextx"
	tunnel "common/rpc/tunnel"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

const (
	InternalServerError = "Internal server error"
	InvalidToken        = "invalid token"
	Forbidden           = "forbidden"
	BadRequest          = "bad request"
	InvalidParameter    = "invalid request parameter"
)

var (
	// Is/New 兼容再导出：导入本包并别名为 errors 的文件可直接使用标准库语义。
	Is  = stderrors.Is
	New = stderrors.New
)

// ErrProtectedContainer 表示目标是系统保留容器，控制面操作必须由服务端拒绝。
// 该哨兵定义在公共错误包中，使错误映射层无需反向依赖业务包即可识别拒绝语义。
var ErrProtectedContainer = stderrors.New("container is protected")

type Error struct {
	Err    string // service 层错误消息
	Msg    string // api 层错误（可读）
	Status int    // 响应状态码
}

func (e Error) Error() string {
	if e.Err != "" {
		return e.Err
	}
	return e.Msg
}

func newError(status int, message string) Error {
	return Error{
		Msg:    message,
		Status: status,
	}
}

func New400Error(error string) Error {
	err := newError(400, BadRequest)
	err.Err = error
	return err
}

// New401Error creates a 401 Unauthorized error with the given message.
func New401Error(error string) Error {
	err := newError(401, InvalidToken)
	err.Err = error
	return err
}

// New409Error creates a 409 Conflict error with the given message.
func New409Error(error string) Error {
	err := newError(409, "conflict")
	err.Err = error
	return err
}

func New500Error(error string) Error {
	err := newError(500, InternalServerError)
	err.Err = error
	return err
}

func New503Error(error string) Error {
	err := newError(http.StatusServiceUnavailable, "service unavailable")
	err.Err = error
	return err
}

func New502Error(error string) Error {
	err := newError(http.StatusBadGateway, "bad gateway")
	err.Err = error
	return err
}

func FromError(err error) Error {
	if err == nil {
		return Error{}
	}

	// 服务层已经构造的 Error 必须原样保留状态码，不能被重新包成 500。
	var appErr Error
	if stderrors.As(err, &appErr) {
		return appErr
	}

	// 请求参数校验失败属于调用方输入错误，必须作为 400 返回而不是内部故障。
	var validationErrors validator.ValidationErrors
	if stderrors.As(err, &validationErrors) {
		e := newError(http.StatusBadRequest, InvalidParameter)
		e.Err = validationErrors.Error()
		return e
	}

	var fieldError validator.FieldError
	if stderrors.As(err, &fieldError) {
		e := newError(http.StatusBadRequest, InvalidParameter)
		e.Err = fieldError.Error()
		return e
	}

	// 受保护容器的控制操作是明确的拒绝语义，不能与内部故障混同为 500。
	if stderrors.Is(err, ErrProtectedContainer) {
		e := newError(http.StatusForbidden, Forbidden)
		e.Err = err.Error()
		return e
	}

	if stderrors.Is(err, contextx.ErrAgentIDRequired) {
		e := newError(http.StatusBadRequest, "agent id is required")
		e.Err = err.Error()
		return e
	}

	if stderrors.Is(err, contextx.ErrMissingAgentID) {
		e := newError(http.StatusBadRequest, "agent id is missing")
		e.Err = err.Error()
		return e
	}

	if stderrors.Is(err, contextx.ErrInvalidAgentID) {
		e := newError(http.StatusBadRequest, "invalid agent id")
		e.Err = err.Error()
		return e
	}

	var offline *tunnel.AgentOfflineError
	if stderrors.As(err, &offline) {
		e := newError(http.StatusServiceUnavailable, "agent offline")
		e.Err = err.Error()
		return e
	}

	var unauthorized *tunnel.AgentUnauthorizedError
	if stderrors.As(err, &unauthorized) {
		e := newError(http.StatusUnauthorized, "agent unauthorized")
		e.Err = err.Error()
		return e
	}

	var duplicate *tunnel.DuplicateAgentError
	if stderrors.As(err, &duplicate) {
		e := newError(http.StatusConflict, "agent already connected")
		e.Err = err.Error()
		return e
	}

	var invalidAgent *tunnel.InvalidAgentIDError
	if stderrors.As(err, &invalidAgent) {
		e := newError(http.StatusBadRequest, "invalid agent")
		e.Err = err.Error()
		return e
	}

	if stderrors.Is(err, gorm.ErrRecordNotFound) {
		e := newError(http.StatusNotFound, "not found")
		e.Err = err.Error()
		return e
	}

	if stderrors.Is(err, context.DeadlineExceeded) {
		e := newError(http.StatusGatewayTimeout, "upstream timeout")
		e.Err = err.Error()
		return e
	}

	return New500Error(err.Error())
}
