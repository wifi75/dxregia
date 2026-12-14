package main

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Salute dei partner: ogni cambio di stato di un nodo partner registrato (collegato o no) finisce in un file
// a eventi. Da lì si calcolano la disponibilità degli ultimi 7 e 30 giorni, le cadute e l'interruzione più lunga.
// Il tempo in cui DXRegia stesso era spento non conta: né come collegato né come scollegato.

const (
	healthUp      = 1 // il partner è collegato
	healthDown    = 0 // il partner non è collegato
	healthResumed = 8 // DXRegia riprende a osservare: lo stato di tutti i partner torna sconosciuto
	healthGap     = 9 // DXRegia ha smesso di osservare (il tempo fino alla ripresa non si misura)
	healthKeep    = 90 * 24 * time.Hour
)

type healthEvent struct {
	Call string `json:"c,omitempty"`
	At   int64  `json:"t"`
	Kind int    `json:"k"`
	Out  bool   `json:"o,omitempty"`
}

type partnerHealth struct {
	Call, Name string
	DXCC       int `json:",omitempty"`
	Direction  string
	Up         bool
	Known      bool
	Since      int64   // da quando è nello stato attuale
	Uptime7    float64 // percentuale; -1 se non ci sono dati
	Uptime30   float64
	Drops7     int
	Drops30    int
	Longest30  int64 // interruzione più lunga negli ultimi 30 giorni, in secondi
	LastDrop   int64 // ultima volta che è caduto, 0 se mai
	Observed30 int64 // secondi osservati negli ultimi 30 giorni
}

var healthState struct {
	sync.Mutex
	root    string
	started bool
	known   map[string]bool
}

func healthFile(root string) string {
	return filepath.Join(root, "local_data", "dxregia-partner-health.jsonl")
}
func healthAlive(root string) string {
	return filepath.Join(root, "local_data", "dxregia-partner-health.alive")
}

func readHealthEvents(root string) []healthEvent {
	file, err := os.Open(healthFile(root))
	if err != nil {
		return nil
	}
	defer file.Close()
	var events []healthEvent
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for scanner.Scan() {
		var event healthEvent
		if json.Unmarshal(scanner.Bytes(), &event) == nil && event.At > 0 {
			events = append(events, event)
		}
	}
	return events
}

func appendHealthEvents(root string, events ...healthEvent) {
	if len(events) == 0 {
		return
	}
	if err := os.MkdirAll(filepath.Dir(healthFile(root)), 0o700); err != nil {
		log.Printf("Partner health: %v", err)
		return
	}
	file, err := os.OpenFile(healthFile(root), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		log.Printf("Partner health: %v", err)
		return
	}
	defer file.Close()
	for _, event := range events {
		line, _ := json.Marshal(event)
		if _, err := file.Write(append(line, '\n')); err != nil {
			log.Printf("Partner health: %v", err)
			return
		}
	}
}

// pruneHealth tiene solo gli ultimi 90 giorni e riscrive il file, se qualcosa è più vecchio.
func pruneHealth(root string, now time.Time) {
	events := readHealthEvents(root)
	cut := now.Add(-healthKeep).Unix()
	if len(events) == 0 || events[0].At >= cut {
		return
	}
	var keep []healthEvent
	for _, event := range events {
		if event.At >= cut || event.Kind == healthResumed || event.Kind == healthGap {
			keep = append(keep, event)
		}
	}
	// Gli eventi di stato più vecchi servono comunque come punto di partenza: si tiene l'ultimo per ogni partner.
	last := map[string]healthEvent{}
	for _, event := range events {
		if event.At < cut && event.Call != "" {
			last[event.Call] = event
		}
	}
	var out []healthEvent
	for _, event := range last {
		event.At = cut
		out = append(out, event)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Call < out[j].Call })
	out = append([]healthEvent{{At: cut, Kind: healthResumed}}, out...)
	for _, event := range keep {
		if event.At >= cut {
			out = append(out, event)
		}
	}
	var text strings.Builder
	for _, event := range out {
		line, _ := json.Marshal(event)
		text.Write(line)
		text.WriteByte('\n')
	}
	if err := os.WriteFile(healthFile(root), []byte(text.String()), 0o600); err != nil {
		log.Printf("Partner health prune: %v", err)
	}
}

