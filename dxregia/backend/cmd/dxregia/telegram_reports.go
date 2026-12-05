package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sort"
	"strings"
	"time"
)

// Rapporti Telegram: ogni rapporto si chiede con un comando e, se il sysop lo vuole, arriva da solo
// all'ora e nei giorni scelti. Il bot non esegue mai comandi della console DXSpider.

// upstreamBaseline è l'ultimo commit del ramo mojo di EA3CV già dentro engine/: si aggiorna a ogni allineamento del motore.
const upstreamBaseline = "83bb14958536748a81ba22bb205536ab761250d1"

var upstreamCommitsURL = "https://api.github.com/repos/EA3CV/dxspider/commits?sha=mojo&per_page=15"

// telegramBackups è il gestore dei backup, impostato all'avvio; resta nil se i backup non sono attivi.
var telegramBackups *backupManager

type telegramReport struct {
	Kind    string
	Enabled bool
	Time    string // HH:MM, ora del server
	// OnlyIfNeeded: il messaggio parte solo quando c'è qualcosa da segnalare (vale per i rapporti con Conditional).
	OnlyIfNeeded bool
	Days    []int  // 0 domenica … 6 sabato; vuoto = ogni giorno
}

// Conditional: il rapporto sa dire quando non serve (nessuna novità, tutto in ordine).
type telegramKind struct {
	Name, Description string
	Conditional       bool
}

// Rapporti che si possono anche programmare. «spot» ha bisogno di un nominativo e si usa solo col comando.
var telegramReportKinds = []telegramKind{
	{"stato", "Stato del nodo e utenti collegati", false},
	{"partner", "Nodi partner: parte solo se qualcuno non è collegato", true},
	{"novita", "Novità del ramo mojo di EA3CV: parte solo se ce ne sono", true},
	{"statistiche", "Spot delle ultime 24 ore per banda e nominativi più spottati", false},
	{"visite", "Visite al portale e Stati di provenienza", false},
	{"propagazione", "Indici solari: parte solo con tempesta geomagnetica (K 5 o più, A 30 o più)", true},
	{"spedizioni", "Spedizioni DX annunciate: parte solo se ce ne sono di nuove", true},
	{"backup", "Backup: parte solo se manca, è vecchio di oltre 36 ore o è fallito", true},
	{"risorse", "Disco e memoria: parte solo se il disco ha meno del 15% libero o la memoria meno del 10%", true},
}

var (
	telegramTimePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	telegramCallPattern = regexp.MustCompile(`^[A-Za-z0-9/]{3,15}$`)
)

func isReportKind(name string) bool {
	for _, kind := range telegramReportKinds {
		if kind.Name == name {
			return true
		}
	}
	return false
}

func validateReports(reports []telegramReport) error {
	if len(reports) > len(telegramReportKinds) {
		return fmt.Errorf("Troppi messaggi automatici.")
	}
	seen := map[string]bool{}
	for _, report := range reports {
		switch {
		case !isReportKind(report.Kind):
			return fmt.Errorf("Messaggio automatico non riconosciuto.")
		case seen[report.Kind]:
			return fmt.Errorf("Il messaggio «%s» è ripetuto.", report.Kind)
		case !telegramTimePattern.MatchString(report.Time):
			return fmt.Errorf("L'ora di «%s» deve essere nel formato 08:30.", report.Kind)
		}
		for _, day := range report.Days {
			if day < 0 || day > 6 {
				return fmt.Errorf("Giorno non valido in «%s».", report.Kind)
			}
		}
		seen[report.Kind] = true
	}
	return nil
}

func (r telegramReport) dueOn(now time.Time) bool {
	if !r.Enabled || now.Format("15:04") < r.Time {
		return false
	}
	if len(r.Days) == 0 {
		return true
	}
	for _, day := range r.Days {
		if day == int(now.Weekday()) {
			return true
		}
	}
	return false
}

// telegramReportText prepara il testo di un rapporto. needed dice se c'è qualcosa da segnalare:
// per i rapporti non condizionali è sempre vero.
func telegramReportText(ctx context.Context, root, kind string) (text string, needed bool) {
	switch kind {
	case "stato":
		return telegramStatus(root), true
	case "partner":
		text = telegramPartners(root)
		return text, partnersNeedAttention(text)
	case "novita":
		return telegramUpstream(ctx, root, false)
	case "statistiche":
		return telegramSpotStats(root, time.Now()), true
	case "visite":
		return telegramVisits(root, time.Now()), true
	case "propagazione":
		return telegramSolar(root), solarStorm(root)
	case "spedizioni":
		return telegramDXpeditions(root), dxpeditionsSignature(root) != telegramSeenGet(root, "spedizioni")
	case "backup":
		return telegramBackupInfo(root), backupNeedsAttention()
	case "risorse":
		return telegramResources(root), resourcesLow(root)
	}
	return "", false
}

