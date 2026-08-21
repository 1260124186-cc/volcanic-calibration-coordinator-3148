package workflow

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
)

type Inspection struct {
	Run       model.CalibrationRun
	Events    []model.Event
	Narrative string
}

func (c *Coordinator) Inspect(ctx context.Context, id string) (Inspection, error) {
	value, err := c.Read(ctx, id)
	if err != nil {
		return Inspection{}, err
	}
	events := c.events.History(id)
	text := fmt.Sprintf("%s has %d samples and state %s", c.Explain(id), len(value.Samples), value.State)
	return Inspection{Run: value, Events: events, Narrative: text}, nil
}

func (c *Coordinator) SubscribeEvents(buffer int) Subscription { return c.events.Subscribe(buffer) }
