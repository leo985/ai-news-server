# AI资讯网后端项目Go版本结构文档

## 1. 项目总体结构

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

## 2. 核心模块详细结构

### 2.1 程序入口 (cmd/server)
- `main.go`: 程序启动入口，初始化配置、数据库连接、路由等

### 2.2 应用逻辑 (internal/app)
- `api/handler/`: HTTP请求处理器
  - `news_handler.go`: 资讯相关接口处理器
  - `category_handler.go`: 分类相关接口处理器
  - `tag_handler.go`: 标签相关接口处理器
  - `comment_handler.go`: 评论相关接口处理器
  - `search_handler.go`: 搜索相关接口处理器
  - `auth_handler.go`: 认证相关接口处理器
  - `user_handler.go`: 用户相关接口处理器
- `service/`: 业务逻辑层
  - `news_service.go`: 资讯业务逻辑
  - `category_service.go`: 分类业务逻辑
  - `tag_service.go`: 标签业务逻辑
  - `comment_service.go`: 评论业务逻辑
  - `search_service.go`: 搜索业务逻辑
  - `auth_service.go`: 认证业务逻辑
  - `user_service.go`: 用户业务逻辑
- `repository/`: 数据访问层
  - `news_repository.go`: 资讯数据访问
  - `category_repository.go`: 分类数据访问
  - `tag_repository.go`: 标签数据访问
  - `comment_repository.go`: 评论数据访问
  - `user_repository.go`: 用户数据访问
  - `favorite_repository.go`: 收藏数据访问
  - `search_history_repository.go`: 搜索历史数据访问

### 2.3 配置管理 (internal/config)
- `config.go`: 配置结构体定义
- `load.go`: 配置加载逻辑

### 2.4 中间件 (internal/middleware)
- `auth.go`: 认证中间件
- `cors.go`: CORS中间件
- `logger.go`: 日志中间件
- `recovery.go`: 错误恢复中间件

### 2.5 数据模型 (internal/model)
- `user.go`: 用户模型
- `news.go`: 资讯模型
- `category.go`: 分类模型
- `tag.go`: 标签模型
- `comment.go`: 评论模型
- `favorite.go`: 收藏模型
- `search_history.go`: 搜索历史模型

### 2.6 路由配置 (internal/router)
- `router.go`: 路由配置和注册

### 2.7 工具函数 (internal/utils)
- `jwt.go`: JWT工具函数
- `password.go`: 密码加密工具函数
- `response.go`: 响应处理工具函数
- `validator.go`: 数据验证工具函数

## 3. 核心模型设计

### 3.1 用户模型 (internal/model/user.go)
```go
package model

import (
    "time"
)

// User 用户模型
type User struct {
    ID        int64     `json:"id" gorm:"primaryKey"`
    Username  string    `json:"username" gorm:"uniqueIndex;not null;size:50"`
    Email     string    `json:"email" gorm:"uniqueIndex;not null;size:100"`
    Password  string    `json:"-" gorm:"not null;size:255"` // 不在JSON中显示密码
    Avatar    string    `json:"avatar" gorm:"size:255"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    IsActive  bool      `json:"is_active" gorm:"default:true"`
    IsAdmin   bool      `json:"is_admin" gorm:"default:false"`
}

