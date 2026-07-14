# Resource CRUD / Pagination / Filters Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为集群、规则、任务、告警、报告补齐分页列表、最小集条件查询与运维向 CRUD（前后端闭环）。

**Architecture:** 沿用 Gin + GORM + `PageResult` 信封；各资源用独立 Filter（form 绑定）在 Service `List` 中组合 `Where`；缺口写接口补齐路由。前端五页统一「筛选 + 表格/卡片 + el-pagination + Dialog」。告警/报告不做手建与改正文。

**Tech Stack:** Go / Gin / GORM / SQLite；Vue3 / Element Plus / Vite / Axios；既有 JWT RBAC。

**Spec:** `docs/superpowers/specs/2026-07-14-resource-crud-query-design.md`

---

## File map

| 文件 | 职责 |
|------|------|
| `backend/internal/model/dto.go` | 新增 Filter / Update / Patch DTO |
| `backend/internal/service/common.go` | 新增 `ErrConflict`（规则仍被引用） |
| `backend/internal/service/services.go` | List 筛选、Update/Delete 等 |
| `backend/internal/service/*_filter_test.go` | Service 层分页/筛选/删除约束测试 |
| `backend/internal/api/handlers/handler.go` | 绑定 query/body、映射错误码 |
| `backend/internal/api/router.go` | 注册新路由 |
| `frontend/src/api/index.ts` | 客户端方法与 `PageResult` 类型 |
| `frontend/src/views/{Clusters,Rules,Tasks,Alerts,Reports}.vue` | 筛选/分页/CRUD UI |

---

### Task 1: DTO 与错误类型

**Files:**
- Modify: `backend/internal/model/dto.go`
- Modify: `backend/internal/service/common.go`

- [ ] **Step 1: 在 `dto.go` 追加类型**（保留现有 `PageQuery` / `Create*`）

```go
type ClusterListQuery struct {
	PageQuery
	Name   string `form:"name"`
	Status string `form:"status"`
}

type UpdateClusterRequest struct {
	Name       string `json:"name" binding:"required"`
	Kubeconfig string `json:"kubeconfig"` // 可选
}

type RuleListQuery struct {
	PageQuery
	Name     string `form:"name"`
	RuleType string `form:"rule_type"`
	Enabled  *bool  `form:"enabled"` // nil=不筛；指针以区分未传与 false
}

type PatchEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

type TaskListQuery struct {
	PageQuery
	Name      string `form:"name"`
	ClusterID uint64 `form:"cluster_id"`
	Status    string `form:"status"`
}

type UpdateTaskRequest struct {
	Name      string   `json:"name" binding:"required"`
	ClusterID uint64   `json:"cluster_id" binding:"required"`
	CronExpr  string   `json:"cron_expr"`
	RuleIDs   []uint64 `json:"rule_ids" binding:"required"`
	Status    string   `json:"status"` // 可选：active / paused；空则保持原值
}

type AlertListQuery struct {
	PageQuery
	Status   string `form:"status"`
	Level    string `form:"level"`
	RuleType string `form:"rule_type"`
}

type PatchAlertStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type ReportListQuery struct {
	PageQuery
	Title         string `form:"title"`
	InspectionID  uint64 `form:"inspection_id"`
}
```

- [ ] **Step 2: 在 `common.go` 增加**

```go
var ErrConflict = errors.New("conflict")
```

（`errors` 已 import。）

- [ ] **Step 3: Commit**

```bash
git add backend/internal/model/dto.go backend/internal/service/common.go
git commit -m "feat(api): add list filter and update DTOs for resource CRUD"
```

---

### Task 2: ClusterService — 筛选 List + Update

**Files:**
- Modify: `backend/internal/service/services.go`
- Create: `backend/internal/service/cluster_filter_test.go`
- Test: 同上

- [ ] **Step 1: 写失败测试** `cluster_filter_test.go`

