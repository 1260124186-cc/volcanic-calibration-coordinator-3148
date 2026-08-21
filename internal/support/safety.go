package support

type SafetyGuide struct {
	Kind     string
	Area     string
	Guidance string
}

var SafetyGuideEntries = []SafetyGuide{
	{Kind: "heat", Area: "safety", Guidance: "keep distance from active vents"},
	{Kind: "ash", Area: "safety", Guidance: "wear eye protection"},
	{Kind: "slope", Area: "safety", Guidance: "maintain a clear retreat path"},
	{Kind: "gas", Area: "safety", Guidance: "work upwind from vents"},
	{Kind: "lightning", Area: "safety", Guidance: "leave exposed ridges"},
	{Kind: "night", Area: "safety", Guidance: "pair field scientists"},
}

func SafetyGuides() []SafetyGuide { return append([]SafetyGuide(nil), SafetyGuideEntries...) }
