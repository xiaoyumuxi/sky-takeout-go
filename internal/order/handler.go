package order

import (
	"strconv"

	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理订单相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建订单 Handler。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// === 用户端 ===

func (h *Handler) Submit(c *gin.Context) {
	var req SubmitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}
	resp, err := h.svc.Submit(c.Request.Context(), req, userID)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, resp)
}

func (h *Handler) Payment(c *gin.Context) {
	var req PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	h.pay(c, req)
}

// PaymentCompat 兼容 PUT /order/payment（表单提交）。
func (h *Handler) PaymentCompat(c *gin.Context) {
	var req PaymentRequest
	if err := c.ShouldBind(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	h.pay(c, req)
}

func (h *Handler) pay(c *gin.Context, req PaymentRequest) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}
	if err := h.svc.Payment(c.Request.Context(), req, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) UserList(c *gin.Context) {
	var req UserPageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}
	page, err := h.svc.UserPageQuery(c.Request.Context(), req, userID)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, page)
}

func (h *Handler) UserDetail(c *gin.Context) {
	id, ok := h.parseID(c, "id")
	if !ok {
		return
	}
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}
	view, err := h.svc.UserGetDetail(c.Request.Context(), id, userID)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, view)
}

func (h *Handler) UserCancel(c *gin.Context) {
	var req CancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	h.userCancel(c, req.ID)
}

func (h *Handler) UserCancelByID(c *gin.Context) {
	id, ok := h.parseID(c, "id")
	if !ok {
		return
	}
	h.userCancel(c, id)
}

func (h *Handler) userCancel(c *gin.Context, orderID int64) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}
	if err := h.svc.UserCancel(c.Request.Context(), orderID, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Remind(c *gin.Context) {
	var req IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	h.remind(c, req.ID)
}

func (h *Handler) RemindByID(c *gin.Context) {
	id, ok := h.parseID(c, "id")
	if !ok {
		return
	}
	h.remind(c, id)
}

func (h *Handler) remind(c *gin.Context, orderID int64) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}
	if err := h.svc.Remind(c.Request.Context(), orderID, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Again(c *gin.Context) {
	var req IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	h.again(c, req.ID)
}

func (h *Handler) AgainByID(c *gin.Context) {
	id, ok := h.parseID(c, "id")
	if !ok {
		return
	}
	h.again(c, id)
}

func (h *Handler) again(c *gin.Context, orderID int64) {
	userID, ok := auth.UserID(c)
	if !ok {
		web.Fail(c, web.ErrUnauthorized)
		return
	}
	if err := h.svc.Again(c.Request.Context(), orderID, userID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

// === 管理端 ===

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

func (h *Handler) GetDetail(c *gin.Context) {
	id, ok := h.parseID(c, "id")
	if !ok {
		return
	}
	view, err := h.svc.GetDetail(c.Request.Context(), id)
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, view)
}

func (h *Handler) Confirm(c *gin.Context) {
	var req ConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	if err := h.svc.Confirm(c.Request.Context(), req.ID); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Reject(c *gin.Context) {
	var req RejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	if err := h.svc.Reject(c.Request.Context(), req.ID, req.RejectionReason); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Cancel(c *gin.Context) {
	var req CancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "参数错误")
		return
	}
	if err := h.svc.Cancel(c.Request.Context(), req.ID, req.CancelReason); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Delivery(c *gin.Context) {
	id, ok := h.parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delivery(c.Request.Context(), id); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Complete(c *gin.Context) {
	id, ok := h.parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Complete(c.Request.Context(), id); err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, nil)
}

func (h *Handler) Statistics(c *gin.Context) {
	stats, err := h.svc.Statistics(c.Request.Context())
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, stats)
}

func (h *Handler) parseID(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		web.FailMsg(c, "订单ID错误")
		return 0, false
	}
	return id, true
}
