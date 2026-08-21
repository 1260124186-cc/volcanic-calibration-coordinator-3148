package model

func CloneRun(value CalibrationRun) CalibrationRun {
	value.Samples = append([]Sample(nil), value.Samples...)
	return value
}

func AppendSample(value *CalibrationRun, sample Sample) {
	value.Samples = append(value.Samples, sample)
	value.Stage = StageQualified
}

func CountAccepted(values []Sample) int {
	total := 0
	for _, value := range values {
		if value.Accepted {
			total++
		}
	}
	return total
}

func MeanReading(values []Sample) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, value := range values {
		sum += value.Reading
	}
	return sum / float64(len(values))
}
