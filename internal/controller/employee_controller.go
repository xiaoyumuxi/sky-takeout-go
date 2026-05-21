package controller

import (
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/pkg/response"

	"github.com/gin-gonic/gin"
)

type EmployeeController struct {
	employeeService *service.EmployeeService
}

func NewEmployeeController(employeeService *service.EmployeeService) *EmployeeController {
	return &EmployeeController{
		// 有关业务逻辑处理的部分都被放在service层了
		employeeService: employeeService,
	}
}

func (ec *EmployeeController) Login(c *gin.Context) {
	var req dto.EmployeeLoginDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	loginVO, err := ec.employeeService.Login(req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, loginVO)
}

func (ec *EmployeeController) Page(c *gin.Context) {
	var req dto.EmployeePageQueryDTO

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	pageResult, err := ec.employeeService.PageQuery(req)
	if err != nil {
		response.Error(c, "查询员工失败")
		return
	}

	response.Success(c, pageResult)
}

func (ec *EmployeeController) Save(c *gin.Context) {
	var req dto.EmployeeSaveDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID := int64(1) // todo:临时兜底后续需要修改

	if value, exists := c.Get("employeeId"); exists {
		if id, ok := value.(int64); ok {
			currentUserID = id
		}
	}

	if err := ec.employeeService.Save(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}
