package crawler

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"
	
	"github.com/gocolly/colly"
	"github.com/mmcdole/gofeed"
	
	"ainews-server/crawler/internal/config"
	"ainews-server/crawler/internal/model"
)

// CollyCrawler 基于Colly的爬虫实现
type CollyCrawler struct {
	config      *config.Config
	collectors  map[int]*colly.Collector
	stats       *Stats
	statsMutex  sync.RWMutex
	running     bool
	runningMutex sync.RWMutex
	stopChan    chan struct{}
}

// NewCollyCrawler 创建新的Colly爬虫实例
func NewCollyCrawler(cfg *config.Config) *CollyCrawler {
	return &CollyCrawler{
		config:     cfg,
		collectors: make(map[int]*colly.Collector),
		stats: &Stats{
			StartTime: time.Now(),
		},
		stopChan: make(chan struct{}),
	}
}

// Start 启动爬虫
func (c *CollyCrawler) Start() error {
	c.runningMutex.Lock()
	defer c.runningMutex.Unlock()
	
	if c.running {
		return fmt.Errorf("爬虫已在运行中")
	}
	
	c.running = true
	c.stats.StartTime = time.Now()
	
	go c.run()
	
	return nil
}

// Stop 停止爬虫
func (c *CollyCrawler) Stop() error {
	c.runningMutex.Lock()
	defer c.runningMutex.Unlock()
	
	if !c.running {
		return fmt.Errorf("爬虫未在运行中")
	}
	
	c.running = false
	close(c.stopChan)
	
	return nil
}

// IsRunning 检查爬虫是否正在运行
func (c *CollyCrawler) IsRunning() bool {
	c.runningMutex.RLock()
	defer c.runningMutex.RUnlock()
	return c.running
}

// Crawl 执行单次爬取任务
func (c *CollyCrawler) Crawl(source model.CrawlerSource) ([]model.CrawlerArticle, error) {
	// 根据数据源类型选择处理方式
	if strings.ToLower(source.Type) == "rss" {
		return c.crawlRSS(source)
	} else if strings.ToLower(source.Type) == "html" {
		return c.crawlHTML(source)
	}
	
	return nil, fmt.Errorf("不支持的数据源类型: %s", source.Type)
}

// GetStats 获取爬虫统计信息
func (c *CollyCrawler) GetStats() *Stats {
	c.statsMutex.RLock()
	defer c.statsMutex.RUnlock()
	return c.stats
}

// run 爬虫主循环
func (c *CollyCrawler) run() {
	// TODO: 实现定时调度逻辑
	// 这里应该与调度器集成，定期执行爬取任务
}

