package api

import (
	"net/url"
	"strconv"

	"meteo/models"
)

func GetForecast(lat, lon float64) (models.Forecast, error) {
	params := url.Values{}
	params.Set("latitude", strconv.FormatFloat(lat, 'f', 4, 64))
	params.Set("longitude", strconv.FormatFloat(lon, 'f', 4, 64))
	params.Set("daily", "temperature_2m_max,temperature_2m_min,weather_code")
	params.Set("timezone", "auto")
	params.Set("forecast_days", "7")

	var forecast models.Forecast
	err := get(meteoURL+"/forecast?"+params.Encode(), &forecast)
	return forecast, err
}
