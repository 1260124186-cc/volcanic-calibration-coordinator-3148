package workflow

import "example.com/volcanic-calibration-coordinator/internal/model"

type Summarizer struct{}

func NewSummarizer() *Summarizer { return &Summarizer{} }

func (s *Summarizer) Build(values []model.Sample) model.Summary {
	summary := model.Summary{}
	summary.Total = len(values)
	summary.Accepted = model.CountAccepted(values)
	summary.Mean = model.MeanReading(values)
	summary.Ready = summary.Total > 0 && summary.Total == summary.Accepted
	return summary
}

func (s *Summarizer) Describe(value model.Summary) string {
	if value.Ready {
		return "all captured samples are accepted"
	}
	if value.Total == 0 {
		return "no samples have been captured"
	}
	return "one or more samples require attention"
}
