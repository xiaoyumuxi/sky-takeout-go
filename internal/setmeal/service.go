package setmeal

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"sky-takeout-go/internal/platform/web"
)

type store interface {
	SaveWithDishes(ctx context.Context, m *Setmeal, dishes []Dish) error
	PageQuery(ctx context.Context, name string, categoryID int64, status, page, pageSize int) ([]Setmeal, int64, error)
	FindByID(ctx context.Context, id int64) (*Setmeal, error)
	FindDishesBySetmealID(ctx context.Context, setmealID int64) ([]Dish, error)
	ListByCategoryID(ctx context.Context, categoryID int64) ([]Setmeal, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	ExistsByNameExcludeID(ctx context.Context, name string, id int64) (bool, error)
	UpdateWithDishes(ctx context.Context, m *Setmeal, dishes []Dish) error
	UpdateStatus(ctx context.Context, id int64, status int, updateUser int64) error
	FindByIDs(ctx context.Context, ids []int64) ([]Setmeal, error)
	DeleteByIDs(ctx context.Context, ids []int64) error
}

// categoryChecker 校验分类为套餐分类。
type categoryChecker interface {
	IsSetmealCategory(ctx context.Context, categoryID int64) error
}

// DishInfo 套餐校验所需的菜品信息（名称、价格、状态）。
type DishInfo struct {
	ID     int64
	Name   string
	Price  float64
	Status int
}

// dishLookup 提供按 ID 批量查询菜品信息的能力，由 dish 领域适配实现。
type dishLookup interface {
	FindInfoByIDs(ctx context.Context, ids []int64) ([]DishInfo, error)
}

// Service 实现套餐业务逻辑。
type Service struct {
	store      store
	categories categoryChecker
	dishes     dishLookup
}

// NewService 创建套餐 Service。
func NewService(s store, categories categoryChecker, dishes dishLookup) *Service {
	return &Service{store: s, categories: categories, dishes: dishes}
}

// Save 新增套餐及套餐菜品关系。
func (s *Service) Save(ctx context.Context, req SaveRequest, currentUserID int64) error {
	m, dishes, err := s.buildForSave(ctx, req, currentUserID)
	if err != nil {
		return err
	}

	exists, err := s.store.ExistsByName(ctx, m.Name)
	if err != nil {
		return errors.New("查询套餐名称失败")
	}
	if exists {
		return errors.New("套餐名称已存在")
	}

	if err := s.store.SaveWithDishes(ctx, m, dishes); err != nil {
		return errors.New("新增套餐失败")
	}
	return nil
}

// PageQuery 分页查询套餐。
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

	setmeals, total, err := s.store.PageQuery(ctx, strings.TrimSpace(req.Name), categoryID, status, page, pageSize)
	if err != nil {
		return nil, err
	}
	return web.NewPage(total, toViews(setmeals, nil)), nil
}

// GetByID 查询套餐及菜品详情。
func (s *Service) GetByID(ctx context.Context, id int64) (*View, error) {
	m, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dishes, err := s.store.FindDishesBySetmealID(ctx, id)
	if err != nil {
		return nil, errors.New("查询套餐菜品失败")
	}
	view := toView(*m, dishes)
	return &view, nil
}

// ListByCategoryID 按分类查询启售套餐（用户端）。
func (s *Service) ListByCategoryID(ctx context.Context, categoryIDText string) ([]View, error) {
	categoryID, err := parseRequiredInt64(categoryIDText, "分类ID")
	if err != nil {
		return nil, err
	}
	setmeals, err := s.store.ListByCategoryID(ctx, categoryID)
	if err != nil {
		return nil, errors.New("查询套餐列表失败")
	}
	return toViews(setmeals, nil), nil
}

// Update 修改套餐。
func (s *Service) Update(ctx context.Context, req UpdateRequest, currentUserID int64) error {
	if req.ID <= 0 {
		return errors.New("套餐ID错误")
	}

	m, dishes, err := s.buildForSave(ctx, SaveRequest{
		Name:          req.Name,
		CategoryID:    req.CategoryID,
		Price:         req.Price,
		Pic:           req.Pic,
		Detail:        req.Detail,
		Status:        req.Status,
		SetmealDishes: req.SetmealDishes,
	}, currentUserID)
	if err != nil {
		return err
	}
	m.ID = req.ID

	if _, err := s.store.FindByID(ctx, req.ID); err != nil {
		return err
	}

	exists, err := s.store.ExistsByNameExcludeID(ctx, m.Name, req.ID)
	if err != nil {
		return errors.New("查询套餐名称失败")
	}
	if exists {
		return errors.New("套餐名称已存在")
	}

	if err := s.store.UpdateWithDishes(ctx, m, dishes); err != nil {
		return errors.New("修改套餐失败")
	}
	return nil
}

