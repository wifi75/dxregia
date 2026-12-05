package main

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Preferenze personali degli utenti del portale: bande, ore di silenzio, avvisi subito o raggruppati, rapporto giornaliero.
// Ogni utente cambia solo le proprie; non toccano mai le impostazioni del sysop. Il sysop decide quali comandi esistono
// per gli utenti (telegramConfig.UserCommands) e può cambiarne la descrizione.

type userCommandSetting struct {
	Off         bool
	Description string
}

type userCommandInfo struct{ Name, Description, Group string }

// userCommandList: tutti i comandi degli utenti, attivi di fabbrica. collega/codice/aiuto sono sempre attivi.
var userCommandList = []userCommandInfo{
	{"spot", "Ultimi spot di un nominativo: /spot IU3WJQ", "Consulta"},
	{"ultimi", "Ultimi spot sulle tue bande: /ultimi 20m", "Consulta"},
	{"oggi", "Riepilogo della giornata, quando vuoi", "Consulta"},
	{"propagazione", "Indici solari e condizioni HF", "Consulta"},
	{"spedizioni", "Spedizioni DX annunciate", "Consulta"},
	{"statistiche", "Spot delle ultime 24 ore", "Consulta"},
	{"allarme", "Avvisami quando un nominativo viene spottato", "Allarmi"},
	{"allarmi", "Nominativi che segui", "Allarmi"},
	{"rimuovi", "Smetti di seguire un nominativo", "Allarmi"},
	{"bande", "Solo le bande che ti interessano", "Personalizza"},
	{"avvisi", "Avvisi subito o raggruppati ogni tot ore", "Personalizza"},
	{"silenzio", "Ore in cui non vuoi avvisi", "Personalizza"},
	{"rapporto", "Un messaggio al giorno all'ora che vuoi", "Personalizza"},
	{"impostazioni", "Vedi le tue scelte", "Personalizza"},
	{"scollega", "Scollega questa chat", "Account"},
}

func userCmdOn(cfg telegramConfig, name string) bool {
	return !cfg.UserCommands[name].Off
}

func userCmdDesc(cfg telegramConfig, info userCommandInfo) string {
	if text := strings.TrimSpace(cfg.UserCommands[info.Name].Description); text != "" {
		return text
	}
	return info.Description
}

func validateUserCommands(items map[string]userCommandSetting) error {
	for name, setting := range items {
		found := false
		for _, info := range userCommandList {
			found = found || info.Name == name
		}
		if !found {
			return fmt.Errorf("Comando utente sconosciuto: %s.", name)
		}
		if len(setting.Description) > 80 || strings.ContainsAny(setting.Description, "<>\r\n") {
			return fmt.Errorf("La descrizione di /%s è troppo lunga o contiene caratteri non ammessi.", name)
		}
	}
	return nil
}

var digestKinds = map[string]string{
	"allarmi":      "i tuoi allarmi (spot delle ultime 24 ore)",
	"propagazione": "indici solari e condizioni HF",
	"spedizioni":   "spedizioni DX annunciate",
	"statistiche":  "spot delle ultime 24 ore",
}

var (
	digestOrder = []string{"allarmi", "propagazione", "spedizioni", "statistiche"}
	quietRange  = regexp.MustCompile(`^(\d{1,2})-(\d{1,2})$`)
	clockTime   = regexp.MustCompile(`^(\d{1,2}):(\d{2})$`)
	batchHours  = map[int]bool{1: true, 3: true, 6: true, 12: true}
)

func isBand(name string) bool {
	for _, band := range analyticsBands {
		if band.Name == name {
			return true
		}
	}
	return false
}

var batchState struct {
	sync.Mutex
	pending map[int64][]publicSpot
	last    map[int64]time.Time
}

func init() {
	batchState.pending = map[int64][]publicSpot{}
	batchState.last = map[int64]time.Time{}
}

func (u telegramUser) quiet(now time.Time) bool {
	if !u.QuietOn {
		return false
	}
	h := now.Hour()
	if u.QuietFrom <= u.QuietTo {
		return h >= u.QuietFrom && h < u.QuietTo
	}
	return h >= u.QuietFrom || h < u.QuietTo
}

func (u telegramUser) bandOK(khz float64) bool {
	if len(u.Bands) == 0 {
		return true
	}
	band := analyticsBand(khz)
	for _, item := range u.Bands {
		if item == band {
			return true
		}
	}
	return false
}

