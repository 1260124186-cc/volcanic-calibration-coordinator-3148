package workflow

import "example.com/volcanic-calibration-coordinator/internal/model"

type Subscription struct {
	hub     *EventHub
	id      uint64
	C       <-chan model.Event
	closed  bool
}

func (h *EventHub) Subscribe(buffer int) Subscription {
	if buffer < 1 {
		buffer = 1
	}
	stream := make(chan model.Event, buffer)
	h.mu.Lock()
	h.next++
	id := h.next
	h.listeners[id] = &listener{stream: stream}
	h.mu.Unlock()
	return Subscription{hub: h, id: id, C: stream}
}

// Close 取消订阅。仅置关闭标志并排空缓冲，不再 close channel，
// 避免与正在投递的 Publish 交错时引发 send-on-closed panic。
func (s *Subscription) Close() {
	if s == nil || s.hub == nil {
		return
	}
	s.hub.mu.Lock()
	l, found := s.hub.listeners[s.id]
	if found {
		delete(s.hub.listeners, s.id)
	}
	if l != nil {
		l.closed = true
		// 排空残留事件，让消费方尽快停止阻塞读取。
		for {
			select {
			case <-l.stream:
			default:
				goto drained
			}
		}
	drained:
	}
	s.closed = true
	s.hub.mu.Unlock()
}

func (s *Subscription) IsClosed() bool {
	if s == nil {
		return true
	}
	if s.closed {
		return true
	}
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	l, found := s.hub.listeners[s.id]
	if !found {
		s.closed = true
		return true
	}
	return l.closed
}
