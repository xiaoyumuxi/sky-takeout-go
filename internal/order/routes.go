package order

import "github.com/gin-gonic/gin"

// RegisterAdmin 注册管理端订单路由到 /admin/order。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	g := authed.Group("/order")
	g.GET("/conditionSearch", h.Page)
	g.GET("/details/:id", h.GetDetail)
	g.PUT("/confirm", h.Confirm)
	g.PUT("/reject", h.Reject)
	g.PUT("/rejection", h.Reject)
	g.PUT("/cancel", h.Cancel)
	g.PUT("/delivery/:id", h.Delivery)
	g.PUT("/complete/:id", h.Complete)
	g.GET("/statistics", h.Statistics)
}

// RegisterUser 注册用户端订单路由到 /user/order。
func (h *Handler) RegisterUser(authed *gin.RouterGroup) {
	g := authed.Group("/order")
	g.POST("/submit", h.Submit)
	g.POST("/payment", h.Payment)
	g.PUT("/payment", h.PaymentCompat)
	g.GET("/list", h.UserList)
	g.GET("/userPage", h.UserList)
	g.GET("/historyOrders", h.UserList)
	g.GET("/orderDetail/:id", h.UserDetail)
	g.PUT("/cancel", h.UserCancel)
	g.PUT("/cancel/:id", h.UserCancelByID)
	g.POST("/remind", h.Remind)
	g.GET("/reminder/:id", h.RemindByID)
	g.POST("/again", h.Again)
	g.POST("/repetition/:id", h.AgainByID)
}
