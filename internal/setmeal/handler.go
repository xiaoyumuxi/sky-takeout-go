package setmeal

import (
	"errors"
	"strconv"
	"strings"

	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理套餐相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建套餐 Handler。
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

func (h *Handler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	view, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, view)
}

func (h *Handler) List(c *gin.Context) {
	setmeals, err := h.svc.ListByCategoryID(c.Request.Context(), c.Query("categoryId"))
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, setmeals)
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
		web.FailMsg(c, "套餐ID错误")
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

// UpdateStatusCompat 兼容 PUT /setmeal/status/:value。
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
			web.FailMsg(c, "套餐ID错误")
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
	ids, err := parseIDs(c.Query("ids"))
	if err != nil {
		web.FailMsg(c, err.Error())
		return
	}

	if err := h.svc.Delete(c.Request.Context(), ids); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func parseIDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		web.FailMsg(c, "套餐ID错误")
		return 0, false
	}
	return id, true
}

func parseIDs(idsText string) ([]int64, error) {
	idsText = strings.TrimSpace(idsText)
	if idsText == "" {
		return nil, errors.New("套餐ID不能为空")
	}
	parts := strings.Split(idsText, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			return nil, errors.New("套餐ID错误")
		}
		ids = append(ids, id)
	}
	return ids, nil
}
