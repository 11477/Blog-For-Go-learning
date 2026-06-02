# Go 全栈博客系统 — 逐步实施指南

> 每步包含：做什么、为什么这么做、代码、验证方法。按顺序执行，不要跳步。
> 数据库：MySQL 8.0

---

## Step 1: 项目脚手架 ✅

**做什么**：创建 `go.mod`、`cmd/server/main.go`、`.gitignore`、`.env.example`

**为什么**：先确保 Go 模块、编译、运行的基础链路通畅，再叠加功能。就像盖楼先打地基。

### 1.1 初始化 Go 模块

```bash
cd /Users/didi/Desktop/blog-project
go mod init github.com/yincharm/go-learn
```

### 1.2 创建入口文件

`cmd/server/main.go`：

```go
package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "hello")
	})
	r.Run(":8080")
}
```

### 1.3 安装依赖

```bash
go get github.com/gin-gonic/gin
```

### 1.4 .gitignore ✅
### 1.5 .env.example ✅

### 1.6 验证 ✅

```bash
go run cmd/server/main.go
```

浏览器访问 `http://localhost:8080`，看到 "hello" 即成功。

---

## Step 2: 配置包 ✅

**做什么**：创建 `internal/config/config.go`

**为什么**：把配置集中管理，避免硬编码。不同环境只需改环境变量，不用改代码。

