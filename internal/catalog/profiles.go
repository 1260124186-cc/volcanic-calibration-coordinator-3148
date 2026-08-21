package catalog

import "fmt"

type Profile struct {
	Name           string
	Minimum        float64
	Maximum        float64
	MinimumSamples int
	Channels       []string
}

type Catalog struct {
	profiles map[string]Profile
}

func NewCatalog() *Catalog {
	return &Catalog{profiles: map[string]Profile{
		"thermal":   {Name: "thermal", Minimum: 10, Maximum: 95, MinimumSamples: 2, Channels: []string{"core", "rim", "vent"}},
		"vibration": {Name: "vibration", Minimum: 0.1, Maximum: 18, MinimumSamples: 3, Channels: []string{"north", "east", "vertical"}},
		"gas":       {Name: "gas", Minimum: 1, Maximum: 500, MinimumSamples: 2, Channels: []string{"sulfur", "carbon", "steam"}},
	}}
}

func (c *Catalog) Lookup(name string) (Profile, error) {
	profile, ok := c.profiles[name]
	if !ok {
		return Profile{}, fmt.Errorf("unknown calibration profile %q", name)
	}
	return profile, nil
}

func (c *Catalog) Names() []string {
	names := make([]string, 0, len(c.profiles))
	for name := range c.profiles {
		names = append(names, name)
	}
	return names
}
