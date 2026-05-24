package controller

import (
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ShopController struct {
	shopService *service.ShopService
}

func NewShopController(shopService *service.ShopService) *ShopController {
	return &ShopController{
		shopService: shopService,
	}
}

func (sc *ShopController) GetStatus(c *gin.Context) {
	status, err := sc.shopService.GetStatus()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, status)
}

func (sc *ShopController) SetStatus(c *gin.Context) {
	status, err := strconv.Atoi(c.Param("status"))
	if err != nil {
		response.Error(c, "店铺状态参数错误")
		return
	}

	if err := sc.shopService.SetStatus(status); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (sc *ShopController) GetPhone(c *gin.Context) {
	response.Success(c, "")
}
