package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/k8s"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/notify"
	"gorm.io/gorm"
)

type AuthService struct {
	DB         *gorm.DB
	JWTSecret  string
	JWTExpireH int
}

func (s *AuthService) Login(username, password string) (*model.User, []string, error) {
	var user model.User
	if err := s.DB.Preload("Roles").Where("username = ? AND status = ?", username, "active").First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}
	if err := bcryptCompare(user.PasswordHash, password); err != nil {
		return nil, nil, ErrInvalidCredentials
	}
	return &user, MergePermissions(user.Roles), nil
}

func (s *AuthService) GetUser(id uint64) (*model.User, error) {
	var user model.User
	if err := s.DB.Preload("Roles").First(&user, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &user, nil
}

type ClusterService struct {
	DB      *gorm.DB
	KubeDir string
}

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

func (s *ClusterService) Create(name, kubeconfig string) (*model.Cluster, error) {
	path, err := SaveKubeconfig(s.KubeDir, fmt.Sprintf("cluster-%d", time.Now().UnixNano()), kubeconfig)
	if err != nil {
		return nil, err
	}
	inspector := k8s.NewInspector(path)
	status := "connected"
	version := ""
	nodeCount := 0
	if err := inspector.TestConnection(context.Background()); err != nil {
		status = "disconnected"
	} else {
		version, _ = inspector.GetVersion(context.Background())
		nodes, _ := inspector.ListNodes(context.Background())
		nodeCount = len(nodes)
	}
	c := &model.Cluster{Name: name, KubeconfigPath: path, Status: status, K8sVersion: version, NodeCount: nodeCount}
	if err := s.DB.Create(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}

func (s *ClusterService) Get(id uint64) (*model.Cluster, error) {
	var c model.Cluster
	if err := s.DB.First(&c, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &c, nil
}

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

func (s *ClusterService) Delete(id uint64) error {
	return s.DB.Delete(&model.Cluster{}, id).Error
}

// Refresh 重新用 kubeconfig 探测版本与节点数（升级 client-go 后需对已接入集群点一次刷新）
func (s *ClusterService) Refresh(id uint64) (*model.Cluster, error) {
	c, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	inspector := k8s.NewInspector(c.KubeconfigPath)
	if err := inspector.TestConnection(context.Background()); err != nil {
		c.Status = "disconnected"
		c.K8sVersion = ""
		c.NodeCount = 0
		_ = s.DB.Save(c)
		return c, fmt.Errorf("connect failed: %w", err)
	}
	c.Status = "connected"
	if v, err := inspector.GetVersion(context.Background()); err == nil {
		c.K8sVersion = v
	}
	if nodes, err := inspector.ListNodes(context.Background()); err == nil {
		c.NodeCount = len(nodes)
	}
	if err := s.DB.Save(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}

func (s *ClusterService) ListNodes(id uint64) ([]k8s.NodeInfo, error) {
	c, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	inspector := k8s.NewInspector(c.KubeconfigPath)
	return inspector.ListNodes(context.Background())
}

func (s *ClusterService) ListNamespaces(id uint64) ([]k8s.PodInfo, error) {
	c, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	inspector := k8s.NewInspector(c.KubeconfigPath)
	return inspector.ListPods(context.Background(), "")
}

type RuleService struct {
	DB *gorm.DB
}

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

func (s *RuleService) Create(req model.CreateRuleRequest) (*model.Rule, error) {
	r := &model.Rule{
		Name: req.Name, RuleType: req.RuleType, Threshold: req.Threshold,
		Scope: req.Scope, Namespace: req.Namespace, Enabled: true,
	}
	if r.Threshold == 0 && req.RuleType != "pod_not_running" && req.RuleType != "node_not_ready" {
		r.Threshold = 80
	}
	if r.Scope == "" {
		r.Scope = "cluster"
	}
	return r, s.DB.Create(r).Error
}

func (s *RuleService) Update(id uint64, req model.CreateRuleRequest) (*model.Rule, error) {
	var r model.Rule
	if err := s.DB.First(&r, id).Error; err != nil {
		return nil, ErrNotFound
	}
	r.Name = req.Name
	r.RuleType = req.RuleType
	r.Threshold = req.Threshold
	r.Scope = req.Scope
	r.Namespace = req.Namespace
	return &r, s.DB.Save(&r).Error
}

func (s *RuleService) SetEnabled(id uint64, enabled bool) error {
	return s.DB.Model(&model.Rule{}).Where("id = ?", id).Update("enabled", enabled).Error
}

type TaskService struct {
	DB *gorm.DB
}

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
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		var insp model.Inspection
		if e := s.DB.Where("task_id = ?", items[i].ID).Order("id desc").First(&insp).Error; e == nil {
			items[i].LastInspection = &insp
		}
	}
	return items, total, nil
}

func (s *TaskService) Create(req model.CreateTaskRequest) (*model.Task, error) {
	var rules []model.Rule
	if err := s.DB.Where("id IN ?", req.RuleIDs).Find(&rules).Error; err != nil {
		return nil, err
	}
	t := &model.Task{
		Name: req.Name, ClusterID: req.ClusterID, CronExpr: req.CronExpr,
		ScheduleType: "cron", Status: "active", Rules: rules,
	}
	return t, s.DB.Create(t).Error
}

func (s *TaskService) Get(id uint64) (*model.Task, error) {
	var t model.Task
	if err := s.DB.Preload("Cluster").Preload("Rules").First(&t, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &t, nil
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

func (s *TaskService) Delete(id uint64) error {
	t, err := s.Get(id)
	if err != nil {
		return err
	}
	if err := s.DB.Model(t).Association("Rules").Clear(); err != nil {
		return err
	}
	res := s.DB.Delete(&model.Task{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *TaskService) SetStatus(id uint64, status string) error {
	return s.DB.Model(&model.Task{}).Where("id = ?", id).Update("status", status).Error
}

func (s *TaskService) ListInspections(taskID uint64, page, pageSize int) ([]model.Inspection, int64, error) {
	page, pageSize = NormalizePage(page, pageSize)
	var items []model.Inspection
	var total int64
	s.DB.Model(&model.Inspection{}).Where("task_id = ?", taskID).Count(&total)
	err := s.DB.Where("task_id = ?", taskID).Order("id desc").
		Offset((page-1)*pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

type InspectionService struct {
	DB *gorm.DB
}

func (s *InspectionService) Run(taskID uint64, alertWebhook string) (*model.Inspection, error) {
	var task model.Task
	if err := s.DB.Preload("Cluster").Preload("Rules").First(&task, taskID).Error; err != nil {
		return nil, ErrNotFound
	}
	if task.Cluster == nil {
		return nil, fmt.Errorf("task has no cluster")
	}
	inspector := k8s.NewInspector(task.Cluster.KubeconfigPath)
	nodes, err := inspector.ListNodes(context.Background())
	if err != nil {
		return nil, fmt.Errorf("list nodes: %w", err)
	}
	pods, err := inspector.ListPods(context.Background(), "")
	if err != nil {
		return nil, fmt.Errorf("list pods: %w", err)
	}

	inspection := &model.Inspection{TaskID: taskID, Status: "running", StartedAt: time.Now()}
	if err := s.DB.Create(inspection).Error; err != nil {
		return nil, err
	}

	var details []model.InspectionDetail
	anomalyCount := 0

	for _, rule := range task.Rules {
		if !rule.Enabled {
			continue
		}
		switch rule.RuleType {
		case "node_cpu":
			for _, n := range nodes {
				isAnomaly := n.CPUPercent > rule.Threshold
				d := model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: rule.RuleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("CPU %.1f%%", n.CPUPercent), IsAnomaly: isAnomaly, MetricValue: n.CPUPercent,
				}
				details = append(details, d)
				if isAnomaly {
					anomalyCount++
				}
			}
		case "node_memory":
			for _, n := range nodes {
				isAnomaly := n.MemPercent > rule.Threshold
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: rule.RuleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("Memory %.1f%%", n.MemPercent), IsAnomaly: isAnomaly, MetricValue: n.MemPercent,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_restart":
			for _, p := range pods {
				isAnomaly := float64(p.Restarts) > rule.Threshold
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: rule.RuleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("Restarts %d", p.Restarts), IsAnomaly: isAnomaly, MetricValue: float64(p.Restarts),
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_not_running":
			for _, p := range pods {
				isAnomaly := p.Phase != "Running"
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: rule.RuleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: "Phase " + p.Phase, IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "node_not_ready":
			for _, n := range nodes {
				isAnomaly := !n.Ready
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: rule.RuleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("Ready=%v", n.Ready), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		}
	}

	if len(details) > 0 {
		s.DB.Create(&details)
	}

	now := time.Now()
	summary := fmt.Sprintf("巡检完成，共 %d 项，异常 %d 项", len(details), anomalyCount)
	inspection.AnomalyCount = anomalyCount
	inspection.Summary = summary
	inspection.Status = "success"
	inspection.FinishedAt = &now
	s.DB.Save(inspection)

	if anomalyCount > 0 {
		var samples []string
		for _, d := range details {
			if !d.IsAnomaly {
				continue
			}
			level := "warning"
			if strings.Contains(d.RuleType, "not") {
				level = "critical"
			}
			alert := model.Alert{
				InspectionID: inspection.ID, RuleType: d.RuleType, Level: level,
				Status: "open", Content: d.ResourceName + ": " + d.Message,
			}
			s.DB.Create(&alert)
			if len(samples) < 5 {
				samples = append(samples, d.ResourceName+": "+d.Message)
			}
		}
		if strings.TrimSpace(alertWebhook) != "" {
			clusterName := ""
			if task.Cluster != nil {
				clusterName = task.Cluster.Name
			}
			if err := notify.PostAlertWebhook(alertWebhook, notify.AlertPayload{
				TaskID: task.ID, TaskName: task.Name, ClusterName: clusterName,
				InspectionID: inspection.ID, AnomalyCount: anomalyCount,
				Summary: summary, Samples: samples,
			}); err != nil {
				log.Printf("webhook: send failed task=%d inspection=%d: %v", task.ID, inspection.ID, err)
			} else {
				log.Printf("webhook: sent task=%d inspection=%d anomalies=%d", task.ID, inspection.ID, anomalyCount)
			}
		}
	}

	return inspection, nil
}

type AlertService struct {
	DB *gorm.DB
}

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

func (s *AlertService) SetStatus(id uint64, status string) error {
	return s.DB.Model(&model.Alert{}).Where("id = ?", id).Update("status", status).Error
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

func (s *AlertService) DeleteBatch(ids []uint64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	res := s.DB.Where("id IN ?", ids).Delete(&model.Alert{})
	return res.RowsAffected, res.Error
}

type DashboardService struct {
	DB *gorm.DB
}

func (s *DashboardService) Summary() (*model.DashboardSummary, error) {
	var summary model.DashboardSummary
	s.DB.Model(&model.Cluster{}).Count(&summary.ClusterCount)
	var nodeSum int64
	s.DB.Model(&model.Cluster{}).Select("COALESCE(SUM(node_count),0)").Scan(&nodeSum)
	summary.NodeCount = nodeSum
	today := time.Now().Truncate(24 * time.Hour)
	s.DB.Model(&model.Inspection{}).Where("started_at >= ?", today).Count(&summary.TodayInspections)
	s.DB.Model(&model.Alert{}).Where("status = ?", "open").Count(&summary.ActiveAlerts)
	return &summary, nil
}

type ReportService struct {
	DB *gorm.DB
}

func (s *ReportService) Generate(inspectionID uint64) (*model.Report, error) {
	var inspection model.Inspection
	if err := s.DB.Preload("Details").First(&inspection, inspectionID).Error; err != nil {
		return nil, ErrNotFound
	}
	var details []model.InspectionDetail
	s.DB.Where("inspection_id = ?", inspectionID).Find(&details)

	var sb strings.Builder
	sb.WriteString("# 巡检报告\n\n")
	sb.WriteString(fmt.Sprintf("## 健康总结\n\n巡检 ID %d，异常 %d 项。\n\n", inspection.ID, inspection.AnomalyCount))
	sb.WriteString("## 异常项清单\n\n")
	hasAnomaly := false
	for _, d := range details {
		if d.IsAnomaly {
			hasAnomaly = true
			sb.WriteString(fmt.Sprintf("- **%s** %s: %s\n", d.RuleType, d.ResourceName, d.Message))
		}
	}
	if !hasAnomaly {
		sb.WriteString("未发现异常。\n")
	}
	sb.WriteString("\n## 处置建议\n\n")
	if hasAnomaly {
		sb.WriteString("请优先处理 critical 级别告警，并复核资源水位与 Pod 重启原因。\n")
	} else {
		sb.WriteString("集群状态良好，建议保持当前巡检频率。\n")
	}

	report := &model.Report{
		InspectionID: inspectionID,
		Title:        fmt.Sprintf("巡检报告 #%d", inspectionID),
		ContentMD:    sb.String(),
		Source:       "template",
	}
	return report, s.DB.Create(report).Error
}

func (s *ReportService) Get(id uint64) (*model.Report, error) {
	var r model.Report
	if err := s.DB.First(&r, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &r, nil
}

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

// bcryptCompare wraps bcrypt to keep auth_service import clean
func bcryptCompare(hash, password string) error {
	return bcryptCompareImpl(hash, password)
}
