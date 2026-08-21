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
// ReplaceIfState 采用乐观锁（CAS）写入：仅当批次当前状态等于 expected 时才替换。
// hook 在持锁前触发，允许并发操作（如 abort）在此期间推进；随后在写锁内重新校验实际状态，
// 若已被并发改动则返回 StateConflict，保证最终状态符合最后一次有效操作。
func (m *Memory) ReplaceIfState(value model.CalibrationRun, expected model.RunState) error {
	if m.beforeReplace != nil {
		m.beforeReplace(value)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.runs[value.ID]
	if !ok {
		return fmt.Errorf("calibration run %s does not exist", value.ID)
	}
	if current.State != expected {
		return model.StateConflict{ID: value.ID, Expected: expected, Actual: current.State}
	}
	m.runs[value.ID] = model.CloneRun(value)
	return nil
}
