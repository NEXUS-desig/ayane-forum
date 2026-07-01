package errors

import "fmt"

// AppError 业务错误，service 层返回，middleware 翻译为 HTTP 状态码。
type AppError struct {
	Code int    // 业务错误码
	Msg  string // 用户可见消息
	HTTP int    // 对应 HTTP 状态码
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Msg)
}

func New(code, http int, msg string) *AppError {
	return &AppError{Code: code, HTTP: http, Msg: msg}
}

// 预定义常见错误
var (
	ErrBadRequest   = New(40000, 400, "请求参数错误")
	ErrUnauthorized = New(40100, 401, "未登录或登录已过期")
	ErrForbidden    = New(40300, 403, "无权限")
	ErrNotFound     = New(40400, 404, "资源不存在")
	ErrConflict     = New(40900, 409, "资源已存在")
	ErrInternal     = New(50000, 500, "服务器内部错误")
)
