package service_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

func TestAlertList_FilterByLevel(t *testing.T) {
	db := testutil.NewTestDB(t)
	_ = db.Create(&model.Alert{Level: "critical", Status: "open", RuleType: "node_cpu", Content: "a"}).Error
	_ = db.Create(&model.Alert{Level: "warning", Status: "open", RuleType: "pod_restart", Content: "b"}).Error
	svc := &service.AlertService{DB: db}
	items, total, err := svc.List(1, 20, "", "critical", "")
	if err != nil || total != 1 || len(items) != 1 || items[0].Level != "critical" {
		t.Fatalf("total=%d err=%v items=%v", total, err, items)
	}
}

func TestAlertDelete(t *testing.T) {
	db := testutil.NewTestDB(t)
	a := &model.Alert{Level: "warning", Status: "open", Content: "x"}
	_ = db.Create(a).Error
	svc := &service.AlertService{DB: db}
	if err := svc.Delete(a.ID); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&model.Alert{}).Count(&count)
	if count != 0 {
		t.Fatalf("count=%d", count)
	}
}