```go
package service_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

func TestClusterList_FilterByNameAndStatus(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := &service.ClusterService{DB: db, KubeDir: t.TempDir()}
	_ = db.Create(&model.Cluster{Name: "prod-east", Status: "connected"}).Error
	_ = db.Create(&model.Cluster{Name: "dev-west", Status: "disconnected"}).Error

	items, total, err := svc.List(1, 20, "prod", "connected")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].Name != "prod-east" {
		t.Fatalf("got total=%d items=%v", total, items)
	}
}

func TestClusterUpdate_RenameOnly(t *testing.T) {
	db := testutil.NewTestDB(t)
	dir := t.TempDir()
	svc := &service.ClusterService{DB: db, KubeDir: dir}
	c := &model.Cluster{Name: "old", Status: "disconnected", KubeconfigPath: dir + "/x.kubeconfig"}
	_ = db.Create(c).Error

	out, err := svc.Update(c.ID, model.UpdateClusterRequest{Name: "new"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Name != "new" {
		t.Fatalf("name=%s", out.Name)
	}
}
```

- [ ] **Step 2: 跑测试确认失败**

Run（在 `backend` 目录）:

```bash
go test ./internal/service/ -run TestClusterList_FilterByNameAndStatus -v
```

Expected: FAIL（`List` 参数不匹配 / 未定义 `Update`）。

- [ ] **Step 3: 实现 Service**

将 `ClusterService.List` 改为：

```go
func (s *ClusterService) List(page, pageSize int, name, status string) ([]model.Cluster, int64, error) {
	page, pageSize = NormalizePage(page, pageSize)
	var items []model.Cluster
	var total int64
	q := s.DB.Model(&model.Cluster{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}
```

新增 `Update`（名称必保存；有 kubeconfig 则覆盖文件并重探；连通失败 → `disconnected`，仍 Save 成功）：

```go
func (s *ClusterService) Update(id uint64, req model.UpdateClusterRequest) (*model.Cluster, error) {
	c, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	c.Name = req.Name
	if strings.TrimSpace(req.Kubeconfig) != "" {
		path, err := SaveKubeconfig(s.KubeDir, fmt.Sprintf("cluster-%d", id), req.Kubeconfig)
		if err != nil {
			return nil, err
		}
		c.KubeconfigPath = path
		inspector := k8s.NewInspector(path)
		if err := inspector.TestConnection(context.Background()); err != nil {
			c.Status = "disconnected"
			c.K8sVersion = ""
			c.NodeCount = 0
		} else {
			c.Status = "connected"
			c.K8sVersion, _ = inspector.GetVersion(context.Background())
			if nodes, err := inspector.ListNodes(context.Background()); err == nil {
				c.NodeCount = len(nodes)
			}
		}
	}
	if err := s.DB.Save(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}
```

确保 `services.go` 已 import `strings`（文件内已有）。

- [ ] **Step 4: 同步改 Handler `ListClusters` 调用签名**（否则编译失败）

在 `handler.go` 的 `ListClusters` 暂用空筛选（完整绑定在 Task 3）：

```go
items, total, err := svc.List(q.Page, q.PageSize, "", "")
```

- [ ] **Step 5: 跑测试确认通过**

```bash
go test ./internal/service/ -run "TestClusterList_FilterByNameAndStatus|TestClusterUpdate_RenameOnly" -v
```

Expected: PASS（`K8S_FORCE_STUB=1` 若环境需要可加上）。

- [ ] **Step 6: Commit**

```bash
git add backend/internal/service/services.go backend/internal/service/cluster_filter_test.go backend/internal/api/handlers/handler.go
git commit -m "feat(cluster): list filters and update service"
```

---

### Task 3: Cluster handlers + 路由

**Files:**
- Modify: `backend/internal/api/handlers/handler.go`
- Modify: `backend/internal/api/router.go`

- [ ] **Step 1: 重写 `ListClusters`，新增 `UpdateCluster`**

