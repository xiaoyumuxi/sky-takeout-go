package controller

import (
	"errors"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type DishController struct {
	dishService *service.DishService
}

func NewDishController(dishService *service.DishService) *DishController {
	return &DishController{
		dishService: dishService,
	}
}

func (dc *DishController) Save(c *gin.Context) {
	var req dto.DishSaveDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := dc.dishService.Save(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (dc *DishController) Page(c *gin.Context) {
	var req dto.DishPageQueryDTO

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	pageResult, err := dc.dishService.PageQuery(req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, pageResult)
}

func (dc *DishController) List(c *gin.Context) {
	dishes, err := dc.dishService.ListByCategoryID(c.Query("categoryId"))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, dishes)
}

func (dc *DishController) GetByID(c *gin.Context) {
	id, ok := parseDishIDParam(c, "id")
	if !ok {
		return
	}

	dish, err := dc.dishService.GetByID(id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, dish)
}

func (dc *DishController) Update(c *gin.Context) {
	var req dto.DishUpdateDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := dc.dishService.Update(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (dc *DishController) UpdateStatus(c *gin.Context) {
	status, err := strconv.Atoi(c.Param("status"))
	if err != nil {
		response.Error(c, "状态参数错误")
		return
	}

	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		response.Error(c, "菜品ID错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := dc.dishService.UpdateStatus(id, status, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (dc *DishController) UpdateStatusCompat(c *gin.Context) {
	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	queryID := c.Query("id")
	if queryID != "" {
		status, err := strconv.Atoi(c.Param("value"))
		if err != nil {
			response.Error(c, "状态参数错误")
			return
		}

		id, err := strconv.ParseInt(queryID, 10, 64)
		if err != nil {
			response.Error(c, "菜品ID错误")
			return
		}

		if err := dc.dishService.UpdateStatus(id, status, currentUserID); err != nil {
			response.Error(c, err.Error())
			return
		}

		response.Success(c, nil)
		return
	}

	id, ok := parseDishIDParam(c, "value")
	if !ok {
		return
	}

	if err := dc.dishService.ToggleStatus(id, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (dc *DishController) Delete(c *gin.Context) {
	ids, err := parseDishIDs(c.Query("ids"))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if err := dc.dishService.Delete(ids); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func parseDishIDParam(c *gin.Context, paramName string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(paramName), 10, 64)
	if err != nil {
		response.Error(c, "菜品ID错误")
		return 0, false
	}

	return id, true
}

func parseDishIDs(idsText string) ([]int64, error) {
	idsText = strings.TrimSpace(idsText)
	if idsText == "" {
		return nil, errors.New("菜品ID不能为空")
	}

	parts := strings.Split(idsText, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			return nil, errors.New("菜品ID错误")
		}
		ids = append(ids, id)
	}

	return ids, nil
}
