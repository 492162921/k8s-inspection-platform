# 后端（Go + Gin）

## 启动

```bash
go run ./cmd/server
```

依赖 PostgreSQL，环境变量见根目录 `.env.example`。

## 分层

- `internal/api` — 路由与 Handler
- `internal/service` — 业务逻辑（巡检、告警、报告）
- `internal/model` — 实体与 DTO
- `internal/k8s` — K8s 巡检接口（当前 stub，可本地演示）
- `internal/middleware` — JWT、RBAC、CORS

## 默认种子数据

- 用户 `admin` / `admin123`（admin 角色）
- 5 条内置巡检规则
