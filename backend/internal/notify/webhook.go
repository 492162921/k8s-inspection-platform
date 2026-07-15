package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// AlertPayload 巡检异常时的 webhook 摘要
type AlertPayload struct {
	TaskID       uint64
	TaskName     string
	ClusterName  string
	InspectionID uint64
	AnomalyCount int
	Summary      string
	Samples      []string // 最多几条异常样例
}

// PostAlertWebhook 向 ALERT_WEBHOOK_URL 推送。钉钉机器人使用 text 消息体。
// 消息正文固定包含关键字「日志」「信息」，以满足钉钉自定义机器人关键词校验。
func PostAlertWebhook(webhookURL string, p AlertPayload) error {
	webhookURL = strings.TrimSpace(webhookURL)
	if webhookURL == "" {
		return nil
	}

	content := buildContent(p)
	var body any
	if strings.Contains(webhookURL, "oapi.dingtalk.com") {
		body = map[string]any{
			"msgtype": "text",
			"text": map[string]string{
				"content": content,
			},
		}
	} else {
		body = map[string]any{
			"event":          "inspection_anomaly",
			"task_id":        p.TaskID,
			"task_name":      p.TaskName,
			"cluster_name":   p.ClusterName,
			"inspection_id":  p.InspectionID,
			"anomaly_count":  p.AnomalyCount,
			"summary":        p.Summary,
			"samples":        p.Samples,
			"message":        content,
		}
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequest(http.MethodPost, webhookURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook http %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	// 钉钉成功时多为 {"errcode":0}；非 0 也记失败
	if strings.Contains(webhookURL, "oapi.dingtalk.com") {
		var ding struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if json.Unmarshal(respBody, &ding) == nil && ding.ErrCode != 0 {
			return fmt.Errorf("dingtalk errcode=%d errmsg=%s", ding.ErrCode, ding.ErrMsg)
		}
	}
	return nil
}

func buildContent(p AlertPayload) string {
	var b strings.Builder
	// 钉钉自定义机器人关键词：必须包含「日志」「信息」
	b.WriteString("【日志】【信息】KubePulse 巡检告警\n")
	b.WriteString(fmt.Sprintf("任务: %s (id=%d)\n", emptyDash(p.TaskName), p.TaskID))
	b.WriteString(fmt.Sprintf("集群: %s\n", emptyDash(p.ClusterName)))
	b.WriteString(fmt.Sprintf("巡检ID: %d\n", p.InspectionID))
	b.WriteString(fmt.Sprintf("异常数: %d\n", p.AnomalyCount))
	if p.Summary != "" {
		b.WriteString("摘要: ")
		b.WriteString(p.Summary)
		b.WriteString("\n")
	}
	if len(p.Samples) > 0 {
		b.WriteString("样例:\n")
		for _, s := range p.Samples {
			b.WriteString("- ")
			b.WriteString(s)
			b.WriteString("\n")
		}
	}
	return b.String()
}

func emptyDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

// PostReportWebhook 将报告推送到钉钉（或通用 webhook）。正文含关键词「日志」「信息」。
func PostReportWebhook(webhookURL string, title, contentMD string, reportID, inspectionID uint64) error {
	webhookURL = strings.TrimSpace(webhookURL)
	if webhookURL == "" {
		return fmt.Errorf("ALERT_WEBHOOK_URL 未配置")
	}

	// 钉钉单条消息有长度限制，截断正文并保留结构
	bodyText := contentMD
	const maxLen = 3500
	if len([]rune(bodyText)) > maxLen {
		runes := []rune(bodyText)
		bodyText = string(runes[:maxLen]) + "\n\n…（内容过长已截断，请在平台查看完整报告）\n"
	}

	var content strings.Builder
	content.WriteString("【日志】【信息】Kubernetes 巡检报告推送\n")
	content.WriteString(fmt.Sprintf("标题: %s\n", emptyDash(title)))
	content.WriteString(fmt.Sprintf("报告ID: %d | 巡检ID: %d\n\n", reportID, inspectionID))
	content.WriteString(bodyText)

	var body any
	if strings.Contains(webhookURL, "oapi.dingtalk.com") {
		body = map[string]any{
			"msgtype": "markdown",
			"markdown": map[string]string{
				"title": "【日志】【信息】巡检报告",
				"text":  content.String(),
			},
		}
	} else {
		body = map[string]any{
			"event":         "report_push",
			"report_id":     reportID,
			"inspection_id": inspectionID,
			"title":         title,
			"content_md":    contentMD,
			"message":       content.String(),
		}
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodPost, webhookURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook http %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	if strings.Contains(webhookURL, "oapi.dingtalk.com") {
		var ding struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if json.Unmarshal(respBody, &ding) == nil && ding.ErrCode != 0 {
			return fmt.Errorf("dingtalk errcode=%d errmsg=%s", ding.ErrCode, ding.ErrMsg)
		}
	}
	return nil
}
