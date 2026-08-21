package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSealedRunRejectsSampleAsBadRequest(t *testing.T) {
	handler := testServer()
	id := open(t, handler)
	for _, body := range []string{`{"channel":"core","reading":42}`, `{"channel":"rim","reading":43}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(body))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/seal", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	req = httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(`{"channel":"core","reading":44}`))
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("sealed sample returned %d: %s", res.Code, res.Body.String())
	}
}
