package dish

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"sky-takeout-go/internal/platform/web"
)

type store interface {
	SaveWithFlavors(ctx context.Context, d *Dish, flavors []Flavor) error
	PageQuery(ctx context.Context, name string, categoryID int64, status, page, pageSize int) ([]Dish, int64, error)
	FindByID(ctx context.Context, id int64) (*Dish, error)
	FindFlavorsByDishID(ctx context.Context, dishID int64) ([]Flavor, error)
	ListByCategoryID(ctx context.Context, categoryID int64) ([]Dish, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	ExistsByNameExcludeID(ctx context.Context, name string, id int64) (bool, error)
	UpdateWithFlavors(ctx context.Context, d *Dish, flavors []Flavor) error
	UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error
	DeleteByIDs(ctx context.Context, ids []int64) error
	FindByIDs(ctx context.Context, ids []int64) ([]Dish, error)
	CountSetmealByDishIDs(ctx context.Context, ids []int64) (int64, error)
}

// categoryChecker 校验分类是否存在且为菜品分类。由 category 领域适配实现。
type categoryChecker interface {
	IsDishCategory(ctx context.Context, categoryID int64) error
}

// Service 实现菜品业务逻辑。
type Service struct {
	store      store
	categories categoryChecker
}

// NewService 创建菜品 Service。
func NewService(s store, categories categoryChecker) *Service {
	return &Service{store: s, categories: categories}
}

// Save 新增菜品及其口味。
func (s *Service) Save(ctx context.Context, req SaveRequest, currentUserID int64) error {
	d, flavors, err := s.buildForSave(ctx, req, currentUserID)
	if err != nil {
		return err
	}

	exists, err := s.store.ExistsByName(ctx, d.Name)
	if err != nil {
		return errors.New("查询菜品名称失败")
	}
	if exists {
		return errors.New("菜品名称已存在")
	}

	if err := s.store.SaveWithFlavors(ctx, d, flavors); err != nil {
		return errors.New("新增菜品失败")
	}
	return nil
}

// PageQuery 分页查询菜品。
func (s *Service) PageQuery(ctx context.Context, req PageQuery) (*web.Page, error) {
	page, pageSize := web.NormalizePage(req.Page, req.PageSize)

	categoryID, err := parseOptionalInt64(req.CategoryID, "分类ID")
	if err != nil {
		return nil, err
	}
	status, err := parseOptionalStatus(req.Status)
	if err != nil {
		return nil, err
	}

	dishes, total, err := s.store.PageQuery(ctx, strings.TrimSpace(req.Name), categoryID, status, page, pageSize)
	if err != nil {
		return nil, err
	}
	return web.NewPage(total, toViews(dishes, nil)), nil
}

// ListByCategoryID 按分类查询启售菜品（用户端）。
func (s *Service) ListByCategoryID(ctx context.Context, categoryIDText string) ([]View, error) {
	categoryID, err := parseRequiredInt64(categoryIDText, "分类ID")
	if err != nil {
		return nil, err
	}

	dishes, err := s.store.ListByCategoryID(ctx, categoryID)
	if err != nil {
		return nil, errors.New("查询菜品列表失败")
	}
	return toViews(dishes, nil), nil
}

// GetByID 查询菜品及口味详情。
func (s *Service) GetByID(ctx context.Context, id int64) (*View, error) {
	d, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	flavors, err := s.store.FindFlavorsByDishID(ctx, id)
	if err != nil {
		return nil, errors.New("查询菜品口味失败")
	}
	view := toView(*d, flavors)
	return &view, nil
}

// Update 修改菜品及口味。
func (s *Service) Update(ctx context.Context, req UpdateRequest, currentUserID int64) error {
	if req.ID <= 0 {
		return errors.New("菜品ID错误")
	}

	d, flavors, err := s.buildForSave(ctx, SaveRequest{
		Name:       req.Name,
		CategoryID: req.CategoryID,
		Price:      req.Price,
		Pic:        req.Pic,
		Detail:     req.Detail,
		Status:     req.Status,
		Flavors:    req.Flavors,
	}, currentUserID)
	if err != nil {
		return err
	}
	d.ID = req.ID

	if _, err := s.store.FindByID(ctx, req.ID); err != nil {
		return err
	}

	exists, err := s.store.ExistsByNameExcludeID(ctx, d.Name, req.ID)
	if err != nil {
		return errors.New("查询菜品名称失败")
	}
	if exists {
		return errors.New("菜品名称已存在")
	}

	if err := s.store.UpdateWithFlavors(ctx, d, flavors); err != nil {
		return errors.New("修改菜品失败")
	}
	return nil
}

// UpdateStatus 起售/停售菜品。
func (s *Service) UpdateStatus(ctx context.Context, id int64, status int, currentUserID int64) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(停售)或者1(起售)")
	}
	if _, err := s.store.FindByID(ctx, id); err != nil {
		return err
	}
	if err := s.store.UpdateStatus(ctx, id, status, currentUserID); err != nil {
		return errors.New("修改菜品状态失败")
	}
	return nil
}

