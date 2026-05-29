// Package config 读取应用配置。配置在 main 中显式 Load，不再是 import 时执行的全局单例。
package config

import "os"

// Config 保存整个应用运行所需的配置项。
type Config struct {
	PostgresDSN             string
	JWTSecret               string
	EmployeeDefaultPassword string

	RedisAddr     string
	RedisPassword string
	RedisDB       string

	UploadDir    string   // 文件上传本地目录
	ImageBaseURL string   // 图片访问基础 URL
	MaxFileSize  int64    // 最大文件字节数 (默认 10MB)
	AllowedExts  []string // 允许的文件扩展名

	CORSOrigins string // 允许的跨域来源，逗号分隔
	Addr        string // HTTP 监听地址
}

// Load 从环境变量读取配置，缺省时使用开发默认值。
func Load() Config {
	return Config{
		PostgresDSN: getEnv(
			"POSTGRES_DSN",
			"host=127.0.0.1 user=postgres password=postgres dbname=sky_takeout_go port=5432 sslmode=disable TimeZone=Asia/Shanghai",
		),
		JWTSecret:               getEnv("JWT_SECRET", "sky-takeout-dev-secret"),
		EmployeeDefaultPassword: getEnv("EMPLOYEE_DEFAULT_PASSWORD", "123456"),
		RedisAddr:               getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:           getEnv("REDIS_PASSWORD", ""),
		RedisDB:                 getEnv("REDIS_DB", "0"),
		UploadDir:               getEnv("UPLOAD_DIR", "./uploads"),
		ImageBaseURL:            getEnv("IMAGE_BASE_URL", "http://localhost:8080/images"),
		MaxFileSize:             10 * 1024 * 1024, // 10MB
		AllowedExts:             []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"},
		CORSOrigins:             getEnv("CORS_ORIGINS", "http://localhost:5173,http://localhost:8080"),
		Addr:                    getEnv("ADDR", ":8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