// UpdateStatus 起售/停售套餐；起售时校验关联菜品均在售。
func (s *Service) UpdateStatus(ctx context.Context, id int64, status int, currentUserID int64) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(停售)或者1(起售)")
	}
	if _, err := s.store.FindByID(ctx, id); err != nil {
		return err
	}
	if status == 1 {
		if err := s.validateDishesForSale(ctx, id); err != nil {
			return err
		}
	}
	if err := s.store.UpdateStatus(ctx, id, status, currentUserID); err != nil {
		return errors.New("修改套餐状态失败")
	}
	return nil
}

// ToggleStatus 切换套餐起售状态。
func (s *Service) ToggleStatus(ctx context.Context, id, currentUserID int64) error {
	m, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	status := 1
	if m.Status == 1 {
		status = 0
	}
	return s.UpdateStatus(ctx, id, status, currentUserID)
}

// Delete 批量删除套餐，校验起售状态。
func (s *Service) Delete(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的套餐")
	}

	setmeals, err := s.store.FindByIDs(ctx, ids)
	if err != nil {
		return errors.New("查询套餐失败")
	}
	if len(setmeals) != len(ids) {
		return errors.New("部分套餐不存在")
	}
	for _, m := range setmeals {
		if m.Status == 1 {
			return errors.New("起售中的套餐不能删除")
		}
	}

	if err := s.store.DeleteByIDs(ctx, ids); err != nil {
		return errors.New("删除套餐失败")
	}
	return nil
}

func (s *Service) buildForSave(ctx context.Context, req SaveRequest, currentUserID int64) (*Setmeal, []Dish, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, nil, errors.New("套餐名称不能为空")
	}

	categoryID := req.CategoryID.Int64()
	if categoryID <= 0 {
		return nil, nil, errors.New("分类ID不能为空")
	}
	if err := s.categories.IsSetmealCategory(ctx, categoryID); err != nil {
		return nil, nil, err
	}

	price := req.Price.Float64()
	if price <= 0 {
		return nil, nil, errors.New("价格必须大于0")
	}

	detail := strings.TrimSpace(req.Detail)
	if detail == "" {
		return nil, nil, errors.New("套餐描述不能为空")
	}

	dishes, err := s.buildDishes(ctx, req.SetmealDishes)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now()
	m := &Setmeal{
		CategoryID: categoryID,
		Name:       name,
		Price:      price,
		Status:     req.Status.Int(),
		Detail:     detail,
		Pic:        req.Pic,
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}
	return m, dishes, nil
}

func (s *Service) buildDishes(ctx context.Context, reqDishes []DishRequest) ([]Dish, error) {
	if len(reqDishes) == 0 {
		return nil, errors.New("套餐下菜品不能为空")
	}

	dishes := make([]Dish, 0, len(reqDishes))
	dishIDs := make([]int64, 0, len(reqDishes))
	seen := make(map[int64]struct{}, len(reqDishes))

	for _, item := range reqDishes {
		dishID := item.DishID.Int64()
		if dishID <= 0 {
			return nil, errors.New("菜品ID不能为空")
		}
		copies := item.Copies.Int()
		if copies <= 0 {
			return nil, errors.New("菜品份数必须大于0")
		}

		if _, ok := seen[dishID]; ok {
			return nil, errors.New("套餐中不能重复添加同一菜品")
		}
		seen[dishID] = struct{}{}
		dishIDs = append(dishIDs, dishID)

		dishes = append(dishes, Dish{
			DishID: dishID,
			Name:   strings.TrimSpace(item.Name),
			Price:  item.Price.Float64(),
			Copies: copies,
		})
	}

	infos, err := s.dishes.FindInfoByIDs(ctx, dishIDs)
	if err != nil {
		return nil, errors.New("查询菜品失败")
	}
	if len(infos) != len(dishIDs) {
		return nil, errors.New("部分菜品不存在")
	}

	infoMap := make(map[int64]DishInfo, len(infos))
	for _, info := range infos {
		infoMap[info.ID] = info
	}
	for i := range dishes {
		info := infoMap[dishes[i].DishID]
		if dishes[i].Name == "" {
			dishes[i].Name = info.Name
		}
		if dishes[i].Price <= 0 {
			dishes[i].Price = info.Price
		}
	}
	return dishes, nil
}

func (s *Service) validateDishesForSale(ctx context.Context, setmealID int64) error {
	setmealDishes, err := s.store.FindDishesBySetmealID(ctx, setmealID)
	if err != nil {
		return errors.New("查询套餐菜品失败")
	}
	if len(setmealDishes) == 0 {
		return errors.New("套餐下菜品不能为空")
	}

	dishIDs := make([]int64, 0, len(setmealDishes))
	for _, sd := range setmealDishes {
		dishIDs = append(dishIDs, sd.DishID)
	}

	infos, err := s.dishes.FindInfoByIDs(ctx, dishIDs)
	if err != nil {
		return errors.New("查询菜品失败")
	}
	if len(infos) != len(dishIDs) {
		return errors.New("套餐中存在已删除菜品，不能起售")
	}
	for _, info := range infos {
		if info.Status != 1 {
			return errors.New("套餐中存在停售菜品，不能起售")
		}
	}
	return nil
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
