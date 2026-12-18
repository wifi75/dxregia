package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Posizione dei radioamatori collegati e dei nodi partner: per ogni nominativo il nodo chiede il locator a HamQTH e/o QRZ
// (con gli account del sysop, salvati solo in local_data), conserva il risultato 30 giorni (3 se non trovato) e lo usa per la mappa.
// Sulla mappa pubblica esce soltanto il quadrato di 4 caratteri (circa 100 km), mai il punto esatto.

var (
	hamqthBase = "https://www.hamqth.com"
	qrzBase    = "https://xmldata.qrz.com/xml/current/"
)

const (
	locatorHitTTL  = 30 * 24 * time.Hour
	locatorMissTTL = 3 * 24 * time.Hour
	locatorMax     = 5000
)

type locatorSettings struct {
	Enabled        bool
	HamQTHCall     string
	HamQTHKey      string
	HamQTHPassword string
	QRZUser        string
	QRZPassword    string
	Only           string `json:",omitempty"`
}

// locatorSettingsView è ciò che si manda al pannello: i segreti non escono mai dal server.
type locatorSettingsView struct {
	Enabled           bool
	HamQTHCall        string
	HamQTHKeySet      bool
	HamQTHPasswordSet bool
	QRZUser           string
	QRZPasswordSet    bool
	Cached            int
	Found             int
	LastError         string
}

type locatorEntry struct {
	Grid   string  `json:",omitempty"`
	Lat    float64 `json:",omitempty"`
	Lon    float64 `json:",omitempty"`
	Source string  `json:",omitempty"`
	At     int64
	Miss   bool `json:",omitempty"`
}

var (
	errLocatorNotFound = errors.New("non trovato")
	errLocatorAuth     = errors.New("accesso rifiutato: controlla utente e password")
	gridSquare         = regexp.MustCompile(`^[A-R]{2}[0-9]{2}`)
	lookupCall         = regexp.MustCompile(`^[A-Z0-9]{3,10}$`)
)

type locatorStore struct {
	mu          sync.Mutex
	root        string
	cache       map[string]locatorEntry
	loaded      bool
	lastError   string
	pausedUntil time.Time
	hamqthToken string
	hamqthUntil time.Time
	qrzKey      string
}

var locators = &locatorStore{}

func locatorSettingsPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-locator-lookup.json")
}
func locatorCachePath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-locators.json")
}

func readLocatorSettings(root string) locatorSettings {
	var settings locatorSettings
	if data, err := os.ReadFile(locatorSettingsPath(root)); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	return settings
}

func (s locatorSettings) hasProvider() bool {
	return (s.HamQTHCall != "" && s.HamQTHPassword != "") || (s.QRZUser != "" && s.QRZPassword != "")
}

func (s locatorSettings) validate() error {
	for _, value := range []string{s.HamQTHCall, s.HamQTHKey, s.HamQTHPassword, s.QRZUser, s.QRZPassword} {
		if len(value) > 200 || strings.ContainsAny(value, "\r\n") {
			return errors.New("Utente, password o chiave non validi.")
		}
	}
	return nil
}

func (l *locatorStore) load(root string) {
	if l.loaded && l.root == root {
		return
	}
	l.root, l.loaded = root, true
	l.cache = map[string]locatorEntry{}
	if data, err := os.ReadFile(locatorCachePath(root)); err == nil {
		_ = json.Unmarshal(data, &l.cache)
	}
}

func (l *locatorStore) save() {
	if len(l.cache) > locatorMax {
		keys := make([]string, 0, len(l.cache))
		for key := range l.cache {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool { return l.cache[keys[i]].At < l.cache[keys[j]].At })
		for _, key := range keys[:len(keys)-locatorMax] {
			delete(l.cache, key)
		}
	}
	encoded, err := json.Marshal(l.cache)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(locatorCachePath(l.root)), 0o700)
	_ = os.WriteFile(locatorCachePath(l.root), encoded, 0o600)
}

// baseCall riduce il nominativo di collegamento (IU3ABC-1, IU3ABC/P) a quello da cercare.
func baseCall(call string) string {
	call = strings.ToUpper(strings.TrimSpace(call))
	if i := strings.IndexByte(call, '-'); i > 0 {
		call = call[:i]
	}
	if strings.Contains(call, "/") {
		best := ""
		for _, part := range strings.Split(call, "/") {
			if len(part) > len(best) {
				best = part
			}
		}
		call = best
	}
	if !lookupCall.MatchString(call) {
		return ""
	}
	return call
}

