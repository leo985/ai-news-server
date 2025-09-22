package repository

import (
	"gorm.io/gorm"
	
	"ainews-server/crawler/internal/model"
)

// ArticleRepository 文章Repository接口
type ArticleRepository interface {
	Create(article *model.CrawlerArticle) error
	CreateBatch(articles []model.CrawlerArticle) error
	Update(article *model.CrawlerArticle) error
	Delete(id int64) error
	GetByID(id int64) (*model.CrawlerArticle, error)
	GetByURL(url string) (*model.CrawlerArticle, error)
	GetAll() ([]model.CrawlerArticle, error)
	GetBySourceID(sourceID int) ([]model.CrawlerArticle, error)
	GetUnpublished() ([]model.CrawlerArticle, error)
	UpdateStatus(id int64, status int) error
}

// articleRepository 文章Repository实现
type articleRepository struct {
	db *gorm.DB
}

// NewArticleRepository 创建文章Repository实例
func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepository{db: db}
}

// Create 创建文章
func (r *articleRepository) Create(article *model.CrawlerArticle) error {
	return r.db.Create(article).Error
}

// CreateBatch 批量创建文章
func (r *articleRepository) CreateBatch(articles []model.CrawlerArticle) error {
	return r.db.CreateInBatches(articles, 100).Error
}

// Update 更新文章
func (r *articleRepository) Update(article *model.CrawlerArticle) error {
	return r.db.Save(article).Error
}

// Delete 删除文章
func (r *articleRepository) Delete(id int64) error {
	return r.db.Delete(&model.CrawlerArticle{}, id).Error
}

// GetByID 根据ID获取文章
func (r *articleRepository) GetByID(id int64) (*model.CrawlerArticle, error) {
	var article model.CrawlerArticle
	err := r.db.First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// GetByURL 根据URL获取文章
func (r *articleRepository) GetByURL(url string) (*model.CrawlerArticle, error) {
	var article model.CrawlerArticle
	err := r.db.Where("url = ?", url).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// GetAll 获取所有文章
func (r *articleRepository) GetAll() ([]model.CrawlerArticle, error) {
	var articles []model.CrawlerArticle
	err := r.db.Find(&articles).Error
	return articles, err
}

// GetBySourceID 根据数据源ID获取文章
func (r *articleRepository) GetBySourceID(sourceID int) ([]model.CrawlerArticle, error) {
	var articles []model.CrawlerArticle
	err := r.db.Where("source_id = ?", sourceID).Find(&articles).Error
	return articles, err
}

// GetUnpublished 获取未发布的文章
func (r *articleRepository) GetUnpublished() ([]model.CrawlerArticle, error) {
	var articles []model.CrawlerArticle
	err := r.db.Where("status = ?", 0).Find(&articles).Error
	return articles, err
}

// UpdateStatus 更新文章状态
func (r *articleRepository) UpdateStatus(id int64, status int) error {
	return r.db.Model(&model.CrawlerArticle{}).Where("id = ?", id).Update("status", status).Error
}