package workflow

import "example.com/volcanic-calibration-coordinator/internal/model"

type Subscription struct {
	C      <-chan model.Event
	cancel func()
}

func (h *EventHub) Subscribe(buffer int) Subscription {
	if buffer < 1 {
		buffer = 1
	}
	stream := make(chan model.Event, buffer)
	h.mu.Lock()
	h.next++
	id := h.next
	h.listeners[id] = stream
	h.mu.Unlock()
	return Subscription{C: stream, cancel: func() {
		h.mu.Lock()
		value, found := h.listeners[id]
		if found {
			delete(h.listeners, id)
			close(value)
		}
		h.mu.Unlock()
	}}
}
func (s Subscription) Close() {
	if s.cancel != nil {
		s.cancel()
	}
}
func (s Subscription) IsClosed() bool { return s.C == nil }
