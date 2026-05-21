package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgres() *gorm.DB {
	dsn := "host=127.0.0.1 user=postgres password=postgres dbname=sky_takeout_go port=5432 sslmode=disable TimeZone=Asia/Shanghai"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("连接 PostgreSQL 失败：", err)
	}

	log.Println("PostgreSQL 连接成功")
	return db
}