// UserResponse 用户响应模型
type UserResponse struct {
    ID        int64     `json:"id"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    Avatar    string    `json:"avatar"`
    CreatedAt time.Time `json:"created_at"`
}
```

### 3.2 资讯模型 (internal/model/news.go)
```go
package model

import (
    "time"
)

// News 资讯模型
type News struct {
    ID           int64      `json:"id" gorm:"primaryKey"`
    Title        string     `json:"title" gorm:"not null;size:255"`
    Summary      string     `json:"summary" gorm:"type:text"`
    Content      string     `json:"content" gorm:"type:text"`
    AuthorID     int64      `json:"author_id"`
    SourceURL    string     `json:"source_url" gorm:"size:500"`
    ImageURL     string     `json:"image_url" gorm:"size:500"`
    IsHot        bool       `json:"is_hot" gorm:"default:false"`
    IsRecommended bool      `json:"is_recommended" gorm:"default:false"`
    ViewCount    int        `json:"view_count" gorm:"default:0"`
    LikeCount    int        `json:"like_count" gorm:"default:0"`
    CommentCount int        `json:"comment_count" gorm:"default:0"`
    PublishedAt  *time.Time `json:"published_at"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`
    Status       int        `json:"status" gorm:"default:1"` // 0:草稿, 1:已发布, 2:已下架
    
    // 关联关系
    Author    User      `json:"author" gorm:"foreignKey:AuthorID"`
    Categories []Category `json:"categories" gorm:"many2many:news_categories;"`
    Tags       []Tag      `json:"tags" gorm:"many2many:news_tags;"`
}

// NewsResponse 资讯响应模型
type NewsResponse struct {
    ID           int64         `json:"id"`
    Title        string        `json:"title"`
    Summary      string        `json:"summary"`
    Content      string        `json:"content"`
    Author       UserResponse  `json:"author"`
    SourceURL    string        `json:"source_url"`
    ImageURL     string        `json:"image_url"`
    IsHot        bool          `json:"is_hot"`
    IsRecommended bool         `json:"is_recommended"`
    ViewCount    int           `json:"view_count"`
    LikeCount    int           `json:"like_count"`
    CommentCount int           `json:"comment_count"`
    PublishedAt  *time.Time    `json:"published_at"`
    CreatedAt    time.Time     `json:"created_at"`
    Categories   []Category    `json:"categories"`
    Tags         []Tag         `json:"tags"`
    AISummary    string        `json:"ai_summary"`
}
```

### 3.3 分类模型 (internal/model/category.go)
```go
package model

import (
    "time"
)

// Category 分类模型
type Category struct {
    ID          int       `json:"id" gorm:"primaryKey"`
    Name        string    `json:"name" gorm:"uniqueIndex;not null;size:50"`
    Slug        string    `json:"slug" gorm:"uniqueIndex;not null;size:50"`
    Description string    `json:"description" gorm:"size:255"`
    Color       string    `json:"color" gorm:"size:20"`
    CreatedAt   time.Time `json:"created_at"`
    
    // 关联关系
    News []News `json:"news" gorm:"many2many:news_categories;"`
}

// CategoryResponse 分类响应模型
type CategoryResponse struct {
    ID          int    `json:"id"`
    Name        string `json:"name"`
    Slug        string `json:"slug"`
    Description string `json:"description"`
    Color       string `json:"color"`
}
```

### 3.4 标签模型 (internal/model/tag.go)
```go
package model

import (
    "time"
)

// Tag 标签模型
type Tag struct {
    ID        int       `json:"id" gorm:"primaryKey"`
    Name      string    `json:"name" gorm:"uniqueIndex;not null;size:50"`
    Slug      string    `json:"slug" gorm:"uniqueIndex;not null;size:50"`
    CreatedAt time.Time `json:"created_at"`
    
    // 关联关系
    News []News `json:"news" gorm:"many2many:news_tags;"`
}

// TagResponse 标签响应模型
type TagResponse struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Slug string `json:"slug"`
}
```

### 3.5 评论模型 (internal/model/comment.go)
```go
package model

import (
    "time"
)

// Comment 评论模型
type Comment struct {
    ID        int64      `json:"id" gorm:"primaryKey"`
    NewsID    int64      `json:"news_id" gorm:"not null;index"`
    UserID    int64      `json:"user_id" gorm:"not null;index"`
    ParentID  *int64     `json:"parent_id" gorm:"index"` // 父评论ID，用于回复功能
    Content   string     `json:"content" gorm:"not null;type:text"`
    LikeCount int        `json:"like_count" gorm:"default:0"`
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
    Status    int        `json:"status" gorm:"default:1"` // 0:待审核, 1:已发布, 2:已删除
    
    // 关联关系
    User   User      `json:"user" gorm:"foreignKey:UserID"`
    News   News      `json:"news" gorm:"foreignKey:NewsID"`
    Parent *Comment  `json:"parent" gorm:"foreignKey:ParentID"`
    Replies []Comment `json:"replies" gorm:"foreignKey:ParentID"`
}
```

## 4. 核心控制器设计

### 4.1 资讯控制器 (internal/app/api/handler/news_handler.go)
```go
package handler

import (
    "net/http"
    "strconv"
    
    "github.com/gin-gonic/gin"
    "ainews/internal/app/service"
    "ainews/internal/utils"
)

type NewsHandler struct {
    newsService service.NewsService
}

func NewNewsHandler(newsService service.NewsService) *NewsHandler {
    return &NewsHandler{newsService: newsService}
}

// GetNewsList 获取资讯列表
func (h *NewsHandler) GetNewsList(c *gin.Context) {
    // 获取查询参数
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
    category := c.Query("category")
    tag := c.Query("tag")
    sort := c.DefaultQuery("sort", "newest")
    
    // 调用服务层获取数据
    result, err := h.newsService.GetNewsList(page, size, category, tag, sort)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "获取资讯列表失败")
        return
    }
    
    utils.SuccessResponse(c, result)
}

// GetRecommendedNews 获取推荐资讯
func (h *NewsHandler) GetRecommendedNews(c *gin.Context) {
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
    
    news, err := h.newsService.GetRecommendedNews(limit)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "获取推荐资讯失败")
        return
    }
    
    utils.SuccessResponse(c, news)
}

// GetNewsDetail 获取资讯详情
func (h *NewsHandler) GetNewsDetail(c *gin.Context) {
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "无效的资讯ID")
        return
    }
    
    news, err := h.newsService.GetNewsDetail(id)
    if err != nil {
        utils.ErrorResponse(c, http.StatusNotFound, "资讯不存在")
        return
    }
    
    utils.SuccessResponse(c, news)
}
```

### 4.2 用户控制器 (internal/app/api/handler/user_handler.go)
```go
package handler

import (
    "net/http"
    
    "github.com/gin-gonic/gin"
    "ainews/internal/app/service"
    "ainews/internal/model"
    "ainews/internal/utils"
)

type UserHandler struct {
    userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

// Register 用户注册
func (h *UserHandler) Register(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required"`
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required,min=6"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "请求参数错误")
        return
    }
    
    user, err := h.userService.Register(req.Username, req.Email, req.Password)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "注册失败")
        return
    }
    
    utils.SuccessResponse(c, user)
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "请求参数错误")
        return
    }
    
    token, user, err := h.userService.Login(req.Username, req.Password)
    if err != nil {
        utils.ErrorResponse(c, http.StatusUnauthorized, "用户名或密码错误")
        return
    }
    
    response := map[string]interface{}{
        "user":  user,
        "token": token,
    }
    
    utils.SuccessResponse(c, response)
}
```

## 5. 核心服务层设计

### 5.1 资讯服务接口 (internal/app/service/news_service.go)
```go
package service

