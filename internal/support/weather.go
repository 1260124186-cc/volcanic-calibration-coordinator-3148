package support

type WeatherNote struct {
	Kind     string
	Area     string
	Guidance string
}

func WeatherNotes() []WeatherNote {
	return []WeatherNote{
		{Kind: "clear", Area: "weather", Guidance: "use normal thermal settling interval"},
		{Kind: "windy", Area: "weather", Guidance: "repeat rim capture after shielding"},
		{Kind: "ash", Area: "weather", Guidance: "inspect gas inlet before capture"},
		{Kind: "cold", Area: "weather", Guidance: "warm vibration leads before alignment"},
		{Kind: "humid", Area: "weather", Guidance: "dry steam cell before reading"},
	}
}
