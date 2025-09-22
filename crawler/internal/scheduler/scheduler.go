package scheduler

import (
	"fmt"
	"log"
	"sync"
	"time"
	
	"github.com/robfig/cron/v3"
	
	"ainews-server/crawler/internal/crawler"
	"ainews-server/crawler/internal/model"
	"ainews-server/crawler/internal/repository"
)

// Scheduler 调度器接口
type Scheduler interface {
	// Start 启动调度器
	Start() error
	
	// Stop 停止调度器
	Stop() error
	
	// AddJob 添加定时任务
	AddJob(source model.CrawlerSource) error
	
	// RemoveJob 移除定时任务
	RemoveJob(sourceID int) error
	
	// ListJobs 列出所有定时任务
	ListJobs() []JobInfo
}

// JobInfo 任务信息
type JobInfo struct {
	SourceID   int        `json:"source_id"`
	SourceName string     `json:"source_name"`
	Schedule   string     `json:"schedule"`
	NextRun    *time.Time `json:"next_run"`
	LastRun    *time.Time `json:"last_run"`
}

// scheduler 调度器实现
type scheduler struct {
	cron        *cron.Cron
	crawler     crawler.Crawler
	sourceRepo  repository.SourceRepository
	articleRepo repository.ArticleRepository
	jobs        map[int]cron.EntryID
	jobsMutex   sync.RWMutex
	running     bool
	runningMutex sync.RWMutex
}

// NewScheduler 创建调度器实例
func NewScheduler(
	c crawler.Crawler,
	sourceRepo repository.SourceRepository,
	articleRepo repository.ArticleRepository,
) Scheduler {
	return &scheduler{
		cron:        cron.New(),
		crawler:     c,
		sourceRepo:  sourceRepo,
		articleRepo: articleRepo,
		jobs:        make(map[int]cron.EntryID),
	}
}

// Start 启动调度器
func (s *scheduler) Start() error {
	s.runningMutex.Lock()
	defer s.runningMutex.Unlock()
	
	if s.running {
		return fmt.Errorf("调度器已在运行中")
	}
	
	// 加载所有启用的数据源并添加为定时任务
	sources, err := s.sourceRepo.GetEnabledSources()
	if err != nil {
		return fmt.Errorf("获取数据源失败: %w", err)
	}
	
	log.Printf("获取到 %d 个启用的数据源", len(sources))
	
	for _, source := range sources {
		log.Printf("正在为数据源添加定时任务: ID=%d, Name=%s, URL=%s, Type=%s", source.ID, source.Name, source.URL, source.Type)
		if err := s.AddJob(source); err != nil {
			log.Printf("添加数据源 %s 的定时任务失败: %v", source.Name, err)
		} else {
			log.Printf("成功为数据源 %s 添加定时任务", source.Name)
		}
	}
	
	// 启动cron调度器
	s.cron.Start()
	s.running = true
	
	log.Println("调度器已启动")
	return nil
}

// Stop 停止调度器
func (s *scheduler) Stop() error {
	s.runningMutex.Lock()
	defer s.runningMutex.Unlock()
	
	if !s.running {
		return fmt.Errorf("调度器未在运行中")
	}
	
	// 停止cron调度器
	s.cron.Stop()
	s.running = false
	
	log.Println("调度器已停止")
	return nil
}

// AddJob 添加定时任务
func (s *scheduler) AddJob(source model.CrawlerSource) error {
	// 构造cron表达式 (每crawlFrequency分钟执行一次)
	schedule := fmt.Sprintf("@every %dm", source.CrawlFrequency)
	
	// 创建任务函数
	jobFunc := func() {
		s.executeCrawlJob(source)
	}
	
	// 添加到cron调度器
	entryID, err := s.cron.AddFunc(schedule, jobFunc)
	if err != nil {
		return fmt.Errorf("添加定时任务失败: %w", err)
	}
	
	// 记录任务ID
	s.jobsMutex.Lock()
	s.jobs[source.ID] = entryID
	s.jobsMutex.Unlock()
	
	log.Printf("已为数据源 %s 添加定时任务，调度规则: %s", source.Name, schedule)
	return nil
}

// RemoveJob 移除定时任务
func (s *scheduler) RemoveJob(sourceID int) error {
	s.jobsMutex.Lock()
	defer s.jobsMutex.Unlock()
	
	entryID, exists := s.jobs[sourceID]
	if !exists {
		return fmt.Errorf("未找到数据源ID为 %d 的定时任务", sourceID)
	}
	
	// 从cron调度器中移除
	s.cron.Remove(entryID)
	
	// 从任务映射中移除
	delete(s.jobs, sourceID)
	
	log.Printf("已移除数据源ID为 %d 的定时任务", sourceID)
	return nil
}

// ListJobs 列出所有定时任务
func (s *scheduler) ListJobs() []JobInfo {
	s.jobsMutex.RLock()
	defer s.jobsMutex.RUnlock()
	
	var jobs []JobInfo
	for sourceID, entryID := range s.jobs {
		entry := s.cron.Entry(entryID)
		
		// 获取数据源信息
		source, err := s.sourceRepo.GetByID(sourceID)
		if err != nil {
			continue
		}
		
		jobInfo := JobInfo{
			SourceID:   sourceID,
			SourceName: source.Name,
			Schedule:   "",
			NextRun:    &entry.Next,
			LastRun:    &entry.Prev,
		}
		
		jobs = append(jobs, jobInfo)
	}
	
	return jobs
}

// executeCrawlJob 执行爬取任务
func (s *scheduler) executeCrawlJob(source model.CrawlerSource) {
	log.Printf("开始执行数据源 %s 的爬取任务", source.Name)
	
	// 执行爬取
	articles, err := s.crawler.Crawl(source)
	if err != nil {
		log.Printf("数据源 %s 爬取失败: %v", source.Name, err)
		return
	}
	
	log.Printf("数据源 %s 爬取完成，共获取 %d 篇文章", source.Name, len(articles))
	
	// 保存文章到数据库
	if len(articles) > 0 {
		// 过滤已存在的文章
		filteredArticles := s.filterDuplicateArticles(articles)
		if len(filteredArticles) > 0 {
			// 批量保存文章
			if err := s.articleRepo.CreateBatch(filteredArticles); err != nil {
				log.Printf("保存文章到数据库失败: %v", err)
			} else {
				log.Printf("成功保存 %d 篇新文章到数据库", len(filteredArticles))
			}
		} else {
			log.Printf("数据源 %s 没有新的文章需要保存", source.Name)
		}
	}
}

// filterDuplicateArticles 过滤重复的文章
func (s *scheduler) filterDuplicateArticles(articles []model.CrawlerArticle) []model.CrawlerArticle {
	var filtered []model.CrawlerArticle
	
	for _, article := range articles {
		// 检查文章是否已存在
		existing, err := s.articleRepo.GetByURL(article.URL)
		if err != nil || existing == nil {
			// 文章不存在，添加到过滤后的列表
			filtered = append(filtered, article)
		}
	}
	
	return filtered
}