package controller

import (
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService        *service.UserService
	addressBookService *service.AddressBookService
	dishService        *service.DishService
	setmealService     *service.SetmealService
}

func NewUserController(
	userService *service.UserService,
	addressBookService *service.AddressBookService,
	dishService *service.DishService,
	setmealService *service.SetmealService,
) *UserController {
	return &UserController{
		userService:        userService,
		addressBookService: addressBookService,
		dishService:        dishService,
		setmealService:     setmealService,
	}
}

func (uc *UserController) Login(c *gin.Context) {
	var req dto.UserLoginDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	loginVO, err := uc.userService.Login(req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, loginVO)
}

func (uc *UserController) SaveAddress(c *gin.Context) {
	var req dto.AddressBookDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := uc.addressBookService.Save(req, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (uc *UserController) ListAddress(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	addresses, err := uc.addressBookService.List(userID)
	if err != nil {
		response.Error(c, "查询地址列表失败")
		return
	}

	response.Success(c, addresses)
}

func (uc *UserController) GetAddressByID(c *gin.Context) {
	id, ok := parseUserIDParam(c, "id", "地址ID错误")
	if !ok {
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	address, err := uc.addressBookService.GetByID(id, userID)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, address)
}

func (uc *UserController) GetDefaultAddress(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	address, err := uc.addressBookService.GetDefault(userID)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, address)
}

func (uc *UserController) UpdateAddress(c *gin.Context) {
	var req dto.AddressBookDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := uc.addressBookService.Update(req, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (uc *UserController) SetDefaultAddress(c *gin.Context) {
	var req dto.AddressBookDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := uc.addressBookService.SetDefault(req.ID, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (uc *UserController) DeleteAddress(c *gin.Context) {
	idText := c.Param("id")
	if idText == "" {
		idText = c.Query("id")
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		response.Error(c, "地址ID错误")
		return
	}

	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Error(c, "未登录")
		return
	}

	if err := uc.addressBookService.Delete(id, userID); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

func (uc *UserController) ListDish(c *gin.Context) {
	dishes, err := uc.dishService.ListByCategoryID(c.Query("categoryId"))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, dishes)
}

func (uc *UserController) ListSetmeal(c *gin.Context) {
	setmeals, err := uc.setmealService.ListByCategoryID(c.Query("categoryId"))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, setmeals)
}

func getCurrentUserID(c *gin.Context) (int64, bool) {
	value, exists := c.Get("userId")
	if !exists {
		return 0, false
	}

	id, ok := value.(int64)
	if !ok {
		return 0, false
	}

	return id, true
}

func parseUserIDParam(c *gin.Context, paramName string, errorMessage string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(paramName), 10, 64)
	if err != nil {
		response.Error(c, errorMessage)
		return 0, false
	}

	return id, true
}
