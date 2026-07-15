# 设计：任务 Cron 进程内调度

日期：2026-07-15  
状态：已实现  
分支：`feature/cron-scheduler`

## 目标

`status=active` 且 `cron_expr` 合法的巡检任务按时自动执行，与「立即执行」共用 `InspectionService.Run`。

## 决策

| 项 | 选择 |
|----|------|
| 库 | `robfig/cron/v3`（标准 5 段） |
| 部署 | 单进程内调度（与架构文档一致；非分布式） |
| 重叠 | 同一 taskID 上一轮未完成则**跳过本轮**并打日志 |
| 热更新 | Create/Update/Delete 后 Sync/Remove；paused 或空/非法 cron → 卸下 |
| Webhook | 仍传入现有 `ALERT_WEBHOOK_URL`（发送逻辑另项） |

## 组件

- `backend/internal/scheduler`：`Scheduler`（Start/Stop/SyncTask/RemoveTask）
- `main` 启动调度并注入 Handler
- Handler 在任务写操作成功后同步调度表
