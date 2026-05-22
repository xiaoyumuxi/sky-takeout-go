package service

import (
	"errors"
	"fmt"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/vo"
	"strconv"
	"strings"
	"time"
)

type DishService struct {
	dishRepository     *repository.DishRepository
	categoryRepository *repository.CategoryRepository
}

func NewDishService(dishRepository *repository.DishRepository, categoryRepository *repository.CategoryRepository) *DishService {
	return &DishService{
		dishRepository:     dishRepository,
		categoryRepository: categoryRepository,
	}
}

func (s *DishService) Save(req dto.DishSaveDTO, currentUserID int64) error {
	dish, flavors, err := s.buildDishForSave(req, currentUserID)
	if err != nil {
		return err
	}

	exists, err := s.dishRepository.ExistsByName(dish.Name)
	if err != nil {
		return errors.New("查询菜品名称失败")
	}
	if exists {
		return errors.New("菜品名称已存在")
	}

	if err := s.dishRepository.SaveWithFlavors(dish, flavors); err != nil {
		return errors.New("新增菜品失败")
	}

	return nil
}

func (s *DishService) PageQuery(req dto.DishPageQueryDTO) (*vo.PageResult, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	categoryID, err := parseOptionalInt64(req.CategoryID, "分类ID")
	if err != nil {
		return nil, err
	}

	status, err := parseOptionalStatus(req.Status)
	if err != nil {
		return nil, err
	}

	dishes, total, err := s.dishRepository.PageQuery(strings.TrimSpace(req.Name), categoryID, status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &vo.PageResult{
		Total:   total,
		Records: dishVOList(dishes, nil),
	}, nil
}

func (s *DishService) ListByCategoryID(categoryIDText string) ([]vo.DishVO, error) {
	categoryID, err := parseRequiredInt64(categoryIDText, "分类ID")
	if err != nil {
		return nil, err
	}

	dishes, err := s.dishRepository.ListByCategoryID(categoryID)
	if err != nil {
		return nil, errors.New("查询菜品列表失败")
	}

	return dishVOList(dishes, nil), nil
}

func (s *DishService) GetByID(id int64) (*vo.DishVO, error) {
	dish, err := s.dishRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	flavors, err := s.dishRepository.FindFlavorsByDishID(id)
	if err != nil {
		return nil, errors.New("查询菜品口味失败")
	}

	dishVO := dishToVO(*dish, flavors)
	return &dishVO, nil
}

func (s *DishService) Update(req dto.DishUpdateDTO, currentUserID int64) error {
	if req.ID <= 0 {
		return errors.New("菜品ID错误")
	}

	dish, flavors, err := s.buildDishForUpdate(req, currentUserID)
	if err != nil {
		return err
	}

	if _, err := s.dishRepository.FindByID(req.ID); err != nil {
		return err
	}

	exists, err := s.dishRepository.ExistsByNameExcludeID(dish.Name, req.ID)
	if err != nil {
		return errors.New("查询菜品名称失败")
	}
	if exists {
		return errors.New("菜品名称已存在")
	}

	if err := s.dishRepository.UpdateWithFlavors(dish, flavors); err != nil {
		return errors.New("修改菜品失败")
	}

	return nil
}

func (s *DishService) UpdateStatus(id int64, status int, currentUserID int64) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(停售)或者1(起售)")
	}

	if _, err := s.dishRepository.FindByID(id); err != nil {
		return err
	}

	if err := s.dishRepository.UpdateStatus(id, status, currentUserID); err != nil {
		return errors.New("修改菜品状态失败")
	}

	return nil
}

func (s *DishService) ToggleStatus(id int64, currentUserID int64) error {
	dish, err := s.dishRepository.FindByID(id)
	if err != nil {
		return err
	}

	status := 1
	if dish.Status == 1 {
		status = 0
	}

	return s.UpdateStatus(id, status, currentUserID)
}

func (s *DishService) Delete(ids []int64) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的菜品")
	}

	dishes, err := s.dishRepository.FindByIDs(ids)
	if err != nil {
		return errors.New("查询菜品失败")
	}
	if len(dishes) != len(ids) {
		return errors.New("部分菜品不存在")
	}

	for _, dish := range dishes {
		if dish.Status == 1 {
			return errors.New("起售中的菜品不能删除")
		}
	}

	setmealCount, err := s.dishRepository.CountSetmealByDishIDs(ids)
	if err != nil {
		return errors.New("检查套餐关联失败")
	}
	if setmealCount > 0 {
		return errors.New("菜品关联了套餐，不能删除")
	}

	if err := s.dishRepository.DeleteByIDs(ids); err != nil {
		return errors.New("删除菜品失败")
	}

	return nil
}

