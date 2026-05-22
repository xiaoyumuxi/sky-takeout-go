package service

import (
	"errors"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/vo"
	"strings"
	"time"
)

type SetmealService struct {
	setmealRepository  *repository.SetmealRepository
	categoryRepository *repository.CategoryRepository
	dishRepository     *repository.DishRepository
}

func NewSetmealService(
	setmealRepository *repository.SetmealRepository,
	categoryRepository *repository.CategoryRepository,
	dishRepository *repository.DishRepository,
) *SetmealService {
	return &SetmealService{
		setmealRepository:  setmealRepository,
		categoryRepository: categoryRepository,
		dishRepository:     dishRepository,
	}
}

func (s *SetmealService) Save(req dto.SetmealSaveDTO, currentUserID int64) error {
	setmeal, dishes, err := s.buildSetmealForSave(req, currentUserID)
	if err != nil {
		return err
	}

	exists, err := s.setmealRepository.ExistsByName(setmeal.Name)
	if err != nil {
		return errors.New("查询套餐名称失败")
	}
	if exists {
		return errors.New("套餐名称已存在")
	}

	if err := s.setmealRepository.SaveWithDishes(setmeal, dishes); err != nil {
		return errors.New("新增套餐失败")
	}

	return nil
}

func (s *SetmealService) PageQuery(req dto.SetmealPageQueryDTO) (*vo.PageResult, error) {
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

	setmeals, total, err := s.setmealRepository.PageQuery(strings.TrimSpace(req.Name), categoryID, status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &vo.PageResult{
		Total:   total,
		Records: setmealVOList(setmeals, nil),
	}, nil
}

func (s *SetmealService) GetByID(id int64) (*vo.SetmealVO, error) {
	setmeal, err := s.setmealRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	dishes, err := s.setmealRepository.FindDishesBySetmealID(id)
	if err != nil {
		return nil, errors.New("查询套餐菜品失败")
	}

	setmealVO := setmealToVO(*setmeal, dishes)
	return &setmealVO, nil
}

func (s *SetmealService) ListByCategoryID(categoryIDText string) ([]vo.SetmealVO, error) {
	categoryID, err := parseRequiredInt64(categoryIDText, "分类ID")
	if err != nil {
		return nil, err
	}

	setmeals, err := s.setmealRepository.ListByCategoryID(categoryID)
	if err != nil {
		return nil, errors.New("查询套餐列表失败")
	}

	return setmealVOList(setmeals, nil), nil
}

func (s *SetmealService) Update(req dto.SetmealUpdateDTO, currentUserID int64) error {
	if req.ID <= 0 {
		return errors.New("套餐ID错误")
	}

	setmeal, dishes, err := s.buildSetmealForUpdate(req, currentUserID)
	if err != nil {
		return err
	}

	if _, err := s.setmealRepository.FindByID(req.ID); err != nil {
		return err
	}

	exists, err := s.setmealRepository.ExistsByNameExcludeID(setmeal.Name, req.ID)
	if err != nil {
		return errors.New("查询套餐名称失败")
	}
	if exists {
		return errors.New("套餐名称已存在")
	}

	if err := s.setmealRepository.UpdateWithDishes(setmeal, dishes); err != nil {
		return errors.New("修改套餐失败")
	}

	return nil
}

func (s *SetmealService) UpdateStatus(id int64, status int, currentUserID int64) error {
	if status != 0 && status != 1 {
		return errors.New("状态参数非法，必须是0(停售)或者1(起售)")
	}

	if _, err := s.setmealRepository.FindByID(id); err != nil {
		return err
	}

	if status == 1 {
		if err := s.validateSetmealDishesForSale(id); err != nil {
			return err
		}
	}

	if err := s.setmealRepository.UpdateStatus(id, status, currentUserID); err != nil {
		return errors.New("修改套餐状态失败")
	}

	return nil
}

func (s *SetmealService) ToggleStatus(id int64, currentUserID int64) error {
	setmeal, err := s.setmealRepository.FindByID(id)
	if err != nil {
		return err
	}

	status := 1
	if setmeal.Status == 1 {
		status = 0
	}

	return s.UpdateStatus(id, status, currentUserID)
}

func (s *SetmealService) Delete(ids []int64) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的套餐")
	}

	setmeals, err := s.setmealRepository.FindByIDs(ids)
	if err != nil {
		return errors.New("查询套餐失败")
	}
	if len(setmeals) != len(ids) {
		return errors.New("部分套餐不存在")
	}

	for _, setmeal := range setmeals {
		if setmeal.Status == 1 {
			return errors.New("起售中的套餐不能删除")
		}
	}

	if err := s.setmealRepository.DeleteByIDs(ids); err != nil {
		return errors.New("删除套餐失败")
	}

	return nil
}

func (s *SetmealService) buildSetmealForSave(req dto.SetmealSaveDTO, currentUserID int64) (*model.Setmeal, []model.SetmealDish, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, nil, errors.New("套餐名称不能为空")
	}

	categoryID, err := parseRequiredInterfaceInt64(req.CategoryID, "分类ID")
	if err != nil {
		return nil, nil, err
	}
	if err := s.validateSetmealCategory(categoryID); err != nil {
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
		return nil, nil, errors.New("套餐描述不能为空")
	}

	dishes, err := s.buildSetmealDishes(req.SetmealDishes)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now()
	setmeal := &model.Setmeal{
		CategoryID: categoryID,
		Name:       name,
		Price:      price,
		Status:     status,
		Detail:     detail,
		Pic:        req.Pic,
		CreateTime: now,
		UpdateTime: now,
		CreateUser: currentUserID,
		UpdateUser: currentUserID,
	}

	return setmeal, dishes, nil
}

