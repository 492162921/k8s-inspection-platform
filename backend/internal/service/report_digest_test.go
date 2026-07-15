package service_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

func TestBuiltinRulesCount(t *testing.T) {
	db := testutil.NewTestDB(t)
	if err := service.Seed(db); err != nil {
		t.Fatal(err)
	}
	var n int64
	db.Model(&model.Rule{}).Count(&n)
	if n < 20 {
		t.Fatalf("want >=20 builtin rules after seed, got %d", n)
	}
	if err := service.Seed(db); err != nil {
		t.Fatal(err)
	}
	var n2 int64
	db.Model(&model.Rule{}).Count(&n2)
	if n2 != n {
		t.Fatalf("seed not idempotent: %d -> %d", n, n2)
	}
}

func TestReportDigestWithin200(t *testing.T) {
	db := testutil.NewTestDB(t)
	insp := &model.Inspection{TaskID: 1, Status: "success", AnomalyCount: 5, Summary: "巡检完成"}
	if err := db.Create(insp).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		_ = db.Create(&model.InspectionDetail{
			InspectionID: insp.ID, RuleType: "pod_crash_loop", ResourceType: "pod",
			ResourceName: "ns/very-long-pod-name-" + strings.Repeat("x", 20),
			Message:      "CrashLoopBackOff=true 详细说明很长很长",
			IsAnomaly:    true,
		}).Error
	}
	svc := &service.ReportService{DB: db}
	r, err := svc.Generate(insp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if r.ContentMD == "" {
		t.Fatal("full content empty")
	}
	if r.Digest == "" {
		t.Fatal("digest empty")
	}
	if utf8.RuneCountInString(r.Digest) > 200 {
		t.Fatalf("digest too long: %d runes: %q", utf8.RuneCountInString(r.Digest), r.Digest)
	}
	if !strings.Contains(r.Digest, "日志") || !strings.Contains(r.Digest, "信息") {
		t.Fatalf("digest missing keywords: %q", r.Digest)
	}
}
