package service_test

import (
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

func TestAuthLoginSuccess(t *testing.T) {
	db := testutil.NewTestDB(t)
	auth := &service.AuthService{DB: db, JWTSecret: "s", JWTExpireH: 1}
	user, perms, err := auth.Login("admin", "admin123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if user.Username != "admin" {
		t.Fatalf("username=%s", user.Username)
	}
	if len(perms) == 0 {
		t.Fatal("expected permissions")
	}
}

func TestAuthLoginWrongPassword(t *testing.T) {
	db := testutil.NewTestDB(t)
	auth := &service.AuthService{DB: db, JWTSecret: "s", JWTExpireH: 1}
	_, _, err := auth.Login("admin", "wrong")
	if err != service.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthLoginUnknownUser(t *testing.T) {
	db := testutil.NewTestDB(t)
	auth := &service.AuthService{DB: db, JWTSecret: "s", JWTExpireH: 1}
	_, _, err := auth.Login("nobody", "admin123")
	if err != service.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}
