package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/volcanic-calibration-coordinator/internal/api"
	"example.com/volcanic-calibration-coordinator/internal/catalog"
	"example.com/volcanic-calibration-coordinator/internal/store"
	"example.com/volcanic-calibration-coordinator/internal/workflow"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testServer() http.Handler {
	coordinator := workflow.NewCoordinator(store.NewMemory(), catalog.NewCatalog(), workflow.NewIDSource(), workflow.NewEventHub(), workflow.NewFixedClock(mustTime()))
	return api.NewServer(coordinator).Handler()
}

func mustTime() (value time.Time) {
	value, _ = time.Parse(time.RFC3339, "2026-08-21T00:00:00Z")
	return value
}

func open(t *testing.T, handler http.Handler) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/calibration-runs", bytes.NewBufferString(`{"station":"Kita","profile":"thermal"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("open returned %d: %s", response.Code, response.Body.String())
	}
	var body struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(response.Body.Bytes(), &body)
	return body.ID
}

func TestServiceOpenRun(t *testing.T) { handler := testServer(); _ = open(t, handler) }

func TestServiceSubmitSample(t *testing.T) {
	handler := testServer()
	id := open(t, handler)
	request := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(`{"channel":"core","reading":42}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("sample returned %d: %s", response.Code, response.Body.String())
	}
}

func TestServiceSealRun(t *testing.T) {
	handler := testServer()
	id := open(t, handler)
	for _, body := range []string{`{"channel":"core","reading":42}`, `{"channel":"rim","reading":43}`} {
		request := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(body))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("sample returned %d", response.Code)
		}
	}
	request := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/seal", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("seal returned %d: %s", response.Code, response.Body.String())
	}
}

func TestServiceRejectsUnknownProfile(t *testing.T) {
	handler := testServer()
	request := httptest.NewRequest(http.MethodPost, "/api/calibration-runs", bytes.NewBufferString(`{"station":"Kita","profile":"missing"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", response.Code)
	}
}

func TestServiceRespectsCanceledContext(t *testing.T) {
	handler := testServer()
	contextValue, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(http.MethodPost, "/api/calibration-runs", bytes.NewBufferString(`{"station":"Kita","profile":"thermal"}`)).WithContext(contextValue)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", response.Code)
	}
}