// userDeliver applica le preferenze a un giro di spot e invia o accumula. Chiamata dal ciclo degli allarmi.
func userDeliver(ctx context.Context, token string, user telegramUser, mine []publicSpot, now time.Time) {
	var kept []publicSpot
	for _, spot := range mine {
		if user.bandOK(spot.Frequency) {
			kept = append(kept, spot)
		}
	}
	if user.quiet(now.In(time.Local)) {
		return // nelle ore di silenzio gli avvisi non si recuperano
	}
	batchState.Lock()
	if user.BatchHours > 0 {
		batchState.pending[user.Chat] = append(batchState.pending[user.Chat], kept...)
		last, ok := batchState.last[user.Chat]
		if !ok {
			batchState.last[user.Chat] = now
			batchState.Unlock()
			return
		}
		if now.Sub(last) < time.Duration(user.BatchHours)*time.Hour || len(batchState.pending[user.Chat]) == 0 {
			batchState.Unlock()
			return
		}
		kept = batchState.pending[user.Chat]
		delete(batchState.pending, user.Chat)
		batchState.last[user.Chat] = now
	}
	batchState.Unlock()
	if len(kept) > 0 && userAlertAllowed(user.Chat, now) {
		_ = telegramSend(ctx, token, user.Chat, spotAlertText(kept))
	}
}

func userDigestText(root string, user telegramUser, kinds []string, now time.Time) string {
	parts := []string{}
	strip := func(text string) string { return strings.TrimPrefix(text, richMark) }
	for _, kind := range digestOrder {
		on := false
		for _, item := range kinds {
			on = on || item == kind
		}
		if !on {
			continue
		}
		switch kind {
		case "allarmi":
			var mine []publicSpot
			for _, spot := range telegramLoadSpots(root, now, 24*time.Hour) {
				if watchMatches(user.Watches, spot.Call) && user.bandOK(spot.Frequency) {
					mine = append(mine, spot)
				}
			}
			if len(mine) == 0 {
				parts = append(parts, "<b>🎯 I tuoi allarmi</b>\nNessuno spot nelle ultime 24 ore.")
			} else {
				parts = append(parts, strip(spotAlertText(mine)))
			}
		case "propagazione":
			parts = append(parts, strip(telegramSolar(root)))
		case "spedizioni":
			parts = append(parts, strip(telegramDXpeditions(root)))
		case "statistiche":
			parts = append(parts, strip(telegramSpotStats(root, now)))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return richMark + strings.Join(parts, "\n\n")
}

// runTelegramUserDigests invia il rapporto giornaliero scelto da ciascun utente.
func runTelegramUserDigests(ctx context.Context, root string) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		cfg, err := readTelegramConfig(root)
		if err != nil || !cfg.Enabled || !cfg.UsersEnabled || cfg.Token == "" || !userCmdOn(cfg, "rapporto") {
			continue
		}
		now := time.Now()
		today := now.Format("2006-01-02")
		for _, user := range readTelegramUsers(root) {
			if user.DigestAt == "" || user.DigestSent == today || now.Format("15:04") < user.DigestAt {
				continue
			}
			if _, ok := registeredEmail(root, user.Call); !ok {
				continue
			}
			text := userDigestText(root, user, user.DigestKinds, now)
			if text == "" || telegramSend(ctx, cfg.Token, user.Chat, text) == nil {
				updateTelegramUser(root, user.Chat, func(u *telegramUser) { u.DigestSent = today })
			}
		}
	}
}

func updateTelegramUser(root string, chat int64, change func(*telegramUser)) bool {
	usersFile.Lock()
	defer usersFile.Unlock()
	users := readTelegramUsers(root)
	for i := range users {
		if users[i].Chat == chat {
			change(&users[i])
			return writeTelegramUsers(root, users) == nil
		}
	}
	return false
}

func userSettingsText(u telegramUser) string {
	bands := "tutte"
	if len(u.Bands) > 0 {
		bands = strings.Join(u.Bands, ", ")
	}
	quiet := "nessuno"
	if u.QuietOn {
		quiet = fmt.Sprintf("dalle %02d alle %02d (ora del nodo)", u.QuietFrom, u.QuietTo)
	}
	mode := "subito, appena arriva lo spot"
	if u.BatchHours > 0 {
		mode = fmt.Sprintf("raggruppati ogni %d h", u.BatchHours)
	}
	digest := "spento"
	if u.DigestAt != "" {
		digest = "alle " + u.DigestAt + ": " + strings.Join(u.DigestKinds, ", ")
	}
	return rich("<b>⚙️ Le tue impostazioni</b> · "+esc(u.Call), "",
		"🎯 Allarmi: "+fmt.Sprint(len(u.Watches)),
		"📻 Bande: "+esc(bands)+"  <i>/bande</i>",
		"⏱ Avvisi: "+mode+"  <i>/avvisi</i>",
		"🌙 Silenzio: "+quiet+"  <i>/silenzio</i>",
		"🗓 Rapporto giornaliero: "+esc(digest)+"  <i>/rapporto</i>")
}

