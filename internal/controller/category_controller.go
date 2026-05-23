package controller

import (
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CategoryController struct {
	categoryService *service.CategoryService
}

func NewCategoryController(categoryService *service.CategoryService) *CategoryController {
	return &CategoryController{
		categoryService: categoryService,
	}
}

func (cc *CategoryController) Save(c *gin.Context) {
	var req dto.CategorySaveDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := cc.categoryService.Save(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (cc *CategoryController) Page(c *gin.Context) {
	var req dto.CategoryPageQueryDTO

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	pageResult, err := cc.categoryService.PageQuery(req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, pageResult)
}

func (cc *CategoryController) List(c *gin.Context) {
	categories, err := cc.categoryService.ListByType(c.Query("type"))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, categories)
}

func (cc *CategoryController) GetByID(c *gin.Context) {
	id, ok := parseCategoryIDParam(c, "id")
	if !ok {
		return
	}

	category, err := cc.categoryService.GetByID(id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, category)
}

func (cc *CategoryController) Update(c *gin.Context) {
	var req dto.CategoryUpdateDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := cc.categoryService.Update(req, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (cc *CategoryController) UpdateStatus(c *gin.Context) {
	status, err := strconv.Atoi(c.Param("status"))
	if err != nil {
		response.Error(c, "状态参数错误")
		return
	}

	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		response.Error(c, "分类ID错误")
		return
	}

	currentUserID, ok := getCurrentEmployeeID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := cc.categoryService.UpdateStatus(id, status, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (cc *CategoryController) UpdateStatusCompat(c *gin.Context) {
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
			response.Error(c, "分类ID错误")
			return
		}

		if err := cc.categoryService.UpdateStatus(id, status, currentUserID); err != nil {
			response.Error(c, err.Error())
			return
		}

		response.Success(c, nil)
		return
	}

	id, ok := parseCategoryIDParam(c, "value")
	if !ok {
		return
	}

	if err := cc.categoryService.ToggleStatus(id, currentUserID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (cc *CategoryController) Delete(c *gin.Context) {
	idText := c.Param("id")
	if idText == "" {
		idText = c.Query("id")
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		response.Error(c, "分类ID错误")
		return
	}

	if err := cc.categoryService.Delete(id); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func parseCategoryIDParam(c *gin.Context, paramName string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(paramName), 10, 64)
	if err != nil {
		response.Error(c, "分类ID错误")
		return 0, false
	}

	return id, true
}
