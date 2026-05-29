package category

import "github.com/gin-gonic/gin"

// RegisterAdmin 注册管理端分类路由到 /admin/category。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	g := authed.Group("/category")
	g.GET("/page", h.Page)
	g.GET("/list", h.List)
	g.POST("", h.Save)
	g.GET("/:id", h.GetByID)
	g.PUT("", h.Update)
	g.POST("/status/:status", h.UpdateStatus)
	g.PUT("/status/:value", h.UpdateStatusCompat)
	g.DELETE("", h.Delete)
	g.DELETE("/:id", h.Delete)
}

// RegisterUser 注册用户端分类路由到 /user/category。
func (h *Handler) RegisterUser(authed *gin.RouterGroup) {
	g := authed.Group("/category")
	g.GET("/list", h.List)
}