// partnersNeedAttention: ogni riga è «NOMINATIVO: stato»; serve avvisare se uno non è «Attivo».
func partnersNeedAttention(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if _, state, ok := strings.Cut(line, ": "); ok && strings.TrimSpace(state) != "Attivo" {
			return true
		}
	}
	return false
}

func solarStorm(root string) bool {
	raw, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-hamqsl.xml"))
	if err != nil {
		return false
	}
	report, err := parseHamQSL(raw)
	if err != nil {
		return false
	}
	k, _ := strconv.Atoi(strings.TrimSpace(report.K))
	a, _ := strconv.Atoi(strings.TrimSpace(report.A))
	return k >= 5 || a >= 30
}

func backupNeedsAttention() bool {
	if telegramBackups == nil {
		return false
	}
	if telegramBackups.lastError != "" {
		return true
	}
	files := telegramBackups.list()
	return telegramBackups.schedule().Enabled && (len(files) == 0 || time.Since(time.Unix(files[0].At, 0)) > 36*time.Hour)
}

func resourcesLow(root string) bool {
	if free, total, ok := diskSpace(root); ok && total > 0 && free*100/total < 15 {
		return true
	}
	if available, total, ok := serverMemory(); ok && total > 0 && available*100/total < 10 {
		return true
	}
	return false
}

func dxpeditionsSignature(root string) string {
	var data adxoData
	raw, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-adxo.json"))
	if err != nil || json.Unmarshal(raw, &data) != nil {
		return ""
	}
	calls := make([]string, 0, len(data.Entries))
	for _, entry := range data.Entries {
		calls = append(calls, entry.Call)
	}
	sort.Strings(calls)
	return strings.Join(calls, ",")
}

// Ciò che l'ultimo messaggio ha già detto, per non ripetere le stesse novità.
func telegramSeenPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-telegram-seen.json")
}

func telegramSeenGet(root, kind string) string {
	seen := map[string]string{}
	if data, err := os.ReadFile(telegramSeenPath(root)); err == nil {
		_ = json.Unmarshal(data, &seen)
	}
	return seen[kind]
}

func telegramSeenSet(root, kind, value string) {
	seen := map[string]string{}
	if data, err := os.ReadFile(telegramSeenPath(root)); err == nil {
		_ = json.Unmarshal(data, &seen)
	}
	seen[kind] = value
	if encoded, err := json.Marshal(seen); err == nil {
		_ = os.MkdirAll(filepath.Dir(telegramSeenPath(root)), 0o700)
		_ = os.WriteFile(telegramSeenPath(root), encoded, 0o600)
	}
}

// --- Novità upstream ---

type upstreamState struct{ Notified string }

