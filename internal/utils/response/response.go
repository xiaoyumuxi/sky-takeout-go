package response

import (
	"errors"
	"net/http"

	"sky-takeout-go/internal/utils/errorcode"

	"github.com/gin-gonic/gin"
)

// Response ：统一的返回格式，标准三段式
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: errorcode.CodeSuccess,
		Msg:  "success",
		Data: data,
	})
}

// Error 返回错误信息（code=0），兼容旧版直接传字符串
func Error(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  msg,
	})
}

// Fail 返回带错误码的业务错误，自动识别 BizError
func Fail(c *gin.Context, err error) {
	var e *errorcode.BizError
	if errors.As(err, &e) {
		c.JSON(http.StatusOK, Response{
			Code: e.Code,
			Msg:  e.Msg,
		})
		return
	}
	// 非 BizError 兜底
	c.JSON(http.StatusOK, Response{
		Code: errorcode.CodeUnknown,
		Msg:  err.Error(),
	})
}
