# AI 驱动 Kubernetes 资源巡检平台

> 以 Vibe Coding（AI 原生研发流程）为方法论落地的实战项目。

## 一句话定位

多集群 Kubernetes 资源巡检平台：定时检查 CPU / 内存 / Pod 异常，异常告警，AI 生成巡检报告。

## 技术栈

| 层 | 技术 |
|:---|:---|
| 后端 | Go + Gin + GORM + PostgreSQL |
| 前端 | Vue 3 + Element Plus + Pinia + Vite |
| 部署 | Docker Compose |
| K8s | client-go（支持真实 kubeconfig；本地可用 `K8S_FORCE_STUB=1`） |

## 快速开始

```bash
cp .env.example .env
docker compose up -d --build
```

- 前端：http://localhost
- 后端 API：http://localhost:8080/api/v1/health
- 默认账号：`admin` / `admin123`

### 本地开发

```bash
cd backend && go run ./cmd/server
cd frontend && npm install && npm run dev
```

- 落地页：http://localhost:5173/
- 登录：http://localhost:5173/login （admin / admin123）
- 控制台：http://localhost:5173/app/dashboard

前端视觉由 **UI/UX Pro Max** 设计系统驱动（`.cursor/skills/` + `design-system/k8s-inspection-platform/`）。

## 目录结构

```text
k8s-inspection-platform/
├── docs/           # PRD、架构、Prompt 规范、开发说明
├── backend/        # Go API + 巡检引擎
├── frontend/       # Vue3 管理界面
└── docker-compose.yml
```

## 当前进度

- [x] 第一阶段 · AI 需求工程：PRD、功能结构图、AI Prompt 规范
- [x] 第二阶段 · AI 辅助架构设计与编码：架构文档、前后端骨架、核心 API、巡检闭环
- [x] 第三阶段 · AI 测试与质量治理：单元/集成测试、质量门禁、CI、测试报告
- [x] 第四阶段 · AI 研发规范沉淀：研发规范、流程图、效率报告、汇报摘要

## 文档索引

| 文档 | 说明 |
|:---|:---|
| [docs/prd.md](docs/prd.md) | 产品需求说明书 |
| [docs/architecture.md](docs/architecture.md) | 系统架构、ER、API |
| [docs/development.md](docs/development.md) | 本地开发与联调 |
| [docs/ai-prompt-guideline.md](docs/ai-prompt-guideline.md) | AI Prompt 规范 |
| [docs/ai-coding-guideline.md](docs/ai-coding-guideline.md) | AI 编码规范 |
| [docs/ai-testing-report.md](docs/ai-testing-report.md) | AI 测试实践报告 |
| [docs/ai-rd-standards.md](docs/ai-rd-standards.md) | **AI 研发规范（最终版）** |
| [docs/ai-rd-workflow.md](docs/ai-rd-workflow.md) | AI 研发流程图 |
| [docs/efficiency-analysis-report.md](docs/efficiency-analysis-report.md) | 效率分析报告 |
| [docs/practice-summary-report.md](docs/practice-summary-report.md) | 领导汇报摘要 |
| [AGENTS.md](AGENTS.md) | AI Agent 操作手册 |

## 验证命令

```bash
cd backend && go build ./... && go test ./...
cd frontend && npm run build
```

一键质量门禁：

```powershell
# Windows
powershell -ExecutionPolicy Bypass -File scripts/verify.ps1
```

```bash
# Git Bash / WSL / Linux
make verify
```
