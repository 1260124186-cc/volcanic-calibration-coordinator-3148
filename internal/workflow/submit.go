package workflow

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
)

func (c *Coordinator) Submit(ctx context.Context, id string, request model.SubmitSampleRequest) (model.Sample, model.CalibrationRun, error) {
	if err := ctx.Err(); err != nil {
		return model.Sample{}, model.CalibrationRun{}, err
	}
	if err := c.validator.CheckSample(request); err != nil {
		return model.Sample{}, model.CalibrationRun{}, err
	}
	// 追加采样是读-改-写，必须持锁原子完成，否则并发上传会互相覆盖丢失采样。
	var sample model.Sample
	value, err := c.store.Mutate(id, func(run model.CalibrationRun) (model.CalibrationRun, error) {
		if run.State != model.RunActive {
			return model.CalibrationRun{}, fmt.Errorf("calibration run %s is not active", id)
		}
		profile, err := c.catalog.Lookup(run.Profile)
		if err != nil {
			return model.CalibrationRun{}, err
		}
		sample = model.Sample{Channel: request.Channel, Reading: request.Reading, CapturedAt: c.clock.Now()}
		sample = c.quality.Evaluate(profile, sample)
		model.AppendSample(&run, sample)
		run.UpdatedAt = sample.CapturedAt
		return run, nil
	})
	if err != nil {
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
