# 系统架构设计 — AI 驱动 Kubernetes 资源巡检平台

> 第二阶段 · AI 辅助架构设计与编码产出。包含系统架构、ER 图、API 接口定义与表结构。

| 项目 | 内容 |
|:---|:---|
| 版本 | v1.0 |
| 状态 | 已实现骨架，业务逻辑持续迭代 |
| 关联 | [PRD](prd.md)、[功能结构图](functional-structure.md)、[开发说明](development.md) |

---

## 1. 系统架构总览

```mermaid
graph TB
  subgraph Client[客户端]
    WEB[Vue3 + Element Plus]
  end

  subgraph Gateway[接入层]
    NGINX[Nginx / Vite Dev Proxy]
  end

  subgraph Backend[后端 Go + Gin]
    AUTH[JWT 鉴权中间件]
    RBAC[RBAC 权限中间件]
    API[REST API 路由]
    SVC[业务服务层]
    SCHED[Cron 调度器]
    INSP[巡检引擎]
    ALERT[告警服务]
    RPT[报告服务 AI/模板]
  end

  subgraph Data[数据与外部]
    PG[(PostgreSQL)]
    K8S[K8s API client-go]
    NOTIFY[Webhook / 邮件]
    LLM[大模型 API]
  end

  WEB --> NGINX --> AUTH --> RBAC --> API
  API --> SVC
  SVC --> PG
  SCHED --> INSP
  INSP --> K8S
  INSP --> PG
  SVC --> ALERT --> NOTIFY
  SVC --> RPT --> LLM
  RPT --> PG
```

### 1.1 分层职责

| 层 | 目录 | 职责 |
|:---|:---|:---|
| API | `internal/api` | 路由、参数校验、响应封装，不写业务逻辑 |
| Service | `internal/service` | 业务编排：巡检、告警、报告、权限 |
| Repository | `internal/repository` | 数据库 CRUD，隔离 GORM |
| Model | `internal/model` | 实体、DTO、枚举 |
| K8s | `internal/k8s` | client-go 封装，只读巡检 |
| Middleware | `internal/middleware` | JWT、RBAC、日志、CORS |
| Config | `internal/config` | 环境变量加载 |

---

## 2. ER 图（概念模型）

```mermaid
erDiagram
  users ||--o{ user_roles : has
  roles ||--o{ user_roles : has
  roles {
    bigint id PK
    string name
    string permissions_json
  }
  users {
    bigint id PK
    string username UK
    string password_hash
    string status
  }
  clusters ||--o{ tasks : runs_on
  clusters {
    bigint id PK
    string name
    string kubeconfig_path
    string status
    string k8s_version
    int node_count
  }
  rules ||--o{ task_rules : used_by
  tasks ||--o{ task_rules : uses
  tasks ||--o{ inspections : produces
  rules {
    bigint id PK
    string rule_type
    float threshold
    string scope
    bool enabled
  }
  tasks {
    bigint id PK
    bigint cluster_id FK
    string schedule_type
    string cron_expr
    string status
  }
  inspections ||--o{ inspection_details : contains
  inspections ||--o{ alerts : triggers
  inspections ||--o| reports : generates
  inspections {
    bigint id PK
    bigint task_id FK
    string status
    int anomaly_count
    timestamp started_at
  }
  alerts {
    bigint id PK
    bigint inspection_id FK
    string level
    string status
    text content
  }
  reports {
    bigint id PK
    bigint inspection_id FK
    text content_md
    string source
  }
```

---

## 3. 数据库表结构（PostgreSQL）

完整 DDL 见 `backend/migrations/001_init.sql`。核心表：

| 表名 | 说明 |
|:---|:---|
| `users` | 用户账号 |
| `roles` | 角色与权限点 JSON |
| `user_roles` | 用户-角色关联 |
| `clusters` | 接入的 K8s 集群 |
| `rules` | 巡检规则 |
| `tasks` | 巡检任务 |
| `task_rules` | 任务-规则多对多 |
| `inspections` | 巡检执行记录 |
| `inspection_details` | 巡检明细项 |
| `alerts` | 告警记录 |
| `reports` | 巡检报告 |

---

## 4. API 接口定义

统一前缀：`/api/v1`。统一响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

错误时 `code != 0`，HTTP 状态码与业务码对应（401/403/404/500）。

### 4.1 认证

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| POST | `/auth/login` | 登录，返回 JWT | 公开 |
| GET | `/auth/me` | 当前用户信息 | 已登录 |

### 4.2 用户与角色（RBAC）

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| GET | `/users` | 用户列表 | `user:read` |
| POST | `/users` | 创建用户 | `user:write` |
| PUT | `/users/:id` | 更新用户 | `user:write` |
| DELETE | `/users/:id` | 删除用户 | `user:write` |
| GET | `/roles` | 角色列表 | `role:read` |
| POST | `/roles` | 创建角色 | `role:write` |

