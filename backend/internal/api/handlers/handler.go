package handlers

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/config"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/httputil"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/middleware"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"gorm.io/gorm"
)

// TaskScheduler 任务 Cron 热更新（可由 scheduler.Scheduler 实现；测试可省略）
type TaskScheduler interface {
	SyncTask(t *model.Task)
	RemoveTask(taskID uint64)
}

type Handler struct {
	Cfg   *config.Config
	DB    *gorm.DB
	Auth  *service.AuthService
	Sched TaskScheduler
}

func New(cfg *config.Config, db *gorm.DB, sched TaskScheduler) *Handler {
	return &Handler{
		Cfg: cfg, DB: db, Sched: sched,
		Auth: &service.AuthService{DB: db, JWTSecret: cfg.JWTSecret, JWTExpireH: cfg.JWTExpireH},
	}
}

func (h *Handler) syncTaskSched(t *model.Task) {
	if h.Sched != nil && t != nil {
		h.Sched.SyncTask(t)
	}
}

func (h *Handler) removeTaskSched(id uint64) {
	if h.Sched != nil {
		h.Sched.RemoveTask(id)
	}
}

func (h *Handler) Health(c *gin.Context) {
	sqlDB, err := h.DB.DB()
	if err != nil || sqlDB.Ping() != nil {
		httputil.Fail(c, 503, 503, "database unavailable")
		return
	}
	httputil.OK(c, gin.H{"status": "up"})
}

func (h *Handler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	user, perms, err := h.Auth.Login(req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			httputil.Unauthorized(c, "invalid credentials")
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	token, err := middleware.SignToken(h.Cfg.JWTSecret, h.Cfg.JWTExpireH, user.ID, user.Username, perms)
	if err != nil {
		httputil.InternalError(c, "token error")
		return
	}
	httputil.OK(c, model.LoginResponse{Token: token, User: *user})
}

func (h *Handler) Me(c *gin.Context) {
	uid, _ := c.Get(middleware.CtxUserIDKey)
	user, err := h.Auth.GetUser(uid.(uint64))
	if err != nil {
		httputil.NotFound(c, "user not found")
		return
	}
	httputil.OK(c, user)
}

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

func (h *Handler) CreateCluster(c *gin.Context) {
	var req model.CreateClusterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.ClusterService{DB: h.DB, KubeDir: h.Cfg.KubeDir}
	cluster, err := svc.Create(req.Name, req.Kubeconfig)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, cluster)
}

func (h *Handler) GetCluster(c *gin.Context) {
	id := parseID(c)
	svc := &service.ClusterService{DB: h.DB, KubeDir: h.Cfg.KubeDir}
	cluster, err := svc.Get(id)
	if err != nil {
		httputil.NotFound(c, err.Error())
		return
	}
	httputil.OK(c, cluster)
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

func (h *Handler) DeleteCluster(c *gin.Context) {
	id := parseID(c)
	svc := &service.ClusterService{DB: h.DB, KubeDir: h.Cfg.KubeDir}
	if err := svc.Delete(id); err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, nil)
}

func (h *Handler) ClusterNodes(c *gin.Context) {
	id := parseID(c)
	svc := &service.ClusterService{DB: h.DB, KubeDir: h.Cfg.KubeDir}
	nodes, err := svc.ListNodes(id)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, nodes)
}

func (h *Handler) RefreshCluster(c *gin.Context) {
	id := parseID(c)
	svc := &service.ClusterService{DB: h.DB, KubeDir: h.Cfg.KubeDir}
	cluster, err := svc.Refresh(id)
	if err != nil {
		if cluster != nil {
			httputil.Fail(c, 502, 502, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, cluster)
}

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

func (h *Handler) CreateRule(c *gin.Context) {
	var req model.CreateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.RuleService{DB: h.DB}
	rule, err := svc.Create(req)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, rule)
}

func (h *Handler) UpdateRule(c *gin.Context) {
	id := parseID(c)
	var req model.CreateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.RuleService{DB: h.DB}
	rule, err := svc.Update(id, req)
	if err != nil {
		httputil.NotFound(c, err.Error())
		return
	}
	httputil.OK(c, rule)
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

func (h *Handler) ListTasks(c *gin.Context) {
	var q model.TaskListQuery
	_ = c.ShouldBindQuery(&q)
	page, pageSize := service.NormalizePage(q.Page, q.PageSize)
	svc := &service.TaskService{DB: h.DB}
	items, total, err := svc.List(page, pageSize, q.Name, q.ClusterID, q.Status)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, model.PageResult{Items: items, Total: total, Page: page, PageSize: pageSize})
}

func (h *Handler) CreateTask(c *gin.Context) {
	var req model.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.TaskService{DB: h.DB}
	task, err := svc.Create(req)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	h.syncTaskSched(task)
	httputil.OK(c, task)
}

func (h *Handler) GetTask(c *gin.Context) {
	id := parseID(c)
	svc := &service.TaskService{DB: h.DB}
	task, err := svc.Get(id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, task)
}

func (h *Handler) UpdateTask(c *gin.Context) {
	id := parseID(c)
	var req model.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.TaskService{DB: h.DB}
	task, err := svc.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	h.syncTaskSched(task)
	httputil.OK(c, task)
}

func (h *Handler) DeleteTask(c *gin.Context) {
	id := parseID(c)
	svc := &service.TaskService{DB: h.DB}
	if err := svc.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	h.removeTaskSched(id)
	httputil.OK(c, nil)
}

func (h *Handler) RunTask(c *gin.Context) {
	id := parseID(c)
	svc := &service.InspectionService{DB: h.DB}
	inspection, err := svc.Run(id, h.Cfg.AlertWebhook)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, inspection)
}

