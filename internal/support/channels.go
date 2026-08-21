package support

type ChannelGuide struct {
	Kind     string
	Area     string
	Guidance string
}

func ChannelGuides() []ChannelGuide {
	return []ChannelGuide{
		{Kind: "core", Area: "central thermal probe", Guidance: "stable after 30 seconds"},
		{Kind: "rim", Area: "crater edge thermal probe", Guidance: "watch gust exposure"},
		{Kind: "vent", Area: "vent thermal probe", Guidance: "wear heat shielding"},
		{Kind: "north", Area: "north vibration axis", Guidance: "align toward crater"},
		{Kind: "east", Area: "east vibration axis", Guidance: "align toward sunrise"},
		{Kind: "vertical", Area: "vertical vibration axis", Guidance: "check ground coupling"},
		{Kind: "sulfur", Area: "sulfur gas cell", Guidance: "purge before capture"},
		{Kind: "carbon", Area: "carbon gas cell", Guidance: "zero against dry air"},
		{Kind: "steam", Area: "steam gas cell", Guidance: "avoid condensation"},
	}
}