func (s *DishService) buildDishForSave(req dto.DishSaveDTO, currentUserID int64) (*model.Dish, []model.DishFlavor, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, nil, errors.New("菜品名称不能为空")
	}

	categoryID, err := parseRequiredInterfaceInt64(req.CategoryID, "分类ID")
	if err != nil {
		return nil, nil, err
	}
	if err := s.validateDishCategory(categoryID); err != nil {
		return nil, nil, err
	}

	price, err := parseRequiredPrice(req.Price)
	if err != nil {
		return nil, nil, err
	}

	status, err := parseOptionalInterfaceStatus(req.Status)
	if err != nil {
		return nil, nil, err
	}

	detail := strings.TrimSpace(req.Detail)
	if detail == "" {
		return nil, nil, errors.New("菜品描述不能为空")
	}

	now := time.Now()
	dish := &model.Dish{
		Name:       name,
		CategoryID: categoryID,
		Price:      price,
		Pic:        req.Pic,
		Detail:     detail,
		Status:     status,
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}

	flavors := buildDishFlavors(req.Flavors)
	return dish, flavors, nil
}

func (s *DishService) buildDishForUpdate(req dto.DishUpdateDTO, currentUserID int64) (*model.Dish, []model.DishFlavor, error) {
	saveReq := dto.DishSaveDTO{
		Name:       req.Name,
		CategoryID: req.CategoryID,
		Price:      req.Price,
		Pic:        req.Pic,
		Detail:     req.Detail,
		Status:     req.Status,
		Flavors:    req.Flavors,
	}

	dish, flavors, err := s.buildDishForSave(saveReq, currentUserID)
	if err != nil {
		return nil, nil, err
	}

	dish.ID = req.ID
	return dish, flavors, nil
}

func (s *DishService) validateDishCategory(categoryID int64) error {
	category, err := s.categoryRepository.FindByID(categoryID)
	if err != nil {
		return err
	}

	if category.Type != 1 {
		return errors.New("菜品只能选择菜品分类")
	}

	return nil
}

func buildDishFlavors(reqFlavors []dto.DishFlavorDTO) []model.DishFlavor {
	flavors := make([]model.DishFlavor, 0, len(reqFlavors))
	for _, flavor := range reqFlavors {
		name := strings.TrimSpace(flavor.Name)
		list := strings.TrimSpace(flavor.List)
		if name == "" || list == "" {
			continue
		}

		flavors = append(flavors, model.DishFlavor{
			Name: name,
			List: list,
		})
	}

	return flavors
}

func parseOptionalStatus(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return -1, nil
	}

	status, err := strconv.Atoi(value)
	if err != nil {
		return -1, errors.New("状态参数错误")
	}
	if status != 0 && status != 1 {
		return -1, errors.New("状态参数非法，必须是0或者1")
	}

	return status, nil
}

func parseOptionalInterfaceStatus(value interface{}) (int, error) {
	text := valueToString(value)
	if text == "" {
		return 0, nil
	}

	status, err := strconv.Atoi(text)
	if err != nil {
		return 0, errors.New("状态参数错误")
	}
	if status != 0 && status != 1 {
		return 0, errors.New("状态参数非法，必须是0或者1")
	}

	return status, nil
}

func parseOptionalInt64(value string, fieldName string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	return parseRequiredInt64(value, fieldName)
}

func parseRequiredInt64(value string, fieldName string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("%s不能为空", fieldName)
	}

	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s必须是数字", fieldName)
	}

	return number, nil
}

func parseRequiredInterfaceInt64(value interface{}, fieldName string) (int64, error) {
	text := valueToString(value)
	if text == "" {
		return 0, fmt.Errorf("%s不能为空", fieldName)
	}

	number, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s必须是数字", fieldName)
	}

	return number, nil
}

func parseRequiredPrice(value interface{}) (float64, error) {
	text := valueToString(value)
	if text == "" {
		return 0, errors.New("价格不能为空")
	}

	price, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, errors.New("价格必须是数字")
	}
	if price <= 0 {
		return 0, errors.New("价格必须大于0")
	}

	return price, nil
}

func valueToString(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func dishVOList(dishes []model.Dish, flavorMap map[int64][]model.DishFlavor) []vo.DishVO {
	result := make([]vo.DishVO, 0, len(dishes))
	for _, dish := range dishes {
		result = append(result, dishToVO(dish, flavorMap[dish.ID]))
	}

	return result
}

func dishToVO(dish model.Dish, flavors []model.DishFlavor) vo.DishVO {
	return vo.DishVO{
		ID:         dish.ID,
		Name:       dish.Name,
		CategoryID: dish.CategoryID,
		Price:      dish.Price,
		Pic:        dish.Pic,
		Detail:     dish.Detail,
		Status:     dish.Status,
		UpdateTime: dish.UpdateTime,
		Flavors:    dishFlavorVOList(flavors),
	}
}

func dishFlavorVOList(flavors []model.DishFlavor) []vo.DishFlavorVO {
	result := make([]vo.DishFlavorVO, 0, len(flavors))
	for _, flavor := range flavors {
		result = append(result, vo.DishFlavorVO{
			ID:     flavor.ID,
			DishID: flavor.DishID,
			Name:   flavor.Name,
			List:   flavor.List,
		})
	}

	return result
}
