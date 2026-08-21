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

func NewMemory() *Memory { return &Memory{runs: make(map[string]model.CalibrationRun)} }
func (m *Memory) Insert(value model.CalibrationRun) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.runs[value.ID]; ok {
		return fmt.Errorf("calibration run %s already exists", value.ID)
	}
	m.runs[value.ID] = model.CloneRun(value)
	return nil
}
func (m *Memory) Read(id string) (model.CalibrationRun, error) {
	return m.ReadContext(context.Background(), id)
}
func (m *Memory) ReadContext(ctx context.Context, id string) (model.CalibrationRun, error) {
	if err := ctx.Err(); err != nil {
		return model.CalibrationRun{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.runs[id]
	if !ok {
		return model.CalibrationRun{}, fmt.Errorf("calibration run %s does not exist", id)
	}
	return model.CloneRun(value), nil
}
func (m *Memory) Replace(value model.CalibrationRun) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.runs[value.ID]; !ok {
		return fmt.Errorf("calibration run %s does not exist", value.ID)
	}
	m.runs[value.ID] = model.CloneRun(value)
	return nil
}
