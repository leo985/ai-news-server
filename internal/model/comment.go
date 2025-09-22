package model

import (
	"time"
)

// Comment 评论模型
type Comment struct {
	ID        int64      `json:"id" gorm:"primaryKey"`
	NewsID    int64      `json:"news_id" gorm:"not null;index"`
	UserID    int64      `json:"user_id" gorm:"not null;index"`
	ParentID  *int64     `json:"parent_id" gorm:"index"` // 父评论ID，用于回复功能
	Content   string     `json:"content" gorm:"not null;type:text"`
	LikeCount int        `json:"like_count" gorm:"default:0"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Status    int        `json:"status" gorm:"default:1"` // 0:待审核, 1:已发布, 2:已删除
	
	// 关联关系
	User   User      `json:"user" gorm:"foreignKey:UserID"`
	News   News      `json:"news" gorm:"foreignKey:NewsID"`
	Parent *Comment  `json:"parent" gorm:"foreignKey:ParentID"`
	Replies []Comment `json:"replies" gorm:"foreignKey:ParentID"`
}