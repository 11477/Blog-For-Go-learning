# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go 全栈博客系统 — 容器化实战项目。技术栈：Go 1.25 + Gin + MySQL + Docker + Nginx。

用户以**学习容器化部署**为目标，实现过程中需要解释每一步的做法和原因。

## Architecture

分层架构，依赖方向为 handler → service → repository → database：

- `cmd/server/main.go` — 入口，负责组装各层依赖并启动
- `internal/config/` — 从环境变量加载配置，提供 DSN 构造
- `internal/handler/` — HTTP 处理器，同时服务 HTML 页面和 JSON API
- `internal/service/` — 业务逻辑层（密码哈希、权限校验等）
- `internal/repository/` — 数据库操作，使用 `database/sql` + `go-sql-driver/mysql`
- `internal/middleware/` — Cookie 会话认证中间件
- `internal/router/` — 路由定义，页面路由和 `/api` 路由组
- `internal/model/` — User/Post/Comment 结构体
- `templates/` — Go html/template 模板，以 base.html 为布局基础
- `migrations/` — SQL 迁移文件，app 启动时自动执行

## Dependencies

仅 4 个外部依赖：`gin-gonic/gin`、`go-sql-driver/mysql`、`golang.org/x/crypto`(bcrypt)、`gorilla/sessions`。其余用标准库。

## Development Commands

```bash
# 运行（需要先启动 MySQL 并设置 .env）
go run cmd/server/main.go

# 构建
go build -o blog ./cmd/server

# 依赖管理
go mod tidy
```

## Container Workflow

```bash
# 完整栈启动
docker compose up

# 仅构建镜像
docker build -t blog .
```

## Database

MySQL 8.0，3 张表：users、posts、comments。外键 CASCADE 删除，索引在 user_id 和 post_id 上。密码使用 bcrypt 哈希存储。连接含重试逻辑（最多 10 次，间隔 2s）。`?` 占位符，`LastInsertId()` 获取自增 ID，DSN 格式 `user:pass@tcp(host:port)/db?parseTime=true`。

## Key Conventions

- 认证方式：Cookie Session（gorilla/sessions），非 JWT
- 权限控制：文章/评论的编辑和删除仅限作者
- API 和页面共享 handler/service/repository，handler 层区分返回 HTML 还是 JSON
- 环境变量配置，通过 `.env` 文件加载（Compose 场景）或直接设置
- 迁移在应用启动时执行，非独立迁移工具
