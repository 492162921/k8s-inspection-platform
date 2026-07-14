# AI 测试实践报告

> 第三阶段 · AI 测试与质量治理产出

| 项目 | 内容 |
|:---|:---|
| 版本 | v1.0 |
| 测试日期 | 2026-07-13 |
| 被测系统 | AI 驱动 Kubernetes 资源巡检平台 |
| 方法论 | Vibe Coding：AI 生成测试 + 人工断言复核 + 机器门禁 |

---

## 1. 测试目标

| 目标 | 说明 |
|:---|:---|
| 验证核心闭环 | 登录 → 集群 → 任务 → 巡检 → 告警 → 报告 |
| 建立质量门禁 | `go test` + 前端 build + CI 流水线 |
| 异常模拟 | stub 数据触发 CPU 超阈值、Pod 重启等异常 |
| 可复现 | 测试使用隔离 SQLite，不依赖外部 PostgreSQL |

---

## 2. 测试策略

```text
单元测试（service / middleware）
  → 集成测试（API httptest 全链路）
  → 构建门禁（frontend build）
  → CI 自动执行（GitHub Actions）
```

### 人机分工

| 角色 | 职责 |
|:---|:---|
| AI | 生成测试用例骨架、边界场景、异常模拟 |
| 人 | 复核断言是否覆盖真实业务、调整阈值与验收标准 |
| 机器 | `go test` / `npm run build` / CI 拦截失败 |

---

## 3. 测试用例清单

### 3.1 单元测试

| 模块 | 用例 | 验证点 |
|:---|:---|:---|
| middleware | `TestHasPermissionWildcard` | `*` 权限 |
| middleware | `TestHasPermissionModuleStar` | `cluster:*` 匹配 |
| middleware | `TestSignAndParseToken` | JWT 签发 |
| service | `TestAuthLoginSuccess` | 正确密码登录 |
| service | `TestAuthLoginWrongPassword` | 错误密码 401 |
| service | `TestInspectionRunDetectsAnomalies` | stub 异常检测 + 告警生成 |
| service | `TestReportGenerateTemplate` | 模板报告降级 |
| service | `TestRuleThresholdUpdate` | 规则阈值修改 |
| service | `TestMergePermissions` | 权限合并 |

### 3.2 API 集成测试

| 用例 | 验证点 |
|:---|:---|
| `TestHealth` | 健康检查 200 |
| `TestLoginInvalid` | 错误凭证 401 |
| `TestLoginAndMe` | 登录 + 获取当前用户 |
| `TestRBACForbiddenWithoutToken` | 无 Token 403/401 |
| `TestE2E_InspectionPipeline` | **全链路闭环** |

### 3.3 异常模拟场景（E2E 覆盖）

| 场景 | stub 数据 | 预期 |
|:---|:---|:---|
| 节点 CPU 超阈值 | node-2 CPU 88% | 触发 `node_cpu` 告警 |
| Pod 重启过多 | api-xyz restarts=3 | 触发 `pod_restart` 告警（阈值默认 3，边界） |

---

## 4. 执行方式

### 本地（Windows）

```powershell
# 一键门禁
powershell -ExecutionPolicy Bypass -File scripts/verify.ps1

# 或分步
cd backend
go test ./... -count=1 -coverprofile=coverage.out
go tool cover -func=coverage.out

cd ../frontend
npm run build
```

### Makefile（Git Bash / WSL）

```bash
make verify
```

---

## 5. 测试结果摘要

> 2026-07-13 实际运行 `go test ./... -count=1 -coverprofile=coverage.out` 结果。

| 包 | 结果 | 语句覆盖率 |
|:---|:---|:---|
| `internal/api`（集成测试） | ok | 97.7% |
| `internal/service` | ok | 57.3% |
| `internal/middleware` | ok | 23.9% |

| 指标 | 结果 |
|:---|:---|
| 后端测试用例数 | 15 |
| 后端测试通过率 | 100% |
| 前端构建 | `npm run build` 通过 |
| CI | push/PR 自动执行 |

说明：`middleware` 覆盖率偏低是因为 `JWTAuth` / `RequirePermission` 的 Gin 中间件分支主要在 API 集成测试中被间接覆盖；核心权限判定函数 `HasPermission` 已有直接单测。

---

## 6. AI 辅助测试效率分析

| 工作项 | 传统手工 | AI 辅助 | 说明 |
|:---|:---|:---|:---|
| 单元测试骨架 | 2–4 小时 | 20–30 分钟 | AI 生成表驱动用例，人审断言 |
| API 集成测试 | 4–8 小时 | 1 小时 | AI 生成 httptest 流程，人补边界 |
| 异常场景设计 | 1–2 小时 | 15 分钟 | 对照 PRD 由 AI 列出矩阵 |
| CI 配置 | 1–2 小时 | 20 分钟 | 模板化 YAML |

**核心洞察**：AI 擅长生成重复性测试代码与场景矩阵；**断言与验收标准必须人工确认**，否则可能「测了但没测对」。

---

## 7. 发现的问题与修复

| 问题 | 严重度 | 处理 |
|:---|:---|:---|
| 本地无 PostgreSQL 导致无法启动 | 高 | 增加 SQLite 开发模式 |
| 8080 端口占用 | 中 | 文档说明 + 进程排查 |
| Vite 代理后端未启动返回 500 | 中 | 启动顺序文档化 |
| K8s 为 stub 非真实集群 | 低 | 测试覆盖 stub 逻辑，真实集群列为后续 |

---

## 8. 风险与后续

| 风险 | 对策 |
|:---|:---|
| AI 生成测试遗漏边界 | 维护测试清单，新功能必须补用例 |
| stub 与真实 K8s 行为差异 | 接入 client-go 后增加集成测试环境 |
| 无 E2E 浏览器测试 | 第四阶段可考虑 Playwright |

---

## 9. 验收结论

- [x] 核心巡检闭环有自动化测试覆盖
- [x] RBAC / 登录有测试覆盖
- [x] 质量门禁脚本可一键执行
- [x] CI 配置就绪
- [ ] 真实 K8s 环境测试（后续）
- [ ] 性能压测（后续）

**结论**：第三阶段目标「建立 AI 代码质量管控体系」一期达成，可作为团队 Vibe Coding 测试规范样板。
