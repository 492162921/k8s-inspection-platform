# 前端（Vue 3 + Element Plus）

设计系统来自 **UI/UX Pro Max** skill（已安装到 `.cursor/skills/`），持久化规则见：

- `design-system/k8s-inspection-platform/MASTER.md`
- `design-system/k8s-inspection-platform/pages/landing.md`

视觉方向：**Soft UI Evolution × Real-Time Ops**（石板深色 + 状态绿 Accent，Fira Code / Fira Sans）。

## 开发

```bash
npm install
npm run dev
```

- 落地页：http://localhost:5173/
- 登录：http://localhost:5173/login
- 控制台：http://localhost:5173/app/dashboard

## 页面

| 路由 | 说明 |
|:---|:---|
| `/` | 落地页（Operations Landing） |
| `/login` | 登录 |
| `/app/dashboard` | 总览 KPI |
| `/app/clusters` | 集群管理 |
| `/app/rules` | 巡检规则 |
| `/app/tasks` | 巡检任务 |
| `/app/alerts` | 告警中心 |
| `/app/reports` | 巡检报告 |
