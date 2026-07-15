package service

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
)

func TestMergePermissions(t *testing.T) {
	roles := []model.Role{
		{PermissionsJSON: `["cluster:read","task:read"]`},
		{PermissionsJSON: `["cluster:write","task:read"]`},
	}
	perms := MergePermissions(roles)
	if len(perms) != 3 {
		t.Fatalf("expected 3 unique perms, got %d", len(perms))
	}
}

func TestNormalizePage(t *testing.T) {
	p, s := NormalizePage(0, 200)
	if p != 1 || s != 20 {
		t.Fatalf("unexpected page normalize: %d %d", p, s)
	}
	p, s = NormalizePageMax(2, 1000, 1000)
	if p != 2 || s != 1000 {
		t.Fatalf("NormalizePageMax: %d %d", p, s)
	}
}
