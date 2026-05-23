package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 统一请求日志中间件
// 记录每个请求的方法、路径、状态码、耗时、客户端 IP
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 请求结束后记录日志
		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method

		if query != "" {
			path = path + "?" + query
		}

		log.Printf("[%d] %s %s | %s | %s",
			status, method, path, latency.Round(time.Millisecond), clientIP)

		// 4xx/5xx 额外记录 error 级别
		if status >= 400 {
			errMsg := c.Errors.ByType(gin.ErrorTypePrivate).String()
			if errMsg != "" {
				log.Printf("[ERROR] %d %s %s | %s", status, method, path, errMsg)
			}
		}
	}
}
