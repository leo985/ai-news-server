package model

import (
	"time"
)

// CrawlerSource 爬虫数据源模型
type CrawlerSource struct {
	ID             int       `json:"id" gorm:"primaryKey"`
	Name           string    `json:"name" gorm:"not null;size:100"`           // 数据源名称
	URL            string    `json:"url" gorm:"not null;size:500"`            // 数据源URL
	Type           string    `json:"type" gorm:"not null;size:20"`            // 类型(RSS/HTML)
	CategoryID     int       `json:"category_id" gorm:"not null"`             // 分类ID
	Enabled        bool      `json:"enabled" gorm:"not null;default:true"`    // 是否启用
	CrawlFrequency int       `json:"crawl_frequency" gorm:"not null"`         // 抓取频率(分钟)
	SelectorTitle  string    `json:"selector_title" gorm:"size:200"`          // 标题选择器
	SelectorContent string   `json:"selector_content" gorm:"size:200"`        // 内容选择器
	SelectorTime   string    `json:"selector_time" gorm:"size:200"`           // 时间选择器
	CreatedAt      time.Time `json:"created_at" gorm:"not null"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"not null"`
}

// CrawlerSourceResponse 爬虫数据源响应模型
type CrawlerSourceResponse struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	URL            string    `json:"url"`
	Type           string    `json:"type"`
	CategoryID     int       `json:"category_id"`
	Enabled        bool      `json:"enabled"`
	CrawlFrequency int       `json:"crawl_frequency"`
	SelectorTitle  string    `json:"selector_title"`
	SelectorContent string   `json:"selector_content"`
	SelectorTime   string    `json:"selector_time"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}