package model

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type PageQuery struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}

type PageResult struct {
	Items    interface{} `json:"items"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type CreateClusterRequest struct {
	Name       string `json:"name" binding:"required"`
	Kubeconfig string `json:"kubeconfig" binding:"required"`
}

type CreateRuleRequest struct {
	Name      string  `json:"name" binding:"required"`
	RuleType  string  `json:"rule_type" binding:"required"`
	Threshold float64 `json:"threshold"`
	Scope     string  `json:"scope"`
	Namespace string  `json:"namespace"`
}

type CreateTaskRequest struct {
	Name     string   `json:"name" binding:"required"`
	ClusterID uint64  `json:"cluster_id" binding:"required"`
	CronExpr string   `json:"cron_expr"`
	RuleIDs  []uint64 `json:"rule_ids" binding:"required"`
}

type GenerateReportRequest struct {
	InspectionID uint64 `json:"inspection_id" binding:"required"`
}

type DashboardSummary struct {
	ClusterCount      int64 `json:"cluster_count"`
	NodeCount         int64 `json:"node_count"`
	TodayInspections  int64 `json:"today_inspections"`
	ActiveAlerts      int64 `json:"active_alerts"`
}

type ClusterListQuery struct {
	PageQuery
	Name   string `form:"name"`
	Status string `form:"status"`
}

type UpdateClusterRequest struct {
	Name       string `json:"name" binding:"required"`
	Kubeconfig string `json:"kubeconfig"` // 可选
}

type RuleListQuery struct {
	PageQuery
	Name     string `form:"name"`
	RuleType string `form:"rule_type"`
	Enabled  *bool  `form:"enabled"` // nil=不筛；指针以区分未传与 false
}

type PatchEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

type TaskListQuery struct {
	PageQuery
	Name      string `form:"name"`
	ClusterID uint64 `form:"cluster_id"`
	Status    string `form:"status"`
}

type UpdateTaskRequest struct {
	Name      string   `json:"name" binding:"required"`
	ClusterID uint64   `json:"cluster_id" binding:"required"`
	CronExpr  string   `json:"cron_expr"`
	RuleIDs   []uint64 `json:"rule_ids" binding:"required"`
	Status    string   `json:"status"` // 可选：active / paused；空则保持原值
}

type AlertListQuery struct {
	PageQuery
	Status   string `form:"status"`
	Level    string `form:"level"`
	RuleType string `form:"rule_type"`
}

type PatchAlertStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type BatchDeleteAlertsRequest struct {
	IDs []uint64 `json:"ids" binding:"required,min=1"`
}

type ReportListQuery struct {
	PageQuery
	Title        string `form:"title"`
	InspectionID uint64 `form:"inspection_id"`
}
