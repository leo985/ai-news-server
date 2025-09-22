package crawler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCollyCrawler(t *testing.T) {
	// 创建测试爬虫实例
	crawler := NewCollyCrawler(nil)
	
	// 测试启动爬虫
	err := crawler.Start()
	assert.NoError(t, err)
	
	// 测试爬虫是否运行
	running := crawler.IsRunning()
	assert.True(t, running)
	
	// 测试停止爬虫
	err = crawler.Stop()
	assert.NoError(t, err)
	
	// 再次测试爬虫是否运行
	running = crawler.IsRunning()
	assert.False(t, running)
}

func TestGenerateSummary(t *testing.T) {
	// 创建爬虫实例
	crawler := NewCollyCrawler(nil)
	
	// 测试短内容摘要
	content := "这是很短的内容"
	summary := crawler.generateSummary(content)
	assert.Equal(t, content, summary)
	
	// 测试长内容摘要
	longContent := "这是很长的内容，超过200个字符。" + 
		"我们需要确保摘要生成函数能够正确处理这种情况。" +
		"当内容超过200个字符时，应该截取前200个字符并添加省略号。" +
		"这是一些额外的文本，用于确保内容长度超过限制。" +
		"更多的文本内容，确保超过200字符限制。"
	
	summary = crawler.generateSummary(longContent)
	assert.True(t, len(summary) <= 203) // 200字符 + "..."
	assert.Equal(t, summary[len(summary)-3:], "...")
}

func TestGenerateArticleID(t *testing.T) {
	// 创建爬虫实例
	crawler := NewCollyCrawler(nil)
	
	// 测试文章ID生成
	url := "https://example.com/article"
	id := crawler.generateArticleID(url)
	
	// 验证ID长度（MD5哈希为32字符）
	assert.Equal(t, 32, len(id))
	
	// 验证相同URL生成相同ID
	id2 := crawler.generateArticleID(url)
	assert.Equal(t, id, id2)
	
	// 验证不同URL生成不同ID
	id3 := crawler.generateArticleID("https://example.com/article2")
	assert.NotEqual(t, id, id3)
}