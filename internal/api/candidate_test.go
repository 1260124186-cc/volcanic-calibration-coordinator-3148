package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRejectedSealLeavesRunActive(t *testing.T) {
	handler := testServer()
	id := open(t, handler)
	req := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(`{"channel":"core","reading":42}`))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	req = httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/seal", nil)
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("first seal returned %d", res.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(`{"channel":"rim","reading":43}`))
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("sample after rejected seal returned %d: %s", res.Code, res.Body.String())
	}
}
