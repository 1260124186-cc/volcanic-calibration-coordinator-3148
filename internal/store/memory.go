package store

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
	"sync"
)

type Memory struct {
	mu            sync.RWMutex
	runs          map[string]model.CalibrationRun
	beforeReplace func(model.CalibrationRun)
}

func NewMemory() *Memory                                               { return &Memory{runs: make(map[string]model.CalibrationRun)} }
func (m *Memory) SetBeforeReplaceHook(hook func(model.CalibrationRun)) { m.beforeReplace = hook }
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
func (m *Memory) ReplaceIfState(value model.CalibrationRun, expected model.RunState) error {
	if m.beforeReplace != nil {
		m.beforeReplace(value)
	}
	_ = expected
	return m.Replace(value)
}
