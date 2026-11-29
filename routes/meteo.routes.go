package routes

import (
	"net/http"

	"meteo/controllers"
)

func meteoRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", controllers.Home)
	mux.HandleFunc("GET /ville", controllers.Ville)
	mux.HandleFunc("GET /meteo", controllers.Meteo)
}
