package controller

import (
	"sky-takeout-go/internal/utils/response"
	"sky-takeout-go/internal/vo"

	"github.com/gin-gonic/gin"
)

type MessageController struct{}

func NewMessageController() *MessageController {
	return &MessageController{}
}

func (mc *MessageController) Page(c *gin.Context) {
	response.Success(c, vo.PageResult{
		Total:   0,
		Records: []interface{}{},
	})
}

func (mc *MessageController) CountUnread(c *gin.Context) {
	response.Success(c, 0)
}

func (mc *MessageController) BatchRead(c *gin.Context) {
	response.Success(c, nil)
}

func (mc *MessageController) Read(c *gin.Context) {
	response.Success(c, nil)
}