// squareOf è il quadrato di 4 caratteri (per esempio JN55) che contiene il punto.
func squareOf(lat, lon float64) string {
	if lat < -90 || lat >= 90 || lon < -180 || lon >= 180 {
		return ""
	}
	lon += 180
	lat += 90
	return string([]byte{byte('A' + int(lon/20)), byte('A' + int(lat/10)), byte('0' + int(math.Mod(lon, 20)/2)), byte('0' + int(math.Mod(lat, 10)))})
}

// squareCenter è il centro del quadrato di 4 caratteri.
func squareCenter(square string) (lat, lon float64, ok bool) {
	if !gridSquare.MatchString(square) {
		return 0, 0, false
	}
	lon = float64(square[0]-'A')*20 + float64(square[2]-'0')*2 + 1 - 180
	lat = float64(square[1]-'A')*10 + float64(square[3]-'0') + 0.5 - 90
	return lat, lon, true
}

func httpGet(ctx context.Context, client *http.Client, target string, header map[string]string) (int, []byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("User-Agent", "DXRegia (+https://github.com/wifi75/dxregia)")
	for name, value := range header {
		request.Header.Set(name, value)
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, nil, errors.New("il servizio non risponde")
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	return response.StatusCode, body, nil
}

func lookupClient() *http.Client { return &http.Client{Timeout: 12 * time.Second} }

func entryFrom(lat, lon float64, hasPos bool, grid, source string) (locatorEntry, error) {
	grid = strings.ToUpper(strings.TrimSpace(grid))
	if math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lon) || math.IsInf(lon, 0) {
		hasPos = false
	}
	if !gridSquare.MatchString(grid) {
		grid = ""
	}
	if grid == "" && hasPos {
		grid = squareOf(lat, lon)
	}
	if grid == "" {
		return locatorEntry{}, errLocatorNotFound
	}
	entry := locatorEntry{Grid: grid, Source: source, At: time.Now().Unix()}
	if hasPos {
		entry.Lat, entry.Lon = lat, lon
	}
	return entry, nil
}

type hamqthAnswer struct {
	Session struct {
		ID    string `xml:"session_id"`
		Error string `xml:"error"`
	} `xml:"session"`
	Search struct {
		Grid string `xml:"grid"`
		Lat  string `xml:"latitude"`
		Lon  string `xml:"longitude"`
	} `xml:"search"`
}

// HamQTH: API XML v1 con sessione (login con utente e password, sessione di circa un'ora).
func (l *locatorStore) hamqth(ctx context.Context, set locatorSettings, call string) (locatorEntry, error) {
	client := lookupClient()
	query := func(extra string) (hamqthAnswer, error) {
		var answer hamqthAnswer
		status, body, err := httpGet(ctx, client, hamqthBase+"/xml.php?"+extra, nil)
		if err != nil {
			return answer, errors.New("HamQTH non risponde")
		}
		if status != http.StatusOK || xml.Unmarshal(body, &answer) != nil {
			return answer, errors.New("HamQTH: risposta non valida")
		}
		return answer, nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		l.mu.Lock()
		session := l.hamqthToken
		l.mu.Unlock()
		if session == "" {
			answer, err := query("u=" + url.QueryEscape(set.HamQTHCall) + "&p=" + url.QueryEscape(set.HamQTHPassword))
			if err != nil {
				return locatorEntry{}, err
			}
			if answer.Session.ID == "" {
				if strings.Contains(strings.ToLower(answer.Session.Error), "wrong") {
					return locatorEntry{}, errLocatorAuth
				}
				return locatorEntry{}, errors.New("HamQTH: " + strings.TrimSpace(answer.Session.Error))
			}
			session = answer.Session.ID
			l.mu.Lock()
			l.hamqthToken = session
			l.mu.Unlock()
		}
		answer, err := query("id=" + url.QueryEscape(session) + "&callsign=" + url.QueryEscape(call) + "&prg=DXRegia")
		if err != nil {
			return locatorEntry{}, err
		}
		problem := strings.ToLower(answer.Session.Error)
		switch {
		case strings.Contains(problem, "not found"):
			return locatorEntry{}, errLocatorNotFound
		case strings.Contains(problem, "expired") || strings.Contains(problem, "does not exist"):
			l.mu.Lock()
			l.hamqthToken = ""
			l.mu.Unlock()
			continue
		case problem != "":
			return locatorEntry{}, errors.New("HamQTH: " + strings.TrimSpace(answer.Session.Error))
		}
		lat, errLat := strconv.ParseFloat(strings.TrimSpace(answer.Search.Lat), 64)
		lon, errLon := strconv.ParseFloat(strings.TrimSpace(answer.Search.Lon), 64)
		return entryFrom(lat, lon, errLat == nil && errLon == nil, answer.Search.Grid, "HamQTH")
	}
	return locatorEntry{}, errors.New("HamQTH: sessione non valida")
}

