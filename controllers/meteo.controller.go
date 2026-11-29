package controllers

import (
	"errors"
	"log"
	"net/http"

	"meteo/helpers"
	"meteo/models"
	"meteo/services"
)

func Home(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusOK, "index", models.SearchPage{})
}

func Ville(w http.ResponseWriter, r *http.Request) {
	q := services.NormalizeQuery(r.URL.Query().Get("q"))

	if err := services.ValidateQuery(q); err != nil {
		helpers.Render(w, http.StatusBadRequest, "index", models.SearchPage{Query: q, Error: err.Error()})
		return
	}

	communes, err := services.SearchCommunes(q)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			helpers.RenderError(w, http.StatusNotFound, "Aucune commune ne correspond à « "+q+" ».")
			return
		}
		renderServiceError(w, err)
		return
	}

	if commune, ok := services.UniqueMatch(q, communes); ok {
		showMeteo(w, commune)
		return
	}
	helpers.Render(w, http.StatusOK, "ville", models.SearchPage{Query: q, Communes: communes})
}

func Meteo(w http.ResponseWriter, r *http.Request) {
	commune, err := services.GetCommune(r.URL.Query().Get("code"))
	if err != nil {
		if errors.Is(err, models.ErrNotFound) || errors.Is(err, models.ErrBadRequest) {
			helpers.RenderError(w, http.StatusNotFound, "Cette commune n'existe pas.")
			return
		}
		renderServiceError(w, err)
		return
	}
	showMeteo(w, commune)
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	helpers.RenderError(w, http.StatusNotFound, "Cette page n'existe pas.")
}

func showMeteo(w http.ResponseWriter, commune models.Commune) {
	page, err := services.GetMeteo(commune)
	if err != nil {
		renderServiceError(w, err)
		return
	}
	helpers.Render(w, http.StatusOK, "meteo", page)
}

func renderServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrNotFound):
		helpers.RenderError(w, http.StatusNotFound, "Cette commune n'existe pas.")
	case errors.Is(err, models.ErrTimeout), errors.Is(err, models.ErrUnavailable):
		log.Println("API :", err)
		helpers.RenderError(w, http.StatusServiceUnavailable, "Service momentanément indisponible.")
	default:
		log.Println("Erreur inattendue :", err)
		helpers.RenderError(w, http.StatusInternalServerError, "Une erreur est survenue.")
	}
}
