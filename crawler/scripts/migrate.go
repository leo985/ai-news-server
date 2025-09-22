package main

import (
	"log"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ainews-server/crawler/internal/model"
)

func main() {
	// 获取项目根目录
	rootDir, err := findProjectRoot()
	if err != nil {
		log.Fatal("无法找到项目根目录:", err)
	}

	// 获取项目根目录的父目录（即ainews-server目录）
	projectRoot := filepath.Dir(rootDir)
	
	// 数据库文件路径 - 使用项目根目录的父目录下的data/ainews.db
	dbPath := filepath.Join(projectRoot, "data", "ainews.db")
	
	// 确保data目录存在
	dataDir := filepath.Join(projectRoot, "data")
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		err = os.MkdirAll(dataDir, 0755)
		if err != nil {
			log.Fatal("无法创建data目录:", err)
		}
	}
	
	// 连接数据库
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("无法连接数据库:", err)
	}

	// 自动迁移模型
	err = db.AutoMigrate(
		&model.CrawlerSource{},
		&model.CrawlerArticle{},
	)
	if err != nil {
		log.Fatal("数据库迁移失败:", err)
	}

	log.Println("数据库迁移完成")
}

// findProjectRoot 查找项目根目录
func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		// 检查是否包含go.mod文件
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		// 向上查找
		parent := filepath.Dir(dir)
		if parent == dir {
			// 已经到达根目录
			break
		}
		dir = parent
	}

	return "", os.ErrNotExist
}