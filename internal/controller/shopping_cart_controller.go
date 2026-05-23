package controller

import (
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ShoppingCartController struct {
	shoppingCartService *service.ShoppingCartService
}

func NewShoppingCartController(shoppingCartService *service.ShoppingCartService) *ShoppingCartController {
	return &ShoppingCartController{
		shoppingCartService: shoppingCartService,
	}
}

func (scc *ShoppingCartController) Add(c *gin.Context) {
	var req dto.ShoppingCartDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := scc.shoppingCartService.Add(req, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (scc *ShoppingCartController) List(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	carts, err := scc.shoppingCartService.List(userID)
	if err != nil {
		response.Error(c, "查询购物车失败")
		return
	}

	response.Success(c, carts)
}

func (scc *ShoppingCartController) Clean(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := scc.shoppingCartService.Clean(userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (scc *ShoppingCartController) Sub(c *gin.Context) {
	var req dto.ShoppingCartDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := scc.shoppingCartService.Sub(req, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (scc *ShoppingCartController) Delete(c *gin.Context) {
	idText := c.Param("id")
	if idText == "" {
		idText = c.Query("id")
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		response.Error(c, "购物车ID错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := scc.shoppingCartService.Delete(id, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (scc *ShoppingCartController) UpdateNumber(c *gin.Context) {
	var req dto.ShoppingCartDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := scc.shoppingCartService.UpdateNumber(req, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}
