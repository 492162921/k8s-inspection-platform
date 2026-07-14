package service_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

func TestReportList_FilterByTitleAndInspectionID(t *testing.T) {
	db := testutil.NewTestDB(t)
	_ = db.Create(&model.Report{InspectionID: 1, Title: "巡检报告 #1", ContentMD: "a", Source: "template"}).Error
	_ = db.Create(&model.Report{InspectionID: 2, Title: "周报 summary", ContentMD: "b", Source: "template"}).Error
	svc := &service.ReportService{DB: db}

	items, total, err := svc.List(1, 20, "巡检", 0)
	if err != nil || total != 1 || len(items) != 1 || items[0].Title != "巡检报告 #1" {
		t.Fatalf("title filter: total=%d err=%v items=%v", total, err, items)
	}

	items, total, err = svc.List(1, 20, "", 2)
	if err != nil || total != 1 || len(items) != 1 || items[0].InspectionID != 2 {
		t.Fatalf("inspection_id filter: total=%d err=%v items=%v", total, err, items)
	}
}

func TestReportDelete(t *testing.T) {
	db := testutil.NewTestDB(t)
	r := &model.Report{InspectionID: 1, Title: "to-delete", ContentMD: "x", Source: "template"}
	_ = db.Create(r).Error
	svc := &service.ReportService{DB: db}
	if err := svc.Delete(r.ID); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&model.Report{}).Count(&count)
	if count != 0 {
		t.Fatalf("count=%d", count)
	}
}
