package config

import (
	"time"
)

// Config 爬虫配置结构
type Config struct {
	Database DatabaseConfig `mapstructure:"database"`
	Server   ServerConfig   `mapstructure:"server"`
	Crawler  CrawlerConfig  `mapstructure:"crawler"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	Source string `mapstructure:"source"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int `mapstructure:"port"`
}

// CrawlerConfig 爬虫配置
type CrawlerConfig struct {
	// 默认请求延迟(毫秒)
	DefaultDelay int `mapstructure:"default_delay"`
	// 最大并发请求数
	MaxConcurrency int `mapstructure:"max_concurrency"`
	// 请求超时时间
	Timeout time.Duration `mapstructure:"timeout"`
	// User-Agent列表
	UserAgents []string `mapstructure:"user_agents"`
}

// GetConfig 获取默认配置
func GetConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			Driver: "sqlite",
			Source: "./data/ainews.db",
		},
		Server: ServerConfig{
			Port: 8081,
		},
		Crawler: CrawlerConfig{
			DefaultDelay:   1000,
			MaxConcurrency: 5,
			Timeout:        30 * time.Second,
			UserAgents: []string{
				"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
				"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
				"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
			},
		},
	}
}