package workflow

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"sync"
	"time"
)

type EventHub struct {
	mu             sync.RWMutex
	history        []model.Event
	listeners      map[uint64]chan model.Event
	next           uint64
	beforeDispatch func()
}

func NewEventHub() *EventHub                          { return &EventHub{listeners: make(map[uint64]chan model.Event)} }
func (h *EventHub) SetBeforeDispatchHook(hook func()) { h.beforeDispatch = hook }
func (h *EventHub) Publish(runID string, stage model.Stage, message string) {
	event := model.CloneEvent(model.Event{RunID: runID, Stage: stage, Message: message, At: time.Now().UTC()})
	h.mu.Lock()
	h.history = append(h.history, event)
	listeners := make([]chan model.Event, 0, len(h.listeners))
	for _, listener := range h.listeners {
		listeners = append(listeners, listener)
	}
	h.mu.Unlock()
	if h.beforeDispatch != nil {
		h.beforeDispatch()
	}
	for _, listener := range listeners {
		select {
		case listener <- event:
		default:
		}
	}
}
func (h *EventHub) History(runID string) []model.Event {
	h.mu.RLock()
	defer h.mu.RUnlock()
	values := make([]model.Event, 0)
	for _, event := range h.history {
		if event.RunID == runID {
			values = append(values, event)
		}
	}
	return values
}
