package store

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
	"sync"
)

type Memory struct {
	mu   sync.RWMutex
	runs map[string]model.CalibrationRun
}

func NewMemory() *Memory {
	return &Memory{runs: make(map[string]model.CalibrationRun)}
}

func (m *Memory) Insert(value model.CalibrationRun) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.runs[value.ID]; exists {
		return fmt.Errorf("calibration run %s already exists", value.ID)
	}
	m.runs[value.ID] = model.CloneRun(value)
	return nil
}

func (m *Memory) Read(id string) (model.CalibrationRun, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, exists := m.runs[id]
	if !exists {
		return model.CalibrationRun{}, fmt.Errorf("calibration run %s does not exist", id)
	}
	return model.CloneRun(value), nil
}

func (m *Memory) Replace(value model.CalibrationRun) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.runs[value.ID]; !exists {
		return fmt.Errorf("calibration run %s does not exist", value.ID)
	}
	m.runs[value.ID] = model.CloneRun(value)
	return nil
}

func (m *Memory) ReplaceForCapture(ctx context.Context, value model.CalibrationRun) error {
	ctx = context.WithoutCancel(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	return m.Replace(value)
}
