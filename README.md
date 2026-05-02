# AI Blog

AI Blog 是一个基于 **Go + Gin + GORM + MySQL + Vue 3** 开发的智能博客系统。项目采用前后端分离架构，后端提供 RESTful API，前端负责页面展示与交互，并集成 AI 写作能力，支持文章生成、续写、改写、润色、翻译、摘要、大纲生成等功能。

本项目适合作为 Go 后端开发练习项目、前后端分离项目模板，也可以作为 AI 内容创作类产品的基础版本继续扩展。

## 项目亮点

- 前后端分离架构，后端使用 Go，前端使用 Vue 3
- 使用 Gin 构建高性能 HTTP API 服务
- 使用 GORM 操作 MySQL 数据库
- 使用 JWT 实现用户登录认证
- 支持文章发布、编辑、删除、查询
- 支持用户头像和文章图片上传
- 集成 AI 写作接口，提升内容创作效率
- 项目结构清晰，分层明确，便于维护和扩展
- 适合学习 Go Web 开发、RESTful API 设计、Vue 前端开发和 AI 接口集成

## 技术栈

### 后端技术

| 技术 | 说明 |
|---|---|
| Go | 后端主要开发语言 |
| Gin | Web 框架，用于构建 HTTP API |
| GORM | ORM 框架，用于操作 MySQL |
| MySQL | 关系型数据库 |
| JWT | 用户认证与接口鉴权 |
| bcrypt | 用户密码加密 |
| godotenv | 环境变量配置加载 |
| CORS | 跨域请求支持 |

### 前端技术

| 技术 | 说明 |
|---|---|
| Vue 3 | 前端框架 |
| Vite | 前端构建工具 |
| Vue Router | 前端路由管理 |
| Pinia | 前端状态管理 |
| Element Plus | UI 组件库 |
| Axios | HTTP 请求库 |
| Marked | Markdown 渲染 |
| Highlight.js | 代码高亮 |

## 功能模块

### 用户模块

- 用户注册
- 用户登录
- 密码加密存储
- JWT Token 认证
- 获取当前登录用户信息
- 用户头像上传

### 文章模块

- 获取文章列表
- 获取文章详情
- 创建文章
- 编辑文章
- 删除文章
- 获取当前用户发布的文章
- 支持 Markdown 内容展示
- 支持文章图片上传

### AI 写作模块

- AI 对话
- AI 生成文章
- AI 续写文章
- AI 改写文章
- AI 生成标题
- AI 生成摘要
- AI 生成文章大纲
- AI 润色内容
- AI 翻译内容
- AI 扩写内容
- AI 简化内容
- AI 服务状态检查

### 文件上传模块

- 上传文章图片
- 上传用户头像
- 静态资源访问
- 本地文件存储

## 项目结构

```text
ai-blog/
├── config/                  # 配置相关代码
│   ├── database.go          # 数据库连接配置
│   └── seed.go              # 初始化测试数据
│
├── controller/              # 控制器层
│   ├── ai_controller.go     # AI 接口控制器
│   ├── article_controller.go# 文章接口控制器
│   ├── auth_controller.go   # 登录注册控制器
│   ├── upload_controller.go # 文件上传控制器
│   └── user_controller.go   # 用户接口控制器
│
├── middleware/              # 中间件
│   └── auth.go              # JWT 鉴权中间件
│
├── model/                   # 数据模型
│   ├── article.go           # 文章模型
│   ├── category.go          # 分类模型
│   ├── tag.go               # 标签模型
│   └── user.go              # 用户模型
│
├── repository/              # 数据访问层
│   ├── article_repository.go
│   └── user_repository.go
│
├── service/                 # 业务逻辑层
│   ├── ai_service.go
│   ├── article_service.go
│   └── user_service.go
│
├── uploads/                 # 上传文件目录
│   └── images/
│
├── utils/                   # 工具函数
│   ├── jwt.go               # JWT 工具
│   └── response.go          # 响应封装
│
├── web/                     # 前端项目
│   ├── src/                 # 前端源码
│   ├── public/              # 静态资源
│   ├── package.json         # 前端依赖配置
│   └── vite.config.js       # Vite 配置
│
├── .env.example             # 环境变量示例
├── .gitignore               # Git 忽略文件配置
├── go.mod                   # Go 模块配置
├── go.sum                   # Go 依赖锁定文件
└── main.go                  # 后端项目入口