func (s *SetmealService) buildSetmealForUpdate(req dto.SetmealUpdateDTO, currentUserID int64) (*model.Setmeal, []model.SetmealDish, error) {
	saveReq := dto.SetmealSaveDTO{
		Name:          req.Name,
		CategoryID:    req.CategoryID,
		Price:         req.Price,
		Pic:           req.Pic,
		Detail:        req.Detail,
		Status:        req.Status,
		SetmealDishes: req.SetmealDishes,
	}

	setmeal, dishes, err := s.buildSetmealForSave(saveReq, currentUserID)
	if err != nil {
		return nil, nil, err
	}

	setmeal.ID = req.ID
	return setmeal, dishes, nil
}

func (s *SetmealService) validateSetmealCategory(categoryID int64) error {
	category, err := s.categoryRepository.FindByID(categoryID)
	if err != nil {
		return err
	}

	if category.Type != 2 {
		return errors.New("套餐只能选择套餐分类")
	}

	return nil
}

func (s *SetmealService) buildSetmealDishes(reqDishes []dto.SetmealDishDTO) ([]model.SetmealDish, error) {
	if len(reqDishes) == 0 {
		return nil, errors.New("套餐下菜品不能为空")
	}

	dishes := make([]model.SetmealDish, 0, len(reqDishes))
	dishIDs := make([]int64, 0, len(reqDishes))
	seen := make(map[int64]struct{}, len(reqDishes))

	for _, item := range reqDishes {
		dishID, err := parseRequiredInterfaceInt64(item.DishID, "菜品ID")
		if err != nil {
			return nil, err
		}

		copies, err := parseRequiredInterfaceInt(item.Copies, "菜品份数")
		if err != nil {
			return nil, err
		}
		if copies <= 0 {
			return nil, errors.New("菜品份数必须大于0")
		}

		price, err := parseRequiredPrice(item.Price)
		if err != nil {
			return nil, err
		}

		if _, ok := seen[dishID]; ok {
			return nil, errors.New("套餐中不能重复添加同一菜品")
		}
		seen[dishID] = struct{}{}
		dishIDs = append(dishIDs, dishID)

		dishes = append(dishes, model.SetmealDish{
			DishID: dishID,
			Name:   strings.TrimSpace(item.Name),
			Price:  price,
			Copies: copies,
		})
	}

	dbDishes, err := s.dishRepository.FindByIDs(dishIDs)
	if err != nil {
		return nil, errors.New("查询菜品失败")
	}
	if len(dbDishes) != len(dishIDs) {
		return nil, errors.New("部分菜品不存在")
	}

	dishMap := make(map[int64]model.Dish, len(dbDishes))
	for _, dish := range dbDishes {
		dishMap[dish.ID] = dish
	}

	for i := range dishes {
		dbDish := dishMap[dishes[i].DishID]
		if dishes[i].Name == "" {
			dishes[i].Name = dbDish.Name
		}
		if dishes[i].Price <= 0 {
			dishes[i].Price = dbDish.Price
		}
	}

	return dishes, nil
}

func (s *SetmealService) validateSetmealDishesForSale(setmealID int64) error {
	setmealDishes, err := s.setmealRepository.FindDishesBySetmealID(setmealID)
	if err != nil {
		return errors.New("查询套餐菜品失败")
	}
	if len(setmealDishes) == 0 {
		return errors.New("套餐下菜品不能为空")
	}

	dishIDs := make([]int64, 0, len(setmealDishes))
	for _, setmealDish := range setmealDishes {
		dishIDs = append(dishIDs, setmealDish.DishID)
	}

	dishes, err := s.dishRepository.FindByIDs(dishIDs)
	if err != nil {
		return errors.New("查询菜品失败")
	}
	if len(dishes) != len(dishIDs) {
		return errors.New("套餐中存在已删除菜品，不能起售")
	}

	for _, dish := range dishes {
		if dish.Status != 1 {
			return errors.New("套餐中存在停售菜品，不能起售")
		}
	}

	return nil
}

func parseRequiredInterfaceInt(value interface{}, fieldName string) (int, error) {
	text := valueToString(value)
	if text == "" {
		return 0, errors.New(fieldName + "不能为空")
	}

	number, err := parseRequiredInt64(text, fieldName)
	if err != nil {
		return 0, err
	}

	return int(number), nil
}

func setmealVOList(setmeals []model.Setmeal, dishMap map[int64][]model.SetmealDish) []vo.SetmealVO {
	result := make([]vo.SetmealVO, 0, len(setmeals))
	for _, setmeal := range setmeals {
		result = append(result, setmealToVO(setmeal, dishMap[setmeal.ID]))
	}

	return result
}

func setmealToVO(setmeal model.Setmeal, dishes []model.SetmealDish) vo.SetmealVO {
	return vo.SetmealVO{
		ID:            setmeal.ID,
		CategoryID:    setmeal.CategoryID,
		Name:          setmeal.Name,
		Price:         setmeal.Price,
		Status:        setmeal.Status,
		Detail:        setmeal.Detail,
		Pic:           setmeal.Pic,
		UpdateTime:    setmeal.UpdateTime,
		SetmealDishes: setmealDishVOList(dishes),
	}
}

func setmealDishVOList(dishes []model.SetmealDish) []vo.SetmealDishVO {
	result := make([]vo.SetmealDishVO, 0, len(dishes))
	for _, dish := range dishes {
		result = append(result, vo.SetmealDishVO{
			ID:        dish.ID,
			SetmealID: dish.SetmealID,
			DishID:    dish.DishID,
			Name:      dish.Name,
			Price:     dish.Price,
			Copies:    dish.Copies,
		})
	}

	return result
}
