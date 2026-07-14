# 设计：集群 / 规则 / 任务 / 告警 / 报告 — 分页、条件查询与 CRUD

日期：2026-07-14  
状态：已实现（feature/resource-crud-query）  
范围：`k8s-inspection-platform` 控制台五类资源

## 1. 背景与目标

控制台「集群、规则、任务、告警、报告」列表多为全量只读或仅部分写操作；后端分页能力未齐用，条件查询几乎空白。本需求补齐：

- 统一分页列表
- 实用最小集条件查询
- 运维向 CRUD（告警/报告不手建、报告不改正文）

成功标准：五页均可「筛选 → 翻页 → 完成约定写操作」；旧客户端不传筛选参数时仍为「全量分页列表」。

## 2. 决策摘要

| 项 | 选择 |
|----|------|
| 告警 / 报告 | 运维向：列表筛选 + 状态/生成/删除；不手建告警；不改正文 |
| 条件查询 | 实用最小集（无时间范围） |
| 写操作语义 | 集群可改名+可选重传 kubeconfig；规则可改+启停+删；任务可改+删+执行；告警改状态+删；报告生成+删 |
| 实现路径 | 共享分页约定 + 五资源后端补齐 + 五页 UI 一起补齐（非仅后端、非通用 ResourceTable） |
| 删除 | 硬删除，无回收站 |

## 3. 统一约定

### 3.1 响应与分页

沿用现有信封与 DTO：

- 成功：`{ code: 0, message: "ok", data }`
- 列表 `data`：`PageResult{ items, total, page, page_size }`
- 查询：`page`（默认 1）、`page_size`（默认 20，上限 100）
- 筛选：省略或空字符串表示不筛；名称/`title` 类为 SQL `LIKE` 模糊匹配

### 3.2 权限

沿用现有 RBAC：`cluster|rule|task|alert|report` 的 `read`/`write`；任务立即执行保留 `task:execute`。

### 3.3 前端交互骨架

每页：筛选栏 + 主操作按钮 → 表格（报告可保留卡片布局但必须分页）→ `el-pagination`。增改用 Dialog；删除二次确认。列表请求始终携带当前 `page`/`page_size` 与筛选项。

## 4. 各资源 API 与行为

### 4.1 集群 `clusters`

| 操作 | Method / Path | 说明 |
|------|---------------|------|
| 列表 | `GET /api/v1/clusters` | 参数：`page`,`page_size`,`name`,`status` |
| 详情 | `GET /api/v1/clusters/:id` | 已有 |
| 创建 | `POST /api/v1/clusters` | 已有 |
| 更新 | `PUT /api/v1/clusters/:id` | **新增**。Body：`name` 必填；`kubeconfig` 可选。有 kubeconfig 时覆盖文件并重探连通性；失败则状态 `disconnected`，仍可保存名称/文件，响应 message 明示连通失败 |
| 删除 | `DELETE /api/v1/clusters/:id` | 已有；前端补齐 |
| 刷新 | `POST /api/v1/clusters/:id/refresh` | 保留 |

### 4.2 规则 `rules`

| 操作 | Method / Path | 说明 |
|------|---------------|------|
| 列表 | `GET /api/v1/rules` | **补分页**。参数：`page`,`page_size`,`name`,`rule_type`,`enabled`（`true`/`false`） |
| 创建 | `POST /api/v1/rules` | 已有；前端补齐 |
| 更新 | `PUT /api/v1/rules/:id` | 已有；字段同创建（name/rule_type/threshold/scope/namespace） |
| 启停 | `PATCH /api/v1/rules/:id/enabled` | **新增路由**。Body：`{"enabled": bool}` |
| 删除 | `DELETE /api/v1/rules/:id` | **新增**。若仍被任务引用 → HTTP 400，message 说明原因 |

不单独强制暴露 `GET /rules/:id`（列表/编辑用列表项即可）；实现时可顺带补 Get，非必需。

### 4.3 任务 `tasks`

