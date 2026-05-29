// Package database 负责建立 PostgreSQL 与 Redis 连接。
// 连接对象通过返回值交给调用方注入，不再使用包级全局变量。
package database

import (
	"context"
	"fmt"
	"strconv"

	"sky-takeout-go/internal/platform/config"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewPostgres 打开 PostgreSQL 连接。失败时返回 error，由调用方决定如何处理。
func NewPostgres(cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.PostgresDSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接 PostgreSQL 失败: %w", err)
	}
	return db, nil
}

// NewRedis 建立 Redis 连接并 Ping 验证可用性。
func NewRedis(ctx context.Context, cfg config.Config) (*redis.Client, error) {
	db, err := strconv.Atoi(cfg.RedisDB)
	if err != nil {
		db = 0
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       db,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("连接 Redis 失败: %w", err)
	}
	return client, nil
}
