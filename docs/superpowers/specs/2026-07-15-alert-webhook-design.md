# 设计：巡检异常 Webhook 推送（钉钉）

日期：2026-07-15  
状态：已实现  
策略：仅当 `anomalyCount > 0` 时推送（方案 A）

## 行为

- 配置：`ALERT_WEBHOOK_URL`（本地 `.env`，勿提交仓库）
- URL 含 `oapi.dingtalk.com` 时发送钉钉 `msgtype=text`
- 正文固定包含关键词「日志」「信息」
- 失败只打日志，不影响巡检落库成功

## 代码

- `backend/internal/notify/webhook.go`
- `InspectionService.Run` 创建告警后调用 `notify.PostAlertWebhook`
