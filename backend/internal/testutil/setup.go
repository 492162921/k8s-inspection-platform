package testutil

import (
	"path/filepath"
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/config"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewTestDB 创建隔离的 SQLite 测试库（每个测试独立文件）
func NewTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Role{}, &model.User{}, &model.Cluster{}, &model.Rule{},
		&model.Task{}, &model.Inspection{}, &model.InspectionDetail{},
		&model.Alert{}, &model.Report{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := service.Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	// Windows 下需在测试结束前关闭连接，否则 TempDir 清理会因文件占用失败
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

// TestConfig 返回测试用配置
func TestConfig() *config.Config {
	return &config.Config{
		AppPort:    "8080",
		AppEnv:     "test",
		DBDriver:   "sqlite",
		JWTSecret:  "test-jwt-secret",
		JWTExpireH: 24,
		KubeDir:    "./data/kubeconfigs-test",
	}
}
