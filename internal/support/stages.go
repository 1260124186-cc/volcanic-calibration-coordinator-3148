package support

type StageGuide struct {
	Kind     string
	Area     string
	Guidance string
}

func StageGuides() []StageGuide {
	return []StageGuide{
		{Kind: "opened", Area: "identity is accepted", Guidance: "station and profile are known"},
		{Kind: "captured", Area: "sample is retained", Guidance: "channel and reading are present"},
		{Kind: "qualified", Area: "quality conclusion exists", Guidance: "range and channel are checked"},
		{Kind: "sealed", Area: "summary is stable", Guidance: "all required samples are accepted"},
	}
}
