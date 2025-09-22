package main

import (
	"log"
	"ainews/internal/config"
	"ainews/internal/model"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化数据库连接
	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 自动迁移数据库表结构
	if err := migrateDatabase(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	log.Println("数据库迁移完成")
}

func migrateDatabase(db *gorm.DB) error {
	// 自动迁移所有模型
	err := db.AutoMigrate(
		&model.User{},
		&model.News{},
		&model.Category{},
		&model.Tag{},
		&model.Comment{},
	)
	return err
}