# AGENTS.md — AI Agent 操作手册

> 本文件定义 AI Agent 在本项目中的操作边界、验证命令与禁止事项，确保 AI 行为可控、可复现。所有 AI 协同开发必须先读本文件与 `README.md`。

---

## 1. 项目背景与目标

- 项目：AI 驱动 Kubernetes 资源巡检平台。
- 方法论：Vibe Coding（AI 原生研发流程），强调规划驱动、上下文固定、质量门禁。
- 交付物：可运行项目 + AI 研发规范 + 效率量化报告。

## 2. 人机分工

- **人负责**：定义目标、设定约束、做最终判断、设计验收门禁。
- **AI 负责**：读取上下文、拆解任务、修改文件、运行命令、沉淀证据。
- **机器门禁负责**：用测试、lint、schema、CI 拦截幻觉、糊弄与越界。

## 3. 允许的操作

- 读取、修改 `docs/`、`backend/`、`frontend/` 下的文档与代码。
- 新增功能模块、测试用例、脚本。
- 提交符合规范的 commit。

## 4. 禁止的操作

- 在代码中硬编码密钥、Token、集群 kubeconfig 等敏感凭证。
- 未经确认的大范围重构或删除已有测试。
- 修改 `.env`（真实配置）、`LICENSE`。
- 顺手改动与当前任务无关的文件。

## 5. 敏感区域（禁止自动修改）

- `.env`（真实环境变量，只允许改 `.env.example`）
- 任何 kubeconfig / 证书 / 密钥文件

## 6. 默认开发流程

1. 明确目标：写清做什么、不做什么、成功标准。
2. 读取上下文：`README.md`、`AGENTS.md`、`docs/`、相关代码。
3. 制定计划：拆成可验证的小步骤，必要时先给人确认。
4. 执行修改：最小影响面，不顺手重构。
5. 运行门禁：跑对应 lint / test。
6. 检查差异：`git diff` 确认无临时文件、无敏感信息。
7. 控制版本：语义清晰的 commit。
8. 同步文档：目录 / 命令 / 配置变化必须同步 `README.md` 与本文件。

## 7. 验证命令（质量门禁）

| 目的 | 命令 |
|:---|:---|
| 后端编译 | `cd backend && go build ./...` |
| 后端测试 | `cd backend && go test ./... -count=1` |
| 后端覆盖率 | `cd backend && go test ./... -coverprofile=coverage.out` |
| 前端构建 | `cd frontend && npm run build` |
| 前端开发 | `cd frontend && npm run dev` |
| 一键门禁(Win) | `powershell -ExecutionPolicy Bypass -File scripts/verify.ps1` |
| 一键门禁(*nix) | `make verify` |
| 一键启动 | `docker compose up -d --build` |
| 健康检查 | `curl http://localhost:8080/api/v1/health` |

**提交前硬门禁**：`go test ./...` 全绿 + `npm run build` 通过。测试使用隔离 SQLite（`internal/testutil`），不依赖外部数据库。CI 见 `.github/workflows/ci.yml`。

## 8. Commit 规范

遵循简化 Conventional Commits：

```text
feat|fix|docs|chore|refactor|test: scope - summary
```

示例：

- `docs: prd - 补充告警中心需求`
- `feat: backend - 集群接入 API`
- `test: backend - 巡检规则单元测试`

## 9. 提交前清单

- [ ] 对应 lint / test 通过
- [ ] 更新相关文档（README / AGENTS）
- [ ] 不携带临时文件或密钥
- [ ] `git diff` 已人工确认

## 10. 文档同步强制规则

任何功能 / 命令 / 配置 / 目录 / 工作流变化，必须同步更新 `README.md` 与 `AGENTS.md`。不确定的内容用 `TODO` 标注，不允许猜测。

## 11. 四阶段规范文档

团队推广与汇报请优先阅读：

- [docs/ai-rd-standards.md](docs/ai-rd-standards.md) — 研发规范最终版
- [docs/ai-rd-workflow.md](docs/ai-rd-workflow.md) — 流程图
- [docs/efficiency-analysis-report.md](docs/efficiency-analysis-report.md) — 效率分析
- [docs/practice-summary-report.md](docs/practice-summary-report.md) — 汇报摘要