```go
func (h *Handler) ListClusters(c *gin.Context) {
	var q model.ClusterListQuery
	_ = c.ShouldBindQuery(&q)
	page, pageSize := service.NormalizePage(q.Page, q.PageSize)
	svc := &service.ClusterService{DB: h.DB, KubeDir: h.Cfg.KubeDir}
	items, total, err := svc.List(page, pageSize, q.Name, q.Status)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, model.PageResult{Items: items, Total: total, Page: page, PageSize: pageSize})
}

func (h *Handler) UpdateCluster(c *gin.Context) {
	id := parseID(c)
	var req model.UpdateClusterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.ClusterService{DB: h.DB, KubeDir: h.Cfg.KubeDir}
	cluster, err := svc.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, cluster)
}
```

- [ ] **Step 2: `router.go` clusters 组增加**

```go
clusters.PUT("/:id", middleware.RequirePermission("cluster:write"), h.UpdateCluster)
```

- [ ] **Step 3: 编译**

```bash
cd backend && go build -o NUL ./cmd/server
```

Expected: 成功。

- [ ] **Step 4: Commit**

```bash
git add backend/internal/api/handlers/handler.go backend/internal/api/router.go
git commit -m "feat(cluster): expose PUT update and filtered list API"
```

---

### Task 4: Rules — 分页筛选、启停路由、删除约束

**Files:**
- Modify: `backend/internal/service/services.go`
- Create: `backend/internal/service/rule_filter_test.go`
- Modify: `backend/internal/api/handlers/handler.go`
- Modify: `backend/internal/api/router.go`

- [ ] **Step 1: 写测试**

```go
package service_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

func TestRuleList_PaginateAndFilter(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := &service.RuleService{DB: db}
	enabled := true
	items, total, err := svc.List(1, 2, "", "node_cpu", &enabled)
	if err != nil {
		t.Fatal(err)
	}
	if total < 1 || len(items) > 2 {
		t.Fatalf("total=%d len=%d", total, len(items))
	}
}

func TestRuleDelete_BlockedWhenReferenced(t *testing.T) {
	db := testutil.NewTestDB(t)
	ruleSvc := &service.RuleService{DB: db}
	var rule model.Rule
	_ = db.First(&rule).Error
	_ = db.Create(&model.Cluster{Name: "c1", Status: "connected"}).Error
	var cluster model.Cluster
	_ = db.First(&cluster).Error
	task := model.Task{Name: "t1", ClusterID: cluster.ID, Status: "active", Rules: []model.Rule{rule}}
	_ = db.Create(&task).Error

	err := ruleSvc.Delete(rule.ID)
	if err != service.ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
```

- [ ] **Step 2: 跑测试预期 FAIL**

```bash
go test ./internal/service/ -run "TestRuleList_PaginateAndFilter|TestRuleDelete_BlockedWhenReferenced" -v
```

- [ ] **Step 3: 实现 `RuleService`**

替换 `List`，新增 `Delete`：

```go
func (s *RuleService) List(page, pageSize int, name, ruleType string, enabled *bool) ([]model.Rule, int64, error) {
	page, pageSize = NormalizePage(page, pageSize)
	var items []model.Rule
	var total int64
	q := s.DB.Model(&model.Rule{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if ruleType != "" {
		q = q.Where("rule_type = ?", ruleType)
	}
	if enabled != nil {
		q = q.Where("enabled = ?", *enabled)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("id asc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (s *RuleService) Delete(id uint64) error {
	var count int64
	if err := s.DB.Table("task_rules").Where("rule_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrConflict
	}
	res := s.DB.Delete(&model.Rule{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
```

`SetEnabled`：若 `RowsAffected==0` 返回 `ErrNotFound`（可选增强）。

- [ ] **Step 4: Handlers**

