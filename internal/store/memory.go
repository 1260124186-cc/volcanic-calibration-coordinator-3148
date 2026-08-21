package store

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
	"runtime"
	"sync"
)

type Memory struct {
	mu                    sync.RWMutex
	runs                  map[string]model.CalibrationRun
	captureMu             sync.Mutex
	captureBarrierN       int
	captureBarrierCount   int
	captureBarrierRelease chan struct{}
}

func NewMemory() *Memory { return &Memory{runs: make(map[string]model.CalibrationRun)} }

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
	runtime.Gosched()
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

func (m *Memory) SetCaptureBarrier(n int) {
	m.captureMu.Lock()
	defer m.captureMu.Unlock()
	m.captureBarrierN = n
	m.captureBarrierCount = 0
	m.captureBarrierRelease = make(chan struct{})
}

func (m *Memory) ReplaceCapture(value model.CalibrationRun) error {
	m.captureMu.Lock()
	if m.captureBarrierN > 0 {
		m.captureBarrierCount++
		if m.captureBarrierCount == m.captureBarrierN {
			close(m.captureBarrierRelease)
		}
		release := m.captureBarrierRelease
		m.captureMu.Unlock()
		<-release
	} else {
		m.captureMu.Unlock()
	}
	return m.Replace(value)
}
