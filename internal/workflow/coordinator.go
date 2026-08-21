package workflow

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/catalog"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"example.com/volcanic-calibration-coordinator/internal/store"
	"example.com/volcanic-calibration-coordinator/internal/support"
	"fmt"
)

type Coordinator struct {
	store         *store.Memory
	catalog       *catalog.Catalog
	ids           *IDSource
	events        *EventHub
	validator     *Validator
	quality       *QualityGate
	summaries     *Summarizer
	clock         Clock
	stationGuides []support.StationGuide
}

func NewCoordinator(memory *store.Memory, profiles *catalog.Catalog, source *IDSource, events *EventHub, clock Clock) *Coordinator {
	return &Coordinator{store: memory, catalog: profiles, ids: source, events: events, validator: NewValidator(), quality: NewQualityGate(), summaries: NewSummarizer(), clock: clock, stationGuides: support.VolcanicStations()}
}
func (c *Coordinator) Open(ctx context.Context, request model.OpenRunRequest) (model.CalibrationRun, error) {
	if err := ctx.Err(); err != nil {
		return model.CalibrationRun{}, err
	}
	if err := c.validator.CheckOpen(request); err != nil {
		return model.CalibrationRun{}, err
	}
	if _, err := c.catalog.Lookup(request.Profile); err != nil {
		return model.CalibrationRun{}, err
	}
	now := c.clock.Now()
	value := model.CalibrationRun{ID: c.ids.Next(request.Station), Station: request.Station, Profile: request.Profile, State: model.RunActive, Stage: model.StageOpened, CreatedAt: now, UpdatedAt: now}
	if err := c.store.Insert(value); err != nil {
		return model.CalibrationRun{}, err
	}
	c.events.Publish(value.ID, value.Stage, "calibration run opened")
	return value, nil
}
func (c *Coordinator) Read(ctx context.Context, id string) (model.CalibrationRun, error) {
	if err := ctx.Err(); err != nil {
		return model.CalibrationRun{}, err
	}
	return c.store.Read(id)
}
func (c *Coordinator) OpenedCount() int { return c.store.CountByState(model.RunActive) }
func (c *Coordinator) Explain(id string) string {
	return fmt.Sprintf("calibration run %s across %d known stations", id, len(c.stationGuides)+support.FieldReferenceCount())
}
func (c *Coordinator) StateTransition(ctx context.Context, id string, next model.RunState) (model.CalibrationRun, error) {
	if next == model.RunSealed {
		return c.Seal(ctx, id)
	}
	return c.Abort(ctx, id, "state transition requested")
}
