package model

import "time"

type User struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex" json:"username"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	Status       string    `gorm:"size:16;default:active" json:"status"`
	Roles        []Role    `gorm:"many2many:user_roles" json:"roles,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Role struct {
	ID              uint64    `gorm:"primaryKey" json:"id"`
	Name            string    `gorm:"size:64;uniqueIndex" json:"name"`
	PermissionsJSON string    `gorm:"type:text" json:"permissions_json"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Cluster struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"size:128" json:"name"`
	KubeconfigPath string    `gorm:"size:512" json:"kubeconfig_path"`
	Status         string    `gorm:"size:32;default:unknown" json:"status"`
	K8sVersion     string    `gorm:"size:64" json:"k8s_version"`
	NodeCount      int       `gorm:"default:0" json:"node_count"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Rule struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:128" json:"name"`
	RuleType  string    `gorm:"size:64" json:"rule_type"`
	Threshold float64   `json:"threshold"`
	Scope     string    `gorm:"size:64;default:cluster" json:"scope"`
	Namespace string    `gorm:"size:128" json:"namespace"`
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Task struct {
	ID             uint64       `gorm:"primaryKey" json:"id"`
	Name           string       `gorm:"size:128" json:"name"`
	ClusterID      uint64       `json:"cluster_id"`
	Cluster        *Cluster     `gorm:"foreignKey:ClusterID" json:"cluster,omitempty"`
	ScheduleType   string       `gorm:"size:16;default:cron" json:"schedule_type"`
	CronExpr       string       `gorm:"size:64" json:"cron_expr"`
	Status         string       `gorm:"size:16;default:active" json:"status"`
	Rules          []Rule       `gorm:"many2many:task_rules" json:"rules,omitempty"`
	LastInspection *Inspection  `gorm:"-" json:"last_inspection,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type Inspection struct {
	ID            uint64              `gorm:"primaryKey" json:"id"`
	TaskID        uint64              `json:"task_id"`
	Status        string              `gorm:"size:16;default:running" json:"status"`
	AnomalyCount  int                 `gorm:"default:0" json:"anomaly_count"`
	Summary       string              `gorm:"type:text" json:"summary"`
	StartedAt     time.Time           `json:"started_at"`
	FinishedAt    *time.Time          `json:"finished_at,omitempty"`
	Details       []InspectionDetail  `gorm:"foreignKey:InspectionID" json:"details,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
}

type InspectionDetail struct {
	ID            uint64    `gorm:"primaryKey" json:"id"`
	InspectionID  uint64    `json:"inspection_id"`
	RuleType      string    `gorm:"size:64" json:"rule_type"`
	ResourceType  string    `gorm:"size:64" json:"resource_type"`
	ResourceName  string    `gorm:"size:256" json:"resource_name"`
	Message       string    `gorm:"type:text" json:"message"`
	IsAnomaly     bool      `gorm:"default:false" json:"is_anomaly"`
	MetricValue   float64   `json:"metric_value"`
	CreatedAt     time.Time `json:"created_at"`
}

type Alert struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	InspectionID uint64    `json:"inspection_id"`
	RuleType     string    `gorm:"size:64" json:"rule_type"`
	Level        string    `gorm:"size:16;default:warning" json:"level"`
	Status       string    `gorm:"size:16;default:open" json:"status"`
	Content      string    `gorm:"type:text" json:"content"`
	CollectedAt  time.Time `json:"collected_at"` // 采集时间（巡检采集时刻）
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Report struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	InspectionID uint64    `json:"inspection_id"`
	Title        string    `gorm:"size:256" json:"title"`
	ContentMD    string    `gorm:"type:text" json:"content_md"`
	Digest       string    `gorm:"size:512" json:"digest"` // 钉钉推送摘要，≤200 字，平台也可查看
	Source       string    `gorm:"size:16;default:template" json:"source"`
	CreatedAt    time.Time `json:"created_at"`
}
