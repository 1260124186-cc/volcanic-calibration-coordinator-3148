package api_test

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/catalog"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"example.com/volcanic-calibration-coordinator/internal/store"
	"example.com/volcanic-calibration-coordinator/internal/workflow"
	"testing"
)

func TestAbortWinsOverSealAfterTheRunWasAborted(t *testing.T) {
	memory := store.NewMemory()
	coordinator := workflow.NewCoordinator(memory, catalog.NewCatalog(), workflow.NewIDSource(), workflow.NewEventHub(), workflow.NewFixedClock(mustTime()))
	run, err := coordinator.Open(context.Background(), model.OpenRunRequest{Station: "Kita", Profile: "thermal"})
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []model.SubmitSampleRequest{{Channel: "core", Reading: 42}, {Channel: "rim", Reading: 43}} {
		if _, _, err := coordinator.Submit(context.Background(), run.ID, sample); err != nil {
			t.Fatal(err)
		}
	}
	sealedAtReplace := make(chan struct{})
	releaseSeal := make(chan struct{})
	memory.SetBeforeReplaceHook(func(value model.CalibrationRun) {
		if value.State == model.RunSealed {
			close(sealedAtReplace)
			<-releaseSeal
		}
	})
	sealDone := make(chan error, 1)
	go func() { _, err := coordinator.Seal(context.Background(), run.ID); sealDone <- err }()
	<-sealedAtReplace
	if _, err := coordinator.Abort(context.Background(), run.ID, "operator stop"); err != nil {
		t.Fatal(err)
	}
	close(releaseSeal)
	if err := <-sealDone; err == nil {
		t.Fatal("seal should lose the state transition after abort")
	}
	final, err := coordinator.Read(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.State != model.RunAborted {
		t.Fatalf("POST /api/calibration-runs/{id}/seal race left state %s", final.State)
	}
}
