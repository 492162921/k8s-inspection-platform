package service_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

// TestInspectionRunDetectsAnomalies 异常模拟：stub 数据 node-2 CPU 88% 应触发告警
func TestInspectionRunDetectsAnomalies(t *testing.T) {
	db := testutil.NewTestDB(t)

	clusterSvc := &service.ClusterService{DB: db, KubeDir: t.TempDir()}
	cluster, err := clusterSvc.Create("test", "apiVersion: v1\nkind: Config")
	if err != nil {
		t.Fatalf("create cluster: %v", err)
	}

	var rules []model.Rule
	if err := db.Find(&rules).Error; err != nil || len(rules) == 0 {
		t.Fatal("no seeded rules")
	}
	ruleIDs := make([]uint64, 0, len(rules))
	for _, r := range rules {
		ruleIDs = append(ruleIDs, r.ID)
	}

	taskSvc := &service.TaskService{DB: db}
	task, err := taskSvc.Create(model.CreateTaskRequest{
		Name: "t1", ClusterID: cluster.ID, CronExpr: "*/5 * * * *", RuleIDs: ruleIDs,
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	inspSvc := &service.InspectionService{DB: db}
	inspection, err := inspSvc.Run(task.ID, "")
	if err != nil {
		t.Fatalf("run inspection: %v", err)
	}
	if inspection.AnomalyCount <= 0 {
		t.Fatalf("expected anomalies, got %d", inspection.AnomalyCount)
	}
	if inspection.Status != "success" {
		t.Fatalf("status=%s", inspection.Status)
	}

	var alertCount int64
	db.Model(&model.Alert{}).Where("inspection_id = ?", inspection.ID).Count(&alertCount)
	if alertCount == 0 {
		t.Fatal("expected alerts created")
	}
}

func TestReportGenerateTemplate(t *testing.T) {
	db := testutil.NewTestDB(t)
	clusterSvc := &service.ClusterService{DB: db, KubeDir: t.TempDir()}
	cluster, _ := clusterSvc.Create("c", "kube")
	var rules []model.Rule
	db.Find(&rules)
	ids := []uint64{rules[0].ID}
	task, _ := (&service.TaskService{DB: db}).Create(model.CreateTaskRequest{
		Name: "t", ClusterID: cluster.ID, RuleIDs: ids,
	})
	inspection, _ := (&service.InspectionService{DB: db}).Run(task.ID, "")

	rptSvc := &service.ReportService{DB: db}
	report, err := rptSvc.Generate(inspection.ID)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if report.ContentMD == "" {
		t.Fatal("empty report")
	}
	if report.Source != "template" {
		t.Fatalf("source=%s", report.Source)
	}
}

func TestRuleThresholdUpdate(t *testing.T) {
	db := testutil.NewTestDB(t)
	ruleSvc := &service.RuleService{DB: db}
	rules, _, _ := ruleSvc.List(1, 20, "", "", nil)
	if len(rules) == 0 {
		t.Fatal("no rules")
	}
	updated, err := ruleSvc.Update(rules[0].ID, model.CreateRuleRequest{
		Name: rules[0].Name, RuleType: "node_cpu", Threshold: 50, Scope: "cluster",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Threshold != 50 {
		t.Fatalf("threshold=%v", updated.Threshold)
	}
}
