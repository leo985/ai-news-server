# AI资讯网后端项目

基于Go语言开发的AI资讯网站后端服务。

## 项目结构

```
ainews-backend/
├── cmd/                    # 程序入口
│   └── server/            # 服务端入口
│       └── main.go
├── internal/               # 私有应用代码
│   ├── app/               # 应用程序特定的业务逻辑
│   │   ├── api/           # HTTP接口层
│   │   │   └── handler/   # 请求处理器
│   │   ├── service/       # 业务逻辑层
│   │   └── repository/    # 数据访问层
│   ├── config/            # 配置相关
│   ├── middleware/        # 中间件
│   ├── model/             # 数据模型
│   ├── router/            # 路由配置
│   └── utils/             # 工具函数
├── pkg/                    # 可被外部应用使用的库代码
├── configs/                # 配置文件
├── deployments/            # 部署相关文件
│   ├── docker/            # Docker配置
│   └── k8s/               # Kubernetes配置
├── docs/                   # 文档
├── scripts/                # 脚本文件
├── web/                    # 前端静态文件
├── go.mod                  # Go模块文件
├── go.sum                  # Go依赖校验文件
└── README.md               # 项目说明
```

## 技术栈

- **框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL
- **配置管理**: Viper
- **认证**: JWT
- **部署**: Docker, Kubernetes

## 快速开始

### 1. 环境准备

确保已安装以下软件：
- Go 1.19+
- MySQL 8.0+
- Docker (可选，用于容器化部署)

### 2. 数据库配置

创建数据库并执行初始化脚本：
```sql
CREATE DATABASE IF NOT EXISTS ainews CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

执行 `scripts/init_db.sql` 脚本创建表结构和初始数据。

### 3. 配置环境变量

复制配置文件并根据实际情况修改：
```bash
cp configs/app.env.example configs/app.env
```

### 4. 安装依赖
```bash
make deps
```

### 5. 数据库迁移
```bash
go run scripts/migrate.go
```

### 6. 运行服务
```bash
make run
```

或者直接运行：
```bash
go run cmd/server/main.go
```

## API文档

API文档位于`docs/api.md`文件中。

## 部署

### Docker部署

1. 构建镜像：
```bash
docker build -t ainews -f deployments/docker/Dockerfile .
```

2. 使用docker-compose启动：
```bash
cd deployments/docker
docker-compose up -d
```

### Kubernetes部署

```bash
kubectl apply -f deployments/k8s/mysql-deployment.yaml
kubectl apply -f deployments/k8s/deployment.yaml
```

## 项目特点

1. **分层架构**: 采用标准的分层架构设计，包括控制器层、服务层、数据访问层
2. **RESTful API**: 遵循RESTful设计原则
3. **JWT认证**: 使用JWT实现用户认证
4. **配置管理**: 使用Viper进行配置管理
5. **日志记录**: 集成Gin默认日志中间件
6. **错误处理**: 统一的错误处理机制
7. **容器化部署**: 支持Docker和Kubernetes部署
8. **CORS支持**: 支持跨域请求

## 目录说明

- `cmd/server`: 程序入口点
- `internal/app`: 核心业务逻辑
- `internal/config`: 配置加载和管理
- `internal/middleware`: 中间件
- `internal/model`: 数据模型定义
- `internal/router`: 路由配置
- `internal/utils`: 工具函数
- `configs`: 配置文件
- `deployments`: 部署相关文件
- `docs`: 项目文档
- `scripts`: 脚本文件
- `web`: 前端静态文件
- `crawler`: AI资讯爬虫模块

## 开发指南

### 添加新的API接口

1. 在`internal/model`中创建数据模型
2. 在`internal/app/repository`中创建数据访问层
3. 在`internal/app/service`中创建业务逻辑层
4. 在`internal/app/api/handler`中创建控制器
5. 在`internal/router/router.go`中注册路由

### 数据库迁移

当数据模型发生变化时，需要执行数据库迁移：
```bash
go run scripts/migrate.go
```

## AI资讯爬虫模块

本项目包含一个独立的AI资讯爬虫模块，用于自动抓取互联网上的AI资讯并存储到数据库中。

### 功能特性

- 支持RSS和HTML页面爬取
- 定时任务调度
- 数据去重处理
- 反爬虫策略
- 数据库存储

### 使用说明

进入爬虫模块目录查看详细说明：
```bash
cd crawler
cat README.md
```

### 启动爬虫服务

```bash
cd crawler
make run
```