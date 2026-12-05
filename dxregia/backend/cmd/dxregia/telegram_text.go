package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Testi dei messaggi Telegram in HTML (grassetto, elenchi, emoji). Il prefisso richMark dice a telegramSend
// di usare parse_mode HTML: chi scrive deve aver già messo l'escape ai testi variabili (esc).

const richMark = "\x01H"

func rich(lines ...string) string { return richMark + strings.Join(lines, "\n") }

// telegramHead è l'intestazione di ogni rapporto: titolo in grassetto e nominativo del nodo.
func telegramHead(root, emoji, title string) string {
	head := "<b>" + emoji + " " + esc(title) + "</b>"
	if call := telegramNodeCall(root); call != "" {
		head += " · " + esc(call)
	}
	return head
}

func flagOf(code string) string {
	code = strings.ToUpper(code)
	if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' {
		return "🏳️"
	}
	return string(rune(0x1F1E6+int(code[0]-'A'))) + string(rune(0x1F1E6+int(code[1]-'A')))
}

// bar disegna sempre 10 caselle, dal verde al rosso: le righe hanno tutte la stessa lunghezza e si allineano.
var barScale = []string{"🟩", "🟩", "🟩", "🟨", "🟨", "🟨", "🟧", "🟧", "🟥", "🟥"}

func bar(value, max int) string {
	if max <= 0 {
		return strings.Repeat("⬜", len(barScale))
	}
	n := (value*len(barScale) + max - 1) / max
	if n < 1 {
		n = 1
	}
	return strings.Join(barScale[:n], "") + strings.Repeat("⬜", len(barScale)-n)
}

func condEmoji(condition string) string {
	switch strings.ToLower(strings.TrimSpace(condition)) {
	case "good":
		return "🟢"
	case "fair":
		return "🟡"
	case "poor":
		return "🔴"
	}
	return "⚪"
}

func telegramStatus(root string) string {
	snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
	if !snapshot.PartnerConnect {
		return rich(telegramHead(root, "📡", "Stato del nodo"), "", "⚠️ Stato Mojo non disponibile.")
	}
	users, nodes := 0, 0
	for _, channel := range snapshot.Channels {
		switch channel.Kind {
		case "node":
			if channel.State == "normal" {
				nodes++
			}
		case "user", "telnet", "web":
			users++
		}
	}
	return rich(telegramHead(root, "📡", "Stato del nodo"), "",
		fmt.Sprintf("🤝 Nodi partner collegati: <b>%d</b>", nodes),
		fmt.Sprintf("👥 Utenti collegati: <b>%d</b>", users))
}

type partnerRow struct{ Call, State string }

func partnerRows(root string) []partnerRow {
	var partners map[string]partner
	data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json"))
	if err != nil || json.Unmarshal(data, &partners) != nil {
		return nil
	}
	snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
	calls := make([]string, 0, len(partners))
	for call := range partners {
		calls = append(calls, call)
	}
	sort.Strings(calls)
	rows := make([]partnerRow, 0, len(calls))
	for _, call := range calls {
		rows = append(rows, partnerRow{call, currentConnection(root, call, snapshot)})
	}
	return rows
}

func partnersNeedAttention(rows []partnerRow) bool {
	for _, row := range rows {
		if row.State != "Attivo" {
			return true
		}
	}
	return false
}

func telegramPartners(root string) string {
	rows := partnerRows(root)
	head := telegramHead(root, "🤝", "Nodi partner")
	if len(rows) == 0 {
		return rich(head, "", "Nessun nodo partner configurato.")
	}
	up := 0
	lines := []string{head, ""}
	for _, row := range rows {
		mark := "🔴"
		if row.State == "Attivo" {
			mark, up = "🟢", up+1
		}
		lines = append(lines, fmt.Sprintf("%s <b>%s</b> — %s", mark, esc(row.Call), esc(row.State)))
	}
	return rich(append(lines, "", fmt.Sprintf("Collegati: <b>%d</b> su %d", up, len(rows)))...)
}

