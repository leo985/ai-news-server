package handler

import (
	"net/http"
	"strconv"
	
	"github.com/gin-gonic/gin"
	"ainews/internal/app/service"
	"ainews/internal/utils"
)

type NewsHandler struct {
	newsService service.NewsService
}

func NewNewsHandler(newsService service.NewsService) *NewsHandler {
	return &NewsHandler{newsService: newsService}
}

// GetNewsList 获取资讯列表
func (h *NewsHandler) GetNewsList(c *gin.Context) {
	// 获取查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	category := c.Query("category")
	tag := c.Query("tag")
	sort := c.DefaultQuery("sort", "newest")
	
	// 调用服务层获取数据
	result, err := h.newsService.GetNewsList(page, size, category, tag, sort)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "获取资讯列表失败")
		return
	}
	
	utils.SuccessResponse(c, result)
}

// GetRecommendedNews 获取推荐资讯
func (h *NewsHandler) GetRecommendedNews(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	
	news, err := h.newsService.GetRecommendedNews(limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "获取推荐资讯失败")
		return
	}
	
	utils.SuccessResponse(c, news)
}

// GetNewsDetail 获取资讯详情
func (h *NewsHandler) GetNewsDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ValidationErrorResponse(c, "无效的资讯ID")
		return
	}
	
	news, err := h.newsService.GetNewsDetail(id)
	if err != nil {
		// 根据错误类型返回不同的状态码和消息
		if err.Error() == "资讯不存在" {
			utils.NotFoundResponse(c, "资讯不存在")
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	
	utils.SuccessResponse(c, news)
}

// GetHotNews 获取热门资讯
func (h *NewsHandler) GetHotNews(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	news, err := h.newsService.GetHotNews(limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "获取热门资讯失败")
		return
	}
	
	utils.SuccessResponse(c, news)
}

// GetNewsByCategory 根据分类获取资讯列表
func (h *NewsHandler) GetNewsByCategory(c *gin.Context) {
	// 获取分类名称
	category := c.Param("category")
	
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	
	// 参数校验
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	
	// 调用服务层获取数据
	result, err := h.newsService.GetNewsList(page, size, category, "", "")
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "获取分类资讯失败")
		return
	}
	
	utils.SuccessResponse(c, result)
}