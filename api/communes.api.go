package api

import (
	"net/url"

	"meteo/models"
)

const communeFields = "code,nom,codesPostaux,codeDepartement,population,centre"

func SearchCommunes(nom string) ([]models.Commune, error) {
	params := url.Values{}
	params.Set("nom", nom)
	params.Set("fields", communeFields)
	params.Set("boost", "population")
	params.Set("limit", "50")

	var communes []models.Commune
	err := get(geoURL+"/communes?"+params.Encode(), &communes)
	return communes, err
}

func GetCommune(code string) (models.Commune, error) {
	params := url.Values{}
	params.Set("fields", communeFields)

	var commune models.Commune
	err := get(geoURL+"/communes/"+url.PathEscape(code)+"?"+params.Encode(), &commune)
	return commune, err
}
