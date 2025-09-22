package model

import (
	"time"
)

// Tag 标签模型
type Tag struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"uniqueIndex;not null;size:50"`
	Slug      string    `json:"slug" gorm:"uniqueIndex;not null;size:50"`
	CreatedAt time.Time `json:"created_at"`
	
	// 关联关系
	News []News `json:"news" gorm:"many2many:news_tags;"`
}

// TagResponse 标签响应模型
type TagResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}