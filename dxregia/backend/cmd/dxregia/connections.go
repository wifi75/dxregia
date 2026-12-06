package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/oschwald/maxminddb-golang"
)

// Storico degli accessi: chi si è collegato al nodo (utenti Telnet/Web e nodi in ingresso), da dove e per quanto tempo.
// Si ricava dal log di DXSpider (local_data/log/AAAA/MM.dat), che registra ogni collegamento e ogni disconnessione.

type accessSession struct {
	Call    string
	Kind    string // user | node
	Host    string
	Country string `json:",omitempty"`
	Start   int64
	End     int64 `json:",omitempty"`
	Seconds int64 `json:",omitempty"`
	Open    bool  `json:",omitempty"`
}

type accessCaller struct {
	Call    string
	Kind    string
	Count   int
	Last    int64
	Host    string
	Country string `json:",omitempty"`
}

type cachedAccess struct {
	at   time.Time
	data []byte
}

var accessCache = struct {
	sync.Mutex
	body map[int]cachedAccess
}{body: map[int]cachedAccess{}}

var (
	accessConnect    = regexp.MustCompile(`^([A-Z0-9/-]{3,16}) connected from (\S+)`)
	accessDisconnect = regexp.MustCompile(`^([A-Z0-9/-]{3,16}) [Dd]isconnected\b`)
)

// parseAccessLine riconosce le righe di collegamento e disconnessione del log di DXSpider.
func parseAccessLine(line string) (at int64, kind, call, host string, connect, ok bool) {
	parts := strings.SplitN(line, "^", 3)
	if len(parts) != 3 {
		return
	}
	switch parts[1] {
	case "DXCommand":
		kind = "user"
	case "DXProt":
		kind = "node"
	default:
		return
	}
	value, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return
	}
	if m := accessConnect.FindStringSubmatch(parts[2]); m != nil {
		return value, kind, m[1], m[2], true, true
	}
	if m := accessDisconnect.FindStringSubmatch(parts[2]); m != nil {
		return value, kind, m[1], "", false, true
	}
	return
}

// buildAccess abbina ogni collegamento alla disconnessione successiva dello stesso nominativo.
func buildAccess(lines []string, since int64, live map[string]bool) ([]accessSession, []accessCaller) {
	var sessions []accessSession
	openAt := map[string]int{}
	for _, line := range lines {
		at, kind, call, host, connect, ok := parseAccessLine(line)
		if !ok || at < since {
			continue
		}
		key := kind + ":" + call
		if connect {
			sessions = append(sessions, accessSession{Call: call, Kind: kind, Host: host, Start: at})
			openAt[key] = len(sessions) - 1
			continue
		}
		if i, found := openAt[key]; found {
			sessions[i].End = at
			sessions[i].Seconds = max(0, at-sessions[i].Start)
			delete(openAt, key)
		}
	}
	for key, i := range openAt {
		if live[key] {
			sessions[i].Open = true
		}
	}
	callers := map[string]*accessCaller{}
	for _, session := range sessions {
		key := session.Kind + ":" + session.Call
		entry := callers[key]
		if entry == nil {
			entry = &accessCaller{Call: session.Call, Kind: session.Kind}
			callers[key] = entry
		}
		entry.Count++
		if session.Start >= entry.Last {
			entry.Last, entry.Host = session.Start, session.Host
		}
	}
	summary := make([]accessCaller, 0, len(callers))
	for _, entry := range callers {
		summary = append(summary, *entry)
	}
	sort.Slice(summary, func(i, j int) bool { return summary[i].Last > summary[j].Last })
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].Start > sessions[j].Start })
	return sessions, summary
}

func readAccessLines(root string, days int, now time.Time) []string {
	var lines []string
	seen := map[string]bool{}
	for back := days; back >= 0; back-- {
		date := now.UTC().AddDate(0, 0, -back)
		path := filepath.Join(root, "local_data", "log", fmt.Sprintf("%04d", date.Year()), fmt.Sprintf("%02d.dat", int(date.Month())))
		if seen[path] {
			continue
		}
		seen[path] = true
		file, err := os.Open(path)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 1<<20)
		for scanner.Scan() {
			// Si lavora sui byte: il log del mese è enorme e quasi tutte le righe non servono, così non si crea una stringa per ognuna.
			raw := scanner.Bytes()
			if bytes.Contains(raw, []byte("onnected")) && (bytes.Contains(raw, []byte("^DXCommand^")) || bytes.Contains(raw, []byte("^DXProt^"))) {
				lines = append(lines, string(raw))
			}
		}
		file.Close()
	}
	return lines
}

func registerConnections(mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	mux.HandleFunc("GET /api/connections", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		days, err := strconv.Atoi(r.URL.Query().Get("days"))
		if err != nil || (days != 1 && days != 7 && days != 30) {
			days = 7
		}
		now := time.Now()
		// Il calcolo rilegge il log del mese: lo stesso risultato vale 20 secondi, così più clic o più sysop non lo ripetono.
		accessCache.Lock()
		if cached, ok := accessCache.body[days]; ok && now.Sub(cached.at) < 20*time.Second {
			body := cached.data
			accessCache.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.Write(body)
			return
		}
		accessCache.Unlock()
		snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
		live := map[string]bool{}
		for _, channel := range snapshot.Channels {
			kind := "user"
			if channel.Kind == "node" {
				kind = "node"
			}
			live[kind+":"+channel.Call] = true
		}
		sessions, callers := buildAccess(readAccessLines(root, days, now), now.Add(-time.Duration(days)*24*time.Hour).Unix(), live)
		if len(sessions) > 500 {
			sessions = sessions[:500]
		}
		if len(callers) > 200 {
			callers = callers[:200]
		}
		if sessions == nil {
			sessions = []accessSession{}
		}
		if callers == nil {
			callers = []accessCaller{}
		}
		if db, err := maxminddb.Open(filepath.Join(root, "dbip-country.mmdb")); err == nil {
			defer db.Close()
			countries := make(map[string]string)
			countryFor := func(host string) string {
				if code, ok := countries[host]; ok {
					return code
				}
				code := accessCountry(db, host)
				countries[host] = code
				return code
			}
			for i := range sessions {
				sessions[i].Country = countryFor(sessions[i].Host)
			}
			for i := range callers {
				callers[i].Country = countryFor(callers[i].Host)
			}
		}
		body, err := json.Marshal(map[string]any{"Days": days, "Sessions": sessions, "Callers": callers})
		if err != nil {
			http.Error(w, "Errore interno.", http.StatusInternalServerError)
			return
		}
		accessCache.Lock()
		accessCache.body[days] = cachedAccess{at: now, data: body}
		accessCache.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
}

func accessCountry(db *maxminddb.Reader, host string) string {
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return ""
	}
	var record struct {
		Country struct {
			Code string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
	}
	if db.Lookup(ip, &record) != nil {
		return ""
	}
	return record.Country.Code
}