type qrzAnswer struct {
	Session struct {
		Key     string `xml:"Key"`
		Error   string `xml:"Error"`
		Message string `xml:"Message"`
	} `xml:"Session"`
	Callsign struct {
		Call string `xml:"call"`
		Grid string `xml:"grid"`
		Lat  string `xml:"lat"`
		Lon  string `xml:"lon"`
	} `xml:"Callsign"`
}

func (l *locatorStore) qrz(ctx context.Context, set locatorSettings, call string) (locatorEntry, error) {
	client := lookupClient()
	query := func(extra string) (qrzAnswer, error) {
		var answer qrzAnswer
		status, body, err := httpGet(ctx, client, qrzBase+"?"+extra, nil)
		if err != nil {
			return answer, errors.New("QRZ non risponde")
		}
		if status != http.StatusOK || xml.Unmarshal(body, &answer) != nil {
			return answer, errors.New("QRZ: risposta non valida")
		}
		return answer, nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		l.mu.Lock()
		key := l.qrzKey
		l.mu.Unlock()
		if key == "" {
			answer, err := query("username=" + url.QueryEscape(set.QRZUser) + ";password=" + url.QueryEscape(set.QRZPassword) + ";agent=DXRegia")
			if err != nil {
				return locatorEntry{}, err
			}
			if answer.Session.Key == "" {
				if strings.Contains(strings.ToLower(answer.Session.Error), "password") || strings.Contains(strings.ToLower(answer.Session.Error), "username") {
					return locatorEntry{}, errLocatorAuth
				}
				return locatorEntry{}, errors.New("QRZ: " + strings.TrimSpace(answer.Session.Error))
			}
			key = answer.Session.Key
			l.mu.Lock()
			l.qrzKey = key
			l.mu.Unlock()
		}
		answer, err := query("s=" + url.QueryEscape(key) + ";callsign=" + url.QueryEscape(call))
		if err != nil {
			return locatorEntry{}, err
		}
		problem := strings.ToLower(answer.Session.Error)
		switch {
		case strings.Contains(problem, "not found"):
			return locatorEntry{}, errLocatorNotFound
		case strings.Contains(problem, "timeout") || strings.Contains(problem, "invalid session"):
			l.mu.Lock()
			l.qrzKey = ""
			l.mu.Unlock()
			continue
		case problem != "":
			return locatorEntry{}, errors.New("QRZ: " + strings.TrimSpace(answer.Session.Error))
		}
		lat, errLat := strconv.ParseFloat(strings.TrimSpace(answer.Callsign.Lat), 64)
		lon, errLon := strconv.ParseFloat(strings.TrimSpace(answer.Callsign.Lon), 64)
		return entryFrom(lat, lon, errLat == nil && errLon == nil, answer.Callsign.Grid, "QRZ")
	}
	return locatorEntry{}, errors.New("QRZ: sessione non valida")
}

// find prova i servizi configurati nell'ordine HamQTH, QRZ e si ferma al primo che dà un locator.
func (l *locatorStore) find(ctx context.Context, set locatorSettings, call string) (locatorEntry, error) {
	var last error = errLocatorNotFound
	answered := false // almeno un servizio ha risposto «non trovato»
	if set.HamQTHCall != "" && set.HamQTHPassword != "" {
		entry, err := l.hamqth(ctx, set, call)
		if err == nil {
			return entry, nil
		}
		if errors.Is(err, errLocatorNotFound) {
			answered = true
		} else {
			last = err
		}
	}
	if set.QRZUser != "" && set.QRZPassword != "" {
		entry, err := l.qrz(ctx, set, call)
		if err == nil {
			return entry, nil
		}
		if errors.Is(err, errLocatorNotFound) {
			answered = true
		} else {
			last = err
		}
	}
	// Se un servizio ha risposto, l'errore dell'altro non deve bloccare la coda di ricerca.
	if answered {
		return locatorEntry{}, errLocatorNotFound
	}
	return locatorEntry{}, last
}

