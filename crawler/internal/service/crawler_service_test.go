package service

import (
	"testing"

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

// Mock文章仓库
type mockArticleRepo struct{}

func (m *mockArticleRepo) Create(article *model.CrawlerArticle) error {
	return nil
}

func (m *mockArticleRepo) CreateBatch(articles []*model.CrawlerArticle) error {
	return nil
}

func (m *mockArticleRepo) Update(article *model.CrawlerArticle) error {
	return nil
}

func (m *mockArticleRepo) Delete(article *model.CrawlerArticle) error {
	return nil
}

func (m *mockArticleRepo) GetByID(id uint) (*model.CrawlerArticle, error) {
	return &model.CrawlerArticle{}, nil
}

func (m *mockArticleRepo) GetByURL(url string) (*model.CrawlerArticle, error) {
	return &model.CrawlerArticle{}, nil
}

func (m *mockArticleRepo) GetBySourceID(sourceID uint) ([]*model.CrawlerArticle, error) {
	return []*model.CrawlerArticle{}, nil
}

func (m *mockArticleRepo) GetAll() ([]*model.CrawlerArticle, error) {
	return []*model.CrawlerArticle{}, nil
}

func (m *mockArticleRepo) GetUnpublished() ([]*model.CrawlerArticle, error) {
	return []*model.CrawlerArticle{}, nil
}

func (m *mockArticleRepo) UpdateStatus(id uint, published bool) error {
	return nil
}

// Mock爬虫
type mockCrawler struct {
	running bool
}

func (m *mockCrawler) Start() error {
	m.running = true
	return nil
}

func (m *mockCrawler) Stop() error {
	m.running = false
	return nil
}

func (m *mockCrawler) IsRunning() bool {
	return m.running
}

func (m *mockCrawler) Crawl(source *model.CrawlerSource) error {
	return nil
}

func (m *mockCrawler) GetStats() *Stats {
	return &Stats{}
}

// Mock调度器
type mockScheduler struct {
	running bool
}

func (m *mockScheduler) Start() error {
	m.running = true
	return nil
}

func (m *mockScheduler) Stop() error {
	m.running = false
	return nil
}

func (m *mockScheduler) AddJob(sourceID uint, schedule string) error {
	return nil
}

func (m *mockScheduler) RemoveJob(sourceID uint) error {
	return nil
}

func (m *mockScheduler) ListJobs() ([]JobInfo, error) {
	return []JobInfo{}, nil
}

func (m *mockScheduler) GetJob(sourceID uint) (*JobInfo, error) {
	return &JobInfo{}, nil
}

func TestCrawlerService(t *testing.T) {
	// 创建mock依赖
	sourceRepo := &mockSourceRepo{}
	articleRepo := &mockArticleRepo{}
	crawler := &mockCrawler{}
	scheduler := &mockScheduler{}
	
	// 创建爬虫服务实例
	service := NewCrawlerService(sourceRepo, articleRepo, crawler, scheduler)
	
	// 测试启动爬虫
	err := service.StartCrawler(1)
	assert.NoError(t, err)
	
	// 测试停止爬虫
	err = service.StopCrawler(1)
	assert.NoError(t, err)
	
	// 测试爬虫运行状态
	running := service.IsCrawlerRunning(1)
	assert.False(t, running)
	
	// 测试获取爬虫统计信息
	stats, err := service.GetCrawlerStats(1)
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	
	// 测试添加数据源
	source := &model.CrawlerSource{
		Name:           "Test Source",
		URL:            "https://example.com",
		Type:           "rss",
		CategoryID:     1,
		Enabled:        true,
		CrawlFrequency: 60,
	}
	
	err = service.AddSource(source)
	assert.NoError(t, err)
	
	// 测试更新数据源
	err = service.UpdateSource(source)
	assert.NoError(t, err)
	
	// 测试删除数据源
	err = service.DeleteSource(1)
	assert.NoError(t, err)
	
	// 测试获取数据源
	foundSource, err := service.GetSource(1)
	assert.NoError(t, err)
	assert.NotNil(t, foundSource)
	
	// 测试列出数据源
	sources, err := service.ListSources()
	assert.NoError(t, err)
	assert.NotNil(t, sources)
	
	// 测试获取数据源统计信息
	sourceStats, err := service.GetSourceStats(1)
	assert.NoError(t, err)
	assert.NotNil(t, sourceStats)
	
	// 测试获取所有数据源统计信息
	allSourceStats, err := service.GetAllSourceStats()
	assert.NoError(t, err)
	assert.NotNil(t, allSourceStats)
}