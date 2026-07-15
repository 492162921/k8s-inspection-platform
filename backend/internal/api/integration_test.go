package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/api"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func doJSON(t *testing.T, r http.Handler, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseResp(t *testing.T, w *httptest.ResponseRecorder) apiResp {
	t.Helper()
	var resp apiResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("parse body %s: %v", w.Body.String(), err)
	}
	return resp
}

func TestHealth(t *testing.T) {
	db := testutil.NewTestDB(t)
	cfg := testutil.TestConfig()
	r := api.NewRouter(cfg, db, nil)
	w := doJSON(t, r, http.MethodGet, "/api/v1/health", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	resp := parseResp(t, w)
	if resp.Code != 0 {
		t.Fatalf("code=%d", resp.Code)
	}
}

func TestLoginInvalid(t *testing.T) {
	db := testutil.NewTestDB(t)
	r := api.NewRouter(testutil.TestConfig(), db, nil)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin", "password": "wrong",
	})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestLoginAndMe(t *testing.T) {
	db := testutil.NewTestDB(t)
	r := api.NewRouter(testutil.TestConfig(), db, nil)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin", "password": "admin123",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var loginData struct {
		Token string `json:"token"`
	}
	resp := parseResp(t, w)
	json.Unmarshal(resp.Data, &loginData)
	if loginData.Token == "" {
		t.Fatal("empty token")
	}

	w2 := doJSON(t, r, http.MethodGet, "/api/v1/auth/me", loginData.Token, nil)
	if w2.Code != http.StatusOK {
		t.Fatalf("me status=%d", w2.Code)
	}
}

func TestRBACForbiddenWithoutToken(t *testing.T) {
	db := testutil.NewTestDB(t)
	r := api.NewRouter(testutil.TestConfig(), db, nil)
	w := doJSON(t, r, http.MethodGet, "/api/v1/clusters", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", w.Code)
	}
}

// TestE2E_InspectionPipeline 核心闭环：集群→任务→巡检→告警→报告
func TestE2E_InspectionPipeline(t *testing.T) {
	db := testutil.NewTestDB(t)
	cfg := testutil.TestConfig()
	r := api.NewRouter(cfg, db, nil)

	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin", "password": "admin123",
	})
	var login struct{ Token string `json:"token"` }
	json.Unmarshal(parseResp(t, w).Data, &login)

	w = doJSON(t, r, http.MethodPost, "/api/v1/clusters", login.Token, map[string]string{
		"name": "e2e", "kubeconfig": "apiVersion: v1",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create cluster: %d %s", w.Code, w.Body.String())
	}
	var cluster struct{ ID uint64 `json:"id"` }
	json.Unmarshal(parseResp(t, w).Data, &cluster)

	w = doJSON(t, r, http.MethodGet, "/api/v1/rules", login.Token, nil)
	var rulesPage struct {
		Items []struct {
			ID uint64 `json:"id"`
		} `json:"items"`
	}
	json.Unmarshal(parseResp(t, w).Data, &rulesPage)
	ids := make([]uint64, len(rulesPage.Items))
	for i, ru := range rulesPage.Items {
		ids[i] = ru.ID
	}

	w = doJSON(t, r, http.MethodPost, "/api/v1/tasks", login.Token, map[string]interface{}{
		"name": "e2e-task", "cluster_id": cluster.ID, "cron_expr": "*/5 * * * *", "rule_ids": ids,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create task: %d %s", w.Code, w.Body.String())
	}
	var task struct{ ID uint64 `json:"id"` }
	json.Unmarshal(parseResp(t, w).Data, &task)

	w = doJSON(t, r, http.MethodPost, "/api/v1/tasks/"+strconv.FormatUint(task.ID, 10)+"/run", login.Token, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("run task: %d %s", w.Code, w.Body.String())
	}
	var inspection struct {
		ID           uint64 `json:"id"`
		AnomalyCount int    `json:"anomaly_count"`
	}
	json.Unmarshal(parseResp(t, w).Data, &inspection)
	if inspection.AnomalyCount <= 0 {
		t.Fatalf("expected anomalies, got %d", inspection.AnomalyCount)
	}

	w = doJSON(t, r, http.MethodGet, "/api/v1/alerts", login.Token, nil)
	var alerts struct {
		Items []interface{} `json:"items"`
		Total int64         `json:"total"`
	}
	json.Unmarshal(parseResp(t, w).Data, &alerts)
	if alerts.Total == 0 {
		t.Fatal("expected alerts")
	}

	w = doJSON(t, r, http.MethodPost, "/api/v1/reports/generate", login.Token, map[string]uint64{
		"inspection_id": inspection.ID,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("report: %d %s", w.Code, w.Body.String())
	}

	w = doJSON(t, r, http.MethodGet, "/api/v1/dashboard/summary", login.Token, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("dashboard: %d", w.Code)
	}
}
