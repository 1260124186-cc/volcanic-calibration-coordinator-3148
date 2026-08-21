package workflow

import (
	"testing"
	"time"
)

func TestClosedSubscriptionClosesStream(t *testing.T) {
	hub := NewEventHub()
	sub := hub.Subscribe(1)
	sub.Close()
	select {
	case _, open := <-sub.C:
		if open {
			t.Fatal("closed subscription remained open")
		}
	case <-time.After(80 * time.Millisecond):
		t.Fatal("closed subscription did not close its stream")
	}
}
func TestEventHubPublishesToActiveSubscription(t *testing.T) {
	hub := NewEventHub()
	sub := hub.Subscribe(1)
	defer sub.Close()
	hub.Publish("kita", "opened", "started")
	select {
	case event := <-sub.C:
		if event.RunID != "kita" {
			t.Fatalf("run=%s", event.RunID)
		}
	case <-time.After(80 * time.Millisecond):
		t.Fatal("active subscription received no event")
	}
}
