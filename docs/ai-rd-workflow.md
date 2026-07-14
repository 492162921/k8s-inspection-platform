# AI 研发流程图

> 第四阶段产出。将 Vibe Coding 抽象流程可视化，便于团队理解与汇报。

---

## 1. 全流程总览

```mermaid
flowchart LR
  subgraph P1[第一阶段 需求工程]
    A1[业务目标] --> A2[AI 生成 PRD]
    A2 --> A3[功能结构图]
    A3 --> A4[Prompt 规范]
  end

  subgraph P2[第二阶段 架构与编码]
    B1[架构/ER/API] --> B2[AI 生成骨架]
    B2 --> B3[前后端实现]
    B3 --> B4[编码规范初稿]
  end

  subgraph P3[第三阶段 测试治理]
    C1[AI 生成测试] --> C2[人工审断言]
    C2 --> C3[质量门禁 CI]
    C3 --> C4[测试实践报告]
  end

  subgraph P4[第四阶段 规范沉淀]
    D1[研发规范] --> D2[流程图]
    D2 --> D3[效率分析]
    D3 --> D4[团队推广]
  end

  P1 --> P2 --> P3 --> P4
```

---

## 2. 单次任务人机协同流程

```mermaid
flowchart TD
  START([收到任务]) --> READ[人: 明确目标/边界/验收标准]
  READ --> CTX[AI: 读取 README/AGENTS/PRD/代码]
  CTX --> PLAN[AI: 输出计划与文件清单]
  PLAN --> CONFIRM{人: 确认计划?}
  CONFIRM -->|否| READ
  CONFIRM -->|是| EXEC[AI: 执行修改/写测试]
  EXEC --> GATE[机器: go test / build / CI]
  GATE --> PASS{门禁通过?}
  PASS -->|否| FIX[AI: 根据报错修复]
  FIX --> GATE
  PASS -->|是| REVIEW[人/AI交叉: Code Review]
  REVIEW --> DOC[同步文档 README/AGENTS]
  DOC --> COMMIT[Git Commit]
  COMMIT --> END([完成])
```

---

## 3. 质量门禁卡点

```mermaid
flowchart LR
  CODE[AI 生成代码] --> BUILD[go build]
  BUILD --> TEST[go test]
  TEST --> FE[npm run build]
  FE --> DIFF[git diff 人工确认]
  DIFF --> MERGE[可合并/可演示]

  BUILD -->|失败| BLOCK1[阻断]
  TEST -->|失败| BLOCK2[阻断]
  FE -->|失败| BLOCK3[阻断]
  DIFF -->|含密钥| BLOCK4[阻断]
```

---

## 4. 本项目业务闭环（巡检平台）

```mermaid
sequenceDiagram
  actor User as 运维/管理员
  participant UI as Vue 前端
  participant API as Go API
  participant Insp as 巡检引擎
  participant DB as 数据库
  participant Alert as 告警服务

  User->>UI: 登录
  UI->>API: POST /auth/login
  API-->>UI: JWT

  User->>UI: 接入集群 / 配置规则 / 创建任务
  UI->>API: CRUD 请求
  API->>DB: 持久化

  User->>UI: 立即执行巡检
  UI->>API: POST /tasks/:id/run
  API->>Insp: RunInspection
  Insp->>Insp: 规则判定 stub/K8s 数据
  Insp->>DB: inspection + details
  Insp->>Alert: 生成告警
  Alert-->>UI: 告警列表更新

  User->>UI: 生成报告
  UI->>API: POST /reports/generate
  API->>DB: 模板/AI 报告
  API-->>UI: Markdown 报告
```

---

## 5. 上下文管理（防「AI 失忆」）

```mermaid
flowchart TB
  subgraph 持久上下文
    R[README.md 项目定位]
    A[AGENTS.md 操作边界]
    P[docs/prd.md 需求真相]
    H[docs/architecture.md 架构真相]
  end

  subgraph 会话上下文
    S[当前任务 Prompt 五要素]
    T[git diff / 测试输出]
  end

  持久上下文 --> S
  S --> AI[Cursor / AI Agent]
  AI --> T
  T --> 持久上下文
```

**实践要点**：

- 新会话先贴 `AGENTS.md` + 相关 docs 锚点。
- 长对话漂移时重新投喂上下文，或新开会话。
- 失败经验写入 `AGENTS.md` 或规范文档。

---

## 6. 工具链

| 阶段 | 工具 |
|:---|:---|
| IDE | Cursor |
| 后端 | Go + Gin + GORM |
| 前端 | Vue3 + Element Plus + Vite |
| 数据库 | SQLite（本地）/ PostgreSQL（Docker） |
| 测试 | go test + httptest |
| CI | GitHub Actions |
| 方法论参考 | vibe-coding-cn |

---

## 7. 与四阶段交付物映射

| 阶段 | 流程节点 | 交付物 |
|:---|:---|:---|
| 一 | 需求工程 | PRD、功能结构图、Prompt 规范 |
| 二 | 架构编码 | architecture.md、前后端代码、编码规范 |
| 三 | 测试治理 | 测试用例、verify 脚本、测试报告 |
| 四 | 规范沉淀 | 本流程图、研发规范、效率报告 |