import (
    "ainews/internal/model"
)

type NewsService interface {
    // 获取资讯列表
    GetNewsList(page, size int, category, tag, sort string) (map[string]interface{}, error)
    
    // 获取推荐资讯
    GetRecommendedNews(limit int) ([]model.NewsResponse, error)
    
    // 获取资讯详情
    GetNewsDetail(id int64) (*model.NewsResponse, error)
    
    // 获取相关新闻
    GetRelatedNews(id int64) ([]model.NewsResponse, error)
    
    // 点赞资讯
    LikeNews(id int64) error
    
    // 收藏资讯
    FavoriteNews(id int64) error
}

type newsService struct {
    newsRepo repository.NewsRepository
}

func NewNewsService(newsRepo repository.NewsRepository) NewsService {
    return &newsService{newsRepo: newsRepo}
}

func (s *newsService) GetNewsList(page, size int, category, tag, sort string) (map[string]interface{}, error) {
    // 实现获取资讯列表逻辑
    result := make(map[string]interface{})
    
    // 调用repository获取数据
    newsList, total, err := s.newsRepo.GetNewsList(page, size, category, tag, sort)
    if err != nil {
        return nil, err
    }
    
    result["items"] = newsList
    result["total"] = total
    result["page"] = page
    result["size"] = size
    result["pages"] = (total + size - 1) / size
    
    return result, nil
}

func (s *newsService) GetRecommendedNews(limit int) ([]model.NewsResponse, error) {
    // 实现获取推荐资讯逻辑
    return s.newsRepo.GetRecommendedNews(limit)
}

func (s *newsService) GetNewsDetail(id int64) (*model.NewsResponse, error) {
    // 实现获取资讯详情逻辑
    return s.newsRepo.GetNewsDetail(id)
}

