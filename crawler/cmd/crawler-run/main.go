package main

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ainews-server/crawler/internal/config"
	"ainews-server/crawler/internal/crawler"
	"ainews-server/crawler/internal/repository"
)

func main() {
	log.Println("手动执行爬虫任务...")

	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 连接数据库
	db, err := connectDatabase(cfg)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 创建Repository
	sourceRepo := repository.NewSourceRepository(db)
	articleRepo := repository.NewArticleRepository(db)

	// 创建爬虫实例
	crawler := crawler.NewCollyCrawler(cfg)

	// 获取所有启用的数据源
	sources, err := sourceRepo.GetEnabledSources()
	if err != nil {
		log.Fatalf("获取数据源失败: %v", err)
	}

	log.Printf("找到 %d 个启用的数据源", len(sources))

	// 为每个数据源执行爬取任务
	for _, source := range sources {
		log.Printf("开始爬取数据源: %s (%s)", source.Name, source.URL)

		// 执行爬取
		articles, err := crawler.Crawl(source)
		if err != nil {
			log.Printf("数据源 %s 爬取失败: %v", source.Name, err)
			continue
		}

		log.Printf("数据源 %s 爬取完成，共获取 %d 篇文章", source.Name, len(articles))

		// 保存文章到数据库
		if len(articles) > 0 {
			// 批量保存文章
			if err := articleRepo.CreateBatch(articles); err != nil {
				log.Printf("保存文章到数据库失败: %v", err)
			} else {
				log.Printf("成功保存 %d 篇文章到数据库", len(articles))
			}
		} else {
			log.Printf("数据源 %s 没有新的文章", source.Name)
		}
	}

	log.Println("手动爬虫任务执行完成")
}

// connectDatabase 连接数据库
func connectDatabase(cfg *config.Config) (*gorm.DB, error) {
	// 查找项目根目录
	rootDir, err := config.FindProjectRoot()
	if err != nil {
		return nil, err
	}

	// 构造数据库路径 - 使用项目根目录的父目录下的data目录
	projectRoot := rootDir
	dbPath := cfg.Database.Source

	// 如果配置中的路径是相对路径，则基于项目根目录构造完整路径
	if !isAbsolutePath(dbPath) {
		// 对于相对路径，我们需要基于项目根目录的父目录构造路径
		// 因为配置文件在crawler目录下，但数据库在项目根目录的父目录下的data目录中
		dbPath = projectRoot + "/../" + dbPath
	}

	// 连接数据库
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

// isAbsolutePath 检查路径是否为绝对路径
func isAbsolutePath(path string) bool {
	if len(path) == 0 {
		return false
	}
	return path[0] == '/' || path[0] == '\\' || (len(path) >= 2 && path[1] == ':')
}