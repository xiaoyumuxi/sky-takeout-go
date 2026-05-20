package controller

import (
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/pkg/response"

	"github.com/gin-gonic/gin"
)

type EmployeeController struct{}

func NewEmployeeController() *EmployeeController {
	return &EmployeeController{}
}

func (ec *EmployeeController) Login(c *gin.Context) {
	var req dto.EmployeeLoginDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	// todo: 登录逻辑写死了，后面需要修改
	if req.Username != "admin" || req.Password != "123456" {
		response.Error(c, "用户名或密码错误")
		return
	}

	response.Success(c, gin.H{
		"id":       1,
		"userName": "admin",
		"name":     "管理员",
		"token":    "test-token",
	})
}
