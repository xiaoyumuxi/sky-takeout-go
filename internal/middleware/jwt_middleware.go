package middleware

import (
	"net/http"
	"strings"

	jwtUtil "sky-takeout-go/pkg/jwt"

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

		c.Set("employeeId", claims.EmployeeID)
		c.Set("username", claims.Username)

		c.Next()
	}
}
