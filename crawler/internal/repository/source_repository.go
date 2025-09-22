package repository

import (
	"log"
	"gorm.io/gorm"
	
	"ainews-server/crawler/internal/model"
)

// SourceRepository 数据源Repository接口
type SourceRepository interface {
	Create(source *model.CrawlerSource) error
	Update(source *model.CrawlerSource) error
	Delete(id int) error
	GetByID(id int) (*model.CrawlerSource, error)
	GetAll() ([]model.CrawlerSource, error)
	GetEnabledSources() ([]model.CrawlerSource, error)
}

// sourceRepository 数据源Repository实现
type sourceRepository struct {
	db *gorm.DB
}

// NewSourceRepository 创建数据源Repository实例
func NewSourceRepository(db *gorm.DB) SourceRepository {
	return &sourceRepository{db: db}
}

// Create 创建数据源
func (r *sourceRepository) Create(source *model.CrawlerSource) error {
	return r.db.Create(source).Error
}

// Update 更新数据源
func (r *sourceRepository) Update(source *model.CrawlerSource) error {
	return r.db.Save(source).Error
}

// Delete 删除数据源
func (r *sourceRepository) Delete(id int) error {
	return r.db.Delete(&model.CrawlerSource{}, id).Error
}

// GetByID 根据ID获取数据源
func (r *sourceRepository) GetByID(id int) (*model.CrawlerSource, error) {
	var source model.CrawlerSource
	err := r.db.First(&source, id).Error
	if err != nil {
		return nil, err
	}
	return &source, nil
}

// GetAll 获取所有数据源
func (r *sourceRepository) GetAll() ([]model.CrawlerSource, error) {
	var sources []model.CrawlerSource
	err := r.db.Find(&sources).Error
	return sources, err
}

// GetEnabledSources 获取所有启用的数据源
func (r *sourceRepository) GetEnabledSources() ([]model.CrawlerSource, error) {
	var sources []model.CrawlerSource
	err := r.db.Find(&sources).Error
	if err != nil {
		return nil, err
	}
	
	// 打印所有数据源信息用于调试
	log.Printf("数据库中总共有 %d 个数据源", len(sources))
	for _, source := range sources {
		log.Printf("数据源信息: ID=%d, Name=%s, Enabled=%v", source.ID, source.Name, source.Enabled)
	}
	
	// 过滤启用的数据源
	var enabledSources []model.CrawlerSource
	for _, source := range sources {
		if source.Enabled {
			enabledSources = append(enabledSources, source)
		}
	}
	
	log.Printf("过滤后得到 %d 个启用的数据源", len(enabledSources))
	return enabledSources, nil
}