func (s *newsService) GetRelatedNews(id int64) ([]model.NewsResponse, error) {
    return s.repo.GetRelatedNews(id)
}

func (s *newsService) LikeNews(id int64) error {
    return s.repo.LikeNews(id)
}

func (s *newsService) FavoriteNews(id int64) error {
    return s.repo.FavoriteNews(id)
}
```

### 5.2 用户服务接口 (internal/app/service/user_service.go)
```go
package service

import (
    "ainews/internal/model"
    "ainews/internal/repository"
    "ainews/internal/utils"
)

type UserService interface {
    // 用户注册
    Register(username, email, password string) (*model.UserResponse, error)
    
    // 用户登录
    Login(username, password string) (string, *model.UserResponse, error)
}

type userService struct {
    userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
    return &userService{userRepo: userRepo}
}

func (s *userService) Register(username, email, password string) (*model.UserResponse, error) {
    // 检查用户名和邮箱是否已存在
    if exists, _ := s.userRepo.ExistsByUsername(username); exists {
        return nil, utils.NewBusinessError("用户名已存在")
    }
    
    if exists, _ := s.userRepo.ExistsByEmail(email); exists {
        return nil, utils.NewBusinessError("邮箱已被注册")
    }
    
    // 密码加密
    hashedPassword, err := utils.HashPassword(password)
    if err != nil {
        return nil, err
    }
    
    // 创建用户
    user := &model.User{
        Username: username,
        Email:    email,
        Password: hashedPassword,
    }
    
    createdUser, err := s.userRepo.Create(user)
    if err != nil {
        return nil, err
    }
    
    // 返回用户响应（不包含密码）
    response := &model.UserResponse{
        ID:        createdUser.ID,
        Username:  createdUser.Username,
        Email:     createdUser.Email,
        Avatar:    createdUser.Avatar,
        CreatedAt: createdUser.CreatedAt,
    }
    
    return response, nil
}

func (s *userService) Login(username, password string) (string, *model.UserResponse, error) {
    // 根据用户名获取用户
    user, err := s.userRepo.GetByUsername(username)
    if err != nil {
        return "", nil, err
    }
    
    // 验证密码
    if !utils.CheckPasswordHash(password, user.Password) {
        return "", nil, utils.NewBusinessError("密码错误")
    }
    
    // 生成JWT token
    token, err := utils.GenerateToken(user.ID, user.Username)
    if err != nil {
        return "", nil, err
    }
    
    // 返回用户响应
    response := &model.UserResponse{
        ID:        user.ID,
        Username:  user.Username,
        Email:     user.Email,
        Avatar:    user.Avatar,
        CreatedAt: user.CreatedAt,
    }
    
    return token, response, nil
}
```

## 6. 数据访问层设计

### 6.1 资讯数据访问接口 (internal/app/repository/news_repository.go)
```go
package repository

import (
    "ainews/internal/model"
)

type NewsRepository interface {
    // 获取资讯列表
    GetNewsList(page, size int, category, tag, sort string) ([]model.NewsResponse, int, error)
    
    // 获取推荐资讯
    GetRecommendedNews(limit int) ([]model.NewsResponse, error)
    
    // 获取资讯详情
    GetNewsDetail(id int64) (*model.NewsResponse, error)
    
    // 获取相关新闻
    GetRelatedNews(id int64) ([]model.NewsResponse, error)
    
    // 点赞资讯
    LikeNews(id int64) error
    
    // 收藏资讯
    FavoriteNews(id int64) error
}

type newsRepository struct {
    db *gorm.DB
}

func NewNewsRepository(db *gorm.DB) NewsRepository {
    return &newsRepository{db: db}
}