// telegramUserPrefs gestisce i comandi di personalizzazione e di riepilogo. Restituisce "" se non è un suo comando.
func telegramUserPrefs(root string, user telegramUser, name string, args []string) string {
	save := func(change func(*telegramUser)) bool { return updateTelegramUser(root, user.Chat, change) }
	failed := rich("⚠️ Non è stato possibile salvare.")
	now := time.Now()
	switch name {
	case "impostazioni":
		return userSettingsText(user)
	case "oggi":
		kinds := user.DigestKinds
		if len(kinds) == 0 {
			kinds = []string{"allarmi", "propagazione", "spedizioni"}
		}
		return userDigestText(root, user, kinds, now)
	case "ultimi":
		bands := user.Bands
		if len(args) > 0 {
			band := strings.ToLower(args[0])
			if !isBand(band) {
				return rich("⚠️ Banda non valida. Esempio: <code>/ultimi 20m</code>")
			}
			bands = []string{band}
		}
		pick := user
		pick.Bands = bands
		var rows []publicSpot
		for _, spot := range telegramLoadSpots(root, now, 3*time.Hour) {
			if pick.bandOK(spot.Frequency) {
				rows = append(rows, spot)
			}
		}
		if len(rows) == 0 {
			return rich("📡 Nessuno spot nelle ultime 3 ore" + map[bool]string{true: " sulle tue bande.", false: "."}[len(bands) > 0])
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].At > rows[j].At })
		if len(rows) > 10 {
			rows = rows[:10]
		}
		lines := []string{"<b>📡 Ultimi spot</b> · ultime 3 ore", ""}
		for _, spot := range rows {
			lines = append(lines, fmt.Sprintf("<b>%s</b> · %.1f kHz (%s) · %s", esc(spot.Call), spot.Frequency, analyticsBand(spot.Frequency), esc(spot.Spotter)))
		}
		return rich(lines...)
	case "bande":
		if len(args) == 0 {
			return rich("📻 Scrivi le bande che ti interessano, per esempio: <code>/bande 20m 40m</code>", "Per tornare a tutte: <code>/bande tutte</code>")
		}
		var list []string
		if strings.ToLower(args[0]) != "tutte" {
			for _, item := range args {
				item = strings.ToLower(item)
				if !isBand(item) {
					return rich("⚠️ Banda non valida: " + esc(item) + ". Esempi: 160m 80m 40m 30m 20m 17m 15m 12m 10m 6m 2m 70cm")
				}
				list = append(list, item)
			}
		}
		if !save(func(u *telegramUser) { u.Bands = list }) {
			return failed
		}
		if list == nil {
			return rich("✅ Ti avviso su tutte le bande.")
		}
		return rich("✅ Ti avviso solo su: <b>" + esc(strings.Join(list, ", ")) + "</b>.")
	case "silenzio":
		if len(args) == 0 {
			return rich("🌙 Scrivi le ore in cui non vuoi avvisi, per esempio: <code>/silenzio 23-7</code>", "Per toglierlo: <code>/silenzio off</code>. L'ora è quella del nodo; gli avvisi del silenzio non vengono recuperati.")
		}
		if strings.ToLower(args[0]) == "off" {
			if !save(func(u *telegramUser) { u.QuietOn = false }) {
				return failed
			}
			return rich("✅ Silenzio tolto.")
		}
		m := quietRange.FindStringSubmatch(args[0])
		if m == nil {
			return rich("⚠️ Formato: <code>/silenzio 23-7</code>")
		}
		from, _ := strconv.Atoi(m[1])
		to, _ := strconv.Atoi(m[2])
		if from > 23 || to > 23 || from == to {
			return rich("⚠️ Le ore vanno da 0 a 23 e devono essere diverse.")
		}
		if !save(func(u *telegramUser) { u.QuietOn, u.QuietFrom, u.QuietTo = true, from, to }) {
			return failed
		}
		return rich(fmt.Sprintf("✅ Silenzio dalle %02d alle %02d.", from, to))
	case "avvisi":
		if len(args) == 0 {
			return rich("⏱ Come vuoi gli avvisi?", "<code>/avvisi subito</code> — appena arriva lo spot", "<code>/avvisi 1h</code>, <code>3h</code>, <code>6h</code>, <code>12h</code> — un solo messaggio riassuntivo ogni tot ore")
		}
		hours := 0
		if arg := strings.ToLower(args[0]); arg != "subito" {
			n, err := strconv.Atoi(strings.TrimSuffix(arg, "h"))
			if err != nil || !batchHours[n] {
				return rich("⚠️ Scrivi <code>/avvisi subito</code> oppure 1h, 3h, 6h, 12h.")
			}
			hours = n
		}
		if !save(func(u *telegramUser) { u.BatchHours = hours }) {
			return failed
		}
		if hours == 0 {
			return rich("✅ Avvisi subito, appena arriva lo spot.")
		}
		return rich(fmt.Sprintf("✅ Un riassunto ogni %d h, solo se c'è qualcosa. Un riavvio del nodo azzera quelli in attesa.", hours))
	case "rapporto":
		if len(args) == 0 {
			lines := []string{"🗓 Un messaggio al giorno, all'ora che scegli:", "<code>/rapporto 08:00 allarmi propagazione</code>", "Contenuti:"}
			for _, kind := range digestOrder {
				lines = append(lines, "• <b>"+kind+"</b> — "+digestKinds[kind])
			}
			return rich(append(lines, "Per spegnerlo: <code>/rapporto off</code>")...)
		}
		if strings.ToLower(args[0]) == "off" {
			if !save(func(u *telegramUser) { u.DigestAt, u.DigestKinds = "", nil }) {
				return failed
			}
			return rich("✅ Rapporto giornaliero spento.")
		}
		m := clockTime.FindStringSubmatch(args[0])
		if m == nil {
			return rich("⚠️ Formato: <code>/rapporto 08:00 allarmi propagazione</code>")
		}
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		if h > 23 || mi > 59 {
			return rich("⚠️ Ora non valida.")
		}
		kinds := []string{}
		for _, item := range args[1:] {
			item = strings.ToLower(item)
			if _, ok := digestKinds[item]; !ok {
				return rich("⚠️ Contenuto non valido: " + esc(item) + ". Scegli tra: " + strings.Join(digestOrder, ", "))
			}
			kinds = append(kinds, item)
		}
		if len(kinds) == 0 {
			kinds = []string{"allarmi", "propagazione"}
		}
		at := fmt.Sprintf("%02d:%02d", h, mi)
		if !save(func(u *telegramUser) { u.DigestAt, u.DigestKinds, u.DigestSent = at, kinds, "" }) {
			return failed
		}
		return rich("✅ Ogni giorno alle <b>" + at + "</b> (ora del nodo): " + esc(strings.Join(kinds, ", ")) + ".")
	}
	return ""
}