| 操作 | Method / Path | 说明 |
|------|---------------|------|
| 列表 | `GET /api/v1/tasks` | 参数：`page`,`page_size`,`name`,`cluster_id`,`status` |
| 详情 | `GET /api/v1/tasks/:id` | **补路由**（Service 已有） |
| 创建 | `POST /api/v1/tasks` | 已有。Body：name, cluster_id, cron_expr, rule_ids |
| 更新 | `PUT /api/v1/tasks/:id` | **新增**。字段同创建；可另支持改 `status`（active/paused）或与 SetStatus 合并清晰定义：本设计允许 Update body 含可选 `status` |
| 删除 | `DELETE /api/v1/tasks/:id` | **补路由** |
| 执行 | `POST /api/v1/tasks/:id/run` | 保留 |
| 巡检 | `GET /api/v1/tasks/:id/inspections` | 保留；支持 `page`/`page_size` |

前端创建/编辑：下拉选择集群与规则，禁止仅手输 ID 作为唯一入口（可保留高级手输，但默认下拉）。

### 4.4 告警 `alerts`（运维向）

| 操作 | Method / Path | 说明 |
|------|---------------|------|
| 列表 | `GET /api/v1/alerts` | 参数：`page`,`page_size`,`status`,`level`,`rule_type` |
| 改状态 | `PATCH /api/v1/alerts/:id/status` | 已有；前端补齐。状态枚举：`open` / `acknowledged` / `closed` |
| 删除 | `DELETE /api/v1/alerts/:id` | **新增** |
| 手建 | — | **不做** |

告警由巡检产生，本轮不提供 POST Create。

### 4.5 报告 `reports`（运维向）

| 操作 | Method / Path | 说明 |
|------|---------------|------|
| 列表 | `GET /api/v1/reports` | 参数：`page`,`page_size`,`title`,`inspection_id` |
| 详情 | `GET /api/v1/reports/:id` | 已有；前端详情抽屉或面板展示 Markdown |
| 生成 | `POST /api/v1/reports/generate` | 已有；UI 可选巡检 ID（手输或下拉若有数据源） |
| 删除 | `DELETE /api/v1/reports/:id` | **新增** |
| 改正文 | — | **不做** |

## 5. 后端落地要点

- 扩展 `PageQuery` 或各资源独立 Filter struct（form tag），在 `List` Service 中组合 `Where` + `NormalizePage` + `Count` + `Offset/Limit`
- Rules 的 `List` 从全量切片改为分页 `PageResult`
- Handler 补齐路由注册于 `router.go`；权限与现网一致
- DTO：`UpdateClusterRequest`（name + optional kubeconfig）、`PatchEnabledRequest`、`PatchAlertStatusRequest`（若未独立）、任务 Update 复用或扩展 `CreateTaskRequest` 并加可选 status

## 6. 前端落地要点

| 页面 | 筛选 | 写操作 |
|------|------|--------|
| `Clusters.vue` | name、status | 创建 / 更新 / 删除 / 刷新 |
| `Rules.vue` | name、rule_type、enabled | 创建 / 更新 / 启停开关 / 删除 |
| `Tasks.vue` | name、cluster_id、status | 创建 / 更新 / 删除 / 执行 |
| `Alerts.vue` | status、level、rule_type | 改状态 / 删除 |
| `Reports.vue` | title、inspection_id | 生成 / 详情 / 删除 |

`frontend/src/api/index.ts` 补齐全部客户端方法；列表返回类型对齐 `PageResult`。

## 7. 错误与边界

- 校验失败：400 + message
- 规则删除仍被引用：400
- 未找到：404
- 集群 `refresh` 连通失败：保持现有 HTTP 502，并将库内状态写为 `disconnected`
- 集群 `PUT` 更新：名称总会保存；若附带 kubeconfig，连通失败时仍保存文件与名称，状态写 `disconnected`，HTTP 仍 200 且 `message`/`data.status` 明示未连通（优先保证能改名，避免整单失败）
- 删除二次确认；无软删

## 8. 测试与验收

- API：各资源 List 分页与筛选；新增 PUT/PATCH/DELETE 冒烟
- UI：五页完成「筛 → 翻页 → 约定 CRUD」一轮
- 回归：不传筛选时列表行为正确；既有 login / dashboard 不受影响

## 9. 本轮明确不做

- 时间范围筛选
- 软删除 / 回收站
- 报告正文编辑、告警手动创建
- 通用高度抽象 `ResourceTable`
- Cron 调度引擎改造（仅任务 CRUD/状态字段）

## 10. 实现顺序建议

1. 后端共享 List/Filter + 各资源 API 补齐  
2. 前端 API 客户端  
3. 五页 UI（可按 Clusters → Rules → Tasks → Alerts → Reports）  
4. 测试与 `verify` 脚本冒烟
