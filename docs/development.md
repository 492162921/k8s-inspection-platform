# 开发与协作说明

> 第二阶段产出。面向开发者与 AI Agent 的本地开发、联调与协作约定。

---

## 1. 环境要求

| 工具 | 版本 |
|:---|:---|
| Go | 1.22+ |
| Node.js | 22+ |
| Docker / Docker Compose | 最新稳定版 |
| PostgreSQL | 16（可用 Docker 提供） |

可选：本地 K8s（kind / minikube）用于真实集群巡检联调。

## 2. 本地启动

### 2.1 一键 Docker（推荐）

```bash
cp .env.example .env
docker compose up -d --build
```

- 前端：http://localhost:5173（开发）或 http://localhost（生产镜像）
- 后端 API：http://localhost:8080
- 默认管理员：`admin` / `admin123`（首次启动自动种子数据）

### 2.2 分体开发（热更新，无需 Docker）

本机未安装 Docker 时，后端在 `APP_ENV=dev` 下**默认使用 SQLite**，数据库文件位于 `data/k8s_inspection.db`。

**后端**

```bash
cd backend
go run ./cmd/server
```

**前端**

```bash
cd frontend
npm install
npm run dev
```

前端 Vite 已将 `/api` 代理到 `http://localhost:8080`。

### 2.3 分体开发（PostgreSQL）

已安装 Docker 或本地 PostgreSQL 时，在项目根目录 `.env` 中设置：

```env
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=inspector
DB_PASSWORD=change_me
DB_NAME=k8s_inspection
```

启动数据库：

```bash
docker compose up -d db
```

再启动后端：

```bash
cd backend && go run ./cmd/server
```

## 3. 验证命令

```bash
# 后端
cd backend && go build ./... && go test ./...

# 前端
cd frontend && npm run build

# 健康检查
curl http://localhost:8080/api/v1/health
```

## 4. 数据库迁移

首次启动时后端自动执行 `migrations/001_init.sql`（若表不存在）。手动执行：

```bash
psql -h localhost -U inspector -d k8s_inspection -f backend/migrations/001_init.sql
```

## 5. 目录约定

- 业务变更同步更新 `docs/architecture.md`（API/表结构变化时）。
- 新模块先在 PRD 登记，再改代码。
- kubeconfig 文件仅存 `data/kubeconfigs/`，禁止提交 Git。

## 6. 联调清单

- [ ] 登录获取 JWT
- [ ] 创建/列表集群（无真实集群时可测连通失败分支）
- [ ] 创建规则与任务，立即执行巡检
- [ ] 查看告警与 Dashboard 汇总
- [ ] 生成报告（无 AI Key 时走模板降级）

## 7. 常见问题

| 问题 | 处理 |
|:---|:---|
| 后端连不上数据库 | 确认 `docker compose ps`，检查 `.env` 中 `DB_*` |
| 前端 401 | Token 过期，重新登录 |
| K8s 巡检失败 | 检查 kubeconfig 路径与集群网络可达性 |
| AI 报告为空 | 配置 `AI_API_BASE_URL` 与 `AI_API_KEY`，或确认模板降级 |
