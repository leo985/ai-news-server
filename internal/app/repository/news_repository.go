package repository

import (
	"ainews/internal/model"
	"gorm.io/gorm"
)

// 验证 newsRepository 是否实现了 NewsRepository 接口
var _ NewsRepository = (*newsRepository)(nil)

type NewsRepository interface {
	// 获取资讯列表
	GetNewsList(page, size int, category, tag, sort string) ([]model.NewsResponse, int64, error)
	
	// 获取推荐资讯
	GetRecommendedNews(limit int) ([]model.NewsResponse, error)
	
	// 获取热门资讯
	GetHotNews(limit int) ([]model.NewsResponse, error)
	
	// 获取资讯详情
	GetNewsDetail(id int64) (*model.NewsResponse, error)
}

type newsRepository struct {
	db *gorm.DB
}

func NewNewsRepository(db *gorm.DB) NewsRepository {
	return &newsRepository{db: db}
}

// 获取热门资讯
func (r *newsRepository) GetHotNews(limit int) ([]model.NewsResponse, error) {
	var newsList []model.News
	
	if err := r.db.Where("is_hot = ? AND status = ?", true, 1).
		Order("view_count DESC, created_at DESC").
		Limit(limit).
		Find(&newsList).Error; err != nil {
		return nil, err
	}
	
	// 转换为响应模型
	var responseList []model.NewsResponse
	for _, news := range newsList {
		// 预加载分类数据
		var categories []model.Category
		r.db.Model(&news).Association("Categories").Find(&categories)
		
		// 获取第一个分类的ID作为CategoryID
		categoryID := int64(0)
		if len(categories) > 0 {
			categoryID = int64(categories[0].ID)
		}
		
		response := model.NewsResponse{
			ID:            news.ID,
			Title:         news.Title,
			Summary:       news.Summary,
			Content:       news.Content,
			SourceURL:     news.SourceURL,
			CoverImage:    news.ImageURL,
			IsHot:         news.IsHot,
			IsRecommended: news.IsRecommended,
			ViewCount:     news.ViewCount,
			LikeCount:     news.LikeCount,
			CommentCount:  news.CommentCount,
			PublishedAt:   news.PublishedAt,
			CreatedAt:     news.CreatedAt,
			CategoryID:    categoryID,
		}
		responseList = append(responseList, response)
	}
	
	return responseList, nil
}

func (r *newsRepository) GetNewsList(page, size int, category, tag, sort string) ([]model.NewsResponse, int64, error) {
	var newsList []model.News
	var total int64
	
	offset := (page - 1) * size
	query := r.db.Model(&model.News{}).Where("status = ?", 1)
	
	// 分类筛选
	if category != "" {
		query = query.Joins("JOIN news_categories ON news.id = news_categories.news_id").
			Joins("JOIN categories ON news_categories.category_id = categories.id").
			Where("categories.slug = ?", category)
	}
	
	// 标签筛选
	if tag != "" {
		query = query.Joins("JOIN news_tags ON news.id = news_tags.news_id").
			Joins("JOIN tags ON news_tags.tag_id = tags.id").
			Where("tags.slug = ?", tag)
	}
	
	// 排序
	switch sort {
	case "hotest":
		query = query.Order("news.view_count DESC, news.created_at DESC")
	default:
		query = query.Order("news.created_at DESC")
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// 获取数据
	if err := query.Offset(offset).Limit(size).Find(&newsList).Error; err != nil {
		return nil, 0, err
	}
	
	// 转换为响应模型
	var responseList []model.NewsResponse
	for _, news := range newsList {
		response := model.NewsResponse{
			ID:            news.ID,
			Title:         news.Title,
			Summary:       news.Summary,
			Content:       news.Content,
			SourceURL:     news.SourceURL,
			CoverImage:    news.ImageURL,
			IsHot:         news.IsHot,
			IsRecommended: news.IsRecommended,
			ViewCount:     news.ViewCount,
			LikeCount:     news.LikeCount,
			CommentCount:  news.CommentCount,
			PublishedAt:   news.PublishedAt,
			CreatedAt:     news.CreatedAt,
		}
		responseList = append(responseList, response)
	}
	
	return responseList, total, nil
}

func (r *newsRepository) GetRecommendedNews(limit int) ([]model.NewsResponse, error) {
	var newsList []model.News
	
	if err := r.db.Where("is_recommended = ? AND status = ?", true, 1).
		Order("created_at DESC").
		Limit(limit).
		Find(&newsList).Error; err != nil {
		return nil, err
	}
	
	// 转换为响应模型
	var responseList []model.NewsResponse
	for _, news := range newsList {
		response := model.NewsResponse{
			ID:        news.ID,
			Title:     news.Title,
			Summary:   news.Summary,
			CoverImage:  news.ImageURL,
		}
		responseList = append(responseList, response)
	}
	
	return responseList, nil
}

func (r *newsRepository) GetNewsDetail(id int64) (*model.NewsResponse, error) {
	var news model.News
	
	if err := r.db.Where("id = ? AND status = ?", id, 1).First(&news).Error; err != nil {
		return nil, err
	}
	
	// 加载关联数据
	r.db.Model(&news).Association("Categories").Find(&news.Categories)
	r.db.Model(&news).Association("Tags").Find(&news.Tags)
	
	response := &model.NewsResponse{
		ID:            news.ID,
		Title:         news.Title,
		Summary:       news.Summary,
		Content:       news.Content,
		SourceURL:     news.SourceURL,
		CoverImage:    news.ImageURL,
		IsHot:         news.IsHot,
		IsRecommended: news.IsRecommended,
		ViewCount:     news.ViewCount,
		LikeCount:     news.LikeCount,
		CommentCount:  news.CommentCount,
		PublishedAt:   news.PublishedAt,
		CreatedAt:     news.CreatedAt,
	}
	
	return response, nil
}