func (l *locatorStore) fresh(entry locatorEntry, now time.Time) bool {
	ttl := locatorHitTTL
	if entry.Miss {
		ttl = locatorMissTTL
	}
	return now.Sub(time.Unix(entry.At, 0)) < ttl
}

// tick cerca la posizione di qualche radioamatore collegato che il nodo non conosce ancora.
func (l *locatorStore) tick(ctx context.Context, root string, now time.Time) {
	settings := readLocatorSettings(root)
	if !settings.Enabled || !settings.hasProvider() {
		return
	}
	l.mu.Lock()
	l.load(root)
	if now.Before(l.pausedUntil) {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
	var todo []string
	seen := map[string]bool{}
	l.mu.Lock()
	// I nodi partner passano per primi: sono pochi e la mappa li mette al loro locator; gli utenti telnet,
	// molti di più, non devono farli aspettare nella coda di 4 ricerche per giro.
	for _, nodes := range []bool{true, false} {
		for _, channel := range snapshot.Channels {
			if (channel.Kind == "node") != nodes {
				continue
			}
			if channel.Kind != "telnet" && channel.Kind != "user" && channel.Kind != "node" {
				continue
			}
			call := baseCall(channel.Call)
			if call == "" || seen[call] {
				continue
			}
			seen[call] = true
			if entry, ok := l.cache[call]; ok && l.fresh(entry, now) {
				continue
			}
			todo = append(todo, call)
			if len(todo) == 4 {
				break
			}
		}
		if len(todo) == 4 {
			break
		}
	}
	l.mu.Unlock()
	for _, call := range todo {
		if ctx.Err() != nil {
			return
		}
		entry, err := l.find(ctx, settings, call)
		l.mu.Lock()
		switch {
		case err == nil:
			l.cache[call] = entry
			l.lastError = ""
		case errors.Is(err, errLocatorNotFound):
			l.cache[call] = locatorEntry{At: now.Unix(), Miss: true}
		default:
			l.lastError = err.Error()
			if errors.Is(err, errLocatorAuth) {
				l.pausedUntil = now.Add(15 * time.Minute)
			}
			l.mu.Unlock()
			return
		}
		l.save()
		l.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(1500 * time.Millisecond):
		}
	}
}

func runLocatorLookups(ctx context.Context, root string) {
	timer := time.NewTicker(20 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-timer.C:
			locators.tick(ctx, root, now)
		}
	}
}

