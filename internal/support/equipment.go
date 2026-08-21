package support

type EquipmentGuide struct {
	Kind     string
	Area     string
	Guidance string
}

var EquipmentGuideEntries = []EquipmentGuide{
	{Kind: "thermocouple", Area: "thermal", Guidance: "calibrate against a shaded reference"},
	{Kind: "geophone", Area: "vibration", Guidance: "seat firmly on bare rock"},
	{Kind: "gascell", Area: "gas", Guidance: "wait for flow stabilization"},
	{Kind: "tripod", Area: "thermal", Guidance: "keep feet outside loose ash"},
	{Kind: "cable", Area: "vibration", Guidance: "route away from heat"},
	{Kind: "filter", Area: "gas", Guidance: "replace when inlet resistance rises"},
}

func EquipmentGuides() []EquipmentGuide {
	return append([]EquipmentGuide(nil), EquipmentGuideEntries...)
}
