package controller

import (
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderController struct {
	orderService *service.OrderService
}

func NewOrderController(orderService *service.OrderService) *OrderController {
	return &OrderController{
		orderService: orderService,
	}
}

func (oc *OrderController) Submit(c *gin.Context) {
	var req dto.OrderSubmitDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	submitVO, err := oc.orderService.Submit(req, userID)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, submitVO)
}

func (oc *OrderController) Payment(c *gin.Context) {
	var req dto.OrderPaymentDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.Payment(req, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) PaymentCompat(c *gin.Context) {
	var req dto.OrderPaymentDTO
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.Payment(req, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) UserList(c *gin.Context) {
	var req dto.UserOrderPageQueryDTO

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	pageResult, err := oc.orderService.UserPageQuery(req, userID)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, pageResult)
}

func (oc *OrderController) UserDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, "订单ID错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	orderVO, err := oc.orderService.UserGetDetail(id, userID)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, orderVO)
}

func (oc *OrderController) UserCancel(c *gin.Context) {
	var req dto.OrderCancelDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.UserCancel(req.ID, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) UserCancelByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, "订单ID错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.UserCancel(id, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Remind(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.Remind(req.ID, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) RemindByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, "订单ID错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.Remind(id, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Again(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.Again(req.ID, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) AgainByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, "订单ID错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := oc.orderService.Again(id, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Page(c *gin.Context) {
	var req dto.OrderPageQueryDTO

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	pageResult, err := oc.orderService.PageQuery(req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, pageResult)
}

func (oc *OrderController) GetDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, "订单ID错误")
		return
	}

	orderVO, err := oc.orderService.GetDetail(id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, orderVO)
}

func (oc *OrderController) Confirm(c *gin.Context) {
	var req dto.OrderConfirmDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	if err := oc.orderService.Confirm(req.ID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Reject(c *gin.Context) {
	var req dto.OrderRejectDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	if err := oc.orderService.Reject(req.ID, req.RejectionReason); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Cancel(c *gin.Context) {
	var req dto.OrderCancelDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	if err := oc.orderService.Cancel(req.ID, req.CancelReason); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Delivery(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, "订单ID错误")
		return
	}

	if err := oc.orderService.Delivery(id); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Complete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, "订单ID错误")
		return
	}

	if err := oc.orderService.Complete(id); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (oc *OrderController) Statistics(c *gin.Context) {
	stats, err := oc.orderService.Statistics()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, stats)
}
