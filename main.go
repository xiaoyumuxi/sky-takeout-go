package main

import (
	"context"
	"log"

	"sky-takeout-go/internal/platform/config"
	"sky-takeout-go/internal/platform/database"
	"sky-takeout-go/internal/server"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("PostgreSQL 连接成功")

	rdb, err := database.NewRedis(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Redis 连接成功")

	srv, err := server.New(cfg, db, rdb)
	if err != nil {
		log.Fatal("初始化服务失败：", err)
	}

	if err := srv.Run(cfg.Addr); err != nil {
		log.Fatal("服务启动失败：", err)
	}
}