```go
func (h *Handler) ListRules(c *gin.Context) {
	var q model.RuleListQuery
	_ = c.ShouldBindQuery(&q)
	page, pageSize := service.NormalizePage(q.Page, q.PageSize)
	svc := &service.RuleService{DB: h.DB}
	items, total, err := svc.List(page, pageSize, q.Name, q.RuleType, q.Enabled)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, model.PageResult{Items: items, Total: total, Page: page, PageSize: pageSize})
}

func (h *Handler) PatchRuleEnabled(c *gin.Context) {
	id := parseID(c)
	var req model.PatchEnabledRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.RuleService{DB: h.DB}
	if err := svc.SetEnabled(id, req.Enabled); err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, gin.H{"id": id, "enabled": req.Enabled})
}

func (h *Handler) DeleteRule(c *gin.Context) {
	id := parseID(c)
	svc := &service.RuleService{DB: h.DB}
	if err := svc.Delete(id); err != nil {
		if errors.Is(err, service.ErrConflict) {
			httputil.BadRequest(c, "rule is referenced by tasks")
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, nil)
}
```

- [ ] **Step 5: 路由**

```go
rules.PATCH("/:id/enabled", middleware.RequirePermission("rule:write"), h.PatchRuleEnabled)
rules.DELETE("/:id", middleware.RequirePermission("rule:write"), h.DeleteRule)
```

- [ ] **Step 6: 测试通过并 commit**

```bash
go test ./internal/service/ -run "TestRuleList|TestRuleDelete" -v
git add backend/internal/service/services.go backend/internal/service/rule_filter_test.go backend/internal/api/handlers/handler.go backend/internal/api/router.go
git commit -m "feat(rules): paginated list, enable patch, and guarded delete"
```

---

### Task 5: Tasks — 筛选、Get/Update/Delete 路由

**Files:**
- Modify: `backend/internal/service/services.go`
- Create: `backend/internal/service/task_filter_test.go`
- Modify: handlers + router

- [ ] **Step 1: 测试**

```go
func TestTaskList_FilterClusterAndStatus(t *testing.T) {
	db := testutil.NewTestDB(t)
	_ = db.Create(&model.Cluster{Name: "c", Status: "connected"}).Error
	var c model.Cluster
	_ = db.First(&c).Error
	_ = db.Create(&model.Task{Name: "nightly", ClusterID: c.ID, Status: "active"}).Error
	_ = db.Create(&model.Task{Name: "paused-one", ClusterID: c.ID, Status: "paused"}).Error
	svc := &service.TaskService{DB: db}
	items, total, err := svc.List(1, 20, "", c.ID, "active")
	if err != nil || total != 1 || items[0].Name != "nightly" {
		t.Fatalf("total=%d err=%v items=%v", total, err, items)
	}
}
```

- [ ] **Step 2: 改 `TaskService.List` 签名并加筛选；新增 `Update`**

```go
func (s *TaskService) List(page, pageSize int, name string, clusterID uint64, status string) ([]model.Task, int64, error) {
	page, pageSize = NormalizePage(page, pageSize)
	var items []model.Task
	var total int64
	q := s.DB.Model(&model.Task{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if clusterID > 0 {
		q = q.Where("cluster_id = ?", clusterID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Cluster").Preload("Rules").Order("id desc").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (s *TaskService) Update(id uint64, req model.UpdateTaskRequest) (*model.Task, error) {
	t, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	var rules []model.Rule
	if err := s.DB.Where("id IN ?", req.RuleIDs).Find(&rules).Error; err != nil {
		return nil, err
	}
	t.Name = req.Name
	t.ClusterID = req.ClusterID
	t.CronExpr = req.CronExpr
	if req.Status != "" {
		t.Status = req.Status
	}
	if err := s.DB.Model(t).Association("Rules").Replace(rules); err != nil {
		return nil, err
	}
	if err := s.DB.Save(t).Error; err != nil {
		return nil, err
	}
	return s.Get(id)
}
```

