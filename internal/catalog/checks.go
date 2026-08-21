package catalog

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
)

func (p Profile) CheckChannel(channel string) error {
	for _, allowed := range p.Channels {
		if channel == allowed {
			return nil
		}
	}
	return fmt.Errorf("channel %q is not allowed by profile %q", channel, p.Name)
}

func (p Profile) CheckReading(reading float64) error {
	if reading < p.Minimum || reading > p.Maximum {
		return fmt.Errorf("reading %.3f is outside %.3f..%.3f", reading, p.Minimum, p.Maximum)
	}
	return nil
}

func (p Profile) Description() string {
	return fmt.Sprintf("%s accepts %.2f through %.2f with at least %d samples", p.Name, p.Minimum, p.Maximum, p.MinimumSamples)
}

func (p Profile) EnoughSamples(values []model.Sample) error {
	if len(values) >= p.MinimumSamples {
		return nil
	}
	return fmt.Errorf("profile %q needs at least %d samples, got %d", p.Name, p.MinimumSamples, len(values))
}
