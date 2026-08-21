package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCanceledReadReturnsCancellationInsteadOfNotFound(t *testing.T) {
	handler := testServer()
	id := open(t, handler)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/calibration-runs/"+id, nil).WithContext(ctx)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("GET /api/calibration-runs/{id} returned %d for canceled request, want %d", resp.Code, http.StatusBadRequest)
	}
}
