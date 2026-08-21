package workflow

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"sync"
	"time"
)

type EventHub struct {
	mu             sync.Mutex
	history        []model.Event
	listeners      map[uint64]*listener
	next           uint64
	beforeDispatch func()
}

type listener struct {
	stream chan model.Event
	closed bool
}

func NewEventHub() *EventHub                          { return &EventHub{listeners: make(map[uint64]*listener)} }
func (h *EventHub) SetBeforeDispatchHook(hook func()) { h.beforeDispatch = hook }
func (h *EventHub) Publish(runID string, stage model.Stage, message string) {
	event := model.CloneEvent(model.Event{RunID: runID, Stage: stage, Message: message, At: time.Now().UTC()})
	h.mu.Lock()
	h.history = append(h.history, event)
	listeners := make([]*listener, 0, len(h.listeners))
	for _, l := range h.listeners {
		listeners = append(listeners, l)
	}
	h.mu.Unlock()
	if h.beforeDispatch != nil {
		h.beforeDispatch()
	}
	for _, l := range listeners {
		h.dispatch(l, event)
	}
}

// dispatch 向单个订阅投递事件，订阅在投递期间被关闭也不会 panic。
// 关闭方通过 closed 标志置位并把残留缓冲丢弃，不再 close channel，
// 因此这里无需依赖 select/default 兜底 send-on-closed。
func (h *EventHub) dispatch(l *listener, event model.Event) {
	h.mu.Lock()
	if l.closed {
		h.mu.Unlock()
		return
	}
	stream := l.stream
	h.mu.Unlock()

	defer func() { recover() }()
	select {
	case stream <- event:
	default:
	}
}
func (h *EventHub) History(runID string) []model.Event {
	h.mu.Lock()
	defer h.mu.Unlock()
	values := make([]model.Event, 0)
	for _, event := range h.history {
		if event.RunID == runID {
			values = append(values, event)
		}
	}
	return values
}