func (r *newsRepository) GetNewsList(page, size int, category, tag, sort string) ([]model.NewsResponse, int, error) {
    var newsList []model.News
    var total int64
    
    offset := (page - 1) * size
    query := r.db.Model(&model.News{}).Where("status = ?", 1)
    
    // 分类筛选
    if category != "" {
        query = query.Joins("JOIN news_categories ON news.id = news_categories.news_id").
            Joins("JOIN categories ON news_categories.category_id = categories.id").
            Where("categories.slug = ?", category)
    }
    
    // 标签筛选
    if tag != "" {
        query = query.Joins("JOIN news_tags ON news.id = news_tags.news_id").
            Joins("JOIN tags ON news_tags.tag_id = tags.id").
            Where("tags.slug = ?", tag)
    }
    
    // 排序
    switch sort {
    case "hotest":
        query = query.Order("view_count DESC, created_at DESC")
    default:
        query = query.Order("created_at DESC")
    }
    
    // 获取总数
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }
    
    // 获取数据
    if err := query.Offset(offset).Limit(size).Find(&newsList).Error; err != nil {
        return nil, 0, err
    }
    
    // 转换为响应模型
    var responseList []model.NewsResponse
    for _, news := range newsList {
        response := model.NewsResponse{
            ID:           news.ID,
            Title:        news.Title,
            Summary:      news.Summary,
            Content:      news.Content,
            SourceURL:    news.SourceURL,
            ImageURL:     news.ImageURL,
            IsHot:        news.IsHot,
            IsRecommended: news.IsRecommended,
            ViewCount:    news.ViewCount,
            LikeCount:    news.LikeCount,
            CommentCount: news.CommentCount,
            PublishedAt:  news.PublishedAt,
            CreatedAt:    news.CreatedAt,
        }
        responseList = append(responseList, response)
    }
    
    return responseList, int(total), nil
}

func (r *newsRepository) GetRecommendedNews(limit int) ([]model.NewsResponse, error) {
    var newsList []model.News
    
    if err := r.db.Where("is_recommended = ? AND status = ?", true, 1).
        Order("created_at DESC").
        Limit(limit).
        Find(&newsList).Error; err != nil {
        return nil, err
    }
    
    // 转换为响应模型
    var responseList []model.NewsResponse
    for _, news := range newsList {
        response := model.NewsResponse{
            ID:           news.ID,
            Title:        news.Title,
            Summary:      news.Summary,
            ImageURL:     news.ImageURL,
        }
        responseList = append(responseList, response)
    }
    
    return responseList, nil
}

func (r *newsRepository) GetNewsDetail(id int64) (*model.NewsResponse, error) {
    var news model.News
    
    if err := r.db.Where("id = ? AND status = ?", id, 1).
        Preload("Author").
        Preload("Categories").
        Preload("Tags").
        First(&news).Error; err != nil {
        return nil, err
    }
    
    response := &model.NewsResponse{
        ID:           news.ID,
        Title:        news.Title,
        Summary:      news.Summary,
        Content:      news.Content,
        Author:       model.UserResponse{
            ID:       news.Author.ID,
            Username: news.Author.Username,
            Avatar:   news.Author.Avatar,
        },
        SourceURL:    news.SourceURL,
        ImageURL:     news.ImageURL,
        IsHot:        news.IsHot,
        IsRecommended: news.IsRecommended,
        ViewCount:    news.ViewCount,
        LikeCount:    news.LikeCount,
        CommentCount: news.CommentCount,
        PublishedAt:  news.PublishedAt,
        CreatedAt:    news.CreatedAt,
        Categories:   news.Categories,
        Tags:         news.Tags,
        AISummary:    "AI生成的摘要内容...", // 实际应用中应从AI服务获取
    }
    
    return response, nil
}

func (r *newsRepository) GetRelatedNews(id int64) ([]model.NewsResponse, error) {
    var newsList []model.News
    
    // 获取指定资讯的分类和标签，用于查找相关资讯
    var mainNews model.News
    err := r.db.Preload("Categories").Preload("Tags").First(&mainNews, id).Error
    if err != nil {
        return nil, err
    }
    
    // 构建相关资讯查询条件
    query := r.db.Model(&model.News{}).
        Where("status = ? AND id != ?", 1, id).
        Order("created_at DESC").
        Limit(5)
    
    // 如果主资讯有分类，则优先查找相同分类的资讯
    if len(mainNews.Categories) > 0 {
        categoryIDs := make([]int64, len(mainNews.Categories))
        for i, cat := range mainNews.Categories {
            categoryIDs[i] = cat.ID
        }
        
        query = query.Joins("JOIN news_categories ON news.id = news_categories.news_id").
            Where("news_categories.category_id IN ?", categoryIDs)
    }
    
    err = query.Find(&newsList).Error
    if err != nil {
        return nil, err
    }
    
    // 转换为响应模型
    var newsResponseList []model.NewsResponse
    for _, news := range newsList {
        newsResponse := model.NewsResponse{
            ID:           news.ID,
            Title:        news.Title,
            Summary:      news.Summary,
            Content:      news.Content,
            Author:       model.UserResponse{ID: news.AuthorID, Username: news.Author.Username},
            SourceURL:    news.SourceURL,
            ImageURL:     news.ImageURL,
            IsHot:        news.IsHot,
            IsRecommended: news.IsRecommended,
            ViewCount:    news.ViewCount,
            LikeCount:    news.LikeCount,
            CommentCount: news.CommentCount,
            PublishedAt:  news.PublishedAt,
            CreatedAt:    news.CreatedAt,
            Categories:   news.Categories,
            Tags:         news.Tags,
        }
        newsResponseList = append(newsResponseList, newsResponse)
    }
    
    return newsResponseList, nil
}

