package catalog

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"strings"
	"testing"
)

// thermal 配置要求至少 2 条采样，用于覆盖 EnoughSamples 的判定边界
func sample(n int) []model.Sample {
	out := make([]model.Sample, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, model.Sample{Channel: "core", Accepted: true})
	}
	return out
}

func TestEnoughSamplesRespectsMinimum(t *testing.T) {
	profile := NewCatalog().profiles["thermal"]

	if err := profile.EnoughSamples(sample(1)); err == nil {
		t.Fatal("expected error when samples below minimum")
	}

	if err := profile.EnoughSamples(sample(2)); err != nil {
		t.Fatalf("expected ok at minimum, got %v", err)
	}

	if err := profile.EnoughSamples(sample(3)); err != nil {
		t.Fatalf("expected ok above minimum, got %v", err)
	}
}

func TestEnoughSamplesReportsMissingCount(t *testing.T) {
	profile := NewCatalog().profiles["vibration"]
	err := profile.EnoughSamples(sample(1))
	if err == nil || !strings.Contains(err.Error(), "3") {
		t.Fatalf("expected message to mention minimum 3, got %v", err)
	}
}