- [ ] **Step 3: Handlers** — 更新 `ListTasks` 绑定 `TaskListQuery`；新增 `GetTask` / `UpdateTask` / `DeleteTask`；映射 `ErrNotFound`。

- [ ] **Step 4: 路由**

```go
tasks.GET("/:id", middleware.RequirePermission("task:read"), h.GetTask)
tasks.PUT("/:id", middleware.RequirePermission("task:write"), h.UpdateTask)
tasks.DELETE("/:id", middleware.RequirePermission("task:write"), h.DeleteTask)
```

注意：`GET /:id` 与 `GET /:id/inspections` 共存时，Gin 按注册顺序匹配；保持 `inspections` 在 `/:id` 之后或使用更具体路径（当前已有 inspections，新增 `GET /:id` 即可）。

- [ ] **Step 5: 测试 + commit**

```bash
go test ./internal/service/ -run TestTaskList_FilterClusterAndStatus -v
git add backend/internal/service/services.go backend/internal/service/task_filter_test.go backend/internal/api/handlers/handler.go backend/internal/api/router.go
git commit -m "feat(tasks): filters and get/update/delete APIs"
```

---

### Task 6: Alerts — level/rule_type 筛选 + Delete

**Files:** service + handlers + router + `alert_filter_test.go`

- [ ] **Step 1: 扩展 `AlertService.List`**

```go
func (s *AlertService) List(page, pageSize int, status, level, ruleType string) ([]model.Alert, int64, error) {
	page, pageSize = NormalizePage(page, pageSize)
	var items []model.Alert
	var total int64
	q := s.DB.Model(&model.Alert{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if level != "" {
		q = q.Where("level = ?", level)
	}
	if ruleType != "" {
		q = q.Where("rule_type = ?", ruleType)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("id desc").Offset((page-1)*pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (s *AlertService) Delete(id uint64) error {
	res := s.DB.Delete(&model.Alert{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
```

- [ ] **Step 2: `ListAlerts` 绑定 `AlertListQuery`；`PatchAlertStatus` 校验 status ∈ `{open,acknowledged,closed}`；新增 `DeleteAlert`。**

- [ ] **Step 3: 路由** `alerts.DELETE("/:id", ...)`

- [ ] **Step 4: 单测造 2 条 Alert，按 `level` 过滤；Delete 后 Count 为 0。Commit。**

```bash
git commit -m "feat(alerts): richer filters and delete API"
```

---

### Task 7: Reports — title/inspection_id 筛选 + Delete

**Files:** service + handlers + router + `report_filter_test.go`

- [ ] **Step 1:**

```go
func (s *ReportService) List(page, pageSize int, title string, inspectionID uint64) ([]model.Report, int64, error) {
	page, pageSize = NormalizePage(page, pageSize)
	var items []model.Report
	var total int64
	q := s.DB.Model(&model.Report{})
	if title != "" {
		q = q.Where("title LIKE ?", "%"+title+"%")
	}
	if inspectionID > 0 {
		q = q.Where("inspection_id = ?", inspectionID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("id desc").Offset((page-1)*pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (s *ReportService) Delete(id uint64) error {
	res := s.DB.Delete(&model.Report{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
```

- [ ] **Step 2: Handler + `DELETE /reports/:id`**

- [ ] **Step 3: 测试 + commit**

```bash
git commit -m "feat(reports): list filters and delete API"
```

---

### Task 8: 后端回归

- [ ] **Step 1: 全量 service + 现有集成测试**

```bash
cd backend
$env:K8S_FORCE_STUB="1"
go test ./...
```

Expected: 全部 PASS。若 `integration_test` 依赖旧 Rules 列表形状（裸数组），改为断言 `data.items`。

- [ ] **Step 2: 必要时修补 `backend/internal/api/integration_test.go` 中对 `/rules` 的断言。Commit。**

```bash
git commit -m "test: align API tests with paginated rules list"
```

---

### Task 9: 前端 API 客户端