func telegramUpstream(ctx context.Context, root string, force bool) (string, bool) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, upstreamCommitsURL, nil)
	if err != nil {
		return "", false
	}
	request.Header.Set("User-Agent", "DXRegia (+https://github.com/wifi75/dxregia)")
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(request)
	if err != nil || response.StatusCode != http.StatusOK {
		if response != nil {
			response.Body.Close()
		}
		return "Controllo di EA3CV mojo non riuscito: GitHub non risponde.", force
	}
	defer response.Body.Close()
	var commits []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
			Author  struct {
				Date string `json:"date"`
			} `json:"author"`
		} `json:"commit"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&commits) != nil || len(commits) == 0 {
		return "Controllo di EA3CV mojo non riuscito: risposta non valida.", force
	}
	var statePath = filepath.Join(root, "local_data", "dxregia-upstream.json")
	var state upstreamState
	if data, err := os.ReadFile(statePath); err == nil {
		_ = json.Unmarshal(data, &state)
	}
	var fresh []string
	for _, commit := range commits {
		if commit.SHA == upstreamBaseline {
			break
		}
		date := commit.Commit.Author.Date
		if len(date) >= 10 {
			date = date[8:10] + "/" + date[5:7]
		}
		title := strings.SplitN(commit.Commit.Message, "\n", 2)[0]
		if len(title) > 90 {
			title = title[:90] + "…"
		}
		fresh = append(fresh, fmt.Sprintf("• %s %s", date, title))
	}
	head := commits[0].SHA
	if commits[len(commits)-1].SHA != upstreamBaseline && len(fresh) == len(commits) {
		fresh = append(fresh, "• … e altri ancora")
	}
	if len(fresh) == 0 {
		return "DXSpider Mojo (EA3CV): nessuna novità. Il motore di DXRegia è all'ultimo commit " + head[:8] + ".", force
	}
	text := fmt.Sprintf("DXSpider Mojo (EA3CV): %d novità dopo il commit %s usato da DXRegia.\n%s\nUltimo: %s", len(fresh), upstreamBaseline[:8], strings.Join(fresh, "\n"), head[:8])
	isNew := force || state.Notified != head
	if isNew && !force {
		_ = os.MkdirAll(filepath.Dir(statePath), 0o700)
		if encoded, err := json.Marshal(upstreamState{Notified: head}); err == nil {
			_ = os.WriteFile(statePath, encoded, 0600)
		}
	}
	return text, isNew
}

// --- Spot e statistiche ---

func telegramLoadSpots(root string, now time.Time, since time.Duration) []publicSpot {
	var all []publicSpot
	cutoff := now.Add(-since).Unix()
	for _, path := range spotArchivePaths(root, now) {
		rows, err := readSpotTail(path, 400000, 24<<20)
		if err != nil {
			continue
		}
		for _, spot := range rows {
			if spot.At >= cutoff {
				all = append(all, spot)
			}
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].At > all[j].At })
	return all
}

func telegramSpotsOf(root, call string, now time.Time) string {
	if !telegramCallPattern.MatchString(call) {
		return "Scrivi un nominativo, per esempio: /spot IU3WJQ"
	}
	call = strings.ToUpper(call)
	lines := []string{}
	for _, spot := range telegramLoadSpots(root, now, 48*time.Hour) {
		if strings.ToUpper(spot.Call) != call {
			continue
		}
		comment := strings.TrimSpace(spot.Comment)
		if len(comment) > 50 {
			comment = comment[:50] + "…"
		}
		lines = append(lines, fmt.Sprintf("%s %.1f da %s %s", time.Unix(spot.At, 0).UTC().Format("02/01 15:04Z"), spot.Frequency, spot.Spotter, comment))
		if len(lines) == 10 {
			break
		}
	}
	if len(lines) == 0 {
		return "Nessuno spot di " + call + " nelle ultime 48 ore."
	}
	return "Ultimi spot di " + call + ":\n" + strings.Join(lines, "\n")
}

func topCounts(counts map[string]int, limit int) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > limit {
		keys = keys[:limit]
	}
	out := make([]string, len(keys))
	for i, key := range keys {
		out[i] = fmt.Sprintf("%s %d", key, counts[key])
	}
	return out
}

func telegramSpotStats(root string, now time.Time) string {
	spots := telegramLoadSpots(root, now, 24*time.Hour)
	if len(spots) == 0 {
		return "Nessuno spot nelle ultime 24 ore."
	}
	bands, calls := map[string]int{}, map[string]int{}
	for _, spot := range spots {
		bands[analyticsBand(spot.Frequency)]++
		calls[strings.ToUpper(spot.Call)]++
	}
	return fmt.Sprintf("Spot nelle ultime 24 ore: %d\nPer banda: %s\nPiù spottati: %s", len(spots), strings.Join(topCounts(bands, 8), " · "), strings.Join(topCounts(calls, 5), " · "))
}

// --- Visite ---

func telegramVisits(root string, now time.Time) string {
	var data trafficData
	raw, err := os.ReadFile(filepath.Join(root, ".dxregia-traffic.json"))
	if err != nil || json.Unmarshal(raw, &data) != nil {
		return "Visite non disponibili."
	}
	today := now.UTC().Format("2006-01-02")
	yesterday := now.UTC().AddDate(0, 0, -1).Format("2006-01-02")
	var week, month uint64
	countries := map[string]int{}
	for i := 0; i < 30; i++ {
		day, ok := data.Days[now.UTC().AddDate(0, 0, -i).Format("2006-01-02")]
		if !ok {
			continue
		}
		month += day.Views
		if i < 7 {
			week += day.Views
		}
		for code, count := range day.Countries {
			countries[code] += int(count)
		}
	}
	text := fmt.Sprintf("Visite al portale\nOggi: %d (visitatori %d)\nIeri: %d\nUltimi 7 giorni: %d\nUltimi 30 giorni: %d\nTotale: %d",
		data.Days[today].Views, data.Days[today].Visitors, data.Days[yesterday].Views, week, month, data.Views)
	if len(countries) > 0 {
		text += "\nStati (30 giorni): " + strings.Join(topCounts(countries, 8), " · ")
	}
	return text
}

// --- Propagazione, spedizioni, backup, risorse ---

func telegramSolar(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-hamqsl.xml"))
	if err != nil {
		return "Indici solari non disponibili."
	}
	report, err := parseHamQSL(raw)
	if err != nil {
		return "Indici solari non disponibili."
	}
	lines := []string{fmt.Sprintf("Indici solari: SFI %s · A %s · K %s · SSN %s", report.SFI, report.A, report.K, report.Sunspots)}
	day, night := []string{}, []string{}
	for _, hf := range report.HF {
		day = append(day, hf.Band+" "+hf.Day)
		night = append(night, hf.Band+" "+hf.Night)
	}
	if len(day) > 0 {
		lines = append(lines, "HF giorno: "+strings.Join(day, ", "), "HF notte: "+strings.Join(night, ", "))
	}
	return strings.Join(lines, "\n")
}

func telegramDXpeditions(root string) string {
	var data adxoData
	raw, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-adxo.json"))
	if err != nil || json.Unmarshal(raw, &data) != nil || len(data.Entries) == 0 {
		return "Nessuna spedizione DX annunciata."
	}
	lines := []string{"Spedizioni DX annunciate:"}
	for i, entry := range data.Entries {
		if i == 8 {
			break
		}
		lines = append(lines, fmt.Sprintf("• %s – %s (%s)", entry.Call, entry.Entity, entry.Dates))
	}
	return strings.Join(lines, "\n")
}

func telegramBackupInfo(root string) string {
	if telegramBackups == nil {
		return "I backup non sono attivi su questo nodo."
	}
	files := telegramBackups.list()
	schedule := telegramBackups.schedule()
	lines := []string{}
	if len(files) == 0 {
		lines = append(lines, "Nessun backup presente.")
	} else {
		lines = append(lines, fmt.Sprintf("Ultimo backup: %s (%.1f MB). Copie conservate: %d.", time.Unix(files[0].At, 0).UTC().Format("02/01/2006 15:04Z"), float64(files[0].Size)/(1<<20), len(files)))
	}
	if schedule.Enabled {
		lines = append(lines, fmt.Sprintf("Backup automatico ogni giorno alle %02d:00 UTC, ne restano %d.", schedule.Hour, schedule.Keep))
	} else {
		lines = append(lines, "Backup automatico spento.")
	}
	if telegramBackups.lastError != "" {
		lines = append(lines, "Ultimo errore: "+telegramBackups.lastError)
	}
	return strings.Join(lines, "\n")
}

func telegramResources(root string) string {
	lines := []string{}
	if free, total, ok := diskSpace(root); ok && total > 0 {
		lines = append(lines, fmt.Sprintf("Disco: %.1f GB liberi su %.1f GB (%d%% usato)", float64(free)/(1<<30), float64(total)/(1<<30), 100-int(free*100/total)))
	}
	if available, total, ok := serverMemory(); ok && total > 0 {
		lines = append(lines, fmt.Sprintf("Memoria: %d MB disponibili su %d MB", available>>20, total>>20))
	}
	if len(lines) == 0 {
		return "Risorse del server non disponibili."
	}
	return strings.Join(lines, "\n")
}

// --- Invio e pianificazione ---

func telegramBroadcast(ctx context.Context, root, text string) bool {
	cfg, err := readTelegramConfig(root)
	if err != nil || !cfg.Enabled || cfg.Token == "" || len(cfg.ChatIDs) == 0 {
		return false
	}
	sent := false
	for _, chat := range cfg.ChatIDs {
		if err := telegramSend(ctx, cfg.Token, chat, text); err != nil {
			log.Printf("Telegram: messaggio automatico non inviato: %v", err)
			continue
		}
		sent = true
	}
	return sent
}

func telegramSentPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-telegram-sent.json")
}

func runTelegramReports(ctx context.Context, root string) {
	sent := map[string]string{}
	if data, err := os.ReadFile(telegramSentPath(root)); err == nil {
		_ = json.Unmarshal(data, &sent)
	}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		cfg, err := readTelegramConfig(root)
		if err != nil || !cfg.Enabled || cfg.Token == "" || len(cfg.ChatIDs) == 0 {
			continue
		}
		now := time.Now()
		today := now.Format("2006-01-02")
		for _, report := range cfg.Reports {
			if sent[report.Kind] == today || !report.dueOn(now) {
				continue
			}
			text, needed := telegramReportText(ctx, root, report.Kind)
			if text != "" && (needed || !report.OnlyIfNeeded) {
				if !telegramBroadcast(ctx, root, "DXRegia"+nodeSuffix(root)+" · "+report.Kind+"\n"+text) {
					continue
				}
				if report.Kind == "spedizioni" {
					telegramSeenSet(root, "spedizioni", dxpeditionsSignature(root))
				}
			}
			sent[report.Kind] = today
			if encoded, err := json.Marshal(sent); err == nil {
				_ = os.WriteFile(telegramSentPath(root), encoded, 0600)
			}
		}
	}
}
