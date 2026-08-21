package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnknownWorkflowCheckDoesNotCreateActiveRun(t *testing.T) {
	handler := testServer()
	req := httptest.NewRequest(http.MethodGet, "/api/workflow-check/unknown", nil)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusNotFound {
		t.Fatalf("unknown workflow returned %d", resp.Code)
	}
	healthReq := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthResp := httptest.NewRecorder()
	handler.ServeHTTP(healthResp, healthReq)
	var body struct {
		Active int `json:"active_runs"`
	}
	_ = json.Unmarshal(healthResp.Body.Bytes(), &body)
	if body.Active != 0 {
		t.Fatalf("GET /api/workflow-check/unknown left %d active runs, want 0", body.Active)
	}
}
