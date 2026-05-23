package controller

import (
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"strconv"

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

func getCurrentEmployeeID(c *gin.Context) (int64, bool) {
	value, exists := c.Get("employeeId")
	if !exists {
		return 0, false
	}

	id, ok := value.(int64)
	if !ok {
		return 0, false
	}

	return id, true
}

func (ec *EmployeeController) Save(c *gin.Context) {
	var req dto.EmployeeSaveDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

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

func (ec *EmployeeController) GetByID(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, "员工ID错误")
		return
	}

	employee, err := ec.employeeService.GetByID(id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, employee)
}

func (ec *EmployeeController) Update(c *gin.Context) {
	var req dto.EmployeeUpdateDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := ec.employeeService.Update(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (ec *EmployeeController) UpdateStatus(c *gin.Context) {
	statusStr := c.Param("status")
	idStr := c.Query("id")

	status, err := strconv.Atoi(statusStr)
	if err != nil {
		response.Error(c, "状态参数错误")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, "员工ID错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := ec.employeeService.UpdateStatus(id, status, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (ec *EmployeeController) ToggleStatus(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, "员工ID错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := ec.employeeService.ToggleStatus(id, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (ec *EmployeeController) Delete(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, "员工ID错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := ec.employeeService.Delete(id, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (ec *EmployeeController) UpdatePassword(c *gin.Context) {
	var req dto.EmployeePasswordDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := ec.employeeService.UpdatePassword(currentUserID, req); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (ec *EmployeeController) Current(c *gin.Context) {
	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	employee, err := ec.employeeService.Current(currentUserID)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, employee)
}

func (ec *EmployeeController) Logout(c *gin.Context) {
	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := ec.employeeService.Logout(currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}
