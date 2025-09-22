package main

import (
	"log"
	"ainews/internal/config"
	"ainews/internal/router"
	"ainews/internal/app/repository"
	"ainews/internal/app/service"
	"ainews/internal/app/api/handler"
	"ainews/internal/middleware"
	"github.com/gin-gonic/gin"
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

	// 初始化路由
	r := gin.New()

	// 注册中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// 初始化依赖
	initDependencies(r, db)

	// 启动服务
	log.Printf("服务器启动，监听端口: %s", cfg.ServerPort)
	err = r.Run(":" + cfg.ServerPort)
	if err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

func initDependencies(r *gin.Engine, db *gorm.DB) {
	// 初始化仓库
	userRepo := repository.NewUserRepository(db)
	newsRepo := repository.NewNewsRepository(db)
	
	// 初始化服务
	userService := service.NewUserService(userRepo)
	newsService := service.NewNewsService(newsRepo)
	
	// 初始化处理器
	userHandler := handler.NewUserHandler(userService)
	newsHandler := handler.NewNewsHandler(newsService)
	
	// 注册路由
	router.RegisterRoutes(r, userHandler, newsHandler)
}