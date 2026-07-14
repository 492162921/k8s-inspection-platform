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
