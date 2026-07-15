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

func TestAlertDeleteBatch(t *testing.T) {
	db := testutil.NewTestDB(t)
	a1 := &model.Alert{Level: "warning", Status: "open", Content: "x"}
	a2 := &model.Alert{Level: "critical", Status: "closed", Content: "y"}
	_ = db.Create(a1).Error
	_ = db.Create(a2).Error
	svc := &service.AlertService{DB: db}
	n, err := svc.DeleteBatch([]uint64{a1.ID, a2.ID})
	if err != nil || n != 2 {
		t.Fatalf("deleted=%d err=%v", n, err)
	}
	var count int64
	db.Model(&model.Alert{}).Count(&count)
	if count != 0 {
		t.Fatalf("want 0 left, got %d", count)
	}
}
