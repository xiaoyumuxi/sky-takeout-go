// Package web 提供统一的 HTTP 响应结构与业务错误码体系。
// 合并了原 utils/response 与 utils/errorcode 两个包的职责。
package web

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一返回格式，标准三段式：code/msg/data。
type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// Success 返回成功响应（code=CodeSuccess）。
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Msg:  "success",
		Data: data,
	})
}

// Fail 返回业务错误：能识别 *Error 携带的错误码，否则按未知错误兜底。
func Fail(c *gin.Context, err error) {
	var e *Error
	if errors.As(err, &e) {
		c.JSON(http.StatusOK, Response{Code: e.Code, Msg: e.Msg})
		return
	}
	// 非业务错误兜底：沿用原版「失败即 code=0」的约定，前端按 code != 1 判失败。
	c.JSON(http.StatusOK, Response{Code: CodeFail, Msg: err.Error()})
}

// FailMsg 返回一条纯文本业务错误（code=0），用于参数绑定等无错误码的场景，
// 与原版前端「code != 1 即失败」的判断兼容。
func FailMsg(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Response{Code: CodeFail, Msg: msg})
}

// Error 业务错误，携带错误码与中文消息。
type Error struct {
	Code int
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

// NewError 创建一个业务错误。
func NewError(code int, msg string) *Error { return &Error{Code: code, Msg: msg} }

// Errorf 格式化创建业务错误。
func Errorf(code int, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// HasCode 判断 err 是否携带指定错误码。
func HasCode(err error, code int) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}
