package main

import (
	"regexp"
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

// Messaggi a colonne fisse: il testo tabellare sta in un blocco a spaziatura fissa e ogni campo ha larghezza costante.
func padR(text string, width int) string {
	runes := []rune(text)
	if len(runes) > width {
		return string(runes[:width-1]) + "…"
	}
	return text + strings.Repeat(" ", width-len(runes))
}

func padL(text string, width int) string {
	if n := len([]rune(text)); n < width {
		return strings.Repeat(" ", width-n) + text
	}
	return text
}

var spaceRun = regexp.MustCompile(` {2,}`)

func pre(lines ...string) string {
	escaped := make([]string, len(lines))
	for i, line := range lines {
		escaped[i] = esc(spaceRun.ReplaceAllString(strings.TrimRight(line, " "), " · "))
	}
	// Testo normale, non un blocco di codice: Telegram sui blocchi mostra il simbolo </> per copiarli, che qui non serve.
	return strings.Join(escaped, "\n")
}

func kv(label, value string) string { return padR(label, 18) + padL(value, 12) }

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
	telnet, web, nodes := 0, 0, 0
	for _, channel := range snapshot.Channels {
		switch channel.Kind {
		case "node":
			if channel.State == "normal" {
				nodes++
			}
		case "telnet":
			telnet++
		case "web":
			web++
		case "user":
			telnet++
		}
	}
	return rich(telegramHead(root, "📡", "Stato del nodo"), pre(
		kv("Nodi partner", fmt.Sprint(nodes)),
		kv("Utenti telnet", fmt.Sprint(telnet)),
		kv("Utenti web", fmt.Sprint(web)),
		kv("Utenti totali", fmt.Sprint(telnet+web))))
}

// telegramOnline elenca chi è collegato in questo momento, telnet e web, con bandiera e nominativo su quattro colonne.
func telegramOnline(root string) string {
	snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
	head := telegramHead(root, "👥", "Utenti collegati")
	if !snapshot.PartnerConnect {
		return rich(head, "", "⚠️ Stato Mojo non disponibile.")
	}
	section := func(kind, title string) []string {
		var items []string
		seen := map[string]bool{}
		for _, channel := range snapshot.Channels {
			if channel.Kind != kind || seen[channel.Call] {
				continue
			}
			seen[channel.Call] = true
			flag := "🏳️"
			if code, ok := dxccCountry[channel.DXCC]; ok {
				flag = flagOf(code)
			}
			items = append(items, flag+" "+padR(channel.Call, 9))
		}
		sort.Strings(items)
		lines := []string{"", fmt.Sprintf("<b>%s</b> · <b>%d</b>", title, len(items))}
		if len(items) == 0 {
			return append(lines, "—")
		}
		const columns = 3
		rows := []string{}
		for i := 0; i < len(items); i += columns {
			end := i + columns
			if end > len(items) {
				end = len(items)
			}
			rows = append(rows, strings.TrimRight(strings.Join(items[i:end], " "), " "))
		}
		return append(lines, pre(rows...))
	}
	body := append(section("telnet", "🖥 Telnet"), section("web", "🌐 Web")...)
	return rich(append([]string{head}, body...)...)
}

