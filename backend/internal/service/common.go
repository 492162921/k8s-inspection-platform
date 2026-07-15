package service

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrConflict = errors.New("conflict")

type Services struct {
	DB     *gorm.DB
	Config interface {
		JWTSecret() string
		JWTExpireH() int
		KubeDir() string
	}
}

type appConfig interface {
	JWTSecret() string
	JWTExpireH() int
	KubeDir() string
}

// Seed 初始化角色、内置规则与默认管理员
func Seed(db *gorm.DB) error {
	roles := []model.Role{
		{Name: "admin", PermissionsJSON: `["*"]`},
		{Name: "operator", PermissionsJSON: `["cluster:*","rule:*","task:*","alert:*","dashboard:read","report:*"]`},
		{Name: "viewer", PermissionsJSON: `["cluster:read","alert:read","dashboard:read","report:read","task:read"]`},
	}
	for _, r := range roles {
		var existing model.Role
		if err := db.Where("name = ?", r.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&r).Error; err != nil {
				return err
			}
		}
	}

	var adminRole model.Role
	if err := db.Where("name = ?", "admin").First(&adminRole).Error; err != nil {
		return err
	}

	var userCount int64
	db.Model(&model.User{}).Count(&userCount)
	if userCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		admin := model.User{Username: "admin", PasswordHash: string(hash), Status: "active", Roles: []model.Role{adminRole}}
		if err := db.Create(&admin).Error; err != nil {
			return err
		}
	} else {
		// 确保 admin 账号存在且可登录（防止早期启动失败导致库不完整）
		var admin model.User
		if err := db.Preload("Roles").Where("username = ?", "admin").First(&admin).Error; err == gorm.ErrRecordNotFound {
			hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			admin = model.User{Username: "admin", PasswordHash: string(hash), Status: "active", Roles: []model.Role{adminRole}}
			if err := db.Create(&admin).Error; err != nil {
				return err
			}
		}
	}

	// 按 rule_type 幂等补齐内置规则（已有库从 5 条扩到 20 条也能补上）
	for _, r := range builtinRules() {
		var n int64
		db.Model(&model.Rule{}).Where("rule_type = ?", r.RuleType).Count(&n)
		if n > 0 {
			continue
		}
		rule := r
		if err := db.Create(&rule).Error; err != nil {
			return err
		}
	}
	return nil
}

func builtinRules() []model.Rule {
	return []model.Rule{
		{Name: "节点 CPU 水位", RuleType: "node_cpu", Threshold: 80, Scope: "cluster", Enabled: true},
		{Name: "节点内存水位", RuleType: "node_memory", Threshold: 85, Scope: "cluster", Enabled: true},
		{Name: "Pod 重启次数", RuleType: "pod_restart", Threshold: 3, Scope: "cluster", Enabled: true},
		{Name: "Pod 非 Running", RuleType: "pod_not_running", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "节点 NotReady", RuleType: "node_not_ready", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "节点磁盘压力", RuleType: "node_disk_pressure", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "节点内存压力", RuleType: "node_memory_pressure", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "节点 PID 压力", RuleType: "node_pid_pressure", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "节点网络不可用", RuleType: "node_network_unavailable", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "节点不可调度", RuleType: "node_unschedulable", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "Pod Pending", RuleType: "pod_pending", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "Pod Failed", RuleType: "pod_failed", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "Pod Unknown", RuleType: "pod_unknown", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "Pod OOMKilled", RuleType: "pod_oomkilled", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "镜像拉取失败", RuleType: "pod_image_pull_backoff", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "CrashLoopBackOff", RuleType: "pod_crash_loop", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "Pod 未就绪", RuleType: "pod_not_ready", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "Pod 被驱逐", RuleType: "pod_evicted", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "容器未就绪", RuleType: "container_not_ready", Threshold: 0, Scope: "cluster", Enabled: true},
		{Name: "Pod 高频重启", RuleType: "pod_restart_high", Threshold: 10, Scope: "cluster", Enabled: true},
	}
}

func ParsePermissions(role model.Role) []string {
	var perms []string
	_ = json.Unmarshal([]byte(role.PermissionsJSON), &perms)
	return perms
}

func MergePermissions(roles []model.Role) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range roles {
		for _, p := range ParsePermissions(r) {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

func SaveKubeconfig(dir, name, content string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+".kubeconfig")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func NormalizePage(page, pageSize int) (int, int) {
	return NormalizePageMax(page, pageSize, 100)
}

// NormalizePageMax 允许指定 pageSize 上限（告警列表可至 1000）
func NormalizePageMax(page, pageSize, maxSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if maxSize < 1 {
		maxSize = 100
	}
	if pageSize < 1 || pageSize > maxSize {
		pageSize = 20
	}
	return page, pageSize
}
