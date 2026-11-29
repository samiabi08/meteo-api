package models

import "time"

type Forecast struct {
	Daily struct {
		Time        []string  `json:"time"`
		TempMax     []float64 `json:"temperature_2m_max"`
		TempMin     []float64 `json:"temperature_2m_min"`
		WeatherCode []int     `json:"weather_code"`
	} `json:"daily"`
}

type Day struct {
	Date     time.Time
	Min      float64
	Max      float64
	Code     int
	BarLeft  float64 
	BarWidth float64 
}

type MeteoPage struct {
	Commune Commune
	Days    []Day
	MapURL  string
}

type SearchPage struct {
	Query    string
	Error    string
	Communes []Commune
}
