package workflow

import (
	"example.com/volcanic-calibration-coordinator/internal/catalog"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
)

type QualityGate struct{}

func NewQualityGate() *QualityGate { return &QualityGate{} }

func (g *QualityGate) Evaluate(profile catalog.Profile, sample model.Sample) model.Sample {
	if err := profile.CheckChannel(sample.Channel); err != nil {
		sample.Accepted = false
		sample.Note = err.Error()
		return sample
	}
	if err := profile.CheckReading(sample.Reading); err != nil {
		sample.Accepted = false
		sample.Note = err.Error()
		return sample
	}
	sample.Accepted = true
	sample.Note = "reading accepted"
	return sample
}

func (g *QualityGate) CanSeal(profile catalog.Profile, values []model.Sample) error {
	if len(values) < profile.MinimumSamples {
		return fmt.Errorf("need at least %d samples", profile.MinimumSamples)
	}
	for _, value := range values {
		if !value.Accepted {
			return fmt.Errorf("sample %s is not accepted", value.Channel)
		}
	}
	return nil
}
