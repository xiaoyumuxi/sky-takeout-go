package jwt

import (
	"errors"
	"time"

	// 这里因为和包名一样因此需要取一个别名
	gjwt "github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("sky-takeout-secret")

type Claims struct {
	EmployeeID int64  `json:"employeeId"`
	Username   string `json:"username"`
	gjwt.RegisteredClaims
}

func GenerateToken(employeeID int64, username string) (string, error) {
	claims := Claims{
		EmployeeID: employeeID,
		Username:   username,
		RegisteredClaims: gjwt.RegisteredClaims{
			ExpiresAt: gjwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  gjwt.NewNumericDate(time.Now()),
		},
	}

	token := gjwt.NewWithClaims(gjwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}
func ParseToken(tokenString string) (*Claims, error) {
	token, err := gjwt.ParseWithClaims(tokenString, &Claims{}, func(token *gjwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("token claims 类型错误")
	}

	if !token.Valid {
		return nil, errors.New("token 无效")
	}

	return claims, nil
}
