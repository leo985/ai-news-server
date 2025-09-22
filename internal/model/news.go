package model

import (
	"time"
)

// News 资讯模型
type News struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	Title        string     `json:"title" gorm:"not null;size:255"`
	Summary      string     `json:"summary" gorm:"type:text"`
	Content      string     `json:"content" gorm:"type:text"`
	AuthorID     int64      `json:"author_id"`
	SourceURL    string     `json:"source_url" gorm:"size:500"`
	ImageURL     string     `json:"image_url" gorm:"size:500"`
	IsHot        bool       `json:"is_hot" gorm:"default:false"`
	IsRecommended bool      `json:"is_recommended" gorm:"default:false"`
	ViewCount    int        `json:"view_count" gorm:"default:0"`
	LikeCount    int        `json:"like_count" gorm:"default:0"`
	CommentCount int        `json:"comment_count" gorm:"default:0"`
	PublishedAt  *time.Time `json:"published_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Status       int        `json:"status" gorm:"default:1"` // 0:草稿, 1:已发布, 2:已下架
	
	// 关联关系
	Author    User      `json:"author" gorm:"foreignKey:AuthorID"`
	Categories []Category `json:"categories" gorm:"many2many:news_categories;"`
	Tags       []Tag      `json:"tags" gorm:"many2many:news_tags;"`
}

// NewsResponse 资讯响应模型
type NewsResponse struct {
	ID           int64         `json:"id"`
	Title        string        `json:"title"`
	Summary      string        `json:"summary"`
	Content      string        `json:"content"`
	Author       UserResponse  `json:"author"`
	SourceURL    string        `json:"source_url"`
	CoverImage   string        `json:"cover_image"`
	IsHot        bool          `json:"is_hot"`
	IsRecommended bool         `json:"is_recommended"`
	ViewCount    int           `json:"view_count"`
	LikeCount    int           `json:"like_count"`
	CommentCount int           `json:"comment_count"`
	PublishedAt  *time.Time    `json:"published_at"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	CategoryID   int64         `json:"category_id"`
	AISummary    string        `json:"ai_summary"`
}