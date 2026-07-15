package service

import (
	"context"
	"fmt"
	"log"
	"sort"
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
	if r.Threshold == 0 && !zeroThresholdRuleType(req.RuleType) {
		r.Threshold = 80
	}
	if r.Scope == "" {
		r.Scope = "cluster"
	}
	return r, s.DB.Create(r).Error
}

func zeroThresholdRuleType(ruleType string) bool {
	switch ruleType {
	case "pod_not_running", "node_not_ready",
		"node_disk_pressure", "node_memory_pressure", "node_pid_pressure",
		"node_network_unavailable", "node_unschedulable",
		"pod_pending", "pod_failed", "pod_unknown", "pod_oomkilled",
		"pod_image_pull_backoff", "pod_crash_loop", "pod_not_ready",
		"pod_evicted", "container_not_ready":
		return true
	default:
		return false
	}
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
		ruleType := normalizeRuleType(rule.RuleType)
		switch ruleType {
		case "node_cpu":
			for _, n := range nodes {
				isAnomaly := n.CPUPercent > rule.Threshold
				d := model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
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
					InspectionID: inspection.ID, RuleType: ruleType,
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
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("Restarts %d", p.Restarts), IsAnomaly: isAnomaly, MetricValue: float64(p.Restarts),
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_restart_high":
			for _, p := range pods {
				isAnomaly := float64(p.Restarts) > rule.Threshold
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("High restarts %d", p.Restarts), IsAnomaly: isAnomaly, MetricValue: float64(p.Restarts),
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_not_running":
			for _, p := range pods {
				isAnomaly := p.Phase != "Running" && p.Phase != "Succeeded"
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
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
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("Ready=%v", n.Ready), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "node_disk_pressure":
			for _, n := range nodes {
				isAnomaly := n.DiskPressure
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("DiskPressure=%v", n.DiskPressure), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "node_memory_pressure":
			for _, n := range nodes {
				isAnomaly := n.MemoryPressure
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("MemoryPressure=%v", n.MemoryPressure), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "node_pid_pressure":
			for _, n := range nodes {
				isAnomaly := n.PIDPressure
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("PIDPressure=%v", n.PIDPressure), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "node_network_unavailable":
			for _, n := range nodes {
				isAnomaly := n.NetworkUnavailable
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("NetworkUnavailable=%v", n.NetworkUnavailable), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "node_unschedulable":
			for _, n := range nodes {
				isAnomaly := n.Unschedulable
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "node", ResourceName: n.Name,
					Message: fmt.Sprintf("Unschedulable=%v", n.Unschedulable), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_pending":
			for _, p := range pods {
				isAnomaly := p.Phase == "Pending"
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: "Phase Pending", IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_failed":
			for _, p := range pods {
				isAnomaly := p.Phase == "Failed"
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: "Phase Failed", IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_unknown":
			for _, p := range pods {
				isAnomaly := p.Phase == "Unknown"
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: "Phase Unknown", IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_oomkilled":
			for _, p := range pods {
				isAnomaly := p.OOMKilled
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("OOMKilled=%v", p.OOMKilled), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_image_pull_backoff":
			for _, p := range pods {
				isAnomaly := p.ImagePullBackOff
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("ImagePullBackOff=%v", p.ImagePullBackOff), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_crash_loop":
			for _, p := range pods {
				isAnomaly := p.CrashLoopBackOff
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("CrashLoopBackOff=%v", p.CrashLoopBackOff), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_not_ready":
			for _, p := range pods {
				isAnomaly := p.Phase == "Running" && !p.Ready
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("Ready=%v", p.Ready), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "pod_evicted":
			for _, p := range pods {
				isAnomaly := p.Evicted
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("Evicted=%v", p.Evicted), IsAnomaly: isAnomaly,
				})
				if isAnomaly {
					anomalyCount++
				}
			}
		case "container_not_ready":
			for _, p := range pods {
				isAnomaly := p.ContainerNotReady && p.Phase == "Running"
				details = append(details, model.InspectionDetail{
					InspectionID: inspection.ID, RuleType: ruleType,
					ResourceType: "pod", ResourceName: p.Namespace + "/" + p.Name,
					Message: fmt.Sprintf("ContainerNotReady=%v", p.ContainerNotReady), IsAnomaly: isAnomaly,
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
		collectedAt := inspection.StartedAt
		if collectedAt.IsZero() {
			collectedAt = time.Now()
		}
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
				CollectedAt: collectedAt,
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
	page, pageSize = NormalizePageMax(page, pageSize, 1000)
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
	err := q.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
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
	if err := s.DB.First(&inspection, inspectionID).Error; err != nil {
		return nil, ErrNotFound
	}
	var details []model.InspectionDetail
	s.DB.Where("inspection_id = ?", inspectionID).Order("is_anomaly desc, id asc").Find(&details)

	var task model.Task
	_ = s.DB.Preload("Cluster").Preload("Rules").First(&task, inspection.TaskID).Error

	clusterName := "-"
	taskName := fmt.Sprintf("#%d", inspection.TaskID)
	if task.ID != 0 {
		taskName = task.Name
		if task.Cluster != nil {
			clusterName = task.Cluster.Name
		}
	}

	started := inspection.StartedAt.Format("2006-01-02 15:04:05")
	finished := "-"
	duration := "-"
	if inspection.FinishedAt != nil {
		finished = inspection.FinishedAt.Format("2006-01-02 15:04:05")
		duration = inspection.FinishedAt.Sub(inspection.StartedAt).Round(time.Millisecond).String()
	}

	var anomalies []model.InspectionDetail
	var normals int
	byRule := map[string]int{}
	byLevelHint := map[string]int{} // critical-ish vs warning by rule type naming
	for _, d := range details {
		if d.IsAnomaly {
			anomalies = append(anomalies, d)
			byRule[d.RuleType]++
			if strings.Contains(d.RuleType, "not") {
				byLevelHint["critical"]++
			} else {
				byLevelHint["warning"]++
			}
		} else {
			normals++
		}
	}

	health := "健康"
	if inspection.AnomalyCount > 0 {
		health = "存在异常"
	}
	if inspection.AnomalyCount >= 20 {
		health = "需重点关注"
	}

	var sb strings.Builder
	sb.WriteString("# Kubernetes 集群巡检报告\n\n")
	sb.WriteString("---\n\n")
	sb.WriteString("## 一、报告信息\n\n")
	sb.WriteString("| 项目 | 内容 |\n| --- | --- |\n")
	sb.WriteString(fmt.Sprintf("| 报告标题 | %s 集群巡检报告 |\n", clusterName))
	sb.WriteString(fmt.Sprintf("| 巡检编号 | #%d |\n", inspection.ID))
	sb.WriteString(fmt.Sprintf("| 关联任务 | %s（ID=%d） |\n", taskName, inspection.TaskID))
	sb.WriteString(fmt.Sprintf("| 目标集群 | %s |\n", clusterName))
	sb.WriteString(fmt.Sprintf("| 开始时间 | %s |\n", started))
	sb.WriteString(fmt.Sprintf("| 结束时间 | %s |\n", finished))
	sb.WriteString(fmt.Sprintf("| 执行耗时 | %s |\n", duration))
	sb.WriteString(fmt.Sprintf("| 巡检状态 | %s |\n", inspection.Status))
	sb.WriteString(fmt.Sprintf("| 生成时间 | %s |\n\n", time.Now().Format("2006-01-02 15:04:05")))

	sb.WriteString("## 二、执行结论\n\n")
	sb.WriteString(fmt.Sprintf("**总体结论：%s**\n\n", health))
	sb.WriteString(fmt.Sprintf("本次巡检共检查指标项 **%d** 条，其中异常 **%d** 条，正常 **%d** 条。",
		len(details), len(anomalies), normals))
	if inspection.Summary != "" {
		sb.WriteString(fmt.Sprintf("系统摘要：%s\n\n", inspection.Summary))
	} else {
		sb.WriteString("\n\n")
	}

	sb.WriteString("### 2.1 规则命中统计\n\n")
	if len(byRule) == 0 {
		sb.WriteString("本次未触发任何异常规则。\n\n")
	} else {
		sb.WriteString("| 规则类型 | 异常数量 |\n| --- | ---: |\n")
		keys := make([]string, 0, len(byRule))
		for k := range byRule {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("| `%s` | %d |\n", k, byRule[k]))
		}
		sb.WriteString("\n")
		sb.WriteString(fmt.Sprintf("其中偏 critical 类（如 NotReady / 非 Running）约 **%d** 项，其余 warning 类约 **%d** 项。\n\n",
			byLevelHint["critical"], byLevelHint["warning"]))
	}

	sb.WriteString("## 三、异常明细\n\n")
	if len(anomalies) == 0 {
		sb.WriteString("未发现需处置的异常项。集群在当前规则集下运行正常。\n\n")
	} else {
		sb.WriteString("| 序号 | 规则 | 资源类型 | 资源名称 | 观测结果 |\n| ---: | --- | --- | --- | --- |\n")
		limit := len(anomalies)
		if limit > 50 {
			limit = 50
		}
		for i := 0; i < limit; i++ {
			d := anomalies[i]
			sb.WriteString(fmt.Sprintf("| %d | `%s` | %s | %s | %s |\n",
				i+1, d.RuleType, d.ResourceType, d.ResourceName, d.Message))
		}
		if len(anomalies) > 50 {
			sb.WriteString(fmt.Sprintf("\n> 另有 %d 条异常未完整列出，请在告警中心按巡检编号筛选查看。\n", len(anomalies)-50))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## 四、处置与改进建议\n\n")
	if len(anomalies) == 0 {
		sb.WriteString("1. 保持现有巡检频率与规则阈值配置。\n")
		sb.WriteString("2. 建议定期复核 RBAC 与 kubeconfig 权限，确保巡检只读账号可用。\n")
		sb.WriteString("3. 若需观测 CPU/内存利用率，请确认集群已部署 metrics-server。\n\n")
	} else {
		sb.WriteString("1. **优先处理**节点 NotReady、Pod 非 Running 等可用性类异常，确认节点网络与 kubelet 状态。\n")
		sb.WriteString("2. 对 Pod 重启超阈项，结合事件与容器日志定位探针失败、OOM 或镜像拉取问题。\n")
		sb.WriteString("3. 对资源水位类告警，评估 HPA/容量扩容或优化工作负载资源请求与限制。\n")
		sb.WriteString("4. 在平台「告警中心」闭环处理：确认 → 关闭；重大项请同步运维值班记录。\n")
		sb.WriteString("5. 建议在下一周期对比异常数量趋势，评估治理效果。\n\n")
	}

	sb.WriteString("## 五、附录\n\n")
	sb.WriteString("- 本报告由 **KubePulse / 曜石巡检平台** 自动或人工生成。\n")
	sb.WriteString("- 报告基于巡检当时只读采样结果，不构成对生产变更的执行指令。\n")
	sb.WriteString("- 钉钉推送使用下方「推送摘要」（≤200 字）；完整正文请在平台查看。\n")

	digest := buildReportDigest(clusterName, inspection.ID, health, anomalies, 200)

	title := fmt.Sprintf("%s 巡检报告 · #%d · %s", clusterName, inspection.ID, time.Now().Format("2006-01-02"))
	report := &model.Report{
		InspectionID: inspectionID,
		Title:        title,
		ContentMD:    sb.String(),
		Digest:       digest,
		Source:       "template",
	}
	return report, s.DB.Create(report).Error
}

const reportDigestMaxRunes = 200

// buildReportDigest 生成钉钉推送专用摘要（含关键词），按 rune 截断至 maxRunes。
func buildReportDigest(clusterName string, inspectionID uint64, health string, anomalies []model.InspectionDetail, maxRunes int) string {
	if maxRunes <= 0 {
		maxRunes = reportDigestMaxRunes
	}
	var b strings.Builder
	b.WriteString("【日志】【信息】")
	b.WriteString(fmt.Sprintf("%s巡检#%d：%s，异常%d项。", emptyDashDigest(clusterName), inspectionID, health, len(anomalies)))
	if len(anomalies) > 0 {
		b.WriteString("样例:")
		for i, d := range anomalies {
			if i >= 3 {
				break
			}
			if i > 0 {
				b.WriteString("；")
			}
			b.WriteString(d.ResourceName)
			b.WriteString(" ")
			b.WriteString(d.Message)
		}
		if len(anomalies) > 3 {
			b.WriteString(fmt.Sprintf("等共%d项", len(anomalies)))
		}
		b.WriteString("。详平台。")
	} else {
		b.WriteString("集群运行正常。")
	}
	return truncateRunes(b.String(), maxRunes)
}

func emptyDashDigest(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return s
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + "…"
}

func normalizeRuleType(ruleType string) string {
	switch ruleType {
	case "cpu_high":
		return "node_cpu"
	case "mem_high":
		return "node_memory"
	default:
		return ruleType
	}
}

func (s *ReportService) Get(id uint64) (*model.Report, error) {
	var r model.Report
	if err := s.DB.First(&r, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &r, nil
}

func (s *ReportService) Push(id uint64, webhookURL string) error {
	r, err := s.Get(id)
	if err != nil {
		return err
	}
	digest := strings.TrimSpace(r.Digest)
	if digest == "" {
		digest = truncateRunes(
			fmt.Sprintf("【日志】【信息】%s（报告#%d 巡检#%d）。请在平台查看完整报告。", r.Title, r.ID, r.InspectionID),
			reportDigestMaxRunes,
		)
	}
	return notify.PostReportWebhook(webhookURL, r.Title, digest, r.ID, r.InspectionID)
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