### 4.3 集群管理

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| GET | `/clusters` | 集群列表 | `cluster:read` |
| POST | `/clusters` | 接入集群（上传 kubeconfig） | `cluster:write` |
| GET | `/clusters/:id` | 集群详情 | `cluster:read` |
| PUT | `/clusters/:id` | 更新集群 | `cluster:write` |
| DELETE | `/clusters/:id` | 删除集群 | `cluster:write` |
| GET | `/clusters/:id/nodes` | 节点列表 | `cluster:read` |
| GET | `/clusters/:id/namespaces` | 命名空间与 Pod 概览 | `cluster:read` |
| POST | `/clusters/:id/test` | 测试连通性 | `cluster:read` |

### 4.4 巡检规则

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| GET | `/rules` | 规则列表 | `rule:read` |
| POST | `/rules` | 创建规则 | `rule:write` |
| PUT | `/rules/:id` | 更新规则（含阈值） | `rule:write` |
| PATCH | `/rules/:id/status` | 启用/停用 | `rule:write` |

### 4.5 巡检任务

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| GET | `/tasks` | 任务列表 | `task:read` |
| POST | `/tasks` | 创建任务 | `task:write` |
| PUT | `/tasks/:id` | 更新任务 | `task:write` |
| DELETE | `/tasks/:id` | 删除任务 | `task:write` |
| POST | `/tasks/:id/run` | 立即执行 | `task:execute` |
| PATCH | `/tasks/:id/status` | 暂停/恢复 | `task:write` |
| GET | `/tasks/:id/inspections` | 执行历史 | `task:read` |

### 4.6 告警中心

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| GET | `/alerts` | 告警列表（支持筛选） | `alert:read` |
| GET | `/alerts/:id` | 告警详情 | `alert:read` |
| PATCH | `/alerts/:id/status` | 确认/关闭 | `alert:write` |

### 4.7 Dashboard

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| GET | `/dashboard/summary` | 总览卡片 | `dashboard:read` |
| GET | `/dashboard/resource-usage` | 资源使用统计 | `dashboard:read` |
| GET | `/dashboard/inspection-trend` | 巡检趋势 | `dashboard:read` |
| GET | `/dashboard/alert-distribution` | 告警分布 | `dashboard:read` |

### 4.8 巡检报告

| 方法 | 路径 | 说明 | 权限 |
|:---|:---|:---|:---|
| GET | `/reports` | 报告列表 | `report:read` |
| GET | `/reports/:id` | 报告详情 | `report:read` |
| POST | `/reports/generate` | 基于巡检记录生成报告 | `report:write` |
| GET | `/reports/:id/export` | 导出 Markdown | `report:read` |

### 4.9 健康检查

| 方法 | 路径 | 说明 |
|:---|:---|:---|
| GET | `/health` | 服务与数据库连通性 |

---

## 5. 权限点定义

内置角色权限映射（存于 `roles.permissions_json`）：

| 角色 | 权限点 |
|:---|:---|
| admin | `*`（全部） |
| operator | `cluster:*`, `rule:*`, `task:*`, `alert:*`, `dashboard:read`, `report:*` |
| viewer | `cluster:read`, `alert:read`, `dashboard:read`, `report:read`, `task:read` |

权限点格式：`模块:操作`，操作含 `read` / `write` / `execute` / `*`。

---

## 6. 巡检引擎流程

```mermaid
sequenceDiagram
  participant Cron as 调度器
  participant Task as 任务服务
  participant Insp as 巡检引擎
  participant K8s as client-go
  participant DB as PostgreSQL
  participant Alert as 告警服务

  Cron->>Task: 触发到期任务
  Task->>Insp: RunInspection(taskID)
  Insp->>K8s: 拉取节点/Pod指标
  K8s-->>Insp: 指标数据
  Insp->>Insp: 按规则阈值判定
  Insp->>DB: 写入 inspection + details
  alt 存在异常
    Insp->>Alert: CreateAlerts
    Alert->>DB: 写入 alerts
    Alert->>Alert: Webhook 通知
  end
```

---

## 7. 技术决策记录

| 决策 | 选择 | 理由 |
|:---|:---|:---|
| ORM | GORM | Go 生态成熟，迁移方便 |
| 鉴权 | JWT + RBAC 中间件 | 无状态，前后端分离友好 |
| 调度 | robfig/cron | 轻量，满足 Cron 表达式 |
| K8s | client-go | 官方 SDK，只读 List/Get |
| 前端路由守卫 | Vue Router + Pinia | 菜单与接口双端校验 |
| AI 报告 | HTTP 调用大模型 API | 失败降级模板报告 |

---

## 8. 部署架构（Docker Compose）

```text
┌─────────────┐     ┌─────────────┐     ┌──────────────┐
│  frontend   │────>│   backend   │────>│  PostgreSQL  │
│  :80/5173   │     │   :8080     │     │   :5432      │
└─────────────┘     └─────────────┘     └──────────────┘
                           │
                    kubeconfig 卷挂载
                    data/kubeconfigs/
```

详见根目录 `docker-compose.yml` 与各服务 `Dockerfile`。
