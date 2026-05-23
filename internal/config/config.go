package config

import "os"

type AppConfig struct {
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
}

var Cfg = LoadConfig()

func LoadConfig() AppConfig {
	return AppConfig{
		PostgresDSN: getEnv(
			"POSTGRES_DSN",
			"host=127.0.0.1 user=postgres password=postgres dbname=sky_takeout_go port=5432 sslmode=disable TimeZone=Asia/Shanghai",
		),
		JWTSecret: getEnv(
			"JWT_SECRET",
			"sky-takeout-dev-secret",
		),
		EmployeeDefaultPassword: getEnv(
			"EMPLOYEE_DEFAULT_PASSWORD",
			"123456",
		),
		RedisAddr:     getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnv("REDIS_DB", "0"),
		UploadDir:     getEnv("UPLOAD_DIR", "./uploads"),
		ImageBaseURL:  getEnv("IMAGE_BASE_URL", "http://localhost:8080/images"),
		MaxFileSize:   10 * 1024 * 1024, // 10MB
		AllowedExts:   []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"},
	}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
