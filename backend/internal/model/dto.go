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
