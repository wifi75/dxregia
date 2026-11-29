package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

// Storico dei paesi che hanno usato il nodo. Il motore scrive dxregia-countries.json (vedi export_countries in
// presence.pm): un elemento per radioamatore, con paese DXCC e anni in cui si è collegato.

type countryUser struct {
	Call  string
	DXCC  int
	First int64
	Last  int64
	Years []int
}

type countryCount struct {
	DXCC  int
	Count int
}

type countriesReport struct {
	Years     []int // anni con almeno un collegamento, dal più recente
	Year      int   // 0 = da sempre
	Operators int
	Countries int
	Items     []countryCount // per numero di radioamatori, poi per codice DXCC
}

func readCountryUsers(path string) []countryUser {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var file struct{ Users []countryUser }
	if json.Unmarshal(data, &file) != nil {
		return nil
	}
	return file.Users
}

// summarizeCountries conta i radioamatori per paese. Con year diverso da 0 conta solo chi si è collegato in quell'anno;
// chi non ha un paese riconosciuto entra nel totale dei radioamatori ma non in quello dei paesi.
func summarizeCountries(users []countryUser, year int) countriesReport {
	report := countriesReport{Year: year, Years: []int{}, Items: []countryCount{}}
	seen := map[int]bool{}
	counts := map[int]int{}
	for _, user := range users {
		for _, y := range user.Years {
			if !seen[y] {
				seen[y] = true
				report.Years = append(report.Years, y)
			}
		}
		if year != 0 && !slices.Contains(user.Years, year) {
			continue
		}
		report.Operators++
		if user.DXCC > 0 {
			counts[user.DXCC]++
		}
	}
	slices.SortFunc(report.Years, func(a, b int) int { return b - a })
	for dxcc, count := range counts {
		report.Items = append(report.Items, countryCount{DXCC: dxcc, Count: count})
	}
	slices.SortFunc(report.Items, func(a, b countryCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return a.DXCC - b.DXCC
	})
	report.Countries = len(report.Items)
	return report
}

func registerCountries(mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	path := filepath.Join(root, "local_data", "dxregia-countries.json")
	mux.HandleFunc("GET /api/countries", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		year := 0
		if text := r.URL.Query().Get("year"); text != "" {
			value, err := strconv.Atoi(text)
			if err != nil || value < 1990 || value > 2200 {
				http.Error(w, "Anno non valido.", http.StatusBadRequest)
				return
			}
			year = value
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(summarizeCountries(readCountryUsers(path), year))
	})
}
