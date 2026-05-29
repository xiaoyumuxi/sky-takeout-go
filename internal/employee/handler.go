package employee

import (
	"strconv"

	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理员工相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建员工 Handler。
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

func (h *Handler) Page(c *gin.Context) {
	var req PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	page, err := h.svc.PageQuery(c.Request.Context(), req)
	if err != nil {
		web.FailMsg(c, "查询员工失败")
		return
	}
	web.Success(c, page)
}

func (h *Handler) Save(c *gin.Context) {
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Save(c.Request.Context(), req, currentUserID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		web.FailMsg(c, "员工ID错误")
		return
	}

	emp, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, emp)
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Update(c.Request.Context(), req, currentUserID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	status, err := strconv.Atoi(c.Param("status"))
	if err != nil {
		web.FailMsg(c, "状态参数错误")
		return
	}

	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		web.FailMsg(c, "员工ID错误")
		return
	}

	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.UpdateStatus(c.Request.Context(), id, currentUserID, status); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) ToggleStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		web.FailMsg(c, "员工ID错误")
		return
	}

	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.ToggleStatus(c.Request.Context(), id, currentUserID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		web.FailMsg(c, "员工ID错误")
		return
	}

	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id, currentUserID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) UpdatePassword(c *gin.Context) {
	var req PasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.UpdatePassword(c.Request.Context(), currentUserID, req); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Current(c *gin.Context) {
	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	emp, err := h.svc.Current(c.Request.Context(), currentUserID)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, emp)
}

func (h *Handler) Logout(c *gin.Context) {
	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.Logout(c.Request.Context(), currentUserID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}
