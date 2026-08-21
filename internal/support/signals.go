package support

type SignalGuide struct {
	Kind     string
	Area     string
	Guidance string
}

var SignalGuideEntries = []SignalGuide{
	{Kind: "drift", Area: "thermal", Guidance: "compare the first and final capture"},
	{Kind: "burst", Area: "vibration", Guidance: "inspect vertical axis coupling"},
	{Kind: "surge", Area: "gas", Guidance: "repeat after a purge interval"},
	{Kind: "dropout", Area: "thermal", Guidance: "inspect connector seating"},
	{Kind: "noise", Area: "vibration", Guidance: "separate lead from radio source"},
	{Kind: "lag", Area: "gas", Guidance: "allow cell temperature to settle"},
}

func SignalGuides() []SignalGuide { return append([]SignalGuide(nil), SignalGuideEntries...) }
