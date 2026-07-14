# AI 研发规范（最终版）

> 第四阶段产出。集大成文档，整合 Prompt、编码、Review、安全、测试、Git 与 AI 使用边界，供团队落地与推广。

| 项目 | 内容 |
|:---|:---|
| 版本 | v1.0（最终版） |
| 适用范围 | Vibe Coding 实战项目及团队推广 |
| 关联文档 | [Prompt 规范](ai-prompt-guideline.md)、[编码规范](ai-coding-guideline.md)、[测试报告](ai-testing-report.md)、[AGENTS.md](../AGENTS.md) |

---

## 1. 总则

### 1.1 定位

本规范不是「让 AI 代替程序员」，而是定义 **人机协同研发** 的可执行标准：

- **人**：定义目标、约束、验收标准，做最终判断。
- **AI**：读取上下文、拆解任务、生成代码/文档/测试，执行可自动化步骤。
- **机器门禁**：用 `go test`、CI、lint、构建脚本拦截不可验证的产出。

### 1.2 核心原则

1. 规划驱动：先 PRD / 架构 / 任务拆解，再编码。
2. 上下文固定：维护 `README.md`、`AGENTS.md`、`docs/` 作为真相源。
3. AI 不能自证正确：重要产出必须测试 + 人工 Review。
4. 规范代码化：能写成测试 / CI 的，不只写在提示词里。
5. 最小改动：一次任务只改相关文件，禁止顺手重构。

---

## 2. Prompt 规范

> 细则见 [ai-prompt-guideline.md](ai-prompt-guideline.md)

### 2.1 五要素模板（强制）

每条开发类 Prompt 必须包含：

| 要素 | 说明 |
|:---|:---|
| 目标 | 一句话可验收的结果 |
| 上下文 | 相关文件、技术栈、目录 |
| 输入/输出 | 数据从哪来、产物形式 |
| 验收标准 | 测试 / 命令 / 页面如何验证 |
| 禁止项 | 不能改什么、不能引入什么 |

### 2.2 执行顺序

```text
复述目标 → 列出涉及文件 → 给出计划 → 人确认 → 再执行修改
```

### 2.3 上下文投喂顺序

1. `AGENTS.md`
2. `README.md`
3. `docs/prd.md` / `docs/architecture.md`
4. 相关代码文件

---

## 3. AI 编码规范

> 细则见 [ai-coding-guideline.md](ai-coding-guideline.md)

### 3.1 分层（后端）

```text
api（路由/校验） → service（业务） → repository/k8s（基础设施）
```

禁止：Handler 写业务逻辑；Service 直接依赖 `gin.Context`。

### 3.2 分层（前端）

```text
views（页面） → api/（请求封装） → store（状态）
```

### 3.3 命名与提交

- 代码符号英文、文档中文。
- Commit：`feat|fix|docs|test: scope - summary`（Conventional Commits 简化版）。

### 3.4 AI 生成代码准入条件

- [ ] `go build ./...` 通过
- [ ] `go test ./...` 通过（新逻辑有对应用例）
- [ ] 无硬编码密钥 / kubeconfig
- [ ] `git diff` 人工确认无无关改动
- [ ] 文档已同步（README / AGENTS / 相关 docs）

---

## 4. Review 规范

### 4.1 人工 Review 清单

| 检查项 | 说明 |
|:---|:---|
| 正确性 | 是否符合 PRD / 架构，逻辑是否正确 |
| 安全 | 无密钥泄露、无 SQL 注入、权限校验完整 |
| 边界 | 空值、错误路径、越权请求 |
| 可维护性 | 分层清晰、命名可读、无重复代码 |
| 可测试性 | 核心逻辑可单测，断言合理 |
| 范围 | 是否混入无关重构或临时文件 |

### 4.2 AI 交叉审计（推荐）

重要模块完成后，**新开会话**，使用 [Prompt 规范 §3.6](ai-prompt-guideline.md) 的审查模板，避免同一上下文自我确认。

### 4.3 Review 结论

- **通过**：可合并 / 可演示。
- **打回**：列出问题 + 严重度（高/中/低）+ 修复建议。
- **阻断**：测试失败、安全项不通过，禁止合并。

---

## 5. 安全规范

