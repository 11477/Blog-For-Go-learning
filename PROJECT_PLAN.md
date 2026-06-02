# Go 全栈博客系统 - 容器化实战项目

> 根据《云原生技术栈》"项目1：容器化博客系统"设计，边做边学容器化部署完整流程。

环境：Go 1.25, Docker 29, Compose 5, macOS ARM64

---

## 项目结构

```
go-learn/
├── cmd/server/main.go              # 入口
├── internal/
│   ├── config/config.go            # 配置加载
│   ├── handler/
│   │   ├── auth.go                 # 登录/注册
│   │   ├── post.go                 # 文章页面+API
│   │   ├── comment.go              # 评论
│   │   └── page.go                 # 首页等页面
│   ├── model/
│   │   ├── user.go
│   │   ├── post.go
│   │   └── comment.go
│   ├── repository/
│   │   ├── db.go                   # DB连接+迁移
│   │   ├── user.go
│   │   ├── post.go
│   │   └── comment.go
│   ├── service/
│   │   ├── user.go
│   │   ├── post.go
│   │   └── comment.go
│   ├── middleware/auth.go          # Cookie会话认证
│   └── router/router.go           # 路由定义
├── templates/                      # HTML模板
│   ├── base.html
│   ├── index.html
│   ├── post.html
│   ├── create.html
│   ├── edit.html
│   ├── login.html
│   └── register.html
├── static/style.css
├── migrations/001_init.sql
├── Dockerfile                      # 多阶段构建
├── docker-compose.yml
├── nginx/nginx.conf
├── .env / .env.example
├── .dockerignore / .gitignore
├── go.mod / go.sum
```

---

## 数据库设计

3 张表，外键 CASCADE 删除，索引优化查询：

```sql
-- users: 用户表
CREATE TABLE IF NOT EXISTS users (
    id          SERIAL PRIMARY KEY,
    username    VARCHAR(50) UNIQUE NOT NULL,
    email       VARCHAR(100) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,   -- bcrypt 哈希
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- posts: 文章表
CREATE TABLE IF NOT EXISTS posts (
    id          SERIAL PRIMARY KEY,
    title       VARCHAR(200) NOT NULL,
    content     TEXT NOT NULL,
    user_id     INTEGER REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- comments: 评论表
CREATE TABLE IF NOT EXISTS comments (
    id          SERIAL PRIMARY KEY,
    content     TEXT NOT NULL,
    post_id     INTEGER REFERENCES posts(id) ON DELETE CASCADE,
    user_id     INTEGER REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_comments_post_id ON comments(post_id);
```

---

## API 设计

### 页面路由 (HTML)

| 路径 | 模板 | 说明 |
|------|------|------|
| `/` | index.html | 首页：文章列表 |
| `/posts/:id` | post.html | 文章详情+评论 |
| `/posts/new` | create.html | 新建文章 |
| `/posts/:id/edit` | edit.html | 编辑文章 |
| `/login` | login.html | 登录页 |
| `/register` | register.html | 注册页 |

### API 路由 (JSON)

| Method | Path | 说明 | 需登录 |
|--------|------|------|--------|
| POST | `/api/register` | 注册 | No |
| POST | `/api/login` | 登录，设置 Cookie | No |
| POST | `/api/logout` | 退出登录 | Yes |
| GET | `/api/posts` | 文章列表 | No |
| GET | `/api/posts/:id` | 文章详情+评论 | No |
| POST | `/api/posts` | 创建文章 | Yes |
| PUT | `/api/posts/:id` | 更新文章（仅作者） | Yes |
| DELETE | `/api/posts/:id` | 删除文章（仅作者） | Yes |
| POST | `/api/posts/:id/comments` | 添加评论 | Yes |
| DELETE | `/api/comments/:id` | 删除评论（仅作者） | Yes |

---

## 依赖 (仅 4 个)

| 包 | 用途 |
|---|---|
| github.com/gin-gonic/gin | HTTP 框架 |
| github.com/lib/pq | PostgreSQL 驱动 |
| golang.org/x/crypto | bcrypt 密码哈希 |
| github.com/gorilla/sessions | Cookie 会话管理 |

其余全部使用标准库：`database/sql`, `html/template`, `net/http`, `encoding/json`, `os`, `log`, `context`。

---

## 实施步骤

每步都可独立运行验证，不要跳步。

### Step 1: 项目脚手架

**创建文件**: `go.mod`, `cmd/server/main.go`, `.gitignore`, `.env.example`

`main.go` 内容：Gin hello world，监听 8080 端口返回 "hello"。

**验证**: `go run cmd/server/main.go` → localhost:8080 返回 hello

---

### Step 2: 配置包

**创建文件**: `internal/config/config.go`

从环境变量读取：DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, PORT, SESSION_KEY。提供合理默认值。

**验证**: 设置 `PORT=9090` 后启动，验证端口切换

---

### Step 3: 数据库连接+建表

**创建文件**: `internal/repository/db.go`, `migrations/001_init.sql`, `internal/model/user.go`, `internal/model/post.go`, `internal/model/comment.go`

