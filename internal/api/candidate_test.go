package api_test

import (
	"bytes"
	"encoding/json"
	"example.com/volcanic-calibration-coordinator/internal/api"
	"example.com/volcanic-calibration-coordinator/internal/catalog"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"example.com/volcanic-calibration-coordinator/internal/store"
	"example.com/volcanic-calibration-coordinator/internal/workflow"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestConcurrentSubmitPreservesEverySample(t *testing.T) {
	memory := store.NewMemory()
	memory.SetCaptureBarrier(16)
	handler := api.NewServer(workflow.NewCoordinator(memory, catalog.NewCatalog(), workflow.NewIDSource(), workflow.NewEventHub(), workflow.NewFixedClock(mustTime()))).Handler()
	id := open(t, handler)
	const total = 16
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/calibration-runs/"+id+"/samples", bytes.NewBufferString(`{"channel":"core","reading":42}`))
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			if resp.Code != http.StatusCreated {
				t.Errorf("POST /api/calibration-runs/{id}/samples returned %d: %s", resp.Code, resp.Body.String())
			}
		}()
	}
	close(start)
	wg.Wait()
	req := httptest.NewRequest(http.MethodGet, "/api/calibration-runs/"+id, nil)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	var body model.CalibrationRun
	_ = json.Unmarshal(resp.Body.Bytes(), &body)
	if got := len(body.Samples); got != total {
		t.Fatalf("concurrent POST /api/calibration-runs/{id}/samples kept %d samples, want %d", got, total)
	}
}
