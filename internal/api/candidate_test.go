package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSealNeedsProfileMinimumSamples(t *testing.T) {
	handler := testServer()
	id := open(t, handler)
	req := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(`{"channel":"core","reading":42}`))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	req = httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/seal", nil)
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("seal with one sample returned %d: %s", res.Code, res.Body.String())
	}
}
