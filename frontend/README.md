# 前端（Vue 3 + Element Plus）

> 占位说明。第二阶段（AI 辅助架构设计与编码）实现。

规划结构：

```text
frontend/
├── src/
│   ├── api/            # 后端接口封装
│   ├── components/     # 通用组件
│   ├── pages/          # 页面（集群、规则、任务、告警、Dashboard、报告）
│   ├── store/          # 状态管理（Pinia）
│   └── router/         # 路由与权限守卫
├── public/
└── vite.config.ts
```

关键边界：前端状态不直接绑定后端数据库结构；接口类型优先从后端 OpenAPI / Swagger 派生。