| 规则 | 要求 |
|:---|:---|
| 密钥管理 | `.env`、kubeconfig、API Key 不得提交 Git；只维护 `.env.example` |
| 日志 | 禁止打印密码、Token、kubeconfig 全文 |
| 鉴权 | 所有写接口必须 JWT + RBAC；前后端双端校验 |
| Prompt 输入 | 禁止向 AI 粘贴生产密钥、真实 kubeconfig（可脱敏） |
| 依赖 | 新增依赖须说明来源与用途 |

---

## 6. 测试规范

> 实践数据见 [ai-testing-report.md](ai-testing-report.md)

### 6.1 测试分层

| 层级 | 工具 | 何时写 |
|:---|:---|:---|
| 单元测试 | `go test` | service / middleware 核心逻辑 |
| 集成测试 | `httptest` + Gin | API 路由与 RBAC |
| E2E 闭环 | 集成测试串联 | 核心业务流程变更时 |
| 构建门禁 | `npm run build` | 前端每次提交前 |

### 6.2 硬门禁（提交前必跑）

```powershell
# Windows
powershell -ExecutionPolicy Bypass -File scripts/verify.ps1
```

```bash
make verify   # 或
cd backend && go test ./... -count=1
cd frontend && npm run build
```

### 6.3 测试原则

- AI 可生成测试代码，**断言必须人工复核**。
- 新功能无测试不得合并（P0 功能必须有覆盖）。
- 测试使用隔离 SQLite（`internal/testutil`），不依赖外部环境。

---

## 7. Git 协作规范

### 7.1 分支

- `main`：可演示 / 可汇报的稳定版本。
- 功能开发：`feat/模块名` 或直接在 `main` 上小步提交（试点期可简化）。

### 7.2 Commit 消息

```text
<type>: <scope> - <summary>

type: feat | fix | docs | test | chore | refactor
```

示例：

- `feat: backend - 巡检任务立即执行`
- `test: api - E2E 巡检闭环集成测试`
- `docs: standards - AI 研发规范最终版`

### 7.3 提交前清单

- [ ] `go test ./...` 全绿
- [ ] `npm run build` 通过
- [ ] 无 `.env`、密钥、临时文件
- [ ] README / AGENTS 已同步

---

## 8. AI 使用边界

### 8.1 适合 AI 的场景

| 场景 | 说明 |
|:---|:---|
| PRD / 架构文档初稿 | 人审后定稿 |
| CRUD / API / 前端页面骨架 | 配合测试验证 |
| 单元测试 / 集成测试生成 | 人审断言 |
| 重复性配置（Docker、CI） | 模板化生成 |
| Debug 辅助 | 提供日志 + 最小复现 |

### 8.2 不适合完全交给 AI 的场景

| 场景 | 原因 |
|:---|:---|
| 生产密钥 / 权限策略最终决策 | 需人负责 |
| 无测试的「看起来能跑」代码 | 幻觉风险 |
| 大范围无计划重构 | 易失控 |
| 安全敏感逻辑单独审计 | 需交叉 Review |

### 8.3 禁止行为

- 让 AI 直接修改 `.env` 或提交含密钥的文件。
- 让 AI 删除已有测试（除非任务明确要求）。
- 在未读 `AGENTS.md` 的情况下让 AI 改代码。
- 把 AI 口头保证当作完成，不跑验证命令。

---

## 9. 角色与职责（团队推广）

| 传统角色 | AI 时代角色 | 职责 |
|:---|:---|:---|
| 编码执行者 | AI 协同架构师 | 定方案、审设计、控质量 |
| 功能开发者 | 需求与任务编排者 | 写清 Prompt、拆任务、验收 |
| 手工实现 | AI 生成 + 人工治理 | Review + 测试门禁 |
| 单点开发 | 全流程协同 | 需求→设计→开发→测试→文档 |

---

## 10. 文档索引（规范体系）

```text
ai-rd-standards.md      ← 本文件（总规范）
├── ai-prompt-guideline.md
├── ai-coding-guideline.md
├── ai-testing-report.md
├── ai-rd-workflow.md
├── efficiency-analysis-report.md
├── prd.md
├── architecture.md
└── AGENTS.md
```

---

## 11. 版本与维护

- 规范随项目演进更新；任何流程变化须同步本文件与 `AGENTS.md`。
- 新成员 onboarding：先读本规范 → [研发流程图](ai-rd-workflow.md) → 跑通 `scripts/verify.ps1`。
