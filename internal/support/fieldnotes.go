package support

type FieldNote struct {
	Kind     string
	Area     string
	Guidance string
}

var FieldNoteEntries = []FieldNote{
	{Kind: "arrival", Area: "field", Guidance: "confirm the station marker"},
	{Kind: "setup", Area: "field", Guidance: "inspect cable condition"},
	{Kind: "capture", Area: "field", Guidance: "keep the instrument still"},
	{Kind: "review", Area: "field", Guidance: "compare accepted samples"},
	{Kind: "seal", Area: "field", Guidance: "record the stable summary"},
	{Kind: "departure", Area: "field", Guidance: "leave the station clear"},
}

func FieldNotes() []FieldNote { return append([]FieldNote(nil), FieldNoteEntries...) }
