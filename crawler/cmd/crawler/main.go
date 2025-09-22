package main
import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	
	"ainews-server/crawler/internal/config"
	"ainews-server/crawler/internal/crawler"
	"ainews-server/crawler/internal/repository"
	"ainews-server/crawler/internal/scheduler"
	"ainews-server/crawler/internal/service"
)

func main() {
	log.Println("AI资讯爬虫服务启动中...")
	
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
	
	// 创建调度器
	scheduler := scheduler.NewScheduler(crawler, sourceRepo, articleRepo)
	
	// 创建服务
	crawlerService := service.NewCrawlerService(crawler, scheduler, sourceRepo, articleRepo)
	
	// 启动调度器
	if err := crawlerService.StartScheduler(); err != nil {
		log.Fatalf("启动调度器失败: %v", err)
	}
	
	// 注册信号处理函数，用于优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	log.Println("AI资讯爬虫服务已启动，按 Ctrl+C 停止服务")
	
	// 等待信号
	<-sigChan
	
	log.Println("正在停止AI资讯爬虫服务...")
	
	// 停止调度器
	if err := crawlerService.StopScheduler(); err != nil {
		log.Printf("停止调度器失败: %v", err)
	}
	
	// 等待一段时间确保所有任务完成
	time.Sleep(2 * time.Second)
	
	log.Println("AI资讯爬虫服务已停止")
}

// connectDatabase 连接数据库
func connectDatabase(cfg *config.Config) (*gorm.DB, error) {
	// 查找项目根目录
	rootDir, err := config.FindProjectRoot()
	if err != nil {
		return nil, err
	}
	
	log.Printf("找到项目根目录: %s", rootDir)
	
	// 构造数据库路径 - 使用项目根目录的父目录下的data目录
	projectRoot := filepath.Dir(rootDir)
	dbPath := filepath.Join(projectRoot, "data", "ainews.db")
	
	log.Printf("实际使用的数据库路径: %s", dbPath)
	
	// 检查数据库文件是否存在
	if _, err := os.Stat(dbPath); err != nil {
		log.Printf("警告: 数据库文件不存在: %v", err)
	} else {
		log.Printf("数据库文件存在")
	}
	
	// 连接数据库
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	
	// 启用连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	
	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	
	return db, nil
}