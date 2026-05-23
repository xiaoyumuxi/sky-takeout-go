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

func UserJWTAuth() gin.HandlerFunc {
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

		tokenString := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}

		claims, err := jwtUtil.ParseUserToken(tokenString)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "token无效",
			})
			c.Abort()
			return
		}

		key := fmt.Sprintf("user:token:%d", claims.UserID)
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

		c.Set("userId", claims.UserID)
		c.Set("openid", claims.OpenID)
		c.Set("tokenString", tokenString)

		c.Next()
	}
}