// partnerRow: Outgoing dice chi chiama chi. Con il collegamento attivo lo dice la sessione; senza sessione conta ciò che è configurato
// (un piano di chiamata con host indicato = ti colleghi tu a lui, altrimenti si collega lui a te).
type partnerRow struct {
	Call, State string
	Outgoing    bool
}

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
		row := partnerRow{Call: call, State: currentConnection(root, call, snapshot)}
		if partners[call].Blocked {
			row.State = blockedState
		}
		known := false
		for _, channel := range snapshot.Channels {
			if channel.Kind == "node" && strings.EqualFold(channel.Call, call) {
				row.Outgoing, known = channel.Outbound, true
			}
		}
		if !known {
			if plan, err := readReconnect(root, call); err == nil && plan.Host != "" && plan.Host != noPartnerHost && !plan.Disabled {
				row.Outgoing = true
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func partnersNeedAttention(rows []partnerRow) bool {
	for _, row := range rows {
		if row.State != "Attivo" && row.State != blockedState {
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
	directory := loadDXCC(root)
	snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
	up := 0
	var incoming, outgoing []string
	var incomingUp, outgoingUp int
	for _, row := range rows {
		mark := "🔴"
		if row.State == "Attivo" {
			mark, up = "🟢", up+1
		} else if row.State == blockedState {
			mark = "⛔"
		}
		line := mark + " " + partnerFlag(directory, snapshot, row.Call) + " " + padR(row.Call, 10) + padR(row.State, 18)
		if row.Outgoing {
			outgoing = append(outgoing, line)
			if row.State == "Attivo" {
				outgoingUp++
			}
		} else {
			incoming = append(incoming, line)
			if row.State == "Attivo" {
				incomingUp++
			}
		}
	}
	section := func(title, hint string, lines []string, active int) []string {
		out := []string{"", fmt.Sprintf("<b>%s</b> · %d su %d collegati", title, active, len(lines)), "<i>" + hint + "</i>"}
		if len(lines) == 0 {
			return append(out, "—")
		}
		return append(out, pre(lines...))
	}
	parts := []string{head}
	parts = append(parts, section("⬇️ IN INGRESSO", "Si collegano loro al tuo nodo", incoming, incomingUp)...)
	parts = append(parts, section("⬆️ IN USCITA", "Il tuo nodo si collega a loro", outgoing, outgoingUp)...)
	parts = append(parts, "", fmt.Sprintf("Totale collegati: <b>%d</b> su %d", up, len(rows)))
	return rich(parts...)
}

// partnerFlag ricava la bandiera del nodo: dal paese che il motore ha già riconosciuto per il collegamento, altrimenti dal prefisso.
func partnerFlag(directory dxccDirectory, snapshot presence, call string) string {
	for _, channel := range snapshot.Channels {
		if strings.EqualFold(channel.Call, call) {
			if code, ok := dxccCountry[channel.DXCC]; ok {
				return flagOf(code)
			}
		}
	}
	if iso, ok := dxccCountry[callsignDXCC(directory.root, call)]; ok {
		return flagOf(iso)
	}
	base := strings.ToUpper(strings.SplitN(call, "-", 2)[0])
	best, bestLen := 0, 0
	for code, entry := range directory.entries {
		if entry.Prefix != "" && len(entry.Prefix) > bestLen && strings.HasPrefix(base, strings.ToUpper(entry.Prefix)) {
			best, bestLen = code, len(entry.Prefix)
		}
	}
	if iso, ok := dxccCountry[best]; ok && bestLen > 0 {
		return flagOf(iso)
	}
	return "🏳️"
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
	bandLines := []string{}
	for _, key := range bandKeys {
		bandLines = append(bandLines, bar(bands[key], bands[bandKeys[0]])+" "+padR(key, 5)+padL(fmt.Sprint(bands[key]), 5))
	}
	lines = append(lines, pre(bandLines...))
	lines = append(lines, "", utr(lang, "st.top"))
	topLines := []string{}
	for i, key := range rankedKeys(calls, 5) {
		topLines = append(topLines, fmt.Sprintf("%d. ", i+1)+padR(key, 12)+padL(fmt.Sprint(calls[key]), 6))
	}
	return rich(append(lines, pre(topLines...))...)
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
	lines := []string{head, "", pre(
		kv("Oggi", fmt.Sprint(data.Days[today].Views)),
		kv("Visitatori oggi", fmt.Sprint(data.Days[today].Visitors)),
		kv("Ieri", fmt.Sprint(data.Days[yesterday].Views)),
		kv("Ultimi 7 giorni", fmt.Sprint(week)),
		kv("Ultimi 30 giorni", fmt.Sprint(month)),
		kv("Totale", fmt.Sprint(data.Views)))}
	if len(countries) > 0 {
		lines = append(lines, "", "<b>🌍 Stati (30 giorni)</b>")
		stateLines := []string{}
		for _, key := range rankedKeys(countries, 8) {
			stateLines = append(stateLines, flagOf(key)+" "+padR(strings.ToUpper(key), 4)+padL(fmt.Sprint(countries[key]), 6))
		}
		lines = append(lines, pre(stateLines...))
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
	lines := []string{head, "", pre(padR("SFI", 5)+padL(report.SFI, 5)+"   "+padR("SSN", 5)+padL(report.Sunspots, 5), padR("A", 5)+padL(report.A, 5)+"   "+padR("K", 5)+padL(report.K, 5))}
	if len(report.HF) > 0 {
		lines = append(lines, "", utr(lang, "so.hf"))
		hfLines := []string{}
		for _, hf := range report.HF {
			hfLines = append(hfLines, padR(hf.Band, 9)+condEmoji(hf.Day)+" "+padR(hf.Day, 6)+condEmoji(hf.Night)+" "+padR(hf.Night, 6))
		}
		lines = append(lines, pre(hfLines...))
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
	rows := []string{}
	for i, entry := range data.Entries {
		if i == 8 {
			break
		}
		rows = append(rows, padR(entry.Call, 11)+padR(entry.Entity, 24), padR("", 11)+padR(entry.Dates, 24))
	}
	return rich(head, "", pre(rows...))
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
		lines = append(lines, mark+" Ultimo backup", pre(
				kv("Data", time.Unix(files[0].At, 0).UTC().Format("02/01 15:04Z")),
				kv("Dimensione", fmt.Sprintf("%.1f MB", float64(files[0].Size)/(1<<20))),
				kv("Copie conservate", fmt.Sprint(len(files)))))
	}
	if schedule.Enabled {
		lines = append(lines, pre(kv("Automatico", fmt.Sprintf("%02d:00 UTC", schedule.Hour)), kv("Ne restano", fmt.Sprint(schedule.Keep))))
	} else {
		lines = append(lines, pre(kv("Automatico", "spento")))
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
		lines = append(lines, mark+" Disco", pre(kv("Liberi", fmt.Sprintf("%.1f GB", float64(free)/(1<<30))), kv("Totale", fmt.Sprintf("%.1f GB", float64(total)/(1<<30))), kv("Usato", fmt.Sprintf("%d%%", used))))
	}
	if available, total, ok := serverMemory(); ok && total > 0 {
		mark := "🧠"
		if available*100/total < 10 {
			mark = "⚠️"
		}
		lines = append(lines, mark+" Memoria", pre(kv("Disponibile", fmt.Sprintf("%d MB", available>>20)), kv("Totale", fmt.Sprintf("%d MB", total>>20))))
	}
	if len(lines) == 2 {
		lines = append(lines, "Risorse del server non disponibili.")
	}
	return rich(lines...)
}
