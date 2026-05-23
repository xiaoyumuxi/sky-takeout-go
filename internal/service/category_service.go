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

type CategoryService struct {
	categoryRepository repository.CategoryRepositoryInterface
}

func NewCategoryService(categoryRepository repository.CategoryRepositoryInterface) *CategoryService {
	return &CategoryService{
		categoryRepository: categoryRepository,
	}
}

func (s *CategoryService) Save(req dto.CategorySaveDTO, currentUserID int64) error {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("分类名称不能为空")
	}

	categoryType, err := parseRequiredCategoryInt(req.Type, "分类类型")
	if err != nil {
		return err
	}
	if err := validateCategoryType(categoryType); err != nil {
		return err
	}

	sort, err := parseRequiredCategoryInt(req.Sort, "排序")
	if err != nil {
		return err
	}
	if sort < 0 {
		return errors.New("排序必须大于等于0")
	}

	exists, err := s.categoryRepository.ExistsByName(name)
	if err != nil {
		return errors.New("查询分类名称失败")
	}
	if exists {
		return errors.New("分类名称已存在")
	}

	now := time.Now()
	category := &model.Category{
		Name:       name,
		Type:       categoryType,
		Sort:       sort,
		Status:     0,
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}

	if err := s.categoryRepository.Save(category); err != nil {
		return errors.New("新增分类失败")
	}

	return nil
}

func (s *CategoryService) PageQuery(req dto.CategoryPageQueryDTO) (*vo.PageResult, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	categoryType, err := parseOptionalCategoryType(req.Type)
	if err != nil {
		return nil, err
	}

	categories, total, err := s.categoryRepository.PageQuery(strings.TrimSpace(req.Name), categoryType, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &vo.PageResult{
		Total:   total,
		Records: categoryVOList(categories),
	}, nil
}

func (s *CategoryService) ListByType(categoryTypeText string) ([]vo.CategoryVO, error) {
	categoryType, err := parseOptionalCategoryType(categoryTypeText)
	if err != nil {
		return nil, err
	}

	categories, err := s.categoryRepository.ListByType(categoryType)
	if err != nil {
		return nil, errors.New("查询分类列表失败")
	}

	return categoryVOList(categories), nil
}

func (s *CategoryService) GetByID(id int64) (*vo.CategoryVO, error) {
	category, err := s.categoryRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	categoryVO := categoryToVO(*category)
	return &categoryVO, nil
}

func (s *CategoryService) Update(req dto.CategoryUpdateDTO, currentUserID int64) error {
	if req.ID <= 0 {
		return errors.New("分类ID错误")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("分类名称不能为空")
	}

	categoryType, err := parseRequiredCategoryInt(req.Type, "分类类型")
	if err != nil {
		return err
	}
	if err := validateCategoryType(categoryType); err != nil {
		return err
	}

	sort, err := parseRequiredCategoryInt(req.Sort, "排序")
	if err != nil {
		return err
	}
	if sort < 0 {
		return errors.New("排序必须大于等于0")
	}

	category, err := s.categoryRepository.FindByID(req.ID)
	if err != nil {
		return err
	}

	exists, err := s.categoryRepository.ExistsByNameExcludeID(name, req.ID)
	if err != nil {
		return errors.New("查询分类名称失败")
	}
	if exists {
		return errors.New("分类名称已存在")
	}

	category.Name = name
	category.Type = categoryType
	category.Sort = sort
	category.UpdateTime = time.Now()
	category.UpdateUser = currentUserID

	if err := s.categoryRepository.Update(category); err != nil {
		return errors.New("修改分类失败")
	}

	return nil
}

func (s *CategoryService) UpdateStatus(id int64, status int, currentUserID int64) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(禁用)或者1(启用)")
	}

	if _, err := s.categoryRepository.FindByID(id); err != nil {
		return err
	}

	if err := s.categoryRepository.UpdateStatus(id, status, currentUserID); err != nil {
		return errors.New("修改分类状态失败")
	}

	return nil
}

func (s *CategoryService) ToggleStatus(id int64, currentUserID int64) error {
	category, err := s.categoryRepository.FindByID(id)
	if err != nil {
		return err
	}

	status := 1
	if category.Status == 1 {
		status = 0
	}

	return s.UpdateStatus(id, status, currentUserID)
}

func (s *CategoryService) Delete(id int64) error {
	if _, err := s.categoryRepository.FindByID(id); err != nil {
		return err
	}

	dishCount, err := s.categoryRepository.CountDishByCategoryID(id)
	if err != nil {
		return errors.New("检查菜品关联失败")
	}
	if dishCount > 0 {
		return errors.New("当前分类关联了菜品，不能删除")
	}

	setmealCount, err := s.categoryRepository.CountSetmealByCategoryID(id)
	if err != nil {
		return errors.New("检查套餐关联失败")
	}
	if setmealCount > 0 {
		return errors.New("当前分类关联了套餐，不能删除")
	}

	if err := s.categoryRepository.DeleteByID(id); err != nil {
		return errors.New("删除分类失败")
	}

	return nil
}

func parseOptionalCategoryType(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	categoryType, err := strconv.Atoi(value)
	if err != nil {
		return 0, errors.New("分类类型错误")
	}

	if err := validateCategoryType(categoryType); err != nil {
		return 0, err
	}

	return categoryType, nil
}

func parseRequiredCategoryInt(value interface{}, fieldName string) (int, error) {
	text := categoryValueToString(value)
	if text == "" {
		return 0, fmt.Errorf("%s不能为空", fieldName)
	}

	number, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%s必须是数字", fieldName)
	}

	return number, nil
}

func categoryValueToString(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case float64:
		if v != float64(int(v)) {
			return ""
		}
		return strconv.Itoa(int(v))
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func validateCategoryType(categoryType int) error {
	if categoryType != 1 && categoryType != 2 {
		return errors.New("分类类型必须是1(菜品分类)或者2(套餐分类)")
	}

	return nil
}

func categoryVOList(categories []model.Category) []vo.CategoryVO {
	result := make([]vo.CategoryVO, 0, len(categories))
	for _, category := range categories {
		result = append(result, categoryToVO(category))
	}

	return result
}

func categoryToVO(category model.Category) vo.CategoryVO {
	return vo.CategoryVO{
		ID:         category.ID,
		Type:       category.Type,
		Name:       category.Name,
		Sort:       category.Sort,
		Status:     category.Status,
		CreateTime: category.CreateTime,
		UpdateTime: category.UpdateTime,
	}
}
