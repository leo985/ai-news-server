package service

import (
	"fmt"
	"log"
	
	"ainews-server/crawler/internal/crawler"
	"ainews-server/crawler/internal/model"
	"ainews-server/crawler/internal/repository"
	"ainews-server/crawler/internal/scheduler"
)

// CrawlerService 爬虫服务接口
type CrawlerService interface {
	// StartCrawler 启动爬虫
	StartCrawler() error
	
	// StopCrawler 停止爬虫
	StopCrawler() error
	
	// IsCrawlerRunning 检查爬虫是否正在运行
	IsCrawlerRunning() bool
	
	// GetCrawlerStats 获取爬虫统计信息
	GetCrawlerStats() *crawler.Stats
	
	// AddSource 添加数据源
	AddSource(source *model.CrawlerSource) error
	
	// UpdateSource 更新数据源
	UpdateSource(source *model.CrawlerSource) error
	
	// DeleteSource 删除数据源
	DeleteSource(id int) error
	
	// GetSourceByID 根据ID获取数据源
	GetSourceByID(id int) (*model.CrawlerSource, error)
	
	// GetAllSources 获取所有数据源
	GetAllSources() ([]model.CrawlerSource, error)
	
	// GetEnabledSources 获取所有启用的数据源
	GetEnabledSources() ([]model.CrawlerSource, error)
	
	// AddArticle 添加文章
	AddArticle(article *model.CrawlerArticle) error
	
	// UpdateArticle 更新文章
	UpdateArticle(article *model.CrawlerArticle) error
	
	// DeleteArticle 删除文章
	DeleteArticle(id int64) error
	
	// GetArticleByID 根据ID获取文章
	GetArticleByID(id int64) (*model.CrawlerArticle, error)
	
	// GetAllArticles 获取所有文章
	GetAllArticles() ([]model.CrawlerArticle, error)
	
	// GetArticlesBySourceID 根据数据源ID获取文章
	GetArticlesBySourceID(sourceID int) ([]model.CrawlerArticle, error)
	
	// GetUnpublishedArticles 获取未发布的文章
	GetUnpublishedArticles() ([]model.CrawlerArticle, error)
	
	// PublishArticle 发布文章
	PublishArticle(id int64) error
	
	// StartScheduler 启动调度器
	StartScheduler() error
	
	// StopScheduler 停止调度器
	StopScheduler() error
	
	// ListScheduledJobs 列出所有定时任务
	ListScheduledJobs() []scheduler.JobInfo
}

// crawlerService 爬虫服务实现
type crawlerService struct {
	crawler     crawler.Crawler
	scheduler   scheduler.Scheduler
	sourceRepo  repository.SourceRepository
	articleRepo repository.ArticleRepository
}

// NewCrawlerService 创建爬虫服务实例
func NewCrawlerService(
	c crawler.Crawler,
	s scheduler.Scheduler,
	sourceRepo repository.SourceRepository,
	articleRepo repository.ArticleRepository,
) CrawlerService {
	return &crawlerService{
		crawler:     c,
		scheduler:   s,
		sourceRepo:  sourceRepo,
		articleRepo: articleRepo,
	}
}

// StartCrawler 启动爬虫
func (s *crawlerService) StartCrawler() error {
	if err := s.crawler.Start(); err != nil {
		return fmt.Errorf("启动爬虫失败: %w", err)
	}
	
	log.Println("爬虫已启动")
	return nil
}

// StopCrawler 停止爬虫
func (s *crawlerService) StopCrawler() error {
	if err := s.crawler.Stop(); err != nil {
		return fmt.Errorf("停止爬虫失败: %w", err)
	}
	
	log.Println("爬虫已停止")
	return nil
}

// IsCrawlerRunning 检查爬虫是否正在运行
func (s *crawlerService) IsCrawlerRunning() bool {
	return s.crawler.IsRunning()
}

// GetCrawlerStats 获取爬虫统计信息
func (s *crawlerService) GetCrawlerStats() *crawler.Stats {
	return s.crawler.GetStats()
}

// AddSource 添加数据源
func (s *crawlerService) AddSource(source *model.CrawlerSource) error {
	if err := s.sourceRepo.Create(source); err != nil {
		return fmt.Errorf("添加数据源失败: %w", err)
	}
	
	// 如果调度器正在运行，添加定时任务
	if s.scheduler != nil {
		// 这里可以考虑添加到调度器中
		// 但通常在调度器启动时统一加载所有启用的数据源
	}
	
	log.Printf("成功添加数据源: %s", source.Name)
	return nil
}

