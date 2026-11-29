package helpers

import (
	"fmt"
	"html/template"
	"math"
	"strconv"
	"strings"
	"time"
)

func FuncMap() template.FuncMap {
	return template.FuncMap{
		"frDate":       FrDate,
		"temp":         Temp,
		"weatherLabel": WeatherLabel,
		"weatherIcon":  WeatherIcon,
	}
}

var (
	frDays   = []string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}
	frMonths = []string{"janv.", "févr.", "mars", "avr.", "mai", "juin",
		"juil.", "août", "sept.", "oct.", "nov.", "déc."}
)

func FrDate(t time.Time) string {
	return fmt.Sprintf("%s %d %s", frDays[t.Weekday()], t.Day(), frMonths[t.Month()-1])
}

func Temp(t float64) string {
	t = math.Round(t*10) / 10
	if t == 0 {
		t = 0
	}
	s := strconv.FormatFloat(t, 'f', 1, 64)
	return strings.Replace(s, ".", ",", 1) + " °C"
}

func WeatherLabel(code int) string {
	switch {
	case code == 0:
		return "Ciel dégagé"
	case code == 1:
		return "Peu nuageux"
	case code == 2:
		return "Partiellement nuageux"
	case code == 3:
		return "Couvert"
	case code == 45 || code == 48:
		return "Brouillard"
	case code >= 51 && code <= 57:
		return "Bruine"
	case code >= 61 && code <= 67:
		return "Pluie"
	case code >= 71 && code <= 77:
		return "Neige"
	case code >= 80 && code <= 82:
		return "Averses"
	case code == 85 || code == 86:
		return "Averses de neige"
	case code >= 95 && code <= 99:
		return "Orage"
	}
	return "Inconnu"
}

func WeatherIcon(code int) string {
	switch {
	case code == 0:
		return "☀️"
	case code == 1:
		return "🌤️"
	case code == 2:
		return "⛅"
	case code == 3:
		return "☁️"
	case code == 45 || code == 48:
		return "🌫️"
	case code >= 51 && code <= 57:
		return "🌦️"
	case code >= 61 && code <= 67:
		return "🌧️"
	case code >= 71 && code <= 77:
		return "❄️"
	case code >= 80 && code <= 82:
		return "🌦️"
	case code == 85 || code == 86:
		return "🌨️"
	case code >= 95 && code <= 99:
		return "⛈️"
	}
	return "❔"
}
