package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetConfig(t *testing.T) {
	// 设置测试环境变量
	os.Setenv("CRAWLER_DATABASE_DRIVER", "sqlite")
	os.Setenv("CRAWLER_DATABASE_DSN", "./test.db")
	os.Setenv("CRAWLER_SERVER_PORT", "8081")
	
	// 测试获取默认配置
	cfg := GetConfig()
	
	// 验证配置不为空
	assert.NotNil(t, cfg)
	
	// 验证数据库配置
	assert.NotNil(t, cfg.Database)
	assert.NotEmpty(t, cfg.Database.Driver)
	assert.NotEmpty(t, cfg.Database.DSN)
	
	// 验证服务器配置
	assert.NotNil(t, cfg.Server)
	assert.Greater(t, cfg.Server.Port, 0)
	
	// 验证爬虫配置
	assert.NotNil(t, cfg.Crawler)
	assert.GreaterOrEqual(t, cfg.Crawler.Delay, 0)
	assert.Greater(t, cfg.Crawler.Concurrent, 0)
	assert.Greater(t, cfg.Crawler.Timeout, 0)
	assert.NotEmpty(t, cfg.Crawler.UserAgents)
}