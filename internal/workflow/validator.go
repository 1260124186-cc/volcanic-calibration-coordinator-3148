package workflow

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
	"strings"
)

type Validator struct{}

func NewValidator() *Validator { return &Validator{} }

func (v *Validator) CheckOpen(request model.OpenRunRequest) error {
	if strings.TrimSpace(request.Station) == "" {
		return fmt.Errorf("station is required")
	}
	if strings.TrimSpace(request.Profile) == "" {
		return fmt.Errorf("profile is required")
	}
	if len([]rune(request.Station)) > 80 {
		return fmt.Errorf("station name is too long")
	}
	return nil
}

func (v *Validator) CheckSample(request model.SubmitSampleRequest) error {
	if strings.TrimSpace(request.Channel) == "" {
		return fmt.Errorf("channel is required")
	}
	if request.Reading != request.Reading {
		return fmt.Errorf("reading must be a number")
	}
	return nil
}