func (r *newsRepository) LikeNews(id int64) error {
    return r.db.Model(&model.News{}).Where("id = ?", id).Update("like_count", gorm.Expr("like_count + ?", 1)).Error
}

func (r *newsRepository) FavoriteNews(id int64) error {
    // 这里应该实现收藏逻辑，例如添加到用户收藏表
    // 为了简化，我们只是增加收藏数
    return r.db.Model(&model.News{}).Where("id = ?", id).Update("favorite_count", gorm.Expr("favorite_count + ?", 1)).Error
}
```

## 7. 工具函数设计

### 7.1 响应工具函数 (internal/utils/response.go)
```go
package utils

import (
    "net/http"
    
    "github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data"`
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}) {
    c.JSON(http.StatusOK, Response{
        Code:    200,
        Message: "success",
        Data:    data,
    })
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, code int, message string) {
    c.JSON(code, Response{
        Code:    code,
        Message: message,
        Data:    nil,
    })
}
```

### 7.2 JWT工具函数 (internal/utils/jwt.go)
```go
package utils

import (
    "time"
    
    "github.com/golang-jwt/jwt/v4"
)

var jwtSecret = []byte("ainews-secret-key")

// Claims JWT声明
type Claims struct {
    UserID   int64  `json:"user_id"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}

// GenerateToken 生成JWT token
func GenerateToken(userID int64, username string) (string, error) {
    nowTime := time.Now()
    expireTime := nowTime.Add(24 * time.Hour) // 24小时过期
    
    claims := Claims{
        UserID:   userID,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(expireTime),
            IssuedAt:  jwt.NewNumericDate(nowTime),
        },
    }
    
    tokenClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    token, err := tokenClaims.SignedString(jwtSecret)
    
    return token, err
}

// ParseToken 解析JWT token
func ParseToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return jwtSecret, nil
    })
    
    if err != nil {
        return nil, err
    }
    
    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, err
}
```

### 7.3 密码加密工具函数 (internal/utils/password.go)
```go
package utils

import (
    "golang.org/x/crypto/bcrypt"
)

// HashPassword 密码加密
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

