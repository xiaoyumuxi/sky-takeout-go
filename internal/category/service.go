package category

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"sky-takeout-go/internal/platform/web"
)

type store interface {
	Create(ctx context.Context, c *Category) error
	PageQuery(ctx context.Context, name string, categoryType, page, pageSize int) ([]Category, int64, error)
	ListByType(ctx context.Context, categoryType int) ([]Category, error)
	FindByID(ctx context.Context, id int64) (*Category, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	ExistsByNameExcludeID(ctx context.Context, name string, id int64) (bool, error)
	Update(ctx context.Context, c *Category) error
	UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error
	DeleteByID(ctx context.Context, id int64) error
	CountDishByCategoryID(ctx context.Context, categoryID int64) (int64, error)
	CountSetmealByCategoryID(ctx context.Context, categoryID int64) (int64, error)
}

// Service 实现分类业务逻辑。
type Service struct {
	store store
}

// NewService 创建分类 Service。
func NewService(s store) *Service { return &Service{store: s} }

// Save 新增分类。
func (s *Service) Save(ctx context.Context, req SaveRequest, currentUserID int64) error {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("分类名称不能为空")
	}

	categoryType := req.Type.Int()
	if err := validateType(categoryType); err != nil {
		return err
	}

	sort := req.Sort.Int()
	if sort < 0 {
		return errors.New("排序必须大于等于0")
	}

	exists, err := s.store.ExistsByName(ctx, name)
	if err != nil {
		return errors.New("查询分类名称失败")
	}
	if exists {
		return errors.New("分类名称已存在")
	}

	now := time.Now()
	c := &Category{
		Name:       name,
		Type:       categoryType,
		Sort:       sort,
		Status:     0,
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}
	if err := s.store.Create(ctx, c); err != nil {
		return errors.New("新增分类失败")
	}
	return nil
}

// PageQuery 分页查询分类。
func (s *Service) PageQuery(ctx context.Context, req PageQuery) (*web.Page, error) {
	page, pageSize := web.NormalizePage(req.Page, req.PageSize)

	categoryType, err := parseOptionalType(req.Type)
	if err != nil {
		return nil, err
	}

	categories, total, err := s.store.PageQuery(ctx, strings.TrimSpace(req.Name), categoryType, page, pageSize)
	if err != nil {
		return nil, err
	}
	return web.NewPage(total, toViews(categories)), nil
}

// ListByType 按类型查询启用的分类列表。
func (s *Service) ListByType(ctx context.Context, typeText string) ([]View, error) {
	categoryType, err := parseOptionalType(typeText)
	if err != nil {
		return nil, err
	}

	categories, err := s.store.ListByType(ctx, categoryType)
	if err != nil {
		return nil, errors.New("查询分类列表失败")
	}
	return toViews(categories), nil
}

// GetByID 根据 ID 查询分类。
func (s *Service) GetByID(ctx context.Context, id int64) (*View, error) {
	c, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	view := toView(*c)
	return &view, nil
}

// Update 修改分类。
func (s *Service) Update(ctx context.Context, req UpdateRequest, currentUserID int64) error {
	if req.ID <= 0 {
		return errors.New("分类ID错误")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("分类名称不能为空")
	}

	categoryType := req.Type.Int()
	if err := validateType(categoryType); err != nil {
		return err
	}

	sort := req.Sort.Int()
	if sort < 0 {
		return errors.New("排序必须大于等于0")
	}

	c, err := s.store.FindByID(ctx, req.ID)
	if err != nil {
		return err
	}

	exists, err := s.store.ExistsByNameExcludeID(ctx, name, req.ID)
	if err != nil {
		return errors.New("查询分类名称失败")
	}
	if exists {
		return errors.New("分类名称已存在")
	}

	c.Name = name
	c.Type = categoryType
	c.Sort = sort
	c.UpdateTime = time.Now()
	c.UpdateUser = currentUserID

	if err := s.store.Update(ctx, c); err != nil {
		return errors.New("修改分类失败")
	}
	return nil
}

// UpdateStatus 启用/禁用分类。
func (s *Service) UpdateStatus(ctx context.Context, id int64, status int, currentUserID int64) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(禁用)或者1(启用)")
	}

	if _, err := s.store.FindByID(ctx, id); err != nil {
		return err
	}

	if err := s.store.UpdateStatus(ctx, id, status, currentUserID); err != nil {
		return errors.New("修改分类状态失败")
	}
	return nil
}

// ToggleStatus 切换分类启用状态。
func (s *Service) ToggleStatus(ctx context.Context, id, currentUserID int64) error {
	c, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}

	status := 1
	if c.Status == 1 {
		status = 0
	}
	return s.UpdateStatus(ctx, id, status, currentUserID)
}

// Delete 删除分类，删除前校验是否关联菜品或套餐。
func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.store.FindByID(ctx, id); err != nil {
		return err
	}

	dishCount, err := s.store.CountDishByCategoryID(ctx, id)
	if err != nil {
		return errors.New("检查菜品关联失败")
	}
	if dishCount > 0 {
		return errors.New("当前分类关联了菜品，不能删除")
	}

	setmealCount, err := s.store.CountSetmealByCategoryID(ctx, id)
	if err != nil {
		return errors.New("检查套餐关联失败")
	}
	if setmealCount > 0 {
		return errors.New("当前分类关联了套餐，不能删除")
	}

	if err := s.store.DeleteByID(ctx, id); err != nil {
		return errors.New("删除分类失败")
	}
	return nil
}

func parseOptionalType(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	categoryType, err := strconv.Atoi(value)
	if err != nil {
		return 0, errors.New("分类类型错误")
	}
	if err := validateType(categoryType); err != nil {
		return 0, err
	}
	return categoryType, nil
}

func validateType(categoryType int) error {
	if categoryType != 1 && categoryType != 2 {
		return errors.New("分类类型必须是1(菜品分类)或者2(套餐分类)")
	}
	return nil
}