func (h *Handler) TaskInspections(c *gin.Context) {
	id := parseID(c)
	var q model.PageQuery
	_ = c.ShouldBindQuery(&q)
	svc := &service.TaskService{DB: h.DB}
	items, total, err := svc.ListInspections(id, q.Page, q.PageSize)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, model.PageResult{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize})
}

func (h *Handler) ListAlerts(c *gin.Context) {
	var q model.AlertListQuery
	_ = c.ShouldBindQuery(&q)
	page, pageSize := service.NormalizePageMax(q.Page, q.PageSize, 1000)
	svc := &service.AlertService{DB: h.DB}
	items, total, err := svc.List(page, pageSize, q.Status, q.Level, q.RuleType)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, model.PageResult{Items: items, Total: total, Page: page, PageSize: pageSize})
}

func (h *Handler) PatchAlertStatus(c *gin.Context) {
	id := parseID(c)
	var req model.PatchAlertStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	switch req.Status {
	case "open", "acknowledged", "closed":
	default:
		httputil.BadRequest(c, "status must be open, acknowledged, or closed")
		return
	}
	svc := &service.AlertService{DB: h.DB}
	if err := svc.SetStatus(id, req.Status); err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, nil)
}

func (h *Handler) DeleteAlert(c *gin.Context) {
	id := parseID(c)
	svc := &service.AlertService{DB: h.DB}
	if err := svc.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, nil)
}

func (h *Handler) BatchDeleteAlerts(c *gin.Context) {
	var req model.BatchDeleteAlertsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.AlertService{DB: h.DB}
	n, err := svc.DeleteBatch(req.IDs)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, gin.H{"deleted": n})
}

func (h *Handler) DashboardSummary(c *gin.Context) {
	svc := &service.DashboardService{DB: h.DB}
	summary, err := svc.Summary()
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, summary)
}

func (h *Handler) GenerateReport(c *gin.Context) {
	var req model.GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	svc := &service.ReportService{DB: h.DB}
	report, err := svc.Generate(req.InspectionID)
	if err != nil {
		httputil.NotFound(c, err.Error())
		return
	}
	httputil.OK(c, report)
}

func (h *Handler) ListReports(c *gin.Context) {
	var q model.ReportListQuery
	_ = c.ShouldBindQuery(&q)
	page, pageSize := service.NormalizePage(q.Page, q.PageSize)
	svc := &service.ReportService{DB: h.DB}
	items, total, err := svc.List(page, pageSize, q.Title, q.InspectionID)
	if err != nil {
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, model.PageResult{Items: items, Total: total, Page: page, PageSize: pageSize})
}

func (h *Handler) GetReport(c *gin.Context) {
	id := parseID(c)
	svc := &service.ReportService{DB: h.DB}
	report, err := svc.Get(id)
	if err != nil {
		httputil.NotFound(c, err.Error())
		return
	}
	httputil.OK(c, report)
}

func (h *Handler) DeleteReport(c *gin.Context) {
	id := parseID(c)
	svc := &service.ReportService{DB: h.DB}
	if err := svc.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, nil)
}

func (h *Handler) PushReport(c *gin.Context) {
	id := parseID(c)
	if strings.TrimSpace(h.Cfg.AlertWebhook) == "" {
		httputil.BadRequest(c, "ALERT_WEBHOOK_URL 未配置")
		return
	}
	svc := &service.ReportService{DB: h.DB}
	if err := svc.Push(id, h.Cfg.AlertWebhook); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httputil.NotFound(c, err.Error())
			return
		}
		httputil.InternalError(c, err.Error())
		return
	}
	httputil.OK(c, gin.H{"pushed": true, "report_id": id})
}

func parseID(c *gin.Context) uint64 {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	return id
}
