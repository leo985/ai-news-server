-- SQLite数据库初始化脚本

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    avatar TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    is_active BOOLEAN DEFAULT 1,
    is_admin BOOLEAN DEFAULT 0
);

-- 创建用户表索引
CREATE INDEX IF NOT EXISTS idx_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_email ON users(email);

-- 分类表
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    description TEXT,
    color TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建分类表索引
CREATE INDEX IF NOT EXISTS idx_category_slug ON categories(slug);

-- 标签表
CREATE TABLE IF NOT EXISTS tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建标签表索引
CREATE INDEX IF NOT EXISTS idx_tag_slug ON tags(slug);

-- 资讯表
CREATE TABLE IF NOT EXISTS news (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    summary TEXT,
    content TEXT,
    author_id INTEGER NOT NULL,
    source_url TEXT,
    image_url TEXT,
    is_hot BOOLEAN DEFAULT 0,
    is_recommended BOOLEAN DEFAULT 0,
    view_count INTEGER DEFAULT 0,
    like_count INTEGER DEFAULT 0,
    comment_count INTEGER DEFAULT 0,
    published_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    status INTEGER DEFAULT 1
);

-- 创建资讯表索引
CREATE INDEX IF NOT EXISTS idx_news_author ON news(author_id);
CREATE INDEX IF NOT EXISTS idx_news_status ON news(status);
CREATE INDEX IF NOT EXISTS idx_news_published ON news(published_at);
CREATE INDEX IF NOT EXISTS idx_news_hot ON news(is_hot);
CREATE INDEX IF NOT EXISTS idx_news_recommended ON news(is_recommended);

-- 资讯分类关联表
CREATE TABLE IF NOT EXISTS news_categories (
    news_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    PRIMARY KEY (news_id, category_id),
    FOREIGN KEY (news_id) REFERENCES news(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);

-- 资讯标签关联表
CREATE TABLE IF NOT EXISTS news_tags (
    news_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (news_id, tag_id),
    FOREIGN KEY (news_id) REFERENCES news(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);

-- 评论表
CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    news_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    parent_id INTEGER,
    content TEXT NOT NULL,
    like_count INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    status INTEGER DEFAULT 1,
    FOREIGN KEY (news_id) REFERENCES news(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_id) REFERENCES comments(id) ON DELETE CASCADE
);

-- 创建评论表索引
CREATE INDEX IF NOT EXISTS idx_comments_news ON comments(news_id);
CREATE INDEX IF NOT EXISTS idx_comments_user ON comments(user_id);
CREATE INDEX IF NOT EXISTS idx_comments_parent ON comments(parent_id);
CREATE INDEX IF NOT EXISTS idx_comments_status ON comments(status);

-- 插入初始分类数据
INSERT OR IGNORE INTO categories (name, slug, description, color) VALUES
('技术', 'tech', '技术资讯', '#3498db'),
('人工智能', 'ai', '人工智能资讯', '#9b59b6'),
('区块链', 'blockchain', '区块链资讯', '#2ecc71'),
('产品', 'product', '产品资讯', '#e74c3c');

-- 插入初始标签数据
INSERT OR IGNORE INTO tags (name, slug) VALUES
('Go', 'go'),
('Python', 'python'),
('JavaScript', 'javascript'),
('React', 'react'),
('Vue', 'vue'),
('机器学习', 'machine-learning'),
('深度学习', 'deep-learning'),
('NLP', 'nlp');

-- 插入默认管理员用户 (密码: admin123)
INSERT OR IGNORE INTO users (username, email, password, is_admin) VALUES
('admin', 'admin@example.com', '$2a$10$5Q7bJXY8J9rHw5J5J5J5J.5J5J5J5J5J5J5J5J5J5J5J5J5J5.', 1);