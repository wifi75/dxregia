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
	{"ultimi", "Ultimi spot sulle tue bande: /latest 20m", "Consulta"},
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
	{"lingua", "Scegli la lingua del bot", "Personalizza"},
	{"suggerimento", "Scrivi un suggerimento al sysop: /suggest il tuo testo", "Account"},
	{"scollega", "Scollega questa chat", "Account"},
}

// userCommandView è la riga che il pannello mostra: nome interno (chiave della configurazione) e nome pubblico.
type userCommandView struct{ Name, Command, Description, Group string }

func userCommandViews() []userCommandView {
	out := make([]userCommandView, 0, len(userCommandList))
	for _, info := range userCommandList {
		out = append(out, userCommandView{info.Name, userCmdPublic(info.Name), info.Description, info.Group})
	}
	return out
}

func userCmdOn(cfg telegramConfig, name string) bool {
	return !cfg.UserCommands[name].Off
}

// userCmdDesc: la descrizione scelta dal sysop vale per tutte le lingue; altrimenti quella del catalogo.
func userCmdDesc(cfg telegramConfig, info userCommandInfo, lang string) string {
	if text := strings.TrimSpace(cfg.UserCommands[info.Name].Description); text != "" {
		return text
	}
	return utr(lang, "cmd."+info.Name)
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

var digestKinds = map[string]bool{"allarmi": true, "propagazione": true, "spedizioni": true, "statistiche": true}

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
		_ = telegramSend(ctx, token, user.Chat, spotAlertTextL(kept, user.lang()))
	}
}

func userDigestText(root string, user telegramUser, kinds []string, now time.Time) string {
	lang := user.lang()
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
				parts = append(parts, utr(lang, "dg.noalarms"))
			} else {
				parts = append(parts, strip(spotAlertTextL(mine, lang)))
			}
		case "propagazione":
			parts = append(parts, strip(telegramSolarL(root, lang)))
		case "spedizioni":
			parts = append(parts, strip(telegramDXpeditionsL(root, lang)))
		case "statistiche":
			parts = append(parts, strip(telegramSpotStatsL(root, now, lang)))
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
	lang := u.lang()
	bands := utr(lang, "v.allbands")
	if len(u.Bands) > 0 {
		bands = strings.Join(u.Bands, ", ")
	}
	quiet := utr(lang, "v.none")
	if u.QuietOn {
		quiet = utr(lang, "v.quiet", u.QuietFrom, u.QuietTo)
	}
	mode := utr(lang, "v.now")
	if u.BatchHours > 0 {
		mode = utr(lang, "v.batch", u.BatchHours)
	}
	digest := utr(lang, "v.off")
	if u.DigestAt != "" {
		digest = utr(lang, "v.at", u.DigestAt, digestKindsPublic(u.DigestKinds))
	}
	return rich(utr(lang, "set.title", esc(u.Call)), "",
		utr(lang, "set.alarms", len(u.Watches)),
		utr(lang, "set.bands", esc(bands)),
		utr(lang, "set.mode", mode),
		utr(lang, "set.quiet", quiet),
		utr(lang, "set.digest", esc(digest)),
		utr(lang, "set.lang", userLangName(lang)))
}

