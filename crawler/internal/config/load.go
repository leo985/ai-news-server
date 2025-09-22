package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// LoadConfig 加载配置文件
func LoadConfig() (*Config, error) {
	// 设置配置文件名称和路径
	viper.SetConfigName("crawler")
	viper.SetConfigType("yaml")
	
	// 添加配置文件搜索路径
	viper.AddConfigPath("./crawler/configs")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")
	
	// 设置默认配置
	setDefaults()
	
	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("未找到配置文件，使用默认配置")
		} else {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
	} else {
		log.Println("成功加载配置文件:", viper.ConfigFileUsed())
	}
	
	// 解析配置
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}
	
	return &config, nil
}

// setDefaults 设置默认配置
func setDefaults() {
	// 数据库配置默认值
	viper.SetDefault("database.driver", "sqlite")
	viper.SetDefault("database.source", "./data/ainews.db")
	
	// 服务器配置默认值
	viper.SetDefault("server.port", 8081)
	
	// 爬虫配置默认值
	viper.SetDefault("crawler.default_delay", 1000)
	viper.SetDefault("crawler.max_concurrency", 5)
	viper.SetDefault("crawler.timeout", "30s")
	viper.SetDefault("crawler.user_agents", []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
	})
}

// FindProjectRoot 查找项目根目录
func FindProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// 先检查当前目录是否包含go.mod文件
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return dir, nil
	}

	// 向上查找直到找到包含go.mod文件的目录
	for {
		parent := filepath.Dir(dir)
		if parent == dir {
			// 已经到达根目录
			break
		}
		
		// 检查父目录是否包含go.mod文件
		if _, err := os.Stat(filepath.Join(parent, "go.mod")); err == nil {
			return parent, nil
		}
		
		dir = parent
	}

	return "", os.ErrNotExist
}