```go
package config

import "os"

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	Port       string
	SessionKey string
}

func Load() *Config {
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "bloguser"),
		DBPassword: getEnv("DB_PASSWORD", "blogpass"),
		DBName:     getEnv("DB_NAME", "blogdb"),
		Port:       getEnv("PORT", "8080"),
		SessionKey: getEnv("SESSION_KEY", "change-me-to-a-random-64-char-string"),
	}
}

// DSN 拼成 MySQL 连接字符串
// parseTime=true 让 DATETIME 自动扫描为 time.Time，否则报错
func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPassword +
		"@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?parseTime=true"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

**关键点**：
- 默认端口 `3306`（MySQL 默认）
- DSN 格式 `user:pass@tcp(host:port)/db?parseTime=true`，`parseTime=true` 让 `DATETIME` 自动映射为 `time.Time`
- `internal/` 目录是 Go 约定，表示这些包不对外暴露

**验证**：`PORT=9090 go run cmd/server/main.go`，确认端口切换到 9090

---

## Step 3: 数据库连接 + 建表

**做什么**：创建 model、migration、数据库连接代码

**为什么**：先让应用能连上数据库并建好表结构，后续业务功能才有地方存数据。

### 3.1 SQL 迁移文件

`migrations/001_init.sql`：

```sql
CREATE TABLE IF NOT EXISTS users (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    username    VARCHAR(50) UNIQUE NOT NULL,
    email       VARCHAR(100) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS posts (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    title       VARCHAR(200) NOT NULL,
    content     TEXT NOT NULL,
    user_id     INT NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS comments (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    content     TEXT NOT NULL,
    post_id     INT NOT NULL,
    user_id     INT NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_comments_post_id ON comments(post_id);
```

**关键点**：
- `INT AUTO_INCREMENT`：MySQL 自增主键（PostgreSQL 用 `SERIAL`）
- `DATETIME` 而非 `TIMESTAMP`：避免 2038 年问题和时区自动转换
- `ON UPDATE CURRENT_TIMESTAMP`：MySQL 特有，更新时自动刷新 updated_at
- 外键用 `FOREIGN KEY (col) REFERENCES table(id)` 语法
- `ON DELETE CASCADE`：删用户时自动删其文章，删文章时自动删其评论

### 3.2 Model 结构体

`internal/model/user.go`：

```go
package model

import "time"

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
```

`internal/model/post.go`：

```go
package model

import "time"

type Post struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

`internal/model/comment.go`：

```go
package model

import "time"

type Comment struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	PostID    int       `json:"post_id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}
```

**关键点**：
- `json:"-"` 让 Password 不被序列化到 JSON
- `Username` 在 Post/Comment 中通过 JOIN 填充，方便展示

### 3.3 数据库连接 + 迁移

`internal/repository/db.go`：

```go
package repository

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB(dsn string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("mysql", dsn)
		if err != nil {
			return nil, err
		}
		err = db.Ping()
		if err == nil {
			break
		}
		db.Close()
		log.Printf("DB not ready, retrying in 2s... (%d/10)", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database after 10 retries: %w", err)
	}

	log.Println("Connected to database")
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	migration, err := os.ReadFile("migrations/001_init.sql")
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	_, err = db.Exec(string(migration))
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Migrations completed")
	return nil
}
```

**关键点**：
- `_ "github.com/go-sql-driver/mysql"` 匿名导入注册 MySQL 驱动
- 重试逻辑（10次，间隔2s）：Docker 中 MySQL 可能比 app 先启动
- `sql.Open` 只验证参数格式，`db.Ping()` 才真正连接

### 3.4 安装依赖

```bash
go get github.com/go-sql-driver/mysql
```

### 3.5 验证

```bash
docker run -d --name blog-mysql \
  -e MYSQL_USER=bloguser \
  -e MYSQL_PASSWORD=blogpass \
  -e MYSQL_DATABASE=blogdb \
  -e MYSQL_ROOT_PASSWORD=rootpass \
  -p 3306:3306 \
  mysql:8.0
```

---

## Step 4: 用户注册/登录

**做什么**：实现认证流程 — repository → service → handler → middleware → templates

**为什么**：认证是其他功能的前置条件，先能注册登录，才能做权限控制。

### 4.1 用户 Repository

`internal/repository/user.go`：

```go
package repository

import (
	"database/sql"
	"github.com/yincharm/go-learn/internal/model"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(username, email, password string) (*model.User, error) {
	result, err := r.db.Exec(
		"INSERT INTO users (username, email, password) VALUES (?, ?, ?)",
		username, email, password,
	)
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	var u model.User
	err = r.db.QueryRow(
		"SELECT id, username, email, created_at FROM users WHERE id = ?", id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByUsername(username string) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow(
		"SELECT id, username, email, password, created_at FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByID(id int) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow(
		"SELECT id, username, email, created_at FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
```

**关键点**：
- MySQL 用 `?` 占位符（PostgreSQL 用 `$1, $2, $3`）
- MySQL 不支持 `RETURNING`，所以先 `Exec` + `LastInsertId()`，再 `QueryRow` 查回完整记录

### 4.2 用户 Service

`internal/service/user.go`：

```go
package service

import (
	"errors"
	"github.com/yincharm/go-learn/internal/model"
	"github.com/yincharm/go-learn/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewUserService(repo *repository.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(username, email, password string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(username, email, string(hash))
}

func (s *UserService) Login(username, password string) (*model.User, error) {
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}
	return user, nil
}

func (s *UserService) FindByID(id int) (*model.User, error) {
	return s.repo.FindByID(id)
}
```

**关键点**：
- `bcrypt.DefaultCost`（10次迭代）够安全且不慢
- 登录失败统一返回 "invalid credentials"，防枚举攻击
- Service 层封装业务规则，Handler 层只管 HTTP 协议

### 4.3 安装依赖

```bash
go get golang.org/x/crypto
go get github.com/gorilla/sessions
```

### 4.4 认证 Handler

`internal/handler/auth.go`：

```go
package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/service"
)

type AuthHandler struct {
	userService *service.UserService
	store       *sessions.CookieStore
}

func NewAuthHandler(us *service.UserService, store *sessions.CookieStore) *AuthHandler {
	return &AuthHandler{userService: us, store: store}
}

func (h *AuthHandler) ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{})
}

func (h *AuthHandler) ShowRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{})
}

func (h *AuthHandler) Register(c *gin.Context) {
	username := c.PostForm("username")
	email := c.PostForm("email")
	password := c.PostForm("password")

	_, err := h.userService.Register(username, email, password)
	if err != nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{"Error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/login")
}

func (h *AuthHandler) Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	user, err := h.userService.Login(username, password)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{"Error": err.Error()})
		return
	}

	session, _ := h.store.Get(c.Request, "blog-session")
	session.Values["user_id"] = user.ID
	session.Save(c.Request, c.Writer)

	c.Redirect(http.StatusFound, "/")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	session, _ := h.store.Get(c.Request, "blog-session")
	session.Values["user_id"] = nil
	session.Save(c.Request, c.Writer)
	c.Redirect(http.StatusFound, "/")
}
```

### 4.5 认证中间件

`internal/middleware/auth.go`：

```go
package middleware

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/service"
)

