package service

import (
	"fmt"
	"ainews/internal/model"
	"ainews/internal/repository"
)

type NewsService interface {
	// 获取资讯列表
	GetNewsList(page, size int, category, tag, sort string) (map[string]interface{}, error)

	// 获取推荐资讯
	GetRecommendedNews(limit int) ([]model.NewsResponse, error)

	// 获取热门资讯
	GetHotNews(limit int) ([]model.NewsResponse, error)

	// 获取资讯详情
	GetNewsDetail(id int64) (*model.NewsResponse, error)
}

type newsService struct {
	newsRepo repository.NewsRepository
}

func NewNewsService(newsRepo repository.NewsRepository) NewsService {
	return &newsService{newsRepo: newsRepo}
}

func (s *newsService) GetNewsList(page, size int, category, tag, sort string) (map[string]interface{}, error) {
	// 实现获取资讯列表逻辑
	result := make(map[string]interface{})

	// 调用repository获取数据
	newsList, total, err := s.newsRepo.GetNewsList(page, size, category, tag, sort)
	if err != nil {
		return nil, err
	}

	result["items"] = newsList
	result["total"] = total
	result["page"] = page
	result["size"] = size
	result["pages"] = int((total + int64(size) - 1) / int64(size))

	return result, nil
}

func (s *newsService) GetRecommendedNews(limit int) ([]model.NewsResponse, error) {
	// 实现获取推荐资讯逻辑
	return s.newsRepo.GetRecommendedNews(limit)
}

func (s *newsService) GetNewsDetail(id int64) (*model.NewsResponse, error) {
	// 实现获取资讯详情逻辑
	news, err := s.newsRepo.GetNewsDetail(id)
	if err != nil {
		// 如果是记录不存在的错误，返回特定的错误信息
		if err.Error() == "record not found" {
			return nil, fmt.Errorf("资讯不存在")
		}
		return nil, err
	}
	return news, nil
}

// 获取热门资讯
func (s *newsService) GetHotNews(limit int) ([]model.NewsResponse, error) {
	// 实现获取热门资讯逻辑
	return s.newsRepo.GetHotNews(limit)
}
