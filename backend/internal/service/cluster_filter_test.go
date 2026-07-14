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
