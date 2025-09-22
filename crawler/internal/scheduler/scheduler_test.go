package scheduler

import (
	"testing"
	"time"

	"ainews-server/crawler/internal/model"
	"github.com/stretchr/testify/assert"
)

// Mock数据源仓库
type mockSourceRepo struct{}

func (m *mockSourceRepo) Create(source *model.CrawlerSource) error {
	return nil
}

func (m *mockSourceRepo) Update(source *model.CrawlerSource) error {
	return nil
}

func (m *mockSourceRepo) Delete(source *model.CrawlerSource) error {
	return nil
}

func (m *mockSourceRepo) GetAll() ([]*model.CrawlerSource, error) {
	return []*model.CrawlerSource{}, nil
}

func (m *mockSourceRepo) GetByID(id uint) (*model.CrawlerSource, error) {
	return &model.CrawlerSource{}, nil
}

func (m *mockSourceRepo) GetByType(sourceType string) ([]*model.CrawlerSource, error) {
	return []*model.CrawlerSource{}, nil
}

// Mock爬虫服务
type mockCrawlerService struct{}

func (m *mockCrawlerService) StartCrawler(sourceID uint) error {
	return nil
}

func (m *mockCrawlerService) StopCrawler(sourceID uint) error {
	return nil
}

func (m *mockCrawlerService) IsCrawlerRunning(sourceID uint) bool {
	return false
}

func (m *mockCrawlerService) GetCrawlerStats(sourceID uint) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

func (m *mockCrawlerService) AddSource(source *model.CrawlerSource) error {
	return nil
}

func (m *mockCrawlerService) UpdateSource(source *model.CrawlerSource) error {
	return nil
}

func (m *mockCrawlerService) DeleteSource(sourceID uint) error {
	return nil
}

func (m *mockCrawlerService) GetSource(sourceID uint) (*model.CrawlerSource, error) {
	return &model.CrawlerSource{}, nil
}

func (m *mockCrawlerService) ListSources() ([]*model.CrawlerSource, error) {
	return []*model.CrawlerSource{}, nil
}

func (m *mockCrawlerService) GetSourceStats(sourceID uint) (*SourceStats, error) {
	return &SourceStats{}, nil
}

func (m *mockCrawlerService) GetAllSourceStats() ([]*SourceStats, error) {
	return []*SourceStats{}, nil
}

func (m *mockCrawlerService) AddJob(sourceID uint, schedule string) error {
	return nil
}

func (m *mockCrawlerService) RemoveJob(sourceID uint) error {
	return nil
}

func (m *mockCrawlerService) ListJobs() ([]JobInfo, error) {
	return []JobInfo{}, nil
}

func (m *mockCrawlerService) GetJob(sourceID uint) (*JobInfo, error) {
	return &JobInfo{}, nil
}

func (m *mockCrawlerService) RunOnce(sourceID uint) error {
	return nil
}

func (m *mockCrawlerService) GetUnpublishedArticles(limit int) ([]*model.CrawlerArticle, error) {
	return []*model.CrawlerArticle{}, nil
}

func (m *mockCrawlerService) PublishArticle(articleID uint) error {
	return nil
}

func (m *mockCrawlerService) GetArticle(articleID uint) (*model.CrawlerArticle, error) {
	return &model.CrawlerArticle{}, nil
}

func (m *mockCrawlerService) UpdateArticle(article *model.CrawlerArticle) error {
	return nil
}

func (m *mockCrawlerService) DeleteArticle(articleID uint) error {
	return nil
}

func (m *mockCrawlerService) SearchArticles(keyword string, limit, offset int) ([]*model.CrawlerArticle, error) {
	return []*model.CrawlerArticle{}, nil
}

func (m *mockCrawlerService) GetArticlesBySource(sourceID uint, limit, offset int) ([]*model.CrawlerArticle, error) {
	return []*model.CrawlerArticle{}, nil
}

func (m *mockCrawlerService) GetArticlesByCategory(category string, limit, offset int) ([]*model.CrawlerArticle, error) {
	return []*model.CrawlerArticle{}, nil
}

func (m *mockCrawlerService) GetArticleCount() (int64, error) {
	return 0, nil
}

func TestScheduler(t *testing.T) {
	// 创建mock依赖
	sourceRepo := &mockSourceRepo{}
	crawlerService := &mockCrawlerService{}
	
	// 创建调度器实例
	scheduler := NewScheduler(sourceRepo, crawlerService)
	
	// 测试启动调度器
	err := scheduler.Start()
	assert.NoError(t, err)
	
	// 测试添加任务
	err = scheduler.AddJob(1, "@every 1h")
	assert.NoError(t, err)
	
	// 测试列出任务
	jobs, err := scheduler.ListJobs()
	assert.NoError(t, err)
	assert.NotNil(t, jobs)
	
	// 测试获取任务
	job, err := scheduler.GetJob(1)
	assert.NoError(t, err)
	assert.NotNil(t, job)
	
	// 测试移除任务
	err = scheduler.RemoveJob(1)
	assert.NoError(t, err)
	
	// 测试停止调度器
	err = scheduler.Stop()
	assert.NoError(t, err)
}