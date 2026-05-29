package category

import (
	"strconv"

	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理分类相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建分类 Handler。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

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

func (h *Handler) Page(c *gin.Context) {
	var req PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}

	page, err := h.svc.PageQuery(c.Request.Context(), req)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, page)
}

func (h *Handler) List(c *gin.Context) {
	categories, err := h.svc.ListByType(c.Request.Context(), c.Query("type"))
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, categories)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	category, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, category)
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
		web.FailMsg(c, "分类ID错误")
		return
	}

	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if err := h.svc.UpdateStatus(c.Request.Context(), id, status, currentUserID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

// UpdateStatusCompat 兼容 PUT /category/status/:value 两种语义：
// 带 query id 则视为设置具体状态，否则切换状态。
func (h *Handler) UpdateStatusCompat(c *gin.Context) {
	currentUserID, ok := auth.EmployeeID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}

	if queryID := c.Query("id"); queryID != "" {
		status, err := strconv.Atoi(c.Param("value"))
		if err != nil {
			web.FailMsg(c, "状态参数错误")
			return
		}
		id, err := strconv.ParseInt(queryID, 10, 64)
		if err != nil {
			web.FailMsg(c, "分类ID错误")
			return
		}
		if err := h.svc.UpdateStatus(c.Request.Context(), id, status, currentUserID); err != nil {
			web.Fail(c, err)
			return
		}
		web.Success(c, nil)
		return
	}

	id, ok := parseIDParam(c, "value")
	if !ok {
		return
	}
	if err := h.svc.ToggleStatus(c.Request.Context(), id, currentUserID); err != nil {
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
		web.FailMsg(c, "分类ID错误")
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func parseIDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		web.FailMsg(c, "分类ID错误")
		return 0, false
	}
	return id, true
}
