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

type SetmealController struct {
	setmealService *service.SetmealService
}

func NewSetmealController(setmealService *service.SetmealService) *SetmealController {
	return &SetmealController{
		setmealService: setmealService,
	}
}

func (sc *SetmealController) Save(c *gin.Context) {
	var req dto.SetmealSaveDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := sc.setmealService.Save(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (sc *SetmealController) Page(c *gin.Context) {
	var req dto.SetmealPageQueryDTO

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	pageResult, err := sc.setmealService.PageQuery(req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, pageResult)
}

func (sc *SetmealController) GetByID(c *gin.Context) {
	id, ok := parseSetmealIDParam(c, "id")
	if !ok {
		return
	}

	setmeal, err := sc.setmealService.GetByID(id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, setmeal)
}

func (sc *SetmealController) List(c *gin.Context) {
	setmeals, err := sc.setmealService.ListByCategoryID(c.Query("categoryId"))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, setmeals)
}

func (sc *SetmealController) Update(c *gin.Context) {
	var req dto.SetmealUpdateDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := sc.setmealService.Update(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (sc *SetmealController) UpdateStatus(c *gin.Context) {
	status, err := strconv.Atoi(c.Param("status"))
	if err != nil {
		response.Error(c, "状态参数错误")
		return
	}

	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		response.Error(c, "套餐ID错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := sc.setmealService.UpdateStatus(id, status, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (sc *SetmealController) UpdateStatusCompat(c *gin.Context) {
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
			response.Error(c, "套餐ID错误")
			return
		}

		if err := sc.setmealService.UpdateStatus(id, status, currentUserID); err != nil {
			response.Error(c, err.Error())
			return
		}

		response.Success(c, nil)
		return
	}

	id, ok := parseSetmealIDParam(c, "value")
	if !ok {
		return
	}

	if err := sc.setmealService.ToggleStatus(id, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (sc *SetmealController) Delete(c *gin.Context) {
	ids, err := parseSetmealIDs(c.Query("ids"))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if err := sc.setmealService.Delete(ids); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func parseSetmealIDParam(c *gin.Context, paramName string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(paramName), 10, 64)
	if err != nil {
		response.Error(c, "套餐ID错误")
		return 0, false
	}

	return id, true
}

func parseSetmealIDs(idsText string) ([]int64, error) {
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