func telegramHelp(cfg telegramConfig) string {
	lines := []string{"<b>📖 Comandi disponibili</b>", ""}
	for _, item := range telegramBuiltins {
		lines = append(lines, "/"+item.Name+" — "+esc(item.Description))
	}
	if len(cfg.Commands) > 0 {
		lines = append(lines, "", "<b>I tuoi comandi</b>")
	}
	for _, command := range cfg.Commands {
		description := command.Description
		if description == "" {
			description = telegramActions[command.Action]
		}
		lines = append(lines, "/"+command.Name+" — "+esc(description))
	}
	return rich(lines...)
}

func telegramSpotsOf(root, call string, now time.Time) string {
	return telegramSpotsOfL(root, call, now, "it")
}

// Le funzioni con suffisso L parlano la lingua dell'utente; quelle senza restano italiane, per il sysop.
func telegramSpotsOfL(root, call string, now time.Time, lang string) string {
	if !telegramCallPattern.MatchString(call) {
		return rich(utr(lang, "sp.usage"))
	}
	call = strings.ToUpper(call)
	head := utr(lang, "sp.head", esc(call))
	lines := []string{}
	for _, spot := range telegramLoadSpots(root, now, 48*time.Hour) {
		if strings.ToUpper(spot.Call) != call {
			continue
		}
		lines = append(lines, fmt.Sprintf("🕒 %s · <b>%.1f</b> kHz (%s) · %s", time.Unix(spot.At, 0).UTC().Format("02/01 15:04Z"), spot.Frequency, analyticsBand(spot.Frequency), utr(lang, "by", esc(spot.Spotter))))
		if comment := strings.TrimSpace(spot.Comment); comment != "" {
			if len(comment) > 60 {
				comment = comment[:60] + "…"
			}
			lines = append(lines, "      <i>"+esc(comment)+"</i>")
		}
		if len(lines) >= 20 {
			break
		}
	}
	if len(lines) == 0 {
		return rich(head, "", utr(lang, "sp.none", esc(call)))
	}
	return rich(append([]string{head, ""}, lines...)...)
}

func telegramSpotStats(root string, now time.Time) string { return telegramSpotStatsL(root, now, "it") }

func telegramSpotStatsL(root string, now time.Time, lang string) string {
	head := telegramHead(root, "📊", utr(lang, "st.title"))
	spots := telegramLoadSpots(root, now, 24*time.Hour)
	if len(spots) == 0 {
		return rich(head, "", utr(lang, "st.none"))
	}
	bands, calls := map[string]int{}, map[string]int{}
	for _, spot := range spots {
		bands[analyticsBand(spot.Frequency)]++
		calls[strings.ToUpper(spot.Call)]++
	}
	lines := []string{head, "", utr(lang, "st.total", len(spots)), "", utr(lang, "st.band")}
	bandKeys := rankedKeys(bands, 8)
	for _, key := range bandKeys {
		lines = append(lines, fmt.Sprintf("%s <b>%s</b> · %d", bar(bands[key], bands[bandKeys[0]]), esc(key), bands[key]))
	}
	lines = append(lines, "", utr(lang, "st.top"))
	for i, key := range rankedKeys(calls, 5) {
		lines = append(lines, fmt.Sprintf("%d. <b>%s</b> — %d", i+1, esc(key), calls[key]))
	}
	return rich(lines...)
}

func rankedKeys(counts map[string]int, limit int) []string {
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
	return keys
}

