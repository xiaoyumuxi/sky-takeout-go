package service

import (
	"errors"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	"strings"
	"time"
)

type ShoppingCartService struct {
	shoppingCartRepository *repository.ShoppingCartRepository
	dishRepository         *repository.DishRepository
	setmealRepository      *repository.SetmealRepository
}

func NewShoppingCartService(
	shoppingCartRepository *repository.ShoppingCartRepository,
	dishRepository *repository.DishRepository,
	setmealRepository *repository.SetmealRepository,
) *ShoppingCartService {
	return &ShoppingCartService{
		shoppingCartRepository: shoppingCartRepository,
		dishRepository:         dishRepository,
		setmealRepository:      setmealRepository,
	}
}

func (s *ShoppingCartService) Add(req dto.ShoppingCartDTO, userID int64) error {
	dishID, setmealID, dishFlavor, err := parseShoppingCartTarget(req)
	if err != nil {
		return err
	}

	cart, err := s.shoppingCartRepository.FindMatched(userID, dishID, setmealID, dishFlavor)
	if err == nil {
		return s.shoppingCartRepository.IncrementNumber(cart.ID, userID, 1)
	}
	if err.Error() != "购物车项不存在" {
		return errors.New("查询购物车失败")
	}

	cart, err = s.buildCartItem(userID, dishID, setmealID, dishFlavor)
	if err != nil {
		return err
	}

	if err := s.shoppingCartRepository.Save(cart); err != nil {
		return errors.New("添加购物车失败")
	}

	return nil
}

func (s *ShoppingCartService) List(userID int64) ([]model.ShoppingCart, error) {
	return s.shoppingCartRepository.ListByUserID(userID)
}

func (s *ShoppingCartService) Clean(userID int64) error {
	if err := s.shoppingCartRepository.Clean(userID); err != nil {
		return errors.New("清空购物车失败")
	}

	return nil
}

func (s *ShoppingCartService) Sub(req dto.ShoppingCartDTO, userID int64) error {
	dishID, setmealID, dishFlavor, err := parseShoppingCartTarget(req)
	if err != nil {
		return err
	}

	cart, err := s.shoppingCartRepository.FindMatched(userID, dishID, setmealID, dishFlavor)
	if err != nil {
		return err
	}

	if cart.Number <= 1 {
		return s.shoppingCartRepository.Delete(cart.ID, userID)
	}

	if err := s.shoppingCartRepository.IncrementNumber(cart.ID, userID, -1); err != nil {
		return errors.New("减少购物车数量失败")
	}

	return nil
}

func (s *ShoppingCartService) Delete(id int64, userID int64) error {
	if _, err := s.shoppingCartRepository.FindByIDAndUserID(id, userID); err != nil {
		return err
	}

	if err := s.shoppingCartRepository.Delete(id, userID); err != nil {
		return errors.New("删除购物车项失败")
	}

	return nil
}

func (s *ShoppingCartService) UpdateNumber(req dto.ShoppingCartDTO, userID int64) error {
	if req.ID <= 0 {
		return errors.New("购物车ID错误")
	}

	number, err := parseRequiredInterfaceInt(req.Number, "购物车数量")
	if err != nil {
		return err
	}
	if number <= 0 {
		return errors.New("购物车数量必须大于0")
	}

	if _, err := s.shoppingCartRepository.FindByIDAndUserID(req.ID, userID); err != nil {
		return err
	}

	if err := s.shoppingCartRepository.UpdateNumber(req.ID, userID, number); err != nil {
		return errors.New("修改购物车数量失败")
	}

	return nil
}

func (s *ShoppingCartService) buildCartItem(userID int64, dishID int64, setmealID int64, dishFlavor string) (*model.ShoppingCart, error) {
	if dishID > 0 {
		dish, err := s.dishRepository.FindByID(dishID)
		if err != nil {
			return nil, err
		}
		if dish.Status != 1 {
			return nil, errors.New("菜品已停售")
		}

		return &model.ShoppingCart{
			Name:       dish.Name,
			Image:      dish.Pic,
			UserID:     userID,
			DishID:     dish.ID,
			DishFlavor: dishFlavor,
			Number:     1,
			Amount:     dish.Price,
			CreateTime: time.Now(),
		}, nil
	}

	setmeal, err := s.setmealRepository.FindByID(setmealID)
	if err != nil {
		return nil, err
	}
	if setmeal.Status != 1 {
		return nil, errors.New("套餐已停售")
	}

	return &model.ShoppingCart{
		Name:       setmeal.Name,
		Image:      setmeal.Pic,
		UserID:     userID,
		SetmealID:  setmeal.ID,
		Number:     1,
		Amount:     setmeal.Price,
		CreateTime: time.Now(),
	}, nil
}

func parseShoppingCartTarget(req dto.ShoppingCartDTO) (int64, int64, string, error) {
	dishID, err := parseOptionalInterfaceInt64(req.DishID, "菜品ID")
	if err != nil {
		return 0, 0, "", err
	}

	setmealID, err := parseOptionalInterfaceInt64(req.SetmealID, "套餐ID")
	if err != nil {
		return 0, 0, "", err
	}

	if dishID <= 0 && setmealID <= 0 {
		return 0, 0, "", errors.New("菜品或套餐不能为空")
	}
	if dishID > 0 && setmealID > 0 {
		return 0, 0, "", errors.New("菜品和套餐不能同时添加")
	}

	return dishID, setmealID, strings.TrimSpace(req.DishFlavor), nil
}

func parseOptionalInterfaceInt64(value interface{}, fieldName string) (int64, error) {
	text := valueToString(value)
	if text == "" || text == "0" {
		return 0, nil
	}

	return parseRequiredInt64(text, fieldName)
}