// crawlRSS 爬取RSS源
func (c *CollyCrawler) crawlRSS(source model.CrawlerSource) ([]model.CrawlerArticle, error) {
	// 创建RSS解析器
	fp := gofeed.NewParser()
	
	// 更新统计信息
	c.statsMutex.Lock()
	c.stats.TotalRequests++
	c.stats.LastUpdate = time.Now()
	c.statsMutex.Unlock()
	
	// 解析RSS feed
	feed, err := fp.ParseURL(source.URL)
	if err != nil {
		// 更新统计信息
		c.statsMutex.Lock()
		c.stats.FailedRequests++
		c.statsMutex.Unlock()
		
		return nil, fmt.Errorf("解析RSS feed失败: %w", err)
	}
	
	// 转换为文章对象
	var articles []model.CrawlerArticle
	for _, item := range feed.Items {
		// 跳过没有链接的文章
		if item.Link == "" {
			continue
		}
		
		// 解析发布时间
		publishedAt := time.Now()
		if item.PublishedParsed != nil {
			publishedAt = *item.PublishedParsed
		} else if item.UpdatedParsed != nil {
			publishedAt = *item.UpdatedParsed
		}
		
		// 获取内容
		content := item.Content
		if content == "" {
			content = item.Description
		}
		
		// 创建文章对象
		article := model.CrawlerArticle{
			SourceID:    source.ID,
			Title:       item.Title,
			Content:     content,
			Summary:     c.generateSummary(content),
			URL:         item.Link,
			PublishedAt: publishedAt,
			Status:      0, // 待审核
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		
		articles = append(articles, article)
	}
	
	// 更新统计信息
	c.statsMutex.Lock()
	c.stats.SuccessfulRequests++
	c.stats.TotalArticles += int64(len(articles))
	c.stats.SuccessfulArticles += int64(len(articles))
	c.statsMutex.Unlock()
	
	return articles, nil
}

// crawlHTML 爬取HTML页面
func (c *CollyCrawler) crawlHTML(source model.CrawlerSource) ([]model.CrawlerArticle, error) {
	// 创建Collector
	collector := colly.NewCollector(
		colly.Async(true),
		colly.MaxDepth(1),
	)
	
	// 设置并发限制
	collector.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: c.config.Crawler.MaxConcurrency,
		RandomDelay: time.Duration(c.config.Crawler.DefaultDelay) * time.Millisecond,
	})
	
	// 设置请求超时
	collector.SetRequestTimeout(c.config.Crawler.Timeout)
	
	// 设置User-Agent
	collector.OnRequest(func(r *colly.Request) {
		// 随机选择User-Agent
		if len(c.config.Crawler.UserAgents) > 0 {
			r.Headers.Set("User-Agent", c.config.Crawler.UserAgents[rand.Intn(len(c.config.Crawler.UserAgents))])
		}
		
		// 更新统计信息
		c.statsMutex.Lock()
		c.stats.TotalRequests++
		c.stats.LastUpdate = time.Now()
		c.statsMutex.Unlock()
	})
	
	// 处理响应
	var articles []model.CrawlerArticle
	collector.OnHTML("body", func(e *colly.HTMLElement) {
		// 根据选择器提取文章信息
		title := ""
		content := ""
		
		if source.SelectorTitle != "" {
			title = e.ChildText(source.SelectorTitle)
		}
		
		if source.SelectorContent != "" {
			content = e.ChildText(source.SelectorContent)
		}
		
		// 如果没有找到标题或内容，则跳过
		if title == "" && content == "" {
			return
		}
		
		// 创建文章对象
		article := model.CrawlerArticle{
			SourceID:    source.ID,
			Title:       title,
			Content:     content,
			Summary:     c.generateSummary(content),
			URL:         e.Request.URL.String(),
			PublishedAt: time.Now(),
			Status:      0,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		
		articles = append(articles, article)
	})
	
	// 处理错误
	collector.OnError(func(r *colly.Response, err error) {
		// 更新统计信息
		c.statsMutex.Lock()
		c.stats.FailedRequests++
		c.stats.LastUpdate = time.Now()
		c.statsMutex.Unlock()
	})
	
	// 发起请求
	err := collector.Visit(source.URL)
	if err != nil {
		return nil, fmt.Errorf("访问URL失败: %w", err)
	}
	
	// 等待所有请求完成
	collector.Wait()
	
	// 更新统计信息
	c.statsMutex.Lock()
	c.stats.SuccessfulRequests++
	c.stats.TotalArticles += int64(len(articles))
	c.stats.SuccessfulArticles += int64(len(articles))
	c.statsMutex.Unlock()
	
	return articles, nil
}

// generateSummary 生成文章摘要
func (c *CollyCrawler) generateSummary(content string) string {
	// 简单的摘要生成逻辑：取前200个字符
	content = strings.TrimSpace(content)
	if len(content) > 200 {
		return content[:200] + "..."
	}
	return content
}

// generateArticleID 生成文章唯一ID
func (c *CollyCrawler) generateArticleID(url string) string {
	hash := md5.Sum([]byte(url))
	return hex.EncodeToString(hash[:])
}