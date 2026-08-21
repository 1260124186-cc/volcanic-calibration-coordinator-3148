package store

import "example.com/volcanic-calibration-coordinator/internal/model"

func (m *Memory) List() []model.CalibrationRun {
	m.mu.RLock()
	defer m.mu.RUnlock()
	values := make([]model.CalibrationRun, 0, len(m.runs))
	for _, value := range m.runs {
		values = append(values, model.CloneRun(value))
	}
	return values
}

func (m *Memory) CountByState(state model.RunState) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	total := 0
	for _, value := range m.runs {
		if value.State == state {
			total++
		}
	}
	return total
}
