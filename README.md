# AI 驱动 Kubernetes 资源巡检平台

> 以 Vibe Coding（AI 原生研发流程）为方法论落地的实战项目：用 AI 协同完成「需求 → 设计 → 开发 → 测试 → 部署 → 迭代」的完整研发闭环。

本项目是《Vibe Coding AI 原生研发流程落地实践计划》的实战载体，用于在一个月内验证并沉淀团队级 AI 研发能力与规范。

---

## 一句话定位

一个面向云原生运维场景的多集群巡检平台：定时检查 Kubernetes 集群的 CPU / 内存 / Pod 异常等健康指标，异常时告警，并由 AI 自动生成巡检报告。

## 目标用户

- 运维 / SRE 工程师：配置巡检规则、查看告警、导出报告。
- 平台管理员：接入集群、管理用户与角色（RBAC）。
- 技术管理者：查看 Dashboard 大盘与巡检报告。

## 一期核心功能

| 模块 | 功能 |
|:---|:---|
| 集群管理 | 多集群统一接入，节点状态与命名空间管理 |
| 巡检规则 | CPU / 内存水位、Pod 异常重启等规则库 |
| 巡检任务 | Cron 定时调度，支持立即执行与周期任务 |
| 告警中心 | 巡检异常实时通知，多渠道触达 |
| 可视化 Dashboard | 集群资源统计与巡检历史可视化 |
| RBAC 权限 | 基于角色的精细化访问控制 |
| AI 巡检报告 | AI 自动生成多维度巡检报告 |

## 技术选型

| 层 | 技术 | 理由 |
|:---|:---|:---|
| 后端 | Go + Gin | 云原生适配好、性能高、并发强 |
| 前端 | Vue 3 + Element Plus | 可视化开发效率高、组件生态成熟 |
| 数据库 | PostgreSQL | 开源、对复杂数据模型支持好 |
| 部署 | Docker + Docker Compose | 环境一致、易演示分发 |
| K8s 交互 | client-go | 官方 SDK，直接访问集群 API |

## 目录结构

```text
k8s-inspection-platform/
├── README.md                 # 本文件：项目定位、安装、启动、目录
├── AGENTS.md                 # AI Agent 操作边界与验证命令
├── LICENSE                   # MIT
├── .gitignore
├── .env.example              # 环境变量样例（不含真实密钥）
├── docker-compose.yml        # 本地一键启动（占位，后续阶段补全）
├── docs/                     # 项目文档
│   ├── prd.md                # 产品需求说明书（第一阶段产出）
│   ├── functional-structure.md   # 功能结构图（第一阶段产出）
│   ├── ai-prompt-guideline.md    # AI Prompt 规范（第一阶段产出）
│   ├── architecture.md       # 系统架构（第二阶段补全）
│   └── development.md         # 开发与协作说明（第二阶段补全）
├── backend/                  # Go + Gin 后端（后续阶段实现）
└── frontend/                 # Vue3 前端（后续阶段实现）
```

## 当前进度

- [x] 第一阶段 · AI 需求工程：PRD、功能结构图、AI Prompt 规范
- [ ] 第二阶段 · AI 辅助架构设计与编码
- [ ] 第三阶段 · AI 测试与质量治理
- [ ] 第四阶段 · AI 研发规范沉淀与成果量化

详见 [docs/prd.md](docs/prd.md)。

## 快速开始（后续阶段可用）

> 当前处于需求工程阶段，代码尚未实现。以下命令为规划中的启动方式。

```bash
cp .env.example .env      # 按需修改配置
docker compose up -d      # 一键启动后端、前端、数据库
```

## 相关文档

- 方法论仓库：`../vibe-coding-cn/`
- 落地计划：`../初步计划.md`、`../Vibe Coding AI原生研发流程落地实践计划.pptx`
