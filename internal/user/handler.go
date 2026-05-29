package user

import (
	"strconv"

	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理用户登录与地址簿相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建用户 Handler。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	resp, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, resp)
}

func (h *Handler) SaveAddress(c *gin.Context) {
	var req AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.SaveAddress(c.Request.Context(), req, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) ListAddress(c *gin.Context) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	addresses, err := h.svc.ListAddress(c.Request.Context(), userID)
	if err != nil {
		web.FailMsg(c, "查询地址列表失败")
		return
	}
	web.Success(c, addresses)
}

func (h *Handler) GetAddressByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		web.FailMsg(c, "地址ID错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	address, err := h.svc.GetAddress(c.Request.Context(), id, userID)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, address)
}

func (h *Handler) GetDefaultAddress(c *gin.Context) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	address, err := h.svc.GetDefaultAddress(c.Request.Context(), userID)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, address)
}

func (h *Handler) UpdateAddress(c *gin.Context) {
	var req AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.UpdateAddress(c.Request.Context(), req, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) SetDefaultAddress(c *gin.Context) {
	var req AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.SetDefaultAddress(c.Request.Context(), req.ID, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) DeleteAddress(c *gin.Context) {
	idText := c.Param("id")
	if idText == "" {
		idText = c.Query("id")
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		web.FailMsg(c, "地址ID错误")
		return
	}

	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.DeleteAddress(c.Request.Context(), id, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

// RegisterLogin 注册用户端登录路由到 /user/user。
func (h *Handler) RegisterLogin(public *gin.RouterGroup) {
	public.POST("/login", h.Login)
}

// RegisterUser 注册用户端地址簿路由到 /user/addressBook。
func (h *Handler) RegisterUser(authed *gin.RouterGroup) {
	g := authed.Group("/addressBook")
	g.POST("", h.SaveAddress)
	g.GET("/list", h.ListAddress)
	g.GET("/default", h.GetDefaultAddress)
	g.PUT("/default", h.SetDefaultAddress)
	g.GET("/:id", h.GetAddressByID)
	g.PUT("", h.UpdateAddress)
	g.DELETE("", h.DeleteAddress)
	g.DELETE("/:id", h.DeleteAddress)
}
