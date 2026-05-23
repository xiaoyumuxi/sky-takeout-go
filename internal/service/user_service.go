package service

import (
	"context"
	"errors"
	"fmt"
	"sky-takeout-go/internal/database"
	"sky-takeout-go/internal/dto"
	"sky-takeout-go/internal/model"
	"sky-takeout-go/internal/repository"
	jwtUtil "sky-takeout-go/internal/utils/jwt"
	"sky-takeout-go/internal/vo"
	"strings"
	"time"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) Login(req dto.UserLoginDTO) (*vo.UserLoginVO, error) {
	openID := normalizeOpenID(req)
	if openID == "" {
		return nil, errors.New("登录凭证不能为空")
	}

	user, err := s.userRepository.FindByOpenID(openID)
	if err != nil {
		if err.Error() != "用户不存在" {
			return nil, errors.New("查询用户失败")
		}

		user = &model.User{
			OpenID:     openID,
			Name:       strings.TrimSpace(req.Name),
			Phone:      strings.TrimSpace(req.Phone),
			Avatar:     strings.TrimSpace(req.Avatar),
			CreateTime: time.Now(),
		}

		if err := s.userRepository.Save(user); err != nil {
			return nil, errors.New("创建用户失败")
		}
	}

	token, err := jwtUtil.GenerateUserToken(user.ID, user.OpenID)
	if err != nil {
		return nil, errors.New("token生成失败")
	}

	key := fmt.Sprintf("user:token:%d", user.ID)
	if err := database.RedisClient.Set(context.Background(), key, token, 24*time.Hour).Err(); err != nil {
		return nil, errors.New("登录状态保存失败")
	}

	return &vo.UserLoginVO{
		ID:     user.ID,
		OpenID: user.OpenID,
		Token:  token,
	}, nil
}

func normalizeOpenID(req dto.UserLoginDTO) string {
	if strings.TrimSpace(req.OpenID) != "" {
		return strings.TrimSpace(req.OpenID)
	}
	if strings.TrimSpace(req.Code) != "" {
		return "mock:" + strings.TrimSpace(req.Code)
	}
	if strings.TrimSpace(req.Phone) != "" {
		return "phone:" + strings.TrimSpace(req.Phone)
	}

	return ""
}