// CheckPasswordHash 验证密码
func CheckPasswordHash(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

## 8. 路由配置

### 8.1 路由配置文件 (internal/router/router.go)
```go
package router

import (
    "github.com/gin-gonic/gin"
    
    "ainews/internal/app/api/handler"
    "ainews/internal/app/service"
    "ainews/internal/app/repository"
    "ainews/internal/middleware"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
    r := gin.Default()
    
    // 初始化repository
    userRepo := repository.NewUserRepository(db)
    newsRepo := repository.NewNewsRepository(db)
    
    // 初始化service
    userService := service.NewUserService(userRepo)
    newsService := service.NewNewsService(newsRepo)
    
    // 初始化handler
    userHandler := handler.NewUserHandler(userService)
    newsHandler := handler.NewNewsHandler(newsService)
    
    // 中间件
    r.Use(middleware.CORS())
    r.Use(middleware.Logger())
    r.Use(middleware.Recovery())
    
    // API路由组
    api := r.Group("/api/v1")
    {
        // 认证相关路由
        auth := api.Group("/auth")
        {
            auth.POST("/register", userHandler.Register)
            auth.POST("/login", userHandler.Login)
        }
        
        // 资讯相关路由
        news := api.Group("/news")
        {
            news.GET("", newsHandler.GetNewsList)
            news.GET("/recommended", newsHandler.GetRecommendedNews)
            news.GET("/:id", newsHandler.GetNewsDetail)
            news.GET("/search", newsHandler.SearchNews)
            news.GET("/category/:category", newsHandler.GetNewsByCategory)
            news.GET("/:id/related", newsHandler.GetRelatedNews)
            news.POST("/:id/like", newsHandler.LikeNews)
            news.POST("/:id/favorite", newsHandler.FavoriteNews)
        }
        
        // 分类相关路由
        categories := api.Group("/categories")
        {
            categories.GET("", newsHandler.GetCategories)
        }
        
        // 需要认证的路由
        authorized := api.Group("")
        authorized.Use(middleware.Auth())
        {
            // 用户相关路由
            user := authorized.Group("/user")
            {
                // 用户相关接口
            }
        }
    }
    
    return r
}
```

## 9. 配置管理

### 9.1 配置结构体 (internal/config/config.go)
```go
package config

type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    JWT      JWTConfig      `mapstructure:"jwt"`
}

type ServerConfig struct {
    Port int `mapstructure:"port"`
}

type DatabaseConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    User     string `mapstructure:"user"`
    Password string `mapstructure:"password"`
    Name     string `mapstructure:"name"`
    SSLMode  string `mapstructure:"ssl_mode"`
}

type RedisConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    Password string `mapstructure:"password"`
    DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
    Secret string `mapstructure:"secret"`
    Expire int    `mapstructure:"expire"`
}
```

## 10. 程序入口

### 10.1 主程序入口 (cmd/server/main.go)
```go
package main

import (
    "log"
    
    "ainews/internal/config"
    "ainews/internal/router"
    "ainews/internal/database"
)

func main() {
    // 加载配置
    cfg, err := config.Load()
    if err != nil {
        log.Fatal("Failed to load config: ", err)
    }
    
    // 初始化数据库
    db, err := database.Init(cfg.Database)
    if err != nil {
        log.Fatal("Failed to initialize database: ", err)
    }
    
    // 设置路由
    r := router.SetupRouter(db)
    
    // 启动服务
    if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
        log.Fatal("Failed to start server: ", err)
    }
}
```

## 11. 依赖管理

### 11.1 Go模块文件 (go.mod)
```go
module ainews

go 1.18

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/golang-jwt/jwt/v4 v4.5.0
    gorm.io/driver/postgres v1.5.2
    gorm.io/gorm v1.25.2
    github.com/spf13/viper v1.16.0
    golang.org/x/crypto v0.12.0
)

require (
    github.com/bytedance/sonic v1.9.1 // indirect
    github.com/gin-contrib/sse v0.1.0 // indirect
    github.com/go-playground/locales v0.14.1 // indirect
    github.com/go-playground/universal-translator v0.18.1 // indirect
    github.com/go-playground/validator/v10 v10.14.0 // indirect
    github.com/goccy/go-json v0.10.2 // indirect
    github.com/jackc/pgpassfile v1.0.0 // indirect
    github.com/jackc/pgservicefile v0.0.0-20221227161230-091c0ba34f0a // indirect
    github.com/jackc/pgx/v5 v5.4.3 // indirect
    github.com/jinzhu/inflection v1.0.0 // indirect
    github.com/jinzhu/now v1.1.5 // indirect
    github.com/json-iterator/go v1.1.12 // indirect
    github.com/klauspost/cpuid/v2 v2.2.4 // indirect
    github.com/leodido/go-urn v1.2.4 // indirect
    github.com/mattn/go-isatty v0.0.19 // indirect
    github.com/pelletier/go-toml/v2 v2.0.8 // indirect
    github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
    github.com/ugorji/go/codec v1.2.11 // indirect
    golang.org/x/arch v0.3.0 // indirect
    golang.org/x/crypto v0.12.0 // indirect
    golang.org/x/net v0.14.0 // indirect
    golang.org/x/sys v0.11.0 // indirect
    golang.org/x/text v0.12.0 // indirect
    google.golang.org/protobuf v1.31.0 // indirect
    gopkg.in/yaml.v3 v3.0.1 // indirect
)
```

## 12. Docker配置

### 12.1 Dockerfile
```dockerfile
# 构建阶段
FROM golang:1.18-alpine AS builder

WORKDIR /app

# 复制go mod和sum文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ainews cmd/server/main.go

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=builder /app/ainews .

# 复制配置文件
COPY ./configs ./configs

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./ainews"]
```

### 12.2 Docker Compose配置 (deployments/docker/docker-compose.yml)
```yaml
version: '3.8'

services:
  web:
    build: ../..
    ports:
      - "8080:8080"
    environment:
      - CONFIG_PATH=/configs/config.yaml
    depends_on:
      - db
      - redis
    volumes:
      - ../../configs:/configs

  db:
    image: postgres:13
    environment:
      - POSTGRES_DB=ainews
      - POSTGRES_USER=user
      - POSTGRES_PASSWORD=password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:6-alpine
    ports:
      - "6379:6379"

volumes:
  postgres_data:
```

## 13. API接口文档

### 13.1 资讯相关接口

#### 获取资讯列表
- **URL**: `GET /api/v1/news`
- **参数**:
  - `page`: 页码(默认1)
  - `size`: 每页数量(默认10)
  - `category`: 分类筛选
  - `tag`: 标签筛选
  - `sort`: 排序方式(newest:最新,hotest:最热)
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "items": [
        {
          "id": 1,
          "title": "OpenAI发布全新大模型GPT-5",
          "summary": "OpenAI近日发布了最新AI大模型GPT-5...",
          "author": {
            "id": 1,
            "username": "张三"
          },
          "publish_time": "2025-09-18T08:00:00Z",
          "tags": [
            {
              "id": 1,
              "name": "大模型"
            },
            {
              "id": 2,
              "name": "前沿技术"
            }
          ],
          "image": "https://placehold.co/600x400?text=GPT-5发布会",
          "is_hot": true,
          "is_recommended": false,
          "view_count": 12000,
          "like_count": 24,
          "comment_count": 8
        }
      ],
      "total": 100,
      "page": 1,
      "size": 10,
      "pages": 10
    }
  }
  ```

#### 获取推荐资讯
- **URL**: `GET /api/v1/news/recommended`
- **参数**:
  - `limit`: 数量限制(默认5)
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": [
      {
        "id": 1,
        "title": "OpenAI发布全新大模型GPT-5",
        "summary": "OpenAI近日发布了最新AI大模型GPT-5...",
        "image": "https://placehold.co/600x400?text=GPT-5发布会"
      }
    ]
  }
  ```