- `db.go`: 连接 PostgreSQL 并执行 `001_init.sql` 建表，含重试逻辑
- model: 定义 User/Post/Comment 结构体，字段与数据库对应

**验证**: `docker run postgres:17-alpine` 启动 PG → app 连接成功 → 表已创建

**新依赖**: `go get github.com/lib/pq`

---

### Step 4: 用户注册/登录

**创建文件**:
- `internal/repository/user.go` — 用户数据库操作
- `internal/service/user.go` — 用户业务逻辑（注册时 bcrypt 哈希密码）
- `internal/handler/auth.go` — 登录/注册处理器
- `internal/middleware/auth.go` — 从 Cookie 读取 session，设置用户到上下文
- `templates/base.html`, `templates/login.html`, `templates/register.html`
- `static/style.css`

**验证**: 浏览器注册用户 → 登录 → Cookie 设置成功

**新依赖**: `go get golang.org/x/crypto`, `go get github.com/gorilla/sessions`

---

### Step 5: 文章 CRUD

**创建文件**:
- `internal/repository/post.go` — 文章数据库操作
- `internal/service/post.go` — 文章业务逻辑
- `internal/handler/post.go` — 文章页面处理器（列表/详情/新建/编辑）
- `templates/index.html`, `templates/post.html`, `templates/create.html`, `templates/edit.html`

权限控制：只有作者可以编辑/删除自己的文章。

**验证**: 浏览器完成 创建→查看→编辑→删除 文章

---

### Step 6: 评论功能

**创建文件**:
- `internal/repository/comment.go`
- `internal/service/comment.go`
- `internal/handler/comment.go`

**修改**: `templates/post.html` 加入评论列表和评论表单

**验证**: 给文章添加评论，刷新后展示

---

### Step 7: 路由组装

**创建文件**: `internal/router/router.go`

**修改**: `cmd/server/main.go` 精简为：加载配置 → 初始化 DB → 创建 Repo/Service/Handler → 初始化路由 → 启动

**验证**: 所有页面和功能正常

---

### Step 8: API 端点 (JSON)

**修改**: handler 增加 API 方法，router 添加 `/api` 路由组

**验证**: `curl localhost:8080/api/posts` 返回 JSON

---

### Step 9: Dockerfile (多阶段构建)

```dockerfile
# Stage 1: Build
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /blog ./cmd/server

# Stage 2: Runtime
FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /blog .
COPY templates/ ./templates/
COPY static/ ./static/
COPY migrations/ ./migrations/
EXPOSE 8080
CMD ["./blog"]
```

**验证**: `docker build -t blog . && docker run --env-file .env blog`

---

### Step 10: Docker Compose 全栈部署

```yaml
services:
  postgres:
    image: postgres:17-alpine
    environment:
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: ${DB_NAME}
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER}"]
      interval: 5s
      timeout: 5s
      retries: 5
    ports:
      - "5432:5432"

  app:
    build: .
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: ${DB_NAME}
      PORT: 8080
      SESSION_KEY: ${SESSION_KEY}
    depends_on:
      postgres:
        condition: service_healthy
    ports:
      - "8080:8080"

  nginx:
    image: nginx:alpine
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
    ports:
      - "80:80"
    depends_on:
      - app

volumes:
  pgdata:
```

**验证**: `docker compose up` → 浏览器访问 http://localhost

---

## Nginx 配置

```nginx
events {
    worker_connections 1024;
}

http {
    upstream app {
        server app:8080;
    }

    server {
        listen 80;
        server_name localhost;

        location / {
            proxy_pass http://app;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
        }
    }
}
```

---

## .env 配置

```
DB_USER=bloguser
DB_PASSWORD=blogpass
DB_NAME=blogdb
SESSION_KEY=change-me-to-a-random-64-char-string
```

---

## 最终验证清单

`docker compose up` 后在浏览器访问 http://localhost：

- [ ] 注册新用户
- [ ] 登录成功
- [ ] 创建文章
- [ ] 查看文章详情
- [ ] 添加评论
- [ ] 编辑自己的文章
- [ ] 删除自己的文章
- [ ] `curl localhost:8080/api/posts` 返回 JSON
- [ ] 数据持久化：重启容器后数据仍在

---

## 学习要点

| 步骤 | 核心知识点 |
|------|-----------|
| Step 1-2 | Go 项目结构、模块管理、环境变量配置 |
| Step 3 | database/sql、PostgreSQL 驱动、迁移 |
| Step 4 | bcrypt、Cookie Session、中间件模式 |
| Step 5-6 | CRUD、RESTful、模板渲染 |
| Step 7 | 依赖注入、分层架构 |
| Step 8 | 同一服务同时提供 HTML 和 JSON |
| Step 9 | 多阶段构建、静态编译、镜像瘦身 |
| Step 10 | 服务编排、健康检查、网络通信、反向代理 |

## 后续扩展方向

- CSRF 防护 (`github.com/utrack/gin-csrf`)
- 版本化迁移 (`golang-migrate/migrate`)
- Prometheus 指标暴露
- HTTPS (Let's Encrypt)
- 部署到 Kubernetes (Helm Chart)
