package response

import (
	"errors"
	"net/http"

	"sky-takeout-go/internal/utils/errorcode"

	"github.com/gin-gonic/gin"
)

// Response ：统一的返回格式，标准三段式
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    errorcode.CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

// Error 返回错误信息（code=0），兼容旧版直接传字符串
func Error(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: message,
	})
}

// Fail 返回带错误码的业务错误，自动识别 BizError
func Fail(c *gin.Context, err error) {
	var e *errorcode.BizError
	if errors.As(err, &e) {
		c.JSON(http.StatusOK, Response{
			Code:    e.Code,
			Message: e.Msg,
		})
		return
	}
	// 非 BizError 兜底
	c.JSON(http.StatusOK, Response{
		Code:    errorcode.CodeUnknown,
		Message: err.Error(),
	})
}