**Files:**
- Modify: `frontend/src/api/index.ts`

- [ ] **Step 1: 替换/扩展为**

```ts
import http from './http'

export type PageResult<T = any> = {
  items: T[]
  total: number
  page: number
  page_size: number
}

export const login = (username: string, password: string) =>
  http.post('/auth/login', { username, password })

export const fetchDashboard = () => http.get('/dashboard/summary')

export const fetchClusters = (params?: object) =>
  http.get('/clusters', { params }) as Promise<PageResult>
export const createCluster = (data: object) => http.post('/clusters', data)
export const updateCluster = (id: number, data: object) => http.put(`/clusters/${id}`, data)
export const deleteCluster = (id: number) => http.delete(`/clusters/${id}`)
export const refreshCluster = (id: number) => http.post(`/clusters/${id}/refresh`)
export const fetchClusterNodes = (id: number) => http.get(`/clusters/${id}/nodes`)

export const fetchRules = (params?: object) =>
  http.get('/rules', { params }) as Promise<PageResult>
export const createRule = (data: object) => http.post('/rules', data)
export const updateRule = (id: number, data: object) => http.put(`/rules/${id}`, data)
export const patchRuleEnabled = (id: number, enabled: boolean) =>
  http.patch(`/rules/${id}/enabled`, { enabled })
export const deleteRule = (id: number) => http.delete(`/rules/${id}`)

export const fetchTasks = (params?: object) =>
  http.get('/tasks', { params }) as Promise<PageResult>
export const getTask = (id: number) => http.get(`/tasks/${id}`)
export const createTask = (data: object) => http.post('/tasks', data)
export const updateTask = (id: number, data: object) => http.put(`/tasks/${id}`, data)
export const deleteTask = (id: number) => http.delete(`/tasks/${id}`)
export const runTask = (id: number) => http.post(`/tasks/${id}/run`)
export const fetchTaskInspections = (id: number, params?: object) =>
  http.get(`/tasks/${id}/inspections`, { params }) as Promise<PageResult>

export const fetchAlerts = (params?: object) =>
  http.get('/alerts', { params }) as Promise<PageResult>
export const patchAlertStatus = (id: number, status: string) =>
  http.patch(`/alerts/${id}/status`, { status })
export const deleteAlert = (id: number) => http.delete(`/alerts/${id}`)

export const fetchReports = (params?: object) =>
  http.get('/reports', { params }) as Promise<PageResult>
export const getReport = (id: number) => http.get(`/reports/${id}`)
export const generateReport = (inspection_id: number) =>
  http.post('/reports/generate', { inspection_id })
export const deleteReport = (id: number) => http.delete(`/reports/${id}`)
```

- [ ] **Step 2: Commit**

```bash
git add frontend/src/api/index.ts
git commit -m "feat(frontend): API client for resource CRUD and filters"
```

---

### Task 10: `Clusters.vue` — 筛选 / 分页 / 改删

**Files:**
- Modify: `frontend/src/views/Clusters.vue`

- [ ] **Step 1: 页面结构**

- 筛选：`el-input`（name）、`el-select`（status：全部/connected/disconnected）、「查询」按钮  
- 表格操作：编辑、删除、刷新  
- 底栏：`el-pagination`（`v-model:current-page` / `page-size` / `total`，`layout="total, prev, pager, next, sizes"`）  
- Dialog：创建与编辑共用；编辑时 kubeconfig 可空（placeholder：留空则不更换）

- [ ] **Step 2: 脚本要点**

```ts
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = ref({ name: '', status: '' })

async function load() {
  loading.value = true
  try {
    const data = await fetchClusters({
      page: page.value,
      page_size: pageSize.value,
      name: filters.value.name || undefined,
      status: filters.value.status || undefined,
    })
    items.value = data.items || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

async function remove(id: number) {
  await ElMessageBox.confirm('确认删除该集群？', '删除确认')
  await deleteCluster(id)
  ElMessage.success('已删除')
  load()
}
```

