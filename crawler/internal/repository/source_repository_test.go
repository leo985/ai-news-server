package repository

import (
	"testing"

	"ainews-server/crawler/internal/model"
	"github.com/stretchr/testify/assert"
)

// Mock数据库连接
type mockDB struct{}

func (m *mockDB) Create(value interface{}) error {
	return nil
}

func (m *mockDB) Save(value interface{}) error {
	return nil
}

func (m *mockDB) Delete(value interface{}) error {
	return nil
}

func (m *mockDB) First(dest interface{}, conds ...interface{}) error {
	return nil
}

func (m *mockDB) Find(dest interface{}, conds ...interface{}) error {
	return nil
}

func (m *mockDB) Where(query interface{}, args ...interface{}) *mockDB {
	return m
}

func TestSourceRepository(t *testing.T) {
	// 创建mock数据库连接
	db := &mockDB{}
	
	// 创建数据源仓库实例
	repo := NewSourceRepository(db)
	
	// 测试创建数据源
	source := &model.CrawlerSource{
		Name:           "Test Source",
		URL:            "https://example.com",
		Type:           "rss",
		CategoryID:     1,
		Enabled:        true,
		CrawlFrequency: 60,
	}
	
	err := repo.Create(source)
	assert.NoError(t, err)
	
	// 测试更新数据源
	source.Name = "Updated Test Source"
	err = repo.Update(source)
	assert.NoError(t, err)
	
	// 测试获取所有数据源
	sources, err := repo.GetAll()
	assert.NoError(t, err)
	assert.NotNil(t, sources)
	
	// 测试根据ID获取数据源
	foundSource, err := repo.GetByID(1)
	assert.NoError(t, err)
	assert.NotNil(t, foundSource)
	
	// 测试根据类型获取数据源
	rssSources, err := repo.GetByType("rss")
	assert.NoError(t, err)
	assert.NotNil(t, rssSources)
	
	// 测试删除数据源
	err = repo.Delete(source)
	assert.NoError(t, err)
}