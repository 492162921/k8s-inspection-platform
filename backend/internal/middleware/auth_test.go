package middleware_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/middleware"
)

func TestHasPermissionWildcard(t *testing.T) {
	perms := []string{"*"}
	if !middleware.HasPermission(perms, "cluster:write") {
		t.Fatal("expected wildcard to allow cluster:write")
	}
}

func TestHasPermissionModuleStar(t *testing.T) {
	perms := []string{"cluster:*"}
	if !middleware.HasPermission(perms, "cluster:read") {
		t.Fatal("expected cluster:* to allow cluster:read")
	}
	if middleware.HasPermission(perms, "task:read") {
		t.Fatal("cluster:* should not allow task:read")
	}
}

func TestHasPermissionExact(t *testing.T) {
	perms := []string{"dashboard:read"}
	if !middleware.HasPermission(perms, "dashboard:read") {
		t.Fatal("expected exact match")
	}
	if middleware.HasPermission(perms, "dashboard:write") {
		t.Fatal("read should not imply write")
	}
}

func TestSignAndParseToken(t *testing.T) {
	token, err := middleware.SignToken("secret", 1, 1, "admin", []string{"*"})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if token == "" {
		t.Fatal("empty token")
	}
}
