package middleware

import (
	"context"
	"fmt"
	"strings"

	"sky-takeout-go/internal/database"
	"sky-takeout-go/internal/utils/errorcode"
	jwtUtil "sky-takeout-go/internal/utils/jwt"
	"sky-takeout-go/internal/utils/response"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			response.Fail(c, errorcode.ErrUnauthorized)
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.Fail(c, errorcode.New(errorcode.CodeUnauthorized, "token格式错误"))
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := jwtUtil.ParseToken(tokenString)
		if err != nil {
			response.Fail(c, errorcode.ErrTokenExpired)
			c.Abort()
			return
		}

		key := fmt.Sprintf("admin:token:%d", claims.EmployeeID)
		redisToken, err := database.RedisClient.Get(context.Background(), key).Result()
		if err != nil {
			response.Fail(c, errorcode.ErrTokenExpired)
			c.Abort()
			return
		}

		if redisToken != tokenString {
			response.Fail(c, errorcode.New(errorcode.CodeUnauthorized, "账号已在其他地方登录，请重新登录"))
			c.Abort()
			return
		}

		c.Set("employeeId", claims.EmployeeID)
		c.Set("username", claims.Username)
		c.Set("tokenString", tokenString)
		c.Next()
	}
}
