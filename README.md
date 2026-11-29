Application météo en Go

Application web en Go qui affiche la météo des 7 prochains jours d'une commune française.
Le serveur trouve les coordonnées de la commune avec l'API Découpage administratif (geo.api.gouv.fr),
puis interroge Open-Meteo. Tout est calculé côté serveur, sans JavaScript.

Lancement

```bash
go run .
```

Puis ouvrir http://localhost:8080

Exemples d'URL

| URL | Résultat | Code |
|---|---|---|
| `/` | Formulaire de recherche | 200 |
| `/ville?q=Aix-en-Provence` | Prévisions d'Aix-en-Provence | 200 |
| `/ville?q=Saint-Martin` | Page de choix des communes (homonymes) | 200 |
| `/ville?q=` | Formulaire + « Veuillez saisir le nom d'une ville. » | 400 |
| `/ville?q=Zzzzz` | « Aucune commune ne correspond à « Zzzzz ». » | 404 |
| `/meteo?code=13001` | Prévisions par code INSEE | 200 |
| `/meteo?code=99999` | « Cette commune n'existe pas. » | 404 |
| `/page-inconnue` | « Cette page n'existe pas. » | 404 |
| API injoignable / trop lente | « Service momentanément indisponible. » | 503 |

Architecture

```
api/          appels HTTP (un seul http.Client, timeout + User-Agent)
models/       structs Commune, Forecast, Day + erreurs
services/     validation, logique métier (jours, barres, URL de la carte)
controllers/  handlers HTTP + choix de la page d'erreur
routes/       déclaration des routes
helpers/      templates (chargés une fois, rendu par buffer) + FuncMap
templates/    layout (head/foot), index, ville, meteo, error
assets/       CSS servi sous /static/
```

Étape 1 – Réponses (tests Postman)

- **Ordre des coordonnées :** le champ `centre` (GeoJSON) donne `[longitude, latitude]`. Open-Meteo attend `latitude` puis `longitude`.
- **Ville inexistante (`nom=Zzzzz`) :** l'API Géo renvoie un tableau vide `[]` avec le code **200**, pas une 404.
- **`nom=Saint-Martin` :** environ 234 communes sont renvoyées.
- **Températures Open-Meteo :** sous forme de tableaux parallèles de nombres décimaux (`temperature_2m_max`, `temperature_2m_min`), un élément par jour, alignés avec le tableau `time`.

## Sources des données

API Découpage administratif · Open-Meteo.com (licence CC BY 4.0) · OpenStreetMap
