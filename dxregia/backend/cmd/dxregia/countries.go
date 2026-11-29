package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Storico dei paesi che hanno usato il nodo. Il motore scrive dxregia-countries.json (vedi export_countries in
// presence.pm): un elemento per radioamatore, con paese DXCC e anni in cui si è collegato.

// whole accetta un numero anche scritto tra virgolette: la prima versione del motore salvava così gli anni.
type whole int64

func (n *whole) UnmarshalJSON(data []byte) error {
	value, err := strconv.ParseInt(strings.Trim(string(data), `"`), 10, 64)
	if err != nil {
		return err
	}
	*n = whole(value)
	return nil
}

type countryUser struct {
	Call  string
	DXCC  whole
	First whole
	Last  whole
	Years []whole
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
		for _, value := range user.Years {
			y := int(value)
			if !seen[y] {
				seen[y] = true
				report.Years = append(report.Years, y)
			}
		}
		if year != 0 && !slices.Contains(user.Years, whole(year)) {
			continue
		}
		report.Operators++
		if user.DXCC > 0 {
			counts[int(user.DXCC)]++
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

// withOnline aggiunge chi è collegato adesso (Telnet o Web), così la scheda segue le connessioni senza aspettare
// il passaggio successivo del motore sull'archivio utenti.
func withOnline(users []countryUser, online presence, now time.Time) []countryUser {
	users = slices.Clone(users)
	index := map[string]int{}
	for i, user := range users {
		index[user.Call] = i
	}
	year := whole(now.UTC().Year())
	for _, channel := range online.Channels {
		if channel.Kind != "telnet" && channel.Kind != "web" {
			continue
		}
		call := strings.ToUpper(channel.Call)
		if cut := strings.LastIndexByte(call, '-'); cut > 0 {
			call = call[:cut]
		}
		if len(call) < 3 {
			continue
		}
		i, known := index[call]
		if !known {
			index[call] = len(users)
			users = append(users, countryUser{Call: call, DXCC: whole(channel.DXCC), First: whole(now.Unix()), Last: whole(now.Unix()), Years: []whole{year}})
			continue
		}
		if users[i].DXCC == 0 {
			users[i].DXCC = whole(channel.DXCC)
		}
		if !slices.Contains(users[i].Years, year) {
			users[i].Years = append(slices.Clone(users[i].Years), year)
		}
	}
	return users
}

func registerCountries(mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	path := filepath.Join(root, "local_data", "dxregia-countries.json")
	presencePath := filepath.Join(root, "local_data", "dxregia-presence.json")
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
		json.NewEncoder(w).Encode(summarizeCountries(withOnline(readCountryUsers(path), readPresence(presencePath), time.Now()), year))
	})
}
