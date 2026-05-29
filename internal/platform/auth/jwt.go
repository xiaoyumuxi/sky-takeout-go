// Package auth 提供 JWT 签发/解析与 Gin 鉴权中间件。
// Manager 持有签名密钥，依赖通过构造注入，不读取全局配置。
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// EmployeeClaims 管理端令牌载荷。
type EmployeeClaims struct {
	EmployeeID int64  `json:"employeeId"`
	Username   string `json:"username"`
	jwt.RegisteredClaims
}

// UserClaims 用户端令牌载荷。
type UserClaims struct {
	UserID int64  `json:"userId"`
	OpenID string `json:"openid"`
	jwt.RegisteredClaims
}

// Manager 负责签发与解析 JWT。
type Manager struct {
	secret []byte
	ttl    time.Duration
}

// NewManager 创建 JWT 管理器，secret 为签名密钥。
func NewManager(secret string) *Manager {
	return &Manager{secret: []byte(secret), ttl: 24 * time.Hour}
}

// GenerateEmployeeToken 为管理端员工签发令牌。
func (m *Manager) GenerateEmployeeToken(employeeID int64, username string) (string, error) {
	claims := EmployeeClaims{
		EmployeeID: employeeID,
		Username:   username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// GenerateUserToken 为用户端签发令牌。
func (m *Manager) GenerateUserToken(userID int64, openID string) (string, error) {
	claims := UserClaims{
		UserID: userID,
		OpenID: openID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// ParseEmployeeToken 解析并校验管理端令牌。
func (m *Manager) ParseEmployeeToken(tokenString string) (*EmployeeClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &EmployeeClaims{}, func(*jwt.Token) (any, error) {
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*EmployeeClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token 无效")
	}
	return claims, nil
}

// ParseUserToken 解析并校验用户端令牌。
func (m *Manager) ParseUserToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(*jwt.Token) (any, error) {
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*UserClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token 无效")
	}
	return claims, nil
}
