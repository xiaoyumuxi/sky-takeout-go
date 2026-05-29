package setmeal

import "github.com/gin-gonic/gin"

// RegisterAdmin 注册管理端套餐路由到 /admin/setmeal。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	g := authed.Group("/setmeal")
	g.GET("/page", h.Page)
	g.GET("/list", h.List)
	g.POST("", h.Save)
	g.GET("/:id", h.GetByID)
	g.PUT("", h.Update)
	g.POST("/status/:status", h.UpdateStatus)
	g.PUT("/status/:value", h.UpdateStatusCompat)
	g.DELETE("", h.Delete)
}

// RegisterUser 注册用户端套餐路由到 /user/setmeal。
func (h *Handler) RegisterUser(authed *gin.RouterGroup) {
	g := authed.Group("/setmeal")
	g.GET("/list", h.List)
	g.GET("/dish/:id", h.GetByID)
}
