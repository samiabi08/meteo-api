package services

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"meteo/api"
	"meteo/models"
)

var (
	ErrEmptyQuery = errors.New("Veuillez saisir le nom d'une ville.")
	ErrShortQuery = errors.New("Le nom doit contenir au moins 2 caractères.")
	ErrLongQuery  = errors.New("Le nom ne doit pas dépasser 60 caractères.")
)

func NormalizeQuery(q string) string {
	return strings.Join(strings.Fields(q), " ")
}

func ValidateQuery(q string) error {
	n := utf8.RuneCountInString(q)
	switch {
	case n == 0:
		return ErrEmptyQuery
	case n < 2:
		return ErrShortQuery
	case n > 60:
		return ErrLongQuery
	}
	return nil
}

func SearchCommunes(q string) ([]models.Commune, error) {
	communes, err := api.SearchCommunes(q)
	if err != nil {
		return nil, err
	}
	if len(communes) == 0 {
		return nil, models.ErrNotFound
	}
	return communes, nil
}

func UniqueMatch(q string, communes []models.Commune) (models.Commune, bool) {
	if len(communes) == 1 {
		return communes[0], true
	}
	var found []models.Commune
	for _, c := range communes {
		if strings.EqualFold(c.Nom, q) {
			found = append(found, c)
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	return models.Commune{}, false
}

var inseeRegexp = regexp.MustCompile(`^(\d{5}|2[AB]\d{3})$`)

func GetCommune(code string) (models.Commune, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !inseeRegexp.MatchString(code) {
		return models.Commune{}, models.ErrNotFound
	}
	return api.GetCommune(code)
}