// publicPosition è ciò che la mappa pubblica può sapere di un radioamatore: il centro del quadrato di 4 caratteri.
// enabled è l'interruttore della ricerca, letto dal chiamante una volta per richiesta: qui non si tocca il disco.
func (l *locatorStore) publicPosition(root, call string, enabled bool) (grid string, lat, lon float64, source string, ok bool) {
	base := baseCall(call)
	if base == "" || !enabled {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.load(root)
	entry, found := l.cache[base]
	if !found || entry.Miss || len(entry.Grid) < 4 || !l.fresh(entry, time.Now()) {
		return
	}
	lat, lon, ok = squareCenter(entry.Grid[:4])
	return entry.Grid[:4], lat, lon, entry.Source, ok
}

func registerLocatorLookup(service context.Context, mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	go runLocatorLookups(service, root)
	guard := func(w http.ResponseWriter, r *http.Request) bool {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return false
		}
		return true
	}
	view := func() locatorSettingsView {
		set := readLocatorSettings(root)
		locators.mu.Lock()
		defer locators.mu.Unlock()
		locators.load(root)
		found := 0
		for _, entry := range locators.cache {
			if !entry.Miss {
				found++
			}
		}
		return locatorSettingsView{Enabled: set.Enabled, HamQTHCall: set.HamQTHCall, HamQTHKeySet: set.HamQTHKey != "", HamQTHPasswordSet: set.HamQTHPassword != "",
			QRZUser: set.QRZUser, QRZPasswordSet: set.QRZPassword != "", Cached: len(locators.cache), Found: found, LastError: locators.lastError}
	}
	mux.HandleFunc("GET /api/locator-lookup", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(view())
	})
	mux.HandleFunc("PUT /api/locator-lookup", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return
		}
		var next locatorSettings
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&next) != nil || decoder.Decode(new(any)) != io.EOF || next.validate() != nil || (next.Only != "" && next.Only != "hamqth" && next.Only != "qrz") {
			http.Error(w, "Impostazioni non valide.", http.StatusBadRequest)
			return
		}
		current := readLocatorSettings(root)
		// Salvataggio di un solo servizio: l'altro resta com'è.
		switch next.Only {
		case "hamqth":
			next.QRZUser, next.QRZPassword = current.QRZUser, current.QRZPassword
		case "qrz":
			next.HamQTHCall, next.HamQTHKey, next.HamQTHPassword = current.HamQTHCall, current.HamQTHKey, current.HamQTHPassword
		}
		next.Only = ""
		// Un segreto lasciato vuoto resta quello già salvato; per toglierlo si svuota anche l'utente.
		if next.HamQTHKey == "" && next.HamQTHCall != "" {
			next.HamQTHKey = current.HamQTHKey
		}
		if next.HamQTHPassword == "" && next.HamQTHCall != "" && next.HamQTHCall == current.HamQTHCall {
			next.HamQTHPassword = current.HamQTHPassword
		}
		if next.QRZPassword == "" && next.QRZUser != "" && next.QRZUser == current.QRZUser {
			next.QRZPassword = current.QRZPassword
		}
		if next.HamQTHCall == "" && next.HamQTHKey == "" {
			next.HamQTHPassword = ""
		}
		encoded, _ := json.Marshal(next)
		if err := os.MkdirAll(filepath.Dir(locatorSettingsPath(root)), 0o700); err != nil || os.WriteFile(locatorSettingsPath(root), encoded, 0o600) != nil {
			http.Error(w, "Impossibile salvare le impostazioni.", http.StatusInternalServerError)
			return
		}
		locators.mu.Lock()
		locators.hamqthToken, locators.qrzKey, locators.pausedUntil, locators.lastError = "", "", time.Time{}, ""
		locators.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(view())
	})
	// La prova mostra, per ogni servizio configurato, cosa risponde davvero con l'account del sysop.
	mux.HandleFunc("POST /api/locator-lookup/test", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		var body struct{ Call, Provider string }
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body)
		if body.Provider != "" && body.Provider != "hamqth" && body.Provider != "qrz" {
			http.Error(w, "Servizio non valido.", http.StatusBadRequest)
			return
		}
		call := baseCall(body.Call)
		if call == "" {
			call = baseCall(telegramNodeCall(root))
		}
		set := readLocatorSettings(root)
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		type result struct {
			Provider string
			OK       bool
			Accepted bool
			Message  string
		}
		out := []result{}
		run := func(name string, fn func(context.Context, locatorSettings, string) (locatorEntry, error)) {
			entry, err := fn(ctx, set, call)
			switch {
			case err == nil:
				extra := ""
				if entry.Lat != 0 || entry.Lon != 0 {
					extra = fmt.Sprintf(", coordinate %.2f %.2f", entry.Lat, entry.Lon)
				}
				out = append(out, result{name, true, true, "Locator " + entry.Grid + extra + " per " + call + "."})
			case errors.Is(err, errLocatorNotFound):
				out = append(out, result{name, false, true, "Accesso accettato, ma per " + call + " non arriva un locator (nominativo non trovato o dato non incluso nell'account gratuito)."})
			default:
				out = append(out, result{name, false, false, err.Error()})
			}
		}
		if body.Provider != "qrz" && set.HamQTHCall != "" && set.HamQTHPassword != "" {
			locators.mu.Lock()
			locators.hamqthToken = ""
			locators.mu.Unlock()
			run("HamQTH", locators.hamqth)
		}
		if body.Provider != "hamqth" && set.QRZUser != "" && set.QRZPassword != "" {
			locators.mu.Lock()
			locators.qrzKey = ""
			locators.mu.Unlock()
			run("QRZ", locators.qrz)
		}
		if len(out) == 0 {
			http.Error(w, "Salva prima un account HamQTH o QRZ.", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"Call": call, "Results": out})
	})
}