翻页 / 改 pageSize / 点查询均调用 `load()`；创建/更新成功后 `load()`。

- [ ] **Step 3: `npm run build`（在 `frontend`）应通过。Commit。**

```bash
git commit -m "feat(ui): clusters page filters, pagination, and CRUD"
```

---

### Task 11: `Rules.vue`

- 筛选：name、rule_type（文本或下拉常见类型）、enabled（全部/true/false）  
- 操作：新建、编辑 Dialog（字段对齐 `CreateRuleRequest`）、表格内 `el-switch` → `patchRuleEnabled`、删除（引用冲突展示后端 message）  
- **注意：** `fetchRules` 现返回 `PageResult`，禁止再把响应当数组。  
- Commit: `feat(ui): rules page CRUD with filters`

---

### Task 12: `Tasks.vue`

- 筛选：name、cluster_id（`el-select` 来自 `fetchClusters({page:1,page_size:100})`）、status  
- Dialog：集群下拉 + 规则多选（`fetchRules` 翻页取够或 page_size=100）+ cron + 可选 status  
- 操作：编辑、删除、立即执行  
- Commit: `feat(ui): tasks page CRUD with cluster/rule pickers`

---

### Task 13: `Alerts.vue`

- 筛选：status / level / rule_type  
- 操作：状态下拉或快捷「确认/关闭」→ `patchAlertStatus`；删除确认  
- 无创建按钮  
- Commit: `feat(ui): alerts filters, status actions, and delete`

---

### Task 14: `Reports.vue`

- 筛选：title、inspection_id  
- 分页（卡片列表或表格均可，必须接 `total`）  
- 生成 Dialog；详情抽屉 `getReport` 展示 `content_md`（可用简易 `<pre>` 或已有样式）  
- 删除  
- Commit: `feat(ui): reports filters, detail drawer, and delete`

---

### Task 15: 端到端验收

- [ ] **Step 1: 启动**

```bash
# terminal A
cd backend
$env:K8S_FORCE_STUB="1"
go run ./cmd/server

# terminal B
cd frontend
npm run dev
```

- [ ] **Step 2: 手动检查清单**

- [ ] 五页均可筛选并翻页  
- [ ] 集群：改名、删除；规则：增改启停删；任务：改删执行；告警：改状态删；报告：生成/详情/删  
- [ ] 规则被任务引用时删除失败有提示  
- [ ] `go test ./...` 仍 PASS  

- [ ] **Step 3: 若有遗漏小修，单独 commit；最后更新 spec 状态为「已实现」可选。**

---

## Spec coverage checklist

| Spec 项 | Task |
|---------|------|
| 统一 PageResult / page / page_size | 1–7, 9 |
| 集群 name/status + PUT + 删 UI | 2–3, 10 |
| 规则分页筛选 + PATCH enabled + DELETE | 4, 11 |
| 任务筛选 + GET/PUT/DELETE | 5, 12 |
| 告警 status/level/rule_type + 改状态 + 删 | 6, 13 |
| 报告 title/inspection_id + 详情 + 删 + 生成 | 7, 14 |
| 运维向（无手建告警/无改正文） | 13–14 |
| 规则引用冲突 400 | 4 |
| 集群 PUT 连通失败仍 200 + disconnected | 2 |
| 测试与验收 | 8, 15 |
| 不做时间范围/软删/ResourceTable | 未列入任务 |

## Placeholder / consistency notes

- Filter 方法签名：`ClusterService.List(page, pageSize, name, status)`；`RuleService.List(..., enabled *bool)`；`TaskService.List(..., clusterID, status)`；`AlertService.List(..., status, level, ruleType)`；`ReportService.List(..., title, inspectionID)`。  
- 前端一律读 `data.items`（经 axios 拦截器后为 `PageResult`）。  
- `ErrConflict` 仅用于规则删除引用冲突。