// ToggleStatus 切换菜品起售状态。
func (s *Service) ToggleStatus(ctx context.Context, id, currentUserID int64) error {
	d, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	status := 1
	if d.Status == 1 {
		status = 0
	}
	return s.UpdateStatus(ctx, id, status, currentUserID)
}

// Delete 批量删除菜品，校验起售状态与套餐关联。
func (s *Service) Delete(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的菜品")
	}

	dishes, err := s.store.FindByIDs(ctx, ids)
	if err != nil {
		return errors.New("查询菜品失败")
	}
	if len(dishes) != len(ids) {
		return errors.New("部分菜品不存在")
	}
	for _, d := range dishes {
		if d.Status == 1 {
			return errors.New("起售中的菜品不能删除")
		}
	}

	setmealCount, err := s.store.CountSetmealByDishIDs(ctx, ids)
	if err != nil {
		return errors.New("检查套餐关联失败")
	}
	if setmealCount > 0 {
		return errors.New("菜品关联了套餐，不能删除")
	}

	if err := s.store.DeleteByIDs(ctx, ids); err != nil {
		return errors.New("删除菜品失败")
	}
	return nil
}

func (s *Service) buildForSave(ctx context.Context, req SaveRequest, currentUserID int64) (*Dish, []Flavor, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, nil, errors.New("菜品名称不能为空")
	}

	categoryID := req.CategoryID.Int64()
	if categoryID <= 0 {
		return nil, nil, errors.New("分类ID不能为空")
	}
	if err := s.categories.IsDishCategory(ctx, categoryID); err != nil {
		return nil, nil, err
	}

	price := req.Price.Float64()
	if price <= 0 {
		return nil, nil, errors.New("价格必须大于0")
	}

	detail := strings.TrimSpace(req.Detail)
	if detail == "" {
		return nil, nil, errors.New("菜品描述不能为空")
	}

	now := time.Now()
	d := &Dish{
		Name:       name,
		CategoryID: categoryID,
		Price:      price,
		Pic:        req.Pic,
		Detail:     detail,
		Status:     req.Status.Int(),
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}
	return d, buildFlavors(req.Flavors), nil
}

func buildFlavors(reqFlavors []FlavorRequest) []Flavor {
	flavors := make([]Flavor, 0, len(reqFlavors))
	for _, f := range reqFlavors {
		name := strings.TrimSpace(f.Name)
		list := strings.TrimSpace(f.List)
		if name == "" || list == "" {
			continue
		}
		flavors = append(flavors, Flavor{Name: name, List: list})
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

func parseOptionalInt64(value, fieldName string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	return parseRequiredInt64(value, fieldName)
}

func parseRequiredInt64(value, fieldName string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New(fieldName + "不能为空")
	}
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errors.New(fieldName + "必须是数字")
	}
	return number, nil
}