// telegramUserHelpFor costruisce l'elenco dei comandi per un utente collegato, secondo le scelte del sysop.
func telegramUserHelpFor(cfg telegramConfig) string {
	lines := []string{"<b>📖 Comandi</b>"}
	group := ""
	for _, info := range userCommandList {
		if !userCmdOn(cfg, info.Name) {
			continue
		}
		if info.Group != group {
			group = info.Group
			lines = append(lines, "", "<b>"+group+"</b>")
		}
		lines = append(lines, "/"+info.Name+" — "+esc(userCmdDesc(cfg, info)))
	}
	return rich(lines...)
}

func telegramMenuKey(cfg telegramConfig) string {
	return fmt.Sprint(cfg.Token, cfg.UsersEnabled, cfg.ChatIDs, cfg.UserCommands)
}

// telegramSetMenus registra il menu «/» di Telegram: quello ridotto per tutti, quello completo per le chat del sysop.
func telegramSetMenus(ctx context.Context, cfg telegramConfig) {
	toList := func(items [][2]string) []map[string]string {
		out := []map[string]string{}
		for _, item := range items {
			text := item[1]
			if len(text) > 250 {
				text = text[:250]
			}
			out = append(out, map[string]string{"command": item[0], "description": text})
		}
		return out
	}
	if cfg.UsersEnabled {
		menu := [][2]string{{"collega", "Collega il tuo nominativo"}}
		for _, info := range userCommandList {
			if userCmdOn(cfg, info.Name) {
				menu = append(menu, [2]string{info.Name, userCmdDesc(cfg, info)})
			}
		}
		menu = append(menu, [2]string{"aiuto", "Elenco comandi"})
		_, _ = telegramCall(ctx, cfg.Token, "setMyCommands", map[string]any{"commands": toList(menu), "scope": map[string]any{"type": "default"}})
	} else {
		_, _ = telegramCall(ctx, cfg.Token, "deleteMyCommands", map[string]any{"scope": map[string]any{"type": "default"}})
	}
	var full [][2]string
	for _, item := range telegramBuiltins {
		full = append(full, [2]string{item.Name, item.Description})
	}
	for _, chat := range cfg.ChatIDs {
		_, _ = telegramCall(ctx, cfg.Token, "setMyCommands", map[string]any{"commands": toList(full), "scope": map[string]any{"type": "chat", "chat_id": chat}})
	}
}
