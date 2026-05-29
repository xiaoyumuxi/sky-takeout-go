package auth

import (
	"context"
	"fmt"
	"strings"

	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// gin.Context 中存放登录态的键。
const (
	ctxEmployeeID = "employeeId"
	ctxUserID     = "userId"
	ctxUsername   = "username"
	ctxOpenID     = "openid"
)

// Middleware 持有鉴权所需依赖，提供管理端/用户端两类登录态校验。
type Middleware struct {
	jwt   *Manager
	redis *redis.Client
}

// NewMiddleware 创建鉴权中间件。
func NewMiddleware(jwt *Manager, redis *redis.Client) *Middleware {
	return &Middleware{jwt: jwt, redis: redis}
}

// Employee 校验管理端登录态：解析令牌并比对 Redis 中保存的最新令牌。
func (m *Middleware) Employee() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractToken(c, "Authorization", "token")
		if tokenString == "" {
			web.Fail(c, web.ErrUnauthorized)
			c.Abort()
			return
		}

		claims, err := m.jwt.ParseEmployeeToken(tokenString)
		if err != nil {
			web.Fail(c, web.ErrTokenExpired)
			c.Abort()
			return
		}

		key := fmt.Sprintf("admin:token:%d", claims.EmployeeID)
		if !m.validateAgainstRedis(c.Request.Context(), key, tokenString, c) {
			return
		}

		c.Set(ctxEmployeeID, claims.EmployeeID)
		c.Set(ctxUsername, claims.Username)
		c.Next()
	}
}

// User 校验用户端登录态。
func (m *Middleware) User() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractToken(c, "Authorization", "authentication", "token")
		if tokenString == "" {
			web.Fail(c, web.ErrUnauthorized)
			c.Abort()
			return
		}

		claims, err := m.jwt.ParseUserToken(tokenString)
		if err != nil {
			web.Fail(c, web.NewError(web.CodeUnauthorized, "token无效"))
			c.Abort()
			return
		}

		key := fmt.Sprintf("user:token:%d", claims.UserID)
		if !m.validateAgainstRedis(c.Request.Context(), key, tokenString, c) {
			return
		}

		c.Set(ctxUserID, claims.UserID)
		c.Set(ctxOpenID, claims.OpenID)
		c.Next()
	}
}

// validateAgainstRedis 比对请求令牌与 Redis 中保存的令牌；不一致或缺失即中止。
func (m *Middleware) validateAgainstRedis(ctx context.Context, key, tokenString string, c *gin.Context) bool {
	redisToken, err := m.redis.Get(ctx, key).Result()
	if err != nil {
		web.Fail(c, web.ErrTokenExpired)
		c.Abort()
		return false
	}
	if redisToken != tokenString {
		web.Fail(c, web.NewError(web.CodeUnauthorized, "账号已在其他地方登录，请重新登录"))
		c.Abort()
		return false
	}
	return true
}

// extractToken 从给定的若干请求头中取出令牌，去除 Bearer 前缀。
func extractToken(c *gin.Context, headers ...string) string {
	var raw string
	for _, h := range headers {
		if raw = c.GetHeader(h); raw != "" {
			break
		}
	}
	return strings.TrimPrefix(raw, "Bearer ")
}

// EmployeeID 从 gin.Context 取出当前登录员工 ID。
func EmployeeID(c *gin.Context) (int64, bool) {
	return int64FromContext(c, ctxEmployeeID)
}

// UserID 从 gin.Context 取出当前登录用户 ID。
func UserID(c *gin.Context) (int64, bool) {
	return int64FromContext(c, ctxUserID)
}

func int64FromContext(c *gin.Context, key string) (int64, bool) {
	value, exists := c.Get(key)
	if !exists {
		return 0, false
	}
	id, ok := value.(int64)
	return id, ok
}
