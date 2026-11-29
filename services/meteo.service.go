package services

import (
	"fmt"
	"math"
	"time"

	"meteo/api"
	"meteo/models"
)

const mapDelta = 0.05

func GetMeteo(commune models.Commune) (models.MeteoPage, error) {
	if !commune.HasCentre() {
		return models.MeteoPage{}, models.ErrNotFound
	}

	forecast, err := api.GetForecast(commune.Lat(), commune.Lon())
	if err != nil {
		return models.MeteoPage{}, err
	}

	days, err := toDays(forecast)
	if err != nil {
		return models.MeteoPage{}, err
	}
	computeBars(days)

	return models.MeteoPage{
		Commune: commune,
		Days:    days,
		MapURL:  mapURL(commune.Lat(), commune.Lon()),
	}, nil
}

func toDays(f models.Forecast) ([]models.Day, error) {
	d := f.Daily
	n := len(d.Time)
	if n == 0 || len(d.TempMin) != n || len(d.TempMax) != n || len(d.WeatherCode) != n {
		return nil, fmt.Errorf("%w : tableaux de tailles différentes", models.ErrUnavailable)
	}

	days := make([]models.Day, 0, n)
	for i := 0; i < n; i++ {
		date, err := time.Parse("2006-01-02", d.Time[i])
		if err != nil {
			return nil, fmt.Errorf("%w : date invalide %q", models.ErrUnavailable, d.Time[i])
		}
		days = append(days, models.Day{
			Date: date,
			Min:  d.TempMin[i],
			Max:  d.TempMax[i],
			Code: d.WeatherCode[i],
		})
	}
	return days, nil
}

func computeBars(days []models.Day) {
	minWeek, maxWeek := math.Inf(1), math.Inf(-1)
	for _, d := range days {
		minWeek = math.Min(minWeek, d.Min)
		maxWeek = math.Max(maxWeek, d.Max)
	}
	span := maxWeek - minWeek

	for i := range days {
		if span <= 0 {
			days[i].BarLeft, days[i].BarWidth = 0, 100
			continue
		}
		days[i].BarLeft = round1((days[i].Min - minWeek) / span * 100)
		days[i].BarWidth = round1((days[i].Max - days[i].Min) / span * 100)
	}
}

func mapURL(lat, lon float64) string {
	return fmt.Sprintf(
		"https://www.openstreetmap.org/export/embed.html?bbox=%.4f,%.4f,%.4f,%.4f&layer=mapnik&marker=%.4f,%.4f",
		lon-mapDelta, lat-mapDelta, lon+mapDelta, lat+mapDelta, lat, lon,
	)
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }
