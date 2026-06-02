# Go 全栈博客系统

一个基于 Go + Gin + MySQL 的全栈博客系统，用于学习容器化部署实战。

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go 1.25 + Gin |
| 数据库 | MySQL 8.0 |
| 前端 | Go html/template + 原生 CSS |
| 容器化 | Docker + Docker Compose |
| 反向代理 | Nginx |

外部依赖仅 4 个：`gin-gonic/gin`、`go-sql-driver/mysql`、`golang.org/x/crypto`(bcrypt)、`gorilla/sessions`。

## 功能

- 用户注册 / 登录（Cookie Session 认证，bcrypt 密码哈希）
- 文章的创建、编辑、删除（仅作者有权操作）
- 评论功能
- HTML 页面 + JSON API 双格式响应
- Docker Compose 一键部署

## 项目结构

```
├── cmd/server/main.go       # 入口，组装依赖并启动
├── internal/
│   ├── config/              # 环境变量 → 配置 + DSN 构造
│   ├── model/               # User / Post / Comment 结构体
│   ├── repository/          # 数据库操作（database/sql）
│   ├── service/             # 业务逻辑（密码哈希、权限校验）
│   ├── handler/             # HTTP 处理器（HTML + JSON）
│   ├── middleware/          # Cookie Session 认证中间件
│   └── router/              # 路由定义
├── templates/               # Go html/template 模板
├── static/                  # CSS 静态文件
├── migrations/              # SQL 迁移文件（启动时自动执行）
├── nginx/nginx.conf         # Nginx 反向代理配置
├── Dockerfile               # 多阶段构建
├── docker-compose.yml       # 完整栈编排
└── .env                     # 环境变量
```

## 分层架构

```
Handler → Service → Repository → MySQL
```

| 层 | 职责 | 不做的事 |
|---|---|---|
| Handler | 取请求参数，选返回格式（HTML/JSON） | 不碰 SQL 和密码 |
| Service | 业务规则（密码哈希、权限校验） | 不碰 HTTP 和 SQL |
| Repository | SQL 执行 + 结果扫描 | 不碰 HTTP 和业务规则 |

## 快速开始

### 本地开发

1. 启动 MySQL 并创建数据库：

```sql
CREATE DATABASE blogdb;
```

2. 配置环境变量（复制 `.env` 并按需修改）：

```bash
DB_HOST=localhost
DB_PORT=3306
DB_USER=bloguser
DB_PASSWORD=blogpass
DB_NAME=blogdb
PORT=8080
SESSION_KEY=<随机生成>
```

3. 运行：

```bash
go run cmd/server/main.go
```

访问 http://localhost:8080

### Docker Compose 部署

```bash
docker compose up --build
```

- Nginx 反向代理：http://localhost:80
- App 直接访问：http://localhost:8080
- MySQL：localhost:3306

## API

### 认证

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/register` | 注册（表单：username, email, password） |
| POST | `/api/login` | 登录（表单：username, password） |

### 文章

| 方法 | 路径 | 说明 | 认证 |
|---|---|---|---|
| GET | `/api/posts` | 文章列表（JSON） | 否 |
| POST | `/api/posts` | 创建文章 | 是 |
| GET | `/api/posts/:id` | 文章详情（JSON） | 否 |
| PUT | `/api/posts/:id` | 更新文章 | 是（仅作者） |
| DELETE | `/api/posts/:id` | 删除文章 | 是（仅作者） |

### 评论

| 方法 | 路径 | 说明 | 认证 |
|---|---|---|---|
| POST | `/api/posts/:id/comments` | 添加评论 | 是 |

## 数据库

3 张表，外键 CASCADE 删除：

- **users** — id, username, email, password(bcrypt), created_at
- **posts** — id, title, content, user_id, created_at, updated_at
- **comments** — id, content, post_id, user_id, created_at

连接含重试逻辑（最多 10 次，间隔 2s），迁移在应用启动时自动执行。

## License

MIT
