# AI 编码规范（初稿）

> 第二阶段产出；已纳入 [AI 研发规范（最终版）](ai-rd-standards.md) 第 3 节。本文保留作模块级速查。

---

## 1. 总则

- AI 生成代码必须经过人工 Review 与测试门禁方可合并。
- 遵循本项目分层：`api → service → repository`，禁止跨层调用。
- 一次任务只改相关文件，禁止顺手重构。

## 2. Go 后端规范

### 2.1 命名

| 类型 | 规范 | 示例 |
|:---|:---|:---|
| 包名 | 小写单词 | `service`, `repository` |
| 接口 | 名词 + er | `ClusterRepository` |
| 实现 | 默认小写或未导出 | `clusterRepository` |
| Handler | 动词 + 资源 | `ListClusters`, `CreateTask` |
| 错误变量 | `Err` 前缀 | `ErrNotFound` |

### 2.2 文件组织

- 每个领域一个 service 文件：`cluster_service.go`
- Handler 按资源拆分：`cluster_handler.go`
- DTO 与实体分离：请求/响应放 `model/dto.go`

### 2.3 错误处理

- 业务错误用自定义 `AppError`，带 `code` 与 `message`。
- 禁止 `panic` 处理可预期错误。
- 日志记录带 `request_id`，不打印密码/kubeconfig 内容。

### 2.4 注释

- 导出函数必须有简短 godoc。
- 复杂业务逻辑注释「为什么」，不注释「做了什么」。

## 3. Vue 前端规范

### 3.1 命名

| 类型 | 规范 | 示例 |
|:---|:---|:---|
| 组件文件 | PascalCase | `ClusterList.vue` |
| 页面 | `views/` 下按模块 | `views/clusters/Index.vue` |
| API 封装 | `api/clusters.ts` | `listClusters()` |
| Store | Pinia，按模块 | `useAuthStore` |

### 3.2 结构

- 页面负责布局与交互，数据请求走 `api/` 层。
- 表格/表单抽公共组件到 `components/`。
- 路由 meta 声明 `permission`，与后端权限点一致。

## 4. 数据库规范

- 表名小写复数：`clusters`, `inspections`
- 主键 `id BIGSERIAL`
- 时间字段 `created_at`, `updated_at`，UTC 存储
- 软删除一期不做，直接物理删除（级联由应用层控制）

## 5. API 规范

- RESTful，版本前缀 `/api/v1`
- 列表接口支持 `page`, `page_size`
- 写操作返回完整资源或 id
- 权限不足统一 403 + `{ code: 403, message: "forbidden" }`

## 6. Git 提交

```
feat|fix|docs|test|chore: scope - 简述
```

示例：`feat: backend - 巡检任务立即执行接口`

## 7. AI 使用边界

- 不让 AI 直接修改 `.env`、kubeconfig、生产配置。
- 不让 AI 删除测试用例（除非任务明确要求）。
- 重要模块完成后用新会话做 AI 交叉审查（见 [AI Prompt 规范](ai-prompt-guideline.md)）。