func AuthRequired(store *sessions.CookieStore, userService *service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, _ := store.Get(c.Request, "blog-session")
		userID, ok := session.Values["user_id"].(int)
		if !ok {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		user, err := userService.FindByID(userID)
		if err != nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Set("user_id", userID)
		c.Next()
	}
}

func SetUser(store *sessions.CookieStore, userService *service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, _ := store.Get(c.Request, "blog-session")
		if userID, ok := session.Values["user_id"].(int); ok {
			if user, err := userService.FindByID(userID); err == nil {
				c.Set("user", user)
				c.Set("user_id", userID)
			}
		}
		c.Next()
	}
}
```

**关键点**：
- `AuthRequired`：强制登录，未登录重定向到 /login
- `SetUser`：可选登录，首页等页面未登录也能看
- `c.Set("user", user)` 把用户信息放进上下文
- `c.Abort()` 中止后续 handler 执行

### 4.6 HTML 模板

`templates/base.html`：

```html
{{define "base.html"}}
<!DOCTYPE html>
<html lang="zh">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}} - Go Blog</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <nav>
        <a href="/">Go Blog</a>
        {{if .User}}
            <span>你好, {{.User.Username}}</span>
            <a href="/posts/new">写文章</a>
            <form action="/api/logout" method="POST" style="display:inline">
                <button type="submit">退出</button>
            </form>
        {{else}}
            <a href="/login">登录</a>
            <a href="/register">注册</a>
        {{end}}
    </nav>
    <main>
        {{template "content" .}}
    </main>
</body>
</html>
{{end}}
```

`templates/login.html`：

```html
{{template "base.html" .}}
{{define "content"}}
<h1>登录</h1>
{{if .Error}}<p class="error">{{.Error}}</p>{{end}}
<form action="/api/login" method="POST">
    <input type="text" name="username" placeholder="用户名" required>
    <input type="password" name="password" placeholder="密码" required>
    <button type="submit">登录</button>
</form>
<p>没有账号？<a href="/register">注册</a></p>
{{end}}
```

`templates/register.html`：

```html
{{template "base.html" .}}
{{define "content"}}
<h1>注册</h1>
{{if .Error}}<p class="error">{{.Error}}</p>{{end}}
<form action="/api/register" method="POST">
    <input type="text" name="username" placeholder="用户名" required>
    <input type="email" name="email" placeholder="邮箱" required>
    <input type="password" name="password" placeholder="密码" required>
    <button type="submit">注册</button>
