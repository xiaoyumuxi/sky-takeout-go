package database

import (
	"context"
	"log"
	"sky-takeout-go/internal/config"
	"strconv"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func InitRedis() *redis.Client {
	db, err := strconv.Atoi(config.Cfg.RedisDB)
	if err != nil {
		db = 0
	}

	RedisClient = redis.NewClient(&redis.Options{
		Addr:     config.Cfg.RedisAddr,
		Password: config.Cfg.RedisPassword,
		DB:       db,
	})

	if err := RedisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatal("连接 Redis 失败：", err)
	}

	log.Println("Redis 连接成功")
	return RedisClient
}
