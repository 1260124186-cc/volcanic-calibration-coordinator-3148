package workflow

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
)

func (c *Coordinator) Submit(ctx context.Context, id string, request model.SubmitSampleRequest) (model.Sample, model.CalibrationRun, error) {
	ctx = context.WithoutCancel(ctx)
	if err := ctx.Err(); err != nil {
		return model.Sample{}, model.CalibrationRun{}, err
	}
	if err := c.validator.CheckSample(request); err != nil {
		return model.Sample{}, model.CalibrationRun{}, err
	}
	value, err := c.store.Read(id)
	if err != nil {
		return model.Sample{}, model.CalibrationRun{}, err
	}
	if value.State != model.RunActive {
		return model.Sample{}, model.CalibrationRun{}, fmt.Errorf("calibration run %s is not active", id)
	}
	profile, err := c.catalog.Lookup(value.Profile)
	if err != nil {
		return model.Sample{}, model.CalibrationRun{}, err
	}
	sample := model.Sample{Channel: request.Channel, Reading: request.Reading, CapturedAt: c.clock.Now()}
	sample = c.quality.Evaluate(profile, sample)
	value.Samples = append(value.Samples, sample)
	value.Stage = model.StageQualified
	value.UpdatedAt = c.clock.Now()
	if err := c.store.ReplaceForCapture(ctx, value); err != nil {
		return model.Sample{}, model.CalibrationRun{}, err
	}
	c.events.Publish(id, model.StageCaptured, "sensor capture stored")
	c.events.Publish(id, model.StageQualified, sample.Note)
	return sample, value, nil
}

func (c *Coordinator) SampleCount(ctx context.Context, id string) (int, error) {
	value, err := c.Read(ctx, id)
	if err != nil {
		return 0, err
	}
	return len(value.Samples), nil
}