func telegramVisits(root string, now time.Time) string {
	head := telegramHead(root, "👀", "Visite al portale")
	var data trafficData
	raw, err := os.ReadFile(filepath.Join(root, ".dxregia-traffic.json"))
	if err != nil || json.Unmarshal(raw, &data) != nil {
		return rich(head, "", "Visite non disponibili.")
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
	lines := []string{head, "",
		fmt.Sprintf("Oggi: <b>%d</b> (visitatori %d)", data.Days[today].Views, data.Days[today].Visitors),
		fmt.Sprintf("Ieri: <b>%d</b>", data.Days[yesterday].Views),
		fmt.Sprintf("Ultimi 7 giorni: <b>%d</b>", week),
		fmt.Sprintf("Ultimi 30 giorni: <b>%d</b>", month),
		fmt.Sprintf("Totale: <b>%d</b>", data.Views)}
	if len(countries) > 0 {
		lines = append(lines, "", "<b>🌍 Stati (30 giorni)</b>")
		for _, key := range rankedKeys(countries, 8) {
			lines = append(lines, fmt.Sprintf("%s %s — %d", flagOf(key), esc(strings.ToUpper(key)), countries[key]))
		}
	}
	return rich(lines...)
}

func telegramSolar(root string) string { return telegramSolarL(root, "it") }

func telegramSolarL(root, lang string) string {
	head := telegramHead(root, "☀️", utr(lang, "so.title"))
	raw, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-hamqsl.xml"))
	if err != nil {
		return rich(head, "", utr(lang, "so.na"))
	}
	report, err := parseHamQSL(raw)
	if err != nil {
		return rich(head, "", utr(lang, "so.na"))
	}
	lines := []string{head, "", fmt.Sprintf("SFI <b>%s</b> · A <b>%s</b> · K <b>%s</b> · SSN <b>%s</b>", esc(report.SFI), esc(report.A), esc(report.K), esc(report.Sunspots))}
	if len(report.HF) > 0 {
		lines = append(lines, "", utr(lang, "so.hf"))
		for _, hf := range report.HF {
			lines = append(lines, fmt.Sprintf("%s %s · %s %s — %s", condEmoji(hf.Day), esc(hf.Day), condEmoji(hf.Night), esc(hf.Night), esc(hf.Band)))
		}
	}
	return rich(lines...)
}

func telegramDXpeditions(root string) string { return telegramDXpeditionsL(root, "it") }

func telegramDXpeditionsL(root, lang string) string {
	head := telegramHead(root, "🧭", utr(lang, "dx.title"))
	var data adxoData
	raw, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-adxo.json"))
	if err != nil || json.Unmarshal(raw, &data) != nil || len(data.Entries) == 0 {
		return rich(head, "", utr(lang, "dx.none"))
	}
	lines := []string{head, ""}
	for i, entry := range data.Entries {
		if i == 8 {
			break
		}
		lines = append(lines, fmt.Sprintf("• <b>%s</b> — %s", esc(entry.Call), esc(entry.Entity)), "    <i>"+esc(entry.Dates)+"</i>")
	}
	return rich(lines...)
}

func telegramBackupInfo(root string) string {
	head := telegramHead(root, "💾", "Backup")
	if telegramBackups == nil {
		return rich(head, "", "I backup non sono attivi su questo nodo.")
	}
	files := telegramBackups.list()
	schedule := telegramBackups.schedule()
	lines := []string{head, ""}
	if len(files) == 0 {
		lines = append(lines, "⚠️ Nessun backup presente.")
	} else {
		mark := "✅"
		if time.Since(time.Unix(files[0].At, 0)) > 36*time.Hour {
			mark = "⚠️"
		}
		lines = append(lines, fmt.Sprintf("%s Ultimo: <b>%s</b> (%.1f MB)", mark, time.Unix(files[0].At, 0).UTC().Format("02/01/2006 15:04Z"), float64(files[0].Size)/(1<<20)),
			fmt.Sprintf("Copie conservate: %d", len(files)))
	}
	if schedule.Enabled {
		lines = append(lines, fmt.Sprintf("Automatico: ogni giorno alle %02d:00 UTC, ne restano %d", schedule.Hour, schedule.Keep))
	} else {
		lines = append(lines, "Automatico: spento")
	}
	if telegramBackups.lastError != "" {
		lines = append(lines, "❌ Ultimo errore: "+esc(telegramBackups.lastError))
	}
	return rich(lines...)
}

func telegramResources(root string) string {
	head := telegramHead(root, "🖥", "Risorse del server")
	lines := []string{head, ""}
	if free, total, ok := diskSpace(root); ok && total > 0 {
		used := 100 - int(free*100/total)
		mark := "💽"
		if free*100/total < 15 {
			mark = "⚠️"
		}
		lines = append(lines, fmt.Sprintf("%s Disco: <b>%.1f GB</b> liberi su %.1f GB (%d%% usato)", mark, float64(free)/(1<<30), float64(total)/(1<<30), used))
	}
	if available, total, ok := serverMemory(); ok && total > 0 {
		mark := "🧠"
		if available*100/total < 10 {
			mark = "⚠️"
		}
		lines = append(lines, fmt.Sprintf("%s Memoria: <b>%d MB</b> disponibili su %d MB", mark, available>>20, total>>20))
	}
	if len(lines) == 2 {
		lines = append(lines, "Risorse del server non disponibili.")
	}
	return rich(lines...)
}
