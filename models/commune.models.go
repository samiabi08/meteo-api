package models

type Centre struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}

type Commune struct {
	Code            string   `json:"code"` 
	Nom             string   `json:"nom"`
	CodesPostaux    []string `json:"codesPostaux"`
	CodeDepartement string   `json:"codeDepartement"`
	Population      int      `json:"population"`
	Centre          *Centre  `json:"centre"`
}

func (c Commune) Lat() float64 { return c.Centre.Coordinates[1] }

func (c Commune) Lon() float64 { return c.Centre.Coordinates[0] }

func (c Commune) HasCentre() bool {
	return c.Centre != nil && len(c.Centre.Coordinates) == 2
}