// UpdateSource 更新数据源
func (s *crawlerService) UpdateSource(source *model.CrawlerSource) error {
	if err := s.sourceRepo.Update(source); err != nil {
		return fmt.Errorf("更新数据源失败: %w", err)
	}
	
	log.Printf("成功更新数据源: %s", source.Name)
	return nil
}

// DeleteSource 删除数据源
func (s *crawlerService) DeleteSource(id int) error {
	// 先获取数据源信息用于日志
	source, err := s.sourceRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("获取数据源失败: %w", err)
	}
	
	if err := s.sourceRepo.Delete(id); err != nil {
		return fmt.Errorf("删除数据源失败: %w", err)
	}
	
	log.Printf("成功删除数据源: %s", source.Name)
	return nil
}

// GetSourceByID 根据ID获取数据源
func (s *crawlerService) GetSourceByID(id int) (*model.CrawlerSource, error) {
	return s.sourceRepo.GetByID(id)
}

// GetAllSources 获取所有数据源
func (s *crawlerService) GetAllSources() ([]model.CrawlerSource, error) {
	return s.sourceRepo.GetAll()
}

// GetEnabledSources 获取所有启用的数据源
func (s *crawlerService) GetEnabledSources() ([]model.CrawlerSource, error) {
	return s.sourceRepo.GetEnabledSources()
}

// AddArticle 添加文章
func (s *crawlerService) AddArticle(article *model.CrawlerArticle) error {
	if err := s.articleRepo.Create(article); err != nil {
		return fmt.Errorf("添加文章失败: %w", err)
	}
	
	log.Printf("成功添加文章: %s", article.Title)
	return nil
}

// UpdateArticle 更新文章
func (s *crawlerService) UpdateArticle(article *model.CrawlerArticle) error {
	if err := s.articleRepo.Update(article); err != nil {
		return fmt.Errorf("更新文章失败: %w", err)
	}
	
	log.Printf("成功更新文章: %s", article.Title)
	return nil
}

// DeleteArticle 删除文章
func (s *crawlerService) DeleteArticle(id int64) error {
	// 先获取文章信息用于日志
	article, err := s.articleRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("获取文章失败: %w", err)
	}
	
	if err := s.articleRepo.Delete(id); err != nil {
		return fmt.Errorf("删除文章失败: %w", err)
	}
	
	log.Printf("成功删除文章: %s", article.Title)
	return nil
}

// GetArticleByID 根据ID获取文章
func (s *crawlerService) GetArticleByID(id int64) (*model.CrawlerArticle, error) {
	return s.articleRepo.GetByID(id)
}

// GetAllArticles 获取所有文章
func (s *crawlerService) GetAllArticles() ([]model.CrawlerArticle, error) {
	return s.articleRepo.GetAll()
}

// GetArticlesBySourceID 根据数据源ID获取文章
func (s *crawlerService) GetArticlesBySourceID(sourceID int) ([]model.CrawlerArticle, error) {
	return s.articleRepo.GetBySourceID(sourceID)
}

// GetUnpublishedArticles 获取未发布的文章
func (s *crawlerService) GetUnpublishedArticles() ([]model.CrawlerArticle, error) {
	return s.articleRepo.GetUnpublished()
}

// PublishArticle 发布文章
func (s *crawlerService) PublishArticle(id int64) error {
	if err := s.articleRepo.UpdateStatus(id, 1); err != nil {
		return fmt.Errorf("发布文章失败: %w", err)
	}
	
	// 获取文章信息用于日志
	article, err := s.articleRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("获取文章失败: %w", err)
	}
	
	log.Printf("成功发布文章: %s", article.Title)
	return nil
}

// StartScheduler 启动调度器
func (s *crawlerService) StartScheduler() error {
	if s.scheduler == nil {
		return fmt.Errorf("调度器未初始化")
	}
	
	if err := s.scheduler.Start(); err != nil {
		return fmt.Errorf("启动调度器失败: %w", err)
	}
	
	log.Println("调度器已启动")
	return nil
}

// StopScheduler 停止调度器
func (s *crawlerService) StopScheduler() error {
	if s.scheduler == nil {
		return fmt.Errorf("调度器未初始化")
	}
	
	if err := s.scheduler.Stop(); err != nil {
		return fmt.Errorf("停止调度器失败: %w", err)
	}
	
	log.Println("调度器已停止")
	return nil
}

// ListScheduledJobs 列出所有定时任务
func (s *crawlerService) ListScheduledJobs() []scheduler.JobInfo {
	if s.scheduler == nil {
		return []scheduler.JobInfo{}
	}
	
	return s.scheduler.ListJobs()
}