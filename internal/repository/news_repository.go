package repository

import (
	"fmt"
	"ainews/internal/model"
	"gorm.io/gorm"
)

type NewsRepository interface {
	GetNewsList(page, size int, category, tag, sort string) ([]model.NewsResponse, int64, error)
	GetRecommendedNews(limit int) ([]model.NewsResponse, error)
	GetHotNews(limit int) ([]model.NewsResponse, error)
	GetNewsDetail(id int64) (*model.NewsResponse, error)
}

type newsRepository struct {
	db *gorm.DB
}

func NewNewsRepository(db *gorm.DB) NewsRepository {
	return &newsRepository{db: db}
}

func (r *newsRepository) GetNewsList(page, size int, category, tag, sort string) ([]model.NewsResponse, int64, error) {
	var newsList []model.News
	var total int64
	
	// 构建查询
	query := r.db.Model(&model.News{}).Where("is_published = ?", true)
	
	// 添加分类筛选
	if category != "" {
		query = query.Joins("JOIN news_categories ON news.id = news_categories.news_id").
				Joins("JOIN categories ON news_categories.category_id = categories.id").
				Where("categories.name = ?", category)
	}
	
	// 添加标签筛选
	if tag != "" {
		query = query.Joins("JOIN news_tags ON news.id = news_tags.news_id").
			Joins("JOIN tags ON news_tags.tag_id = tags.id").
			Where("tags.name = ?", tag)
	}
	
	// 获取总数
	query.Count(&total)
	
	// 添加排序
	switch sort {
	case "oldest":
		query = query.Order("created_at ASC")
	case "popular":
		query = query.Order("view_count DESC")
	default:
		query = query.Order("created_at DESC")
	}
	
	// 添加分页
	offset := (page - 1) * size
	query = query.Offset(offset).Limit(size)
	
	// 预加载分类和标签数据
	query = query.Preload("Categories").Preload("Tags")
	
	// 执行查询
	err := query.Find(&newsList).Error
	if err != nil {
		return nil, 0, err
	}
	
	// 转换为响应模型
	var response []model.NewsResponse
	for _, news := range newsList {
		// 获取新闻的分类ID
		var categoryID int64
		if len(news.Categories) > 0 {
			categoryID = int64(news.Categories[0].ID)
		}
		
		// 调试信息
		fmt.Printf("News ID: %d, Title: %s, Categories: %v, CategoryID: %d\n", news.ID, news.Title, news.Categories, categoryID)
		
		response = append(response, model.NewsResponse{
			ID:           news.ID,
			Title:        news.Title,
			Summary:      news.Summary,
			Content:      news.Content,
			CoverImage:   news.ImageURL,
			ViewCount:    news.ViewCount,
			CreatedAt:    news.CreatedAt,
			UpdatedAt:    news.UpdatedAt,
			CategoryID:   categoryID,
		})
	}

	return response, total, nil
}

func (r *newsRepository) GetRecommendedNews(limit int) ([]model.NewsResponse, error) {
	var newsList []model.News
	
	// 获取推荐资讯（按浏览量排序）
	err := r.db.Where("is_published = ?", true).
		Order("view_count DESC").
		Limit(limit).
		Preload("Categories").
		Find(&newsList).Error
	if err != nil {
		return nil, err
	}
	
	// 转换为响应模型
	var response []model.NewsResponse
	for _, news := range newsList {
		// 获取新闻的分类ID
		var categoryID int64
		if len(news.Categories) > 0 {
			categoryID = int64(news.Categories[0].ID)
		}
		
		response = append(response, model.NewsResponse{
			ID:          news.ID,
			Title:       news.Title,
			Summary:     news.Summary,
			Content:     news.Content,
			CoverImage:  news.ImageURL,
			ViewCount:   news.ViewCount,
			CreatedAt:   news.CreatedAt,
			UpdatedAt:   news.UpdatedAt,
			CategoryID:  categoryID,
		})
	}
	
	return response, nil
}

func (r *newsRepository) GetHotNews(limit int) ([]model.NewsResponse, error) {
	var newsList []model.News
	
	// 获取热门资讯（按浏览量排序）
	err := r.db.Where("is_published = ?", true).
		Order("view_count DESC").
		Limit(limit).
		Find(&newsList).Error
	if err != nil {
		return nil, err
	}
	
	// 转换为响应模型
	var response []model.NewsResponse
	for _, news := range newsList {
		response = append(response, model.NewsResponse{
			ID:          news.ID,
			Title:       news.Title,
			Summary:     news.Summary,
			Content:     news.Content,
			CoverImage:  news.ImageURL,
			ViewCount:   news.ViewCount,
			CreatedAt:   news.CreatedAt,
			UpdatedAt:   news.UpdatedAt,
		})
	}
	
	return response, nil
}

func (r *newsRepository) GetNewsDetail(id int64) (*model.NewsResponse, error) {
	var news model.News
	
	// 获取资讯详情
	err := r.db.Where("id = ? AND is_published = ?", id, true).First(&news).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("新闻不存在或未发布，ID: %d", id)
		}
		return nil, fmt.Errorf("数据库查询错误: %v", err)
	}
	
	// 增加浏览量
	r.db.Model(&news).Update("view_count", news.ViewCount+1)
	
	// 获取新闻的分类ID
	var categoryID int64
	if len(news.Categories) > 0 {
		categoryID = int64(news.Categories[0].ID)
	}
	
	// 转换为响应模型
	response := &model.NewsResponse{
		ID:          news.ID,
		Title:       news.Title,
		Summary:     news.Summary,
		Content:     news.Content,
		Author: model.UserResponse{
			ID:       news.AuthorID,
			Username: news.Author.Username,
			Email:    news.Author.Email,
			Avatar:   news.Author.Avatar,
			CreatedAt: news.Author.CreatedAt,
		},
		SourceURL:   news.SourceURL,
		CoverImage:  news.ImageURL,
		IsHot:       news.IsHot,
		IsRecommended: news.IsRecommended,
		ViewCount:   news.ViewCount + 1,
		LikeCount:   news.LikeCount,
		CommentCount: news.CommentCount,
		PublishedAt: news.PublishedAt,
		CreatedAt:   news.CreatedAt,
		UpdatedAt:   news.UpdatedAt,
		CategoryID:  categoryID,
	}
	
	return response, nil
}