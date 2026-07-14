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
