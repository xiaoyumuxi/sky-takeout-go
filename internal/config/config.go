package config

import "os"

type AppConfig struct {
	PostgresDSN             string
	JWTSecret               string
	EmployeeDefaultPassword string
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
	}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
