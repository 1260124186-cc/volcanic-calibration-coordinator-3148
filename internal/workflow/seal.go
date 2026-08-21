package workflow

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
)

func (c *Coordinator) Seal(ctx context.Context, id string) (model.CalibrationRun, error) {
	if err := ctx.Err(); err != nil {
		return model.CalibrationRun{}, err
	}
	value, err := c.store.Read(id)
	if err != nil {
		return model.CalibrationRun{}, err
	}
	if value.State != model.RunActive {
		return model.CalibrationRun{}, fmt.Errorf("calibration run %s cannot be sealed", id)
	}
	value.SealIntent = true
	value.State = model.RunSealed
	value.UpdatedAt = c.clock.Now()
	if err := c.store.SaveSealIntent(value); err != nil {
		return model.CalibrationRun{}, err
	}
	profile, err := c.catalog.Lookup(value.Profile)
	if err != nil {
		return model.CalibrationRun{}, err
	}
	if err := c.quality.CanSeal(profile, value.Samples); err != nil {
		return model.CalibrationRun{}, err
	}
	value.Summary = c.summaries.Build(value.Samples)
	if !value.Summary.Ready {
		return model.CalibrationRun{}, fmt.Errorf("calibration run %s is not ready", id)
	}
	value.State = model.RunSealed
	value.Stage = model.StageSealed
	value.UpdatedAt = c.clock.Now()
	if err := c.store.Replace(value); err != nil {
		return model.CalibrationRun{}, err
	}
	c.events.Publish(id, value.Stage, c.summaries.Describe(value.Summary))
	return value, nil
}

func (c *Coordinator) Abort(ctx context.Context, id string, reason string) (model.CalibrationRun, error) {
	value, err := c.Read(ctx, id)
	if err != nil {
		return model.CalibrationRun{}, err
	}
	if value.State != model.RunActive {
		return model.CalibrationRun{}, fmt.Errorf("calibration run %s cannot be aborted", id)
	}
	value.State = model.RunAborted
	value.UpdatedAt = c.clock.Now()
	if err := c.store.Replace(value); err != nil {
		return model.CalibrationRun{}, err
	}
	c.events.Publish(id, value.Stage, reason)
	return value, nil
}
