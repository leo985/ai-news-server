package crawler

import (
	"time"
	
	"ainews-server/crawler/internal/model"
)

// Crawler 爬虫接口
type Crawler interface {
	// Start 启动爬虫
	Start() error
	
	// Stop 停止爬虫
	Stop() error
	
	// IsRunning 检查爬虫是否正在运行
	IsRunning() bool
	
	// Crawl 执行单次爬取任务
	Crawl(source model.CrawlerSource) ([]model.CrawlerArticle, error)
	
	// GetStats 获取爬虫统计信息
	GetStats() *Stats
}

// Stats 爬虫统计信息
type Stats struct {
	// 总请求数
	TotalRequests int64 `json:"total_requests"`
	
	// 成功请求数
	SuccessfulRequests int64 `json:"successful_requests"`
	
	// 失败请求数
	FailedRequests int64 `json:"failed_requests"`
	
	// 总处理文章数
	TotalArticles int64 `json:"total_articles"`
	
	// 成功处理文章数
	SuccessfulArticles int64 `json:"successful_articles"`
	
	// 开始时间
	StartTime time.Time `json:"start_time"`
	
	// 最后更新时间
	LastUpdate time.Time `json:"last_update"`
}

// Article 爬取的文章结构
type Article struct {
	// 标题
	Title string `json:"title"`
	
	// 内容
	Content string `json:"content"`
	
	// 摘要
	Summary string `json:"summary"`
	
	// 原文链接
	URL string `json:"url"`
	
	// 发布时间
	PublishedAt time.Time `json:"published_at"`
}