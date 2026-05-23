package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"sky-takeout-go/internal/database"
	jwtUtil "sky-takeout-go/internal/utils/jwt"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "未登录",
			})
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "token格式错误",
			})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := jwtUtil.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "token无效",
			})
			c.Abort()
			return
		}

		key := fmt.Sprintf("admin:token:%d", claims.EmployeeID)

		redisToken, err := database.RedisClient.Get(context.Background(), key).Result()
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "登录状态已失效，请重新登录",
			})
			c.Abort()
			return
		}

		if redisToken != tokenString {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "账号已在其他地方登录，请重新登录",
			})
			c.Abort()
			return
		}

		c.Set("employeeId", claims.EmployeeID)
		c.Set("username", claims.Username)
		c.Set("tokenString", tokenString)

		c.Next()
	}
}
