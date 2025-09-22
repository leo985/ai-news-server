# 爬虫服务Makefile

# 默认目标
.PHONY: help
help:
	@echo "AI资讯爬虫服务 Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make build        - 构建爬虫服务"
	@echo "  make run          - 运行爬虫服务"
	@echo "  make run-once     - 手动执行一次爬虫任务"
	@echo "  make test         - 运行测试"
	@echo "  make clean        - 清理构建文件"
	@echo "  make migrate      - 运行数据库迁移"
	@echo "  make tidy         - 整理Go模块依赖"

# 构建爬虫服务
.PHONY: build
build:
	@echo "构建爬虫服务..."
	go build -o bin/crawler ./cmd/crawler
	@echo "构建手动执行爬虫任务..."
	go build -o bin/crawler-run ./cmd/crawler-run

# 运行爬虫服务
.PHONY: run
run:
	@echo "运行爬虫服务..."
	go run ./cmd/crawler

# 手动执行一次爬虫任务
.PHONY: run-once
run-once:
	@echo "手动执行一次爬虫任务..."
	go run ./cmd/crawler-run

# 运行测试
.PHONY: test
test:
	@echo "运行测试..."
	go test -v ./...

# 清理构建文件
.PHONY: clean
clean:
	@echo "清理构建文件..."
	rm -rf bin/

# 运行数据库迁移
.PHONY: migrate
migrate:
	@echo "运行数据库迁移..."
	go run ./scripts/migrate.go

# 整理Go模块依赖
.PHONY: tidy
tidy:
	@echo "整理Go模块依赖..."
	go mod tidy

# 安装依赖
.PHONY: deps
deps:
	@echo "安装依赖..."
	go get github.com/gocolly/colly
	go get github.com/robfig/cron/v3
	go get gorm.io/gorm
	go get gorm.io/driver/sqlite
	go get github.com/spf13/viper
	go mod tidy