</form>
<p>已有账号？<a href="/login">登录</a></p>
{{end}}
```

### 4.7 CSS 样式

`static/style.css`：

```css
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: -apple-system, sans-serif; max-width: 800px; margin: 0 auto; padding: 20px; }
nav { display: flex; gap: 16px; align-items: center; padding: 16px 0; border-bottom: 1px solid #eee; margin-bottom: 20px; }
nav a { text-decoration: none; color: #333; }
.error { color: #e74c3c; }
form { display: flex; flex-direction: column; gap: 12px; max-width: 400px; }
input, textarea { padding: 8px; border: 1px solid #ddd; border-radius: 4px; }
button { padding: 8px 16px; background: #3498db; color: white; border: none; border-radius: 4px; cursor: pointer; }
button:hover { background: #2980b9; }
.post-item { padding: 16px 0; border-bottom: 1px solid #eee; }
.post-item h2 { margin-bottom: 4px; }
.post-item h2 a { text-decoration: none; color: #2c3e50; }
.meta { color: #999; font-size: 0.9em; }
.actions { margin-top: 16px; display: flex; gap: 8px; }
.actions a { padding: 4px 12px; background: #ecf0f1; border-radius: 4px; text-decoration: none; color: #333; }
.comment { padding: 12px 0; border-top: 1px solid #eee; }
```

---

## Step 5: 文章 CRUD

**做什么**：文章的增删改查 — repository → service → handler → templates

**为什么**：文章是博客核心。CRUD 是最典型的 Web 操作，练习分层架构完整闭环。

### 5.1 文章 Repository

`internal/repository/post.go`：

```go
package repository

import (
	"database/sql"
	"github.com/yincharm/go-learn/internal/model"
)

type PostRepo struct {
	db *sql.DB
}

func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db}
}

func (r *PostRepo) List() ([]model.Post, error) {
	rows, err := r.db.Query(
		"SELECT p.id, p.title, p.content, p.user_id, u.username, p.created_at, p.updated_at " +
			"FROM posts p JOIN users u ON p.user_id = u.id ORDER BY p.created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var p model.Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.UserID, &p.Username, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PostRepo) FindByID(id int) (*model.Post, error) {
	var p model.Post
	err := r.db.QueryRow(
		"SELECT p.id, p.title, p.content, p.user_id, u.username, p.created_at, p.updated_at "+
			"FROM posts p JOIN users u ON p.user_id = u.id WHERE p.id = ?", id,
	).Scan(&p.ID, &p.Title, &p.Content, &p.UserID, &p.Username, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepo) Create(title, content string, userID int) (*model.Post, error) {
	result, err := r.db.Exec(
		"INSERT INTO posts (title, content, user_id) VALUES (?, ?, ?)",
		title, content, userID,
	)
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	var p model.Post
	err = r.db.QueryRow(
		"SELECT id, title, content, user_id, created_at, updated_at FROM posts WHERE id = ?", id,
	).Scan(&p.ID, &p.Title, &p.Content, &p.UserID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	var username string
	r.db.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	p.Username = username

	return &p, nil
}

func (r *PostRepo) Update(id int, title, content string) error {
	_, err := r.db.Exec(
		"UPDATE posts SET title = ?, content = ? WHERE id = ?",
		title, content, id,
	)
	return err
}

func (r *PostRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM posts WHERE id = ?", id)
	return err
}
```

**关键点**：
- `LastInsertId()` + 单独 SELECT：MySQL 不支持 `RETURNING`，需要两次查询
- `updated_at` 不需要手动设置，建表时 `ON UPDATE CURRENT_TIMESTAMP` 已自动处理

### 5.2 文章 Service

`internal/service/post.go`：

```go
package service

import (
	"errors"
	"github.com/yincharm/go-learn/internal/model"
	"github.com/yincharm/go-learn/internal/repository"
)

type PostService struct {
	repo *repository.PostRepo
}

func NewPostService(repo *repository.PostRepo) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) List() ([]model.Post, error) {
	return s.repo.List()
}

func (s *PostService) FindByID(id int) (*model.Post, error) {
	return s.repo.FindByID(id)
}

func (s *PostService) Create(title, content string, userID int) (*model.Post, error) {
	return s.repo.Create(title, content, userID)
}

func (s *PostService) Update(id, userID int, title, content string) error {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if post.UserID != userID {
		return errors.New("unauthorized")
	}
	return s.repo.Update(id, title, content)
}

func (s *PostService) Delete(id, userID int) error {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if post.UserID != userID {
		return errors.New("unauthorized")
	}
	return s.repo.Delete(id)
}
```

**关键点**：Update/Delete 先查再改，校验 `post.UserID != userID` 实现权限控制

### 5.3 文章 Handler

`internal/handler/post.go`：

```go
package handler

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
	"github.com/yincharm/go-learn/internal/model"
	"github.com/yincharm/go-learn/internal/service"
)

type PostHandler struct {
	postService    *service.PostService
	commentService *service.CommentService
}

func NewPostHandler(ps *service.PostService, cs *service.CommentService) *PostHandler {
	return &PostHandler{postService: ps, commentService: cs}
}

func (h *PostHandler) Index(c *gin.Context) {
	posts, err := h.postService.List()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "index.html", gin.H{"Error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "index.html", gin.H{"Posts": posts})
}

func (h *PostHandler) Show(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	post, err := h.postService.FindByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "index.html", gin.H{"Error": "文章不存在"})
		return
	}
	comments, _ := h.commentService.ListByPostID(id)
	c.HTML(http.StatusOK, "post.html", gin.H{"Post": post, "Comments": comments})
}

func (h *PostHandler) New(c *gin.Context) {
	c.HTML(http.StatusOK, "create.html", gin.H{})
}

func (h *PostHandler) Create(c *gin.Context) {
	userID := c.GetInt("user_id")
	title := c.PostForm("title")
	content := c.PostForm("content")

	post, err := h.postService.Create(title, content, userID)
	if err != nil {
		c.HTML(http.StatusBadRequest, "create.html", gin.H{"Error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(post.ID))
}

func (h *PostHandler) Edit(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	post, err := h.postService.FindByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "index.html", gin.H{"Error": "文章不存在"})
		return
	}
	c.HTML(http.StatusOK, "edit.html", gin.H{"Post": post})
}

func (h *PostHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	title := c.PostForm("title")
	content := c.PostForm("content")

	if err := h.postService.Update(id, userID, title, content); err != nil {
		c.HTML(http.StatusForbidden, "edit.html", gin.H{"Error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(id))
}

func (h *PostHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	if err := h.postService.Delete(id, userID); err != nil {
		c.HTML(http.StatusForbidden, "index.html", gin.H{"Error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/")
}

// --- API methods ---

func (h *PostHandler) APIList(c *gin.Context) {
	posts, err := h.postService.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, posts)
}

func (h *PostHandler) APIShow(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	post, err := h.postService.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}
	c.JSON(http.StatusOK, post)
}

func (h *PostHandler) APICreate(c *gin.Context) {
	userID := c.GetInt("user_id")
	var input struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	post, err := h.postService.Create(input.Title, input.Content, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, post)
}

func (h *PostHandler) APIUpdate(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	var input struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.postService.Update(id, userID, input.Title, input.Content); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func (h *PostHandler) APIDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	if err := h.postService.Delete(id, userID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func currentUser(c *gin.Context) *model.User {
	if u, exists := c.Get("user"); exists {
		return u.(*model.User)
	}
	return nil
}
```

### 5.4 文章模板

`templates/index.html`：

```html
{{template "base.html" .}}
{{define "content"}}
<h1>文章列表</h1>
{{if .User}}
<a href="/posts/new">写文章</a>
{{end}}
{{range .Posts}}
<div class="post-item">
    <h2><a href="/posts/{{.ID}}">{{.Title}}</a></h2>
    <p class="meta">{{.Username}} · {{.CreatedAt.Format "2006-01-02 15:04"}}</p>
</div>
{{else}}
<p>还没有文章，快来写第一篇吧！</p>
{{end}}
{{end}}
```

`templates/post.html`：

```html
{{template "base.html" .}}
{{define "content"}}
<article>
    <h1>{{.Post.Title}}</h1>
    <p class="meta">{{.Post.Username}} · {{.Post.CreatedAt.Format "2006-01-02 15:04"}}</p>
    <div>{{.Post.Content}}</div>

    {{if and .User (eq .User.ID .Post.UserID)}}
    <div class="actions">
        <a href="/posts/{{.Post.ID}}/edit">编辑</a>
        <form action="/api/posts/{{.Post.ID}}/delete" method="POST" style="display:inline">
            <button type="submit" onclick="return confirm('确认删除？')">删除</button>
        </form>
    </div>
    {{end}}
</article>

<hr>
<h3>评论</h3>
{{range .Comments}}
<div class="comment">
    <strong>{{.Username}}</strong> <span class="meta">{{.CreatedAt.Format "2006-01-02 15:04"}}</span>
    <p>{{.Content}}</p>
</div>
{{else}}
<p>暂无评论</p>
{{end}}

{{if .User}}
<h3>发表评论</h3>
<form action="/api/posts/{{.Post.ID}}/comments" method="POST">
    <textarea name="content" rows="3" placeholder="说点什么..." required></textarea>
    <button type="submit">提交评论</button>
</form>
{{end}}
{{end}}
```

`templates/create.html`：

```html
{{template "base.html" .}}
{{define "content"}}
<h1>写文章</h1>
{{if .Error}}<p class="error">{{.Error}}</p>{{end}}
<form action="/api/posts" method="POST">
    <input type="text" name="title" placeholder="标题" required>
    <textarea name="content" rows="10" placeholder="内容" required></textarea>
    <button type="submit">发布</button>
</form>
{{end}}
```

`templates/edit.html`：

```html
{{template "base.html" .}}
{{define "content"}}
<h1>编辑文章</h1>
{{if .Error}}<p class="error">{{.Error}}</p>{{end}}
<form action="/api/posts/{{.Post.ID}}" method="POST">
    <input type="hidden" name="_method" value="PUT">
    <input type="text" name="title" value="{{.Post.Title}}" required>
    <textarea name="content" rows="10" required>{{.Post.Content}}</textarea>
    <button type="submit">保存</button>
</form>
{{end}}
```

---

## Step 6: 评论功能

**做什么**：评论的创建和删除

**为什么**：评论让博客有互动能力，练习外键关联操作。

### 6.1 评论 Repository

`internal/repository/comment.go`：

```go
package repository

import (
	"database/sql"
	"github.com/yincharm/go-learn/internal/model"
)

type CommentRepo struct {
	db *sql.DB
}

func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

func (r *CommentRepo) ListByPostID(postID int) ([]model.Comment, error) {
	rows, err := r.db.Query(
		"SELECT c.id, c.content, c.post_id, c.user_id, u.username, c.created_at "+
			"FROM comments c JOIN users u ON c.user_id = u.id "+
			"WHERE c.post_id = ? ORDER BY c.created_at", postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var c model.Comment
		if err := rows.Scan(&c.ID, &c.Content, &c.PostID, &c.UserID, &c.Username, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

func (r *CommentRepo) Create(content string, postID, userID int) (*model.Comment, error) {
	result, err := r.db.Exec(
		"INSERT INTO comments (content, post_id, user_id) VALUES (?, ?, ?)",
		content, postID, userID,
	)
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	var c model.Comment
	err = r.db.QueryRow(
		"SELECT id, content, post_id, user_id, created_at FROM comments WHERE id = ?", id,
	).Scan(&c.ID, &c.Content, &c.PostID, &c.UserID, &c.CreatedAt)
	if err != nil {
		return nil, err
	}

	var username string
	r.db.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	c.Username = username

	return &c, nil
}

func (r *CommentRepo) FindByID(id int) (*model.Comment, error) {
	var c model.Comment
	err := r.db.QueryRow(
		"SELECT id, content, post_id, user_id FROM comments WHERE id = ?", id,
	).Scan(&c.ID, &c.Content, &c.PostID, &c.UserID)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CommentRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM comments WHERE id = ?", id)
	return err
}
```

### 6.2 评论 Service

`internal/service/comment.go`：

```go
package service

import (
	"errors"
	"github.com/yincharm/go-learn/internal/model"
	"github.com/yincharm/go-learn/internal/repository"
)

type CommentService struct {
	repo *repository.CommentRepo
}

func NewCommentService(repo *repository.CommentRepo) *CommentService {
	return &CommentService{repo: repo}
}

func (s *CommentService) ListByPostID(postID int) ([]model.Comment, error) {
	return s.repo.ListByPostID(postID)
}

func (s *CommentService) Create(content string, postID, userID int) (*model.Comment, error) {
	return s.repo.Create(content, postID, userID)
}

func (s *CommentService) Delete(id, userID int) error {
	comment, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if comment.UserID != userID {
		return errors.New("unauthorized")
	}
	return s.repo.Delete(id)
}
```

### 6.3 评论 Handler

`internal/handler/comment.go`：

```go
package handler

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
	"github.com/yincharm/go-learn/internal/service"
)

type CommentHandler struct {
	commentService *service.CommentService
	postService    *service.PostService
}

func NewCommentHandler(cs *service.CommentService, ps *service.PostService) *CommentHandler {
	return &CommentHandler{commentService: cs, postService: ps}
}

func (h *CommentHandler) Create(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	content := c.PostForm("content")

	_, err := h.commentService.Create(content, postID, userID)
	if err != nil {
		c.HTML(http.StatusBadRequest, "post.html", gin.H{"Error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(postID))
}

func (h *CommentHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	if err := h.commentService.Delete(id, userID); err != nil {
		c.HTML(http.StatusForbidden, "post.html", gin.H{"Error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/")
}

// --- API methods ---

func (h *CommentHandler) APICreate(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	var input struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	comment, err := h.commentService.Create(input.Content, postID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, comment)
}

func (h *CommentHandler) APIDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	if err := h.commentService.Delete(id, userID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
```

---

## Step 7: 路由组装

**做什么**：创建 `router.go`，精简 `main.go` 为纯组装逻辑

**为什么**：把路由定义从 main.go 抽出来，让入口只负责"连接各部分"。这是依赖注入的思想。

### 7.1 路由定义

`internal/router/router.go`：

```go
package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/handler"
	"github.com/yincharm/go-learn/internal/middleware"
	"github.com/yincharm/go-learn/internal/service"
)

func Setup(
	r *gin.Engine,
	us *service.UserService,
	ps *service.PostService,
	cs *service.CommentService,
	store *sessions.CookieStore,
) {
	authHandler := handler.NewAuthHandler(us, store)
	postHandler := handler.NewPostHandler(ps, cs)
	commentHandler := handler.NewCommentHandler(cs, ps)

	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")
	r.Use(middleware.SetUser(store, us))

	// 页面路由
	r.GET("/", postHandler.Index)
	r.GET("/posts/new", middleware.AuthRequired(store, us), postHandler.New)
	r.GET("/posts/:id", postHandler.Show)
	r.GET("/posts/:id/edit", middleware.AuthRequired(store, us), postHandler.Edit)
	r.GET("/login", authHandler.ShowLogin)
	r.GET("/register", authHandler.ShowRegister)

	// 表单提交路由
	r.POST("/api/register", authHandler.Register)
	r.POST("/api/login", authHandler.Login)
	r.POST("/api/logout", middleware.AuthRequired(store, us), authHandler.Logout)
	r.POST("/api/posts", middleware.AuthRequired(store, us), postHandler.Create)
	r.POST("/api/posts/:id", middleware.AuthRequired(store, us), postHandler.Update)
	r.POST("/api/posts/:id/delete", middleware.AuthRequired(store, us), postHandler.Delete)
	r.POST("/api/posts/:id/comments", middleware.AuthRequired(store, us), commentHandler.Create)
	r.POST("/api/comments/:id/delete", middleware.AuthRequired(store, us), commentHandler.Delete)

	// JSON API 路由
	api := r.Group("/api")
	{
		api.GET("/posts", postHandler.APIList)
		api.GET("/posts/:id", postHandler.APIShow)
		api.POST("/posts", middleware.AuthRequired(store, us), postHandler.APICreate)
		api.PUT("/posts/:id", middleware.AuthRequired(store, us), postHandler.APIUpdate)
		api.DELETE("/posts/:id", middleware.AuthRequired(store, us), postHandler.APIDelete)
		api.POST("/posts/:id/comments", middleware.AuthRequired(store, us), commentHandler.APICreate)
		api.DELETE("/comments/:id", middleware.AuthRequired(store, us), commentHandler.APIDelete)
		api.POST("/logout", middleware.AuthRequired(store, us), authHandler.Logout)
	}
}
```

### 7.2 精简 main.go

`cmd/server/main.go`：

```go
package main

import (
	"log"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/config"
	"github.com/yincharm/go-learn/internal/repository"
	"github.com/yincharm/go-learn/internal/router"
	"github.com/yincharm/go-learn/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := repository.ConnectDB(cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := repository.RunMigrations(db); err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepo(db)
	postRepo := repository.NewPostRepo(db)
	commentRepo := repository.NewCommentRepo(db)

	userService := service.NewUserService(userRepo)
	postService := service.NewPostService(postRepo)
	commentService := service.NewCommentService(commentRepo)

	store := sessions.NewCookieStore([]byte(cfg.SessionKey))

	r := gin.Default()
	router.Setup(r, userService, postService, commentService, store)

	log.Printf("Starting server on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
```

**关键点**：main 变成纯组装逻辑：配置 → DB → Repo → Service → 路由 → 启动

### 7.3 验证

```bash
go mod tidy
go run cmd/server/main.go
```

浏览器测试完整流程：注册 → 登录 → 创建文章 → 添加评论 → 编辑 → 删除

---

## Step 8: API 端点 (JSON)

**说明**：已在 Step 5、6 的 handler 中实现 API 方法，Step 7 的 `/api` 路由组中注册。无需额外代码。

**验证**：

```bash
curl http://localhost:8080/api/posts
curl http://localhost:8080/api/posts/1
```

---

## Step 9: Dockerfile (多阶段构建)

**做什么**：创建 Dockerfile，用多阶段构建生成最小镜像

**为什么**：多阶段构建让最终镜像只包含二进制和必要文件，镜像从 ~1GB 缩小到 ~20MB。

`Dockerfile`：

```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /blog ./cmd/server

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

**关键点**：
- `go mod download` 先于 `COPY . .`，利用 Docker 缓存
- `CGO_ENABLED=0` 生成纯静态二进制，Alpine 上可直接运行
- 只 COPY 必要文件：二进制、模板、静态资源、迁移脚本

**验证**：`docker build -t blog . && docker run --env-file .env -e DB_HOST=host.docker.internal -p 8080:8080 blog`

---

## Step 10: Docker Compose 全栈部署

**做什么**：一键启动 MySQL + App + Nginx 三个容器

**为什么**：Compose 声明式定义所有服务，一条命令启动整个技术栈。

### 10.1 docker-compose.yml

```yaml
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_USER: ${DB_USER}
      MYSQL_PASSWORD: ${DB_PASSWORD}
      MYSQL_DATABASE: ${DB_NAME}
      MYSQL_ROOT_PASSWORD: ${DB_PASSWORD}
    volumes:
      - mysqldata:/var/lib/mysql
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 5s
      timeout: 5s
      retries: 10
    ports:
      - "3306:3306"

  app:
    build: .
    environment:
      DB_HOST: mysql
      DB_PORT: 3306
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: ${DB_NAME}
      PORT: 8080
      SESSION_KEY: ${SESSION_KEY}
    depends_on:
      mysql:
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
  mysqldata:
```

**关键点**：
- `healthcheck` + `depends_on.condition: service_healthy`：MySQL 就绪后才启动 app
- `DB_HOST: mysql`：Compose 内部 DNS，服务名就是主机名
- `MYSQL_ROOT_PASSWORD`：MySQL 容器必须设置

### 10.2 Nginx 配置

`nginx/nginx.conf`：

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

### 10.3 创建 .env

```bash
cp .env.example .env
# 编辑 .env，将 SESSION_KEY 改为随机字符串
```

### 10.4 验证

```bash
docker compose up --build
```

浏览器访问 `http://localhost`，完成验证清单：

- [ ] 注册新用户
- [ ] 登录成功
- [ ] 创建文章
- [ ] 查看文章详情
- [ ] 添加评论
- [ ] 编辑自己的文章
- [ ] 删除自己的文章
- [ ] `curl localhost:8080/api/posts` 返回 JSON
- [ ] 重启容器后数据仍在

---

## MySQL vs PostgreSQL 速查

| 差异点 | PostgreSQL | MySQL |
|--------|-----------|-------|
| Go 驱动 | `lib/pq` | `go-sql-driver/mysql` |
| 占位符 | `$1, $2, $3` | `?, ?, ?` |
| 自增主键 | `SERIAL` | `INT AUTO_INCREMENT` |
| INSERT 获取 ID | `RETURNING id` | `result.LastInsertId()` |
| 时间类型 | `TIMESTAMP` | `DATETIME` |
| 自动更新时间 | 手动 `SET updated_at` | `ON UPDATE CURRENT_TIMESTAMP` |
| DSN 格式 | `postgres://user:pass@host:port/db` | `user:pass@tcp(host:port)/db?parseTime=true` |
| Docker 镜像 | `postgres:16-alpine` | `mysql:8.0` |
| 默认端口 | 5432 | 3306 |
