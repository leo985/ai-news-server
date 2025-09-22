package repository

import (
	"testing"
	"time"

	"ainews-server/crawler/internal/model"
	"github.com/stretchr/testify/assert"
)

// Mock数据库连接
type mockArticleDB struct{}

func (m *mockArticleDB) Create(value interface{}) error {
	return nil
}

func (m *mockArticleDB) Save(value interface{}) error {
	return nil
}

func (m *mockArticleDB) Delete(value interface{}) error {
	return nil
}

func (m *mockArticleDB) First(dest interface{}, conds ...interface{}) error {
	return nil
}

func (m *mockArticleDB) Find(dest interface{}, conds ...interface{}) error {
	return nil
}

func (m *mockArticleDB) Where(query interface{}, args ...interface{}) *mockArticleDB {
	return m
}

func (m *mockArticleDB) Limit(limit int) *mockArticleDB {
	return m
}

func (m *mockArticleDB) Order(value interface{}) *mockArticleDB {
	return m
}

func TestArticleRepository(t *testing.T) {
	// 创建mock数据库连接
	db := &mockArticleDB{}
	
	// 创建文章仓库实例
	repo := NewArticleRepository(db)
	
	// 测试创建文章
	article := &model.CrawlerArticle{
		Title:       "Test Article",
		URL:         "https://example.com/article",
		Content:     "This is a test article content",
		Summary:     "This is a test article summary",
		PublishedAt: time.Now(),
		SourceID:    1,
		Status:      0,
	}
	
	err := repo.Create(article)
	assert.NoError(t, err)
	
	// 测试批量创建文章
	articles := []*model.CrawlerArticle{
		{
			Title:       "Test Article 1",
			URL:         "https://example.com/article1",
			Content:     "This is test article 1 content",
			Summary:     "This is test article 1 summary",
			PublishedAt: time.Now(),
			SourceID:    1,
			Status:      0,
		},
		{
			Title:       "Test Article 2",
			URL:         "https://example.com/article2",
			Content:     "This is test article 2 content",
			Summary:     "This is test article 2 summary",
			PublishedAt: time.Now(),
			SourceID:    2,
			Status:      0,
		},
	}
	
	err = repo.CreateBatch(articles)
	assert.NoError(t, err)
	
	// 测试更新文章
	article.Title = "Updated Test Article"
	err = repo.Update(article)
	assert.NoError(t, err)
	
	// 测试根据ID获取文章
	foundArticle, err := repo.GetByID(1)
	assert.NoError(t, err)
	assert.NotNil(t, foundArticle)
	
	// 测试根据URL获取文章
	foundArticle, err = repo.GetByURL("https://example.com/article")
	assert.NoError(t, err)
	assert.NotNil(t, foundArticle)
	
	// 测试根据数据源ID获取文章
	articlesBySource, err := repo.GetBySourceID(1)
	assert.NoError(t, err)
	assert.NotNil(t, articlesBySource)
	
	// 测试获取所有文章
	allArticles, err := repo.GetAll()
	assert.NoError(t, err)
	assert.NotNil(t, allArticles)
	
	// 测试获取未发布的文章
	unpublishedArticles, err := repo.GetUnpublished()
	assert.NoError(t, err)
	assert.NotNil(t, unpublishedArticles)
	
	// 测试更新文章状态
	err = repo.UpdateStatus(1, true)
	assert.NoError(t, err)
	
	// 测试删除文章
	err = repo.Delete(article)
	assert.NoError(t, err)
}