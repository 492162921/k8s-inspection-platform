# 后端（Go + Gin）

> 占位说明。第二阶段（AI 辅助架构设计与编码）实现。

规划分层（参考 vibe-coding-cn 工程模板）：

```text
backend/
├── cmd/                # 程序入口
├── internal/
│   ├── api/            # 路由、参数校验、响应格式
│   ├── service/        # 业务逻辑（巡检、告警、报告）
│   ├── repository/     # 数据库访问（PostgreSQL）
│   ├── k8s/            # client-go 集群交互
│   └── model/          # 数据模型 / DTO
├── configs/
└── tests/
```

关键边界：`api` 只处理协议，`service` 承载业务，`repository` 隔离数据库，`k8s` 隔离集群 SDK。
