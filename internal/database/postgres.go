package database

import (
	"log"
	"sky-takeout-go/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgres() *gorm.DB {

	db, err := gorm.Open(postgres.Open(config.Cfg.PostgresDSN), &gorm.Config{})
	if err != nil {
		log.Fatal("连接 PostgreSQL 失败：", err)
	}

	log.Println("PostgreSQL 连接成功")
	return db
}
