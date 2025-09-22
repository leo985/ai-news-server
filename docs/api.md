# API文档

## 用户相关接口

### 用户注册

**POST** `/api/v1/register`

请求参数：
```json
{
  "username": "用户名",
  "email": "邮箱",
  "password": "密码"
}
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "username": "用户名",
    "email": "邮箱",
    "avatar": "",
    "created_at": "2023-01-01T00:00:00Z"
  }
}
```

### 用户登录

**POST** `/api/v1/login`

请求参数：
```json
{
  "username": "用户名",
  "password": "密码"
}
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "user": {
      "id": 1,
      "username": "用户名",
      "email": "邮箱",
      "avatar": "",
      "created_at": "2023-01-01T00:00:00Z"
    },
    "token": "JWT_TOKEN"
  }
}
```

## 资讯相关接口

### 获取资讯列表

**GET** `/api/v1/news`

查询参数：
- `page`: 页码，默认1
- `size`: 每页数量，默认10
- `category`: 分类slug
- `tag`: 标签slug
- `sort`: 排序方式，`newest`（最新）或`hotest`（最热）

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "title": "资讯标题",
        "summary": "资讯摘要",
        "content": "资讯内容",
        "author": {
          "id": 1,
          "username": "作者",
          "email": "作者邮箱",
          "avatar": "",
          "created_at": "2023-01-01T00:00:00Z"
        },
        "source_url": "来源链接",
        "image_url": "图片链接",
        "is_hot": false,
        "is_recommended": false,
        "view_count": 0,
        "like_count": 0,
        "comment_count": 0,
        "published_at": "2023-01-01T00:00:00Z",
        "created_at": "2023-01-01T00:00:00Z",
        "categories": [],
        "tags": [],
        "ai_summary": ""
      }
    ],
    "total": 100,
    "page": 1,
    "size": 10,
    "pages": 10
  }
}
```

### 获取推荐资讯

**GET** `/api/v1/news/recommended`

查询参数：
- `limit`: 数量限制，默认5

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "title": "资讯标题",
      "summary": "资讯摘要",
      "image_url": "图片链接"
    }
  ]
}
```

### 获取资讯详情

**GET** `/api/v1/news/{id}`

路径参数：
- `id`: 资讯ID

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "title": "资讯标题",
    "summary": "资讯摘要",
    "content": "资讯内容",
    "author": {
      "id": 1,
      "username": "作者",
      "email": "作者邮箱",
      "avatar": "",
      "created_at": "2023-01-01T00:00:00Z"
    },
    "source_url": "来源链接",
    "image_url": "图片链接",
    "is_hot": false,
    "is_recommended": false,
    "view_count": 0,
    "like_count": 0,
    "comment_count": 0,
    "published_at": "2023-01-01T00:00:00Z",
    "created_at": "2023-01-01T00:00:00Z",
    "categories": [],
    "tags": [],
    "ai_summary": ""
  }
}
```