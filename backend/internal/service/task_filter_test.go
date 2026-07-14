package service_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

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

func TestTaskDelete_ClearsRuleAssociations(t *testing.T) {
	db := testutil.NewTestDB(t)
	clusterSvc := &service.ClusterService{DB: db, KubeDir: t.TempDir()}
	cluster, err := clusterSvc.Create("c1", "apiVersion: v1\nkind: Config")
	if err != nil {
		t.Fatalf("create cluster: %v", err)
	}

	ruleSvc := &service.RuleService{DB: db}
	rule, err := ruleSvc.Create(model.CreateRuleRequest{
		Name: "isolatable", RuleType: "node_cpu", Threshold: 80, Scope: "cluster",
	})
	if err != nil {
		t.Fatalf("create rule: %v", err)
	}

	taskSvc := &service.TaskService{DB: db}
	task, err := taskSvc.Create(model.CreateTaskRequest{
		Name: "t1", ClusterID: cluster.ID, CronExpr: "*/5 * * * *", RuleIDs: []uint64{rule.ID},
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	if err := taskSvc.Delete(task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if err := ruleSvc.Delete(rule.ID); err != nil {
		t.Fatalf("delete rule after task delete: %v", err)
	}
}
