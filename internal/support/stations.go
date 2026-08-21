package support

type StationGuide struct {
	Code       string
	Region     string
	AlertLimit float64
	Note       string
}

func VolcanicStations() []StationGuide {
	return []StationGuide{
		{Code: "Kita", Region: "northern ridge", AlertLimit: 72.5, Note: "thermal vents near the summit"},
		{Code: "Mori", Region: "eastern slope", AlertLimit: 61.0, Note: "vibration sensors follow a basalt shelf"},
		{Code: "Sora", Region: "southern valley", AlertLimit: 48.0, Note: "gas manifold is sheltered from ash"},
		{Code: "Aka", Region: "western crater", AlertLimit: 83.0, Note: "thermal probe requires shade checks"},
		{Code: "Nami", Region: "outer plain", AlertLimit: 29.5, Note: "wide temperature swing after sunset"},
	}
}