#### 获取资讯详情
- **URL**: `GET /api/v1/news/{id}`
- **响应**:
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "id": 1,
      "title": "OpenAI发布全新大模型GPT-5",
      "summary": "OpenAI近日发布了最新AI大模型GPT-5...",
      "content": "<p>详细内容...</p>",
      "author": {
        "id": 1,
        "username": "张三",
        "avatar": "https://placehold.co/100x100"
      },
      "publish_time": "2025-09-18T08:00:00Z",
      "tags": [
        {
          "id": 1,
          "name": "大模型"
        },
        {
          "id": 2,
          "name": "前沿技术"
        }
      ],
      "categories": [
        {
          "id": 1,
          "name": "AI大模型",
          "color": "bg-blue-500"
        }
      ],
      "source_url": "https://originalnews.com/openai-model",
      "image": "https://placehold.co/600x400?text=GPT-5发布会",
      "ai_summary": "GPT-5在多项基准测试中超越人类水平...",
      "view_count": 12000,
      "like_count": 24,
      "comment_count": 8
    }
  }
  ```

### 13.2 用户相关接口

#### 用户注册
- **URL**: `POST /api/v1/auth/register`
- **请求体**:
  ```json
  {
    "username": "用户名",
    "email": "邮箱",
    "password": "密码"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "注册成功",
    "data": {
      "id": 1,
      "username": "用户名",
      "email": "邮箱",
      "avatar": "",
      "created_at": "2025-09-18T08:00:00Z"
    }
  }
  ```

#### 用户登录
- **URL**: `POST /api/v1/auth/login`
- **请求体**:
  ```json
  {
    "username": "用户名",
    "password": "密码"
  }
  ```
- **响应**:
  ```json
  {
    "code": 200,
    "message": "登录成功",
    "data": {
      "user": {
        "id": 1,
        "username": "用户名",
        "email": "邮箱",
        "avatar": "",
        "created_at": "2025-09-18T08:00:00Z"
      },
      "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
    }
  }
  ```