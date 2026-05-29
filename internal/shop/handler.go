package shop

import (
	"strconv"

	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理店铺状态相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建店铺 Handler。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) GetStatus(c *gin.Context) {
	status, err := h.svc.GetStatus(c.Request.Context())
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, status)
}

func (h *Handler) SetStatus(c *gin.Context) {
	status, err := strconv.Atoi(c.Param("status"))
	if err != nil {
		web.FailMsg(c, "店铺状态参数错误")
		return
	}
	if err := h.svc.SetStatus(c.Request.Context(), status); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

// GetPhone 返回店铺电话（占位，与原版一致返回空字符串）。
func (h *Handler) GetPhone(c *gin.Context) {
	web.Success(c, "")
}

// RegisterAdmin 注册管理端店铺路由到 /admin/shop。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	g := authed.Group("/shop")
	g.GET("/status", h.GetStatus)
	g.PUT("/:status", h.SetStatus)
}

// RegisterUser 注册用户端店铺路由到 /user/shop。
func (h *Handler) RegisterUser(authed *gin.RouterGroup) {
	g := authed.Group("/shop")
	g.GET("/status", h.GetStatus)
	g.GET("/phone", h.GetPhone)
}
