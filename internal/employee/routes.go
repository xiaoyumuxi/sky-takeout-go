package employee

import "github.com/gin-gonic/gin"

// RegisterLogin 注册免鉴权的员工登录路由到 /admin/employee。
func (h *Handler) RegisterLogin(public *gin.RouterGroup) {
	public.POST("/login", h.Login)
}

// RegisterAdmin 注册已鉴权的管理端员工路由到 /admin/employee。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	g := authed.Group("/employee")
	g.GET("/page", h.Page)
	g.GET("/current", h.Current)
	g.POST("", h.Save)
	g.POST("/add", h.Save)
	g.GET("/:id", h.GetByID)
	g.PUT("", h.Update)
	g.PUT("/update", h.Update)
	g.POST("/status/:status", h.UpdateStatus)
	g.PUT("/status/:id", h.ToggleStatus)
	g.DELETE("/delete/:id", h.Delete)
	g.PUT("/password", h.UpdatePassword)
	g.PUT("/fixpwd", h.UpdatePassword)
	g.PUT("/editPassword", h.UpdatePassword)
	g.POST("/logout", h.Logout)
}
