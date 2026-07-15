package notify_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/notify"
)

func TestPostAlertWebhook_GenericIncludesKeywords(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`ok`))
	}))
	defer srv.Close()

	err := notify.PostAlertWebhook(srv.URL, notify.AlertPayload{
		TaskID: 3, TaskName: "aaa", ClusterName: "aliyun2",
		InspectionID: 12, AnomalyCount: 2, Summary: "巡检完成，异常 2 项",
		Samples: []string{"ns/pod: Restarts 9"},
	})
	if err != nil {
		t.Fatal(err)
	}
	msg, _ := gotBody["message"].(string)
	if !strings.Contains(msg, "日志") || !strings.Contains(msg, "信息") {
		t.Fatalf("message missing keywords: %q", msg)
	}
}

func TestPostAlertWebhook_DingTalkFormatAndKeywords(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer srv.Close()

	// URL 查询串带上 oapi.dingtalk.com 以触发钉钉消息体，同时仍打到本地 httptest
	url := srv.URL + "?oapi.dingtalk.com=1"
	err := notify.PostAlertWebhook(url, notify.AlertPayload{
		TaskID: 1, TaskName: "t", ClusterName: "c",
		InspectionID: 9, AnomalyCount: 1, Summary: "异常 1 项",
		Samples: []string{"node-1: Ready=false"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["msgtype"] != "text" {
		t.Fatalf("want msgtype=text, got %#v", gotBody)
	}
	text, _ := gotBody["text"].(map[string]any)
	content, _ := text["content"].(string)
	if !strings.Contains(content, "日志") || !strings.Contains(content, "信息") {
		t.Fatalf("content missing keywords: %q", content)
	}
}
