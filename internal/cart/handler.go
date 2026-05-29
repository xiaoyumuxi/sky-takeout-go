package cart

import (
	"strconv"

	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理购物车相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建购物车 Handler。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Add(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Add(c.Request.Context(), req, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	items, err := h.svc.List(c.Request.Context(), userID)
	if err != nil {
		web.FailMsg(c, "查询购物车失败")
		return
	}
	web.Success(c, items)
}

func (h *Handler) Clean(c *gin.Context) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Clean(c.Request.Context(), userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Sub(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Sub(c.Request.Context(), req, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Delete(c *gin.Context) {
	idText := c.Param("id")
	if idText == "" {
		idText = c.Query("id")
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		web.FailMsg(c, "购物车ID错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) UpdateNumber(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.UpdateNumber(c.Request.Context(), req, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

// RegisterUser 注册用户端购物车路由到 /user/shoppingCart。
func (h *Handler) RegisterUser(authed *gin.RouterGroup) {
	g := authed.Group("/shoppingCart")
	g.POST("", h.Add)
	g.POST("/add", h.Add)
	g.GET("/list", h.List)
	g.DELETE("/clean", h.Clean)
	g.POST("/sub", h.Sub)
	g.PUT("", h.UpdateNumber)
	g.DELETE("", h.Delete)
	g.DELETE("/:id", h.Delete)
}