// recordPartnerHealth viene chiamata ogni pochi secondi con l'ultima lettura delle sessioni.
func recordPartnerHealth(root string, snapshot presence, partners map[string]partner, now time.Time) {
	if !snapshot.PartnerConnect {
		return
	}
	healthState.Lock()
	defer healthState.Unlock()
	if !healthState.started || healthState.root != root {
		healthState.started, healthState.root, healthState.known = true, root, map[string]bool{}
		var events []healthEvent
		if len(readHealthEvents(root)) > 0 {
			// Il tempo tra l'ultimo segno di vita e adesso non è stato osservato.
			alive := now.Unix()
			if data, err := os.ReadFile(healthAlive(root)); err == nil {
				if value, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64); err == nil && value > 0 && value < alive {
					alive = value
				}
			}
			events = append(events, healthEvent{At: alive, Kind: healthGap})
		}
		events = append(events, healthEvent{At: now.Unix(), Kind: healthResumed})
		appendHealthEvents(root, events...)
		pruneHealth(root, now)
	}
	connected := map[string]presenceChannel{}
	for _, channel := range snapshot.Channels {
		if channel.Kind == "node" && channel.State == "normal" {
			connected[channel.Call] = channel
		}
	}
	var changes []healthEvent
	for call := range partners {
		channel, up := connected[call]
		if seen, ok := healthState.known[call]; ok && seen == up {
			continue
		}
		healthState.known[call] = up
		kind := healthDown
		if up {
			kind = healthUp
		}
		changes = append(changes, healthEvent{Call: call, At: now.Unix(), Kind: kind, Out: up && channel.Outbound})
	}
	appendHealthEvents(root, changes...)
	if now.Second() < 5 {
		_ = os.WriteFile(healthAlive(root), []byte(strconv.FormatInt(now.Unix(), 10)), 0o600)
	}
}

// computeHealth calcola la salute di un partner dagli eventi, fino a `now`.
func computeHealth(events []healthEvent, call string, now time.Time) partnerHealth {
	result := partnerHealth{Call: call, Uptime7: -1, Uptime30: -1}
	end := now.Unix()
	from7, from30 := end-7*86400, end-30*86400
	var (
		monitoring      bool
		state           = -1
		at              int64
		up7, obs7       int64
		up30, obs30     int64
		downSince       int64
		drops7, drops30 int
		longest         int64
	)
	account := func(to int64) {
		if !monitoring || state < 0 || to <= at {
			return
		}
		span := func(from int64) (up, observed int64) {
			start := max(at, from)
			if to <= start {
				return 0, 0
			}
			if state == healthUp {
				return to - start, to - start
			}
			return 0, to - start
		}
		u, o := span(from7)
		up7, obs7 = up7+u, obs7+o
		u, o = span(from30)
		up30, obs30 = up30+u, obs30+o
	}
	closeOutage := func(to int64) {
		if downSince > 0 {
			if length := to - max(downSince, from30); length > longest {
				longest = length
			}
		}
		downSince = 0
	}
	for _, event := range events {
		if event.Call != "" && event.Call != call {
			continue
		}
		account(event.At)
		at = event.At
		switch event.Kind {
		case healthResumed:
			monitoring, state = true, -1
			closeOutage(event.At)
		case healthGap:
			monitoring = false
			closeOutage(event.At)
		case healthUp, healthDown:
			if event.Kind == healthDown && state == healthUp && monitoring {
				if event.At >= from7 {
					drops7++
				}
				if event.At >= from30 {
					drops30++
					result.LastDrop = event.At
				}
			}
			if event.Kind == healthDown && state != healthDown {
				downSince = event.At
			} else if event.Kind == healthUp {
				closeOutage(event.At)
			}
			if state != event.Kind || result.Since == 0 {
				result.Since = event.At
			}
			state = event.Kind
			result.Known = true
			if event.Kind == healthUp {
				result.Direction = "Ingresso"
				if event.Out {
					result.Direction = "Uscita"
				}
			}
		}
	}
	account(end)
	if monitoring && state == healthDown {
		closeOutage(end)
	}
	result.Up = monitoring && state == healthUp
	if obs7 > 0 {
		result.Uptime7 = float64(up7) * 100 / float64(obs7)
	}
	if obs30 > 0 {
		result.Uptime30 = float64(up30) * 100 / float64(obs30)
	}
	result.Drops7, result.Drops30, result.Longest30, result.Observed30 = drops7, drops30, longest, obs30
	return result
}

func registerPartnerHealth(mux *http.ServeMux, root string, auth *sysopAuth) {
	mux.HandleFunc("GET /api/partner-health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if auth == nil || !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		var partners map[string]partner
		if data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json")); err == nil {
			_ = json.Unmarshal(data, &partners)
		}
		snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
		events := readHealthEvents(root)
		now := time.Now()
		rows := []partnerHealth{}
		for call, p := range partners {
			row := computeHealth(events, call, now)
			row.Name, row.DXCC = p.Name, snapshot.PartnerDXCC[call]
			rows = append(rows, row)
		}
		sort.Slice(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			if (a.Uptime30 < 0) != (b.Uptime30 < 0) {
				return b.Uptime30 < 0
			}
			if a.Uptime30 != b.Uptime30 {
				return a.Uptime30 < b.Uptime30
			}
			return a.Call < b.Call
		})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"Now": now.Unix(), "Partners": rows})
	})
}
