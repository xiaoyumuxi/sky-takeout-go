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

func UserJWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			authHeader = c.GetHeader("authentication")
		}
		if authHeader == "" {
			authHeader = c.GetHeader("token")
		}
		if authHeader == "" {
			response.Fail(c, errorcode.ErrUnauthorized)
			c.Abort()
			return
		}

		tokenString := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}

		claims, err := jwtUtil.ParseUserToken(tokenString)
		if err != nil {
			response.Fail(c, errorcode.New(errorcode.CodeUnauthorized, "token无效"))
			c.Abort()
			return
		}

		key := fmt.Sprintf("user:token:%d", claims.UserID)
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

		c.Set("userId", claims.UserID)
		c.Set("openid", claims.OpenID)
		c.Set("tokenString", tokenString)

		c.Next()
	}
}
