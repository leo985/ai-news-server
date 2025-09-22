package router

import (
	"ainews/internal/app/api/handler"
	"ainews/internal/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册路由
func RegisterRoutes(r *gin.Engine, userHandler *handler.UserHandler, newsHandler *handler.NewsHandler) {
	// 公开路由
	public := r.Group("/api/v1")
	{
		// 用户相关路由
		public.POST("/register", userHandler.Register)
		public.POST("/login", userHandler.Login)
		
		// 资讯相关路由
		public.GET("/news", newsHandler.GetNewsList)
		public.GET("/news/recommended", newsHandler.GetRecommendedNews)
		public.GET("/news/hot", newsHandler.GetHotNews)
		public.GET("/news/:id", newsHandler.GetNewsDetail)
		
		// 分类资讯路由
		public.GET("/news/category/:category", newsHandler.GetNewsByCategory)
	}
	
	// 兼容根路径下的新闻路由
	r.GET("/news/recommended", newsHandler.GetRecommendedNews)
	r.GET("/news/category/:category", newsHandler.GetNewsList)
	
	// 需要认证的路由
	private := r.Group("/api/v1")
	private.Use(middleware.Auth())
	{
		// 未来需要认证的路由可以放在这里
	}
}