// telegramUserPrefs gestisce i comandi di personalizzazione e di riepilogo. Restituisce "" se non è un suo comando.
func telegramUserPrefs(root string, user telegramUser, name string, args []string) string {
	lang := user.lang()
	save := func(change func(*telegramUser)) bool { return updateTelegramUser(root, user.Chat, change) }
	failed := rich(utr(lang, "w.savefail"))
	now := time.Now()
	switch name {
	case "impostazioni":
		return userSettingsText(user)
	case "lingua":
		codes := strings.Join(userLangs[:], " ")
		if len(args) == 0 {
			lines := []string{utr(lang, "lg.current", userLangName(lang)), ""}
			for i, code := range userLangs {
				lines = append(lines, "<code>"+code+"</code> — "+userLangNames[i])
			}
			return rich(append(lines, "", utr(lang, "lg.how", codes))...)
		}
		next := normUserLang(args[0])
		if next == "" {
			return rich(utr(lang, "lg.bad", codes))
		}
		if !save(func(u *telegramUser) { u.Lang = next }) {
			return failed
		}
		return rich(utr(next, "lg.set", userLangName(next)))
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
				return rich(utr(lang, "last.bad"))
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
			if len(bands) > 0 {
				return rich(utr(lang, "last.none.mine"))
			}
			return rich(utr(lang, "last.none"))
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].At > rows[j].At })
		if len(rows) > 10 {
			rows = rows[:10]
		}
		lines := []string{utr(lang, "last.head"), ""}
		for _, spot := range rows {
			lines = append(lines, fmt.Sprintf("<b>%s</b> · %.1f kHz (%s) · %s", esc(spot.Call), spot.Frequency, analyticsBand(spot.Frequency), esc(spot.Spotter)))
		}
		return rich(lines...)
	case "bande":
		if len(args) == 0 {
			return rich(utr(lang, "bands.usage"))
		}
		var list []string
		if !wordsAll[strings.ToLower(args[0])] {
			for _, item := range args {
				item = strings.ToLower(item)
				if !isBand(item) {
					return rich(utr(lang, "bands.bad", esc(item)))
				}
				list = append(list, item)
			}
		}
		if !save(func(u *telegramUser) { u.Bands = list }) {
			return failed
		}
		if list == nil {
			return rich(utr(lang, "bands.all"))
		}
		return rich(utr(lang, "bands.set", esc(strings.Join(list, ", "))))
	case "silenzio":
		if len(args) == 0 {
			return rich(utr(lang, "quiet.usage"))
		}
		if strings.ToLower(args[0]) == "off" {
			if !save(func(u *telegramUser) { u.QuietOn = false }) {
				return failed
			}
			return rich(utr(lang, "quiet.off"))
		}
		m := quietRange.FindStringSubmatch(args[0])
		if m == nil {
			return rich(utr(lang, "quiet.format"))
		}
		from, _ := strconv.Atoi(m[1])
		to, _ := strconv.Atoi(m[2])
		if from > 23 || to > 23 || from == to {
			return rich(utr(lang, "quiet.range"))
		}
		if !save(func(u *telegramUser) { u.QuietOn, u.QuietFrom, u.QuietTo = true, from, to }) {
			return failed
		}
		return rich(utr(lang, "quiet.set", from, to))
	case "avvisi":
		if len(args) == 0 {
			return rich(utr(lang, "alerts.usage"))
		}
		hours := 0
		if arg := strings.ToLower(args[0]); !wordsNow[arg] {
			n, err := strconv.Atoi(strings.TrimSuffix(arg, "h"))
			if err != nil || !batchHours[n] {
				return rich(utr(lang, "alerts.bad"))
			}
			hours = n
		}
		if !save(func(u *telegramUser) { u.BatchHours = hours }) {
			return failed
		}
		if hours == 0 {
			return rich(utr(lang, "alerts.now"))
		}
		return rich(utr(lang, "alerts.batch", hours))
	case "rapporto":
		if len(args) == 0 {
			lines := []string{utr(lang, "dg.intro"), "<code>/report 08:00 alerts propagation</code>", utr(lang, "dg.contents")}
			for _, kind := range digestOrder {
				lines = append(lines, "• <b>"+digestKindEnglish[kind]+"</b> — "+utr(lang, "dk."+kind))
			}
			return rich(append(lines, utr(lang, "dg.offhint"))...)
		}
		if strings.ToLower(args[0]) == "off" {
			if !save(func(u *telegramUser) { u.DigestAt, u.DigestKinds = "", nil }) {
				return failed
			}
			return rich(utr(lang, "dg.offok"))
		}
		m := clockTime.FindStringSubmatch(args[0])
		if m == nil {
			return rich(utr(lang, "dg.format"))
		}
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		if h > 23 || mi > 59 {
			return rich(utr(lang, "dg.badtime"))
		}
		kinds := []string{}
		for _, item := range args[1:] {
			kind := digestKindInternal(item)
			if kind == "" {
				return rich(utr(lang, "dg.badkind", esc(strings.ToLower(item)), digestKindsPublic(digestOrder)))
			}
			kinds = append(kinds, kind)
		}
		if len(kinds) == 0 {
			kinds = []string{"allarmi", "propagazione"}
		}
		at := fmt.Sprintf("%02d:%02d", h, mi)
		if !save(func(u *telegramUser) { u.DigestAt, u.DigestKinds, u.DigestSent = at, kinds, "" }) {
			return failed
		}
		return rich(utr(lang, "dg.set", at, esc(digestKindsPublic(kinds))))
	}
	return ""
}

// telegramUserHelpFor costruisce l'elenco dei comandi per un utente collegato, secondo le scelte del sysop.
func telegramUserHelpFor(cfg telegramConfig, lang string) string {
	lines := []string{utr(lang, "help.title")}
	group := ""
	for _, info := range userCommandList {
		if !userCmdOn(cfg, info.Name) {
			continue
		}
		if info.Group != group {
			group = info.Group
			lines = append(lines, "", "<b>"+esc(utr(lang, "grp."+group))+"</b>")
		}
		lines = append(lines, "/"+userCmdPublic(info.Name)+" — "+esc(userCmdDesc(cfg, info, lang)))
	}
	return rich(lines...)
}

func telegramMenuKey(cfg telegramConfig) string {
	return fmt.Sprint(cfg.Token, cfg.UsersEnabled, cfg.ChatIDs, cfg.UserCommands)
}

// userMenu è il menu «/» degli utenti in una lingua: solo i nomi inglesi dei comandi.
func userMenu(cfg telegramConfig, lang string) [][2]string {
	menu := [][2]string{{"link", utr(lang, "menu.collega")}}
	for _, info := range userCommandList {
		if userCmdOn(cfg, info.Name) {
			menu = append(menu, [2]string{userCmdPublic(info.Name), userCmdDesc(cfg, info, lang)})
		}
	}
	return append(menu, [2]string{"help", utr(lang, "menu.aiuto")})
}

// telegramSetMenus registra il menu «/» di Telegram: quello degli utenti (uno per lingua, l'italiano è il predefinito)
// e quello completo per le chat del sysop.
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
	for _, lang := range userLangs {
		payload := map[string]any{"scope": map[string]any{"type": "default"}}
		if lang != "it" {
			payload["language_code"] = lang
		}
		if !cfg.UsersEnabled {
			_, _ = telegramCall(ctx, cfg.Token, "deleteMyCommands", payload)
			continue
		}
		payload["commands"] = toList(userMenu(cfg, lang))
		_, _ = telegramCall(ctx, cfg.Token, "setMyCommands", payload)
	}
	var full [][2]string
	for _, item := range telegramBuiltins {
		full = append(full, [2]string{item.Name, item.Description})
	}
	for _, chat := range cfg.ChatIDs {
		_, _ = telegramCall(ctx, cfg.Token, "setMyCommands", map[string]any{"commands": toList(full), "scope": map[string]any{"type": "chat", "chat_id": chat}})
	}
}
