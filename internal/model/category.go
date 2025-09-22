package model

import (
	"time"
)

// Category 分类模型
type Category struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"uniqueIndex;not null;size:50"`
	Slug        string    `json:"slug" gorm:"uniqueIndex;not null;size:50"`
	Description string    `json:"description" gorm:"size:255"`
	Color       string    `json:"color" gorm:"size:20"`
	CreatedAt   time.Time `json:"created_at"`
	
	// 关联关系
	News []News `json:"news" gorm:"many2many:news_categories;"`
}

// CategoryResponse 分类响应模型
type CategoryResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Color       string `json:"color"`
}