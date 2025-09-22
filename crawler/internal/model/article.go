package model

import (
	"time"
)

// CrawlerArticle 爬虫文章模型
type CrawlerArticle struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	SourceID    int       `json:"source_id" gorm:"not null"`              // 数据源ID
	Title       string    `json:"title" gorm:"not null;size:255"`         // 标题
	Content     string    `json:"content" gorm:"type:text"`               // 内容
	Summary     string    `json:"summary" gorm:"type:text"`               // 摘要
	URL         string    `json:"url" gorm:"not null;size:500"`           // 原文链接
	PublishedAt time.Time `json:"published_at" gorm:"not null"`           // 发布时间
	Status      int       `json:"status" gorm:"not null;default:0"`       // 状态(0:待审核,1:已发布)
	CreatedAt   time.Time `json:"created_at" gorm:"not null"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"not null"`
}

// CrawlerArticleResponse 爬虫文章响应模型
type CrawlerArticleResponse struct {
	ID          int64     `json:"id"`
	SourceID    int       `json:"source_id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Summary     string    `json:"summary"`
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"published_at"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ArticleWithSource 包含数据源信息的文章模型
type ArticleWithSource struct {
	CrawlerArticle
	Source CrawlerSource `json:"source" gorm:"foreignKey:SourceID"`
}