package workflow

import (
	"testing"
	"time"
)

func TestClosedSubscriptionDoesNotPanicOnPublish(t *testing.T) {
	hub := NewEventHub()
	sub := hub.Subscribe(1)
	snapshot := make(chan struct{})
	release := make(chan struct{})
	hub.SetBeforeDispatchHook(func() { close(snapshot); <-release })
	panicSeen := make(chan any, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if value := recover(); value != nil {
				panicSeen <- value
			}
		}()
		hub.Publish("run-1", "captured", "sample")
	}()
	select {
	case <-snapshot:
	case <-time.After(time.Second):
		t.Fatal("publish did not reach dispatch barrier")
	}
	sub.Close()
	close(release)
	<-done
	select {
	case value := <-panicSeen:
		t.Fatalf("closed event stream caused panic: %v", value)
	default:
	}
}
