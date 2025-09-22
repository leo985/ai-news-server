# AI资讯爬虫服务

AI资讯爬虫服务是一个自动化爬虫系统，定期从互联网上抓取AI相关的资讯内容，并将其存储到数据库中，以保证AI资讯网站的内容能够持续更新。

## 功能特性

- 支持RSS和HTML页面爬取
- 定时任务调度
- 数据去重处理
- 反爬虫策略
- 数据库存储
- 统计监控

## 技术栈

- **语言**: Go
- **爬虫框架**: Colly
- **数据库**: SQLite
- **定时任务**: cron
- **配置管理**: Viper

## 项目结构

```
crawler/
├── cmd/
│   └── crawler/           # 程序入口
├── configs/               # 配置文件
├── docs/                  # 文档
├── internal/
│   ├── config/            # 配置管理
│   ├── crawler/           # 爬虫核心逻辑
│   ├── model/             # 数据模型
│   ├── repository/        # 数据访问层
│   ├── scheduler/         # 定时调度器
│   └── service/           # 业务逻辑层
├── scripts/               # 脚本文件
├── Makefile               # 构建脚本
├── README.md              # 说明文档
└── go.mod                 # Go模块文件
```

## 快速开始

### 1. 安装依赖

```bash
make deps
```

### 2. 数据库迁移

```bash
make migrate
```

### 3. 构建服务

```bash
make build
```

### 4. 运行服务

```bash
make run
```

或者直接运行:

```bash
./bin/crawler
```

### 5. 手动执行爬虫任务

除了定时任务，你也可以手动执行爬虫任务:

```bash
# 使用go run命令
go run cmd/crawler-run

# 或者构建后运行二进制文件
make build
./bin/crawler-run
```

## 配置说明

配置文件位于 `configs/crawler.yaml`:

```yaml
# 数据库配置
database:
  driver: "sqlite"
  source: "./data/ainews.db"

# 爬虫配置
crawler:
  default_delay: 1000      # 默认请求延迟(毫秒)
  max_concurrency: 5       # 最大并发请求数
  timeout: "30s"           # 请求超时时间
  user_agents:             # User-Agent列表
    - "Mozilla/5.0 ..."
```

## 数据源配置

数据源通过数据库表 `crawler_sources` 进行配置:

| 字段名 | 类型 | 说明 |
|-------|------|------|
| name | VARCHAR(100) | 数据源名称 |
| url | VARCHAR(500) | 数据源URL |
| type | VARCHAR(20) | 类型(RSS/HTML) |
| category_id | INT | 分类ID |
| enabled | BOOLEAN | 是否启用 |
| crawl_frequency | INT | 抓取频率(分钟) |
| selector_title | VARCHAR(200) | 标题选择器 |
| selector_content | VARCHAR(200) | 内容选择器 |
| selector_time | VARCHAR(200) | 时间选择器 |

## API接口

爬虫服务提供以下管理接口:

- `POST /crawler/start` - 启动爬虫
- `POST /crawler/stop` - 停止爬虫
- `GET /crawler/status` - 查看状态
- `POST /crawler/run` - 手动触发抓取

## 开发指南

### 运行测试

```bash
make test
```

### 代码格式化

```bash
go fmt ./...
```

## 部署方案

### 独立部署

作为独立服务运行:

```bash
./bin/crawler
```

### 集成部署

集成到现有Web服务中，共享数据库连接。

## 监控和日志

服务会输出详细的运行日志，包括:

- 爬取任务执行情况
- 成功/失败统计
- 错误信息

## 扩展性设计

- 插件化架构，支持自定义解析器
- 分布式部署支持
- 任务分发机制

## 安全考虑

- 请求频率控制
- User-Agent伪装
- 反爬虫策略应对