// Package message 实现系统消息接口（当前为占位实现，返回空数据）。
package message

import (
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理系统消息相关 HTTP 请求。
type Handler struct{}

// NewHandler 创建消息 Handler。
func NewHandler() *Handler { return &Handler{} }

func (h *Handler) Page(c *gin.Context) {
	web.Success(c, web.NewPage(0, []any{}))
}

func (h *Handler) CountUnread(c *gin.Context) {
	web.Success(c, 0)
}

func (h *Handler) BatchRead(c *gin.Context) {
	web.Success(c, nil)
}

func (h *Handler) Read(c *gin.Context) {
	web.Success(c, nil)
}

// RegisterAdmin 注册管理端消息路由到 /admin/messages。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	g := authed.Group("/messages")
	g.GET("/page", h.Page)
	g.GET("/countUnread", h.CountUnread)
	g.PUT("/batch", h.BatchRead)
	g.PUT("/:id", h.Read)
}
