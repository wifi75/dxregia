package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Utenti del portale su Telegram: chi è registrato sul nodo può collegare la propria chat al bot per seguire i propri
// nominativi e consultare spot e statistiche. Il collegamento passa dall'email della registrazione: il bot manda un codice
// a quell'indirizzo e la chat si collega solo se il codice torna indietro. Gli utenti non ricevono mai gli avvisi del sysop
// e non possono usare i suoi comandi.

const (
	maxUserWatches   = 10
	codeValidity     = 10 * time.Minute
	codeAttempts     = 5
	codesPerChatHour = 3
	codesPerHour     = 30
	userAlertsHour   = 40
)

type telegramUser struct {
	Call     string
	Chat     int64
	LinkedAt time.Time
	Watches  []string
	Lang     string // lingua dei messaggi (vedi telegram_users_i18n.go)
	// Preferenze personali (vedi telegram_users_prefs.go).
	Bands       []string
	QuietOn     bool
	QuietFrom   int
	QuietTo     int
	BatchHours  int
	DigestAt    string
	DigestKinds []string
	DigestSent  string
}

type pendingLink struct {
	Call     string
	Digest   string
	Expires  time.Time
	Attempts int
	Lang     string
}

var userState struct {
	sync.Mutex
	pending map[int64]pendingLink
	asked   map[int64][]time.Time // richieste di codice per chat, ultima ora
	global  []time.Time
	alerts  map[int64][]time.Time // avvisi inviati per chat, ultima ora
}

func init() {
	userState.pending = map[int64]pendingLink{}
	userState.asked = map[int64][]time.Time{}
	userState.alerts = map[int64][]time.Time{}
}

func telegramUsersPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-telegram-users.json")
}

var usersFile sync.Mutex

func readTelegramUsers(root string) []telegramUser {
	var users []telegramUser
	if data, err := os.ReadFile(telegramUsersPath(root)); err == nil {
		_ = json.Unmarshal(data, &users)
	}
	return users
}

func writeTelegramUsers(root string, users []telegramUser) error {
	if err := os.MkdirAll(filepath.Dir(telegramUsersPath(root)), 0o700); err != nil {
		return err
	}
	return writePrivateJSON(telegramUsersPath(root), users)
}

// registeredEmail restituisce l'email di un nominativo registrato e confermato sul nodo.
func registeredEmail(root, call string) (string, bool) {
	items := map[string]registration{}
	data, err := os.ReadFile(filepath.Join(root, ".dxregia-registrations.json"))
	if err != nil || json.Unmarshal(data, &items) != nil {
		return "", false
	}
	item, ok := items[strings.ToUpper(call)]
	if !ok || item.Status != regDone || item.Email == "" {
		return "", false
	}
	return item.Email, true
}

func telegramUserByChat(root string, chat int64) (telegramUser, bool) {
	for _, user := range readTelegramUsers(root) {
		if user.Chat == chat {
			if _, ok := registeredEmail(root, user.Call); !ok {
				// La registrazione è stata revocata: il collegamento non vale più.
				telegramUnlink(root, chat)
				return telegramUser{}, false
			}
			return user, true
		}
	}
	return telegramUser{}, false
}

func telegramUnlink(root string, chat int64) bool {
	usersFile.Lock()
	defer usersFile.Unlock()
	users := readTelegramUsers(root)
	next := users[:0]
	for _, user := range users {
		if user.Chat != chat {
			next = append(next, user)
		}
	}
	if len(next) == len(users) {
		return false
	}
	return writeTelegramUsers(root, next) == nil
}

func telegramUnlinkCall(root, call string) bool {
	for _, user := range readTelegramUsers(root) {
		if strings.EqualFold(user.Call, call) {
			return telegramUnlink(root, user.Chat)
		}
	}
	return false
}

func codeDigest(chat int64, code string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", chat, code)))
	return hex.EncodeToString(sum[:])
}

func recent(list []time.Time, window time.Duration, now time.Time) []time.Time {
	kept := list[:0]
	for _, at := range list {
		if now.Sub(at) < window {
			kept = append(kept, at)
		}
	}
	return kept
}

// telegramUserHelp è la guida per chi non ha ancora collegato la chat; per gli utenti collegati c'è telegramUserHelpFor.
func telegramUserHelp(lang string) string { return rich(utr(lang, "help.pre")) }

// telegramUserAnswer risponde a una chat non autorizzata come sysop. Restituisce "" se non va risposto.
func telegramUserAnswer(root string, chat int64, text, langCode string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "/") {
		return ""
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	if at := strings.Index(name, "@"); at >= 0 {
		name = name[:at]
	}
	if internal := userCmdInternal(name); internal != "" {
		name = internal // i nomi inglesi e quelli italiani vanno allo stesso comando
	}
	arg := ""
	args := fields[1:]
	if len(args) > 0 {
		arg = args[0]
	}
	cfg, _ := readTelegramConfig(root)
	user, linked := telegramUserByChat(root, chat)
	detected := normUserLang(langCode)
	lang := detected
	if lang == "" {
		lang = "it"
	}
	if linked {
		if userLangIndex(user.Lang) < 0 {
			// Utente collegato prima delle lingue: si fissa quella di Telegram (o l'italiano).
			updateTelegramUser(root, chat, func(u *telegramUser) { u.Lang = lang })
			user.Lang = lang
		}
		lang = user.Lang
	}
	switch name {
	case "start", "aiuto":
		if linked {
			return telegramUserHelpFor(cfg, lang)
		}
		return telegramUserHelp(lang)
	case "collega":
		return telegramRequestLink(root, chat, arg, lang)
	case "codice":
		return telegramConfirmLink(root, chat, arg, lang, cfg)
	}
	if !linked {
		return rich(utr(lang, "need.link"))
	}
	known := false
	for _, info := range userCommandList {
		known = known || info.Name == name
	}
	if known && !userCmdOn(cfg, name) {
		return rich(utr(lang, "cmd.off"))
	}
	switch name {
	case "spot":
		return telegramSpotsOfL(root, arg, time.Now(), lang)
	case "statistiche":
		return telegramSpotStatsL(root, time.Now(), lang)
	case "propagazione":
		return telegramSolarL(root, lang)
	case "spedizioni":
		return telegramDXpeditionsL(root, lang)
	case "allarme", "allarmi", "rimuovi":
		return telegramUserWatchEdit(root, user, name, arg)
	case "impostazioni", "bande", "silenzio", "avvisi", "rapporto", "oggi", "ultimi", "lingua":
		return telegramUserPrefs(root, user, name, args)
	case "suggerimento":
		return telegramUserSuggestion(root, user, chat, strings.TrimSpace(strings.Join(args, " ")), lang)
	case "scollega":
		if telegramUnlink(root, chat) {
			return rich(utr(lang, "unlink.ok"))
		}
		return rich(utr(lang, "unlink.fail"))
	}
	return rich(utr(lang, "cmd.unknown"))
}

func telegramRequestLink(root string, chat int64, call, lang string) string {
	neutral := rich(utr(lang, "link.neutral"))
	call = strings.ToUpper(strings.TrimSpace(call))
	if !userCall.MatchString(call) {
		return rich(utr(lang, "link.usage"))
	}
	now := time.Now()
	userState.Lock()
	userState.asked[chat] = recent(userState.asked[chat], time.Hour, now)
	userState.global = recent(userState.global, time.Hour, now)
	if len(userState.asked[chat]) >= codesPerChatHour || len(userState.global) >= codesPerHour {
		userState.Unlock()
		return rich(utr(lang, "link.toomany"))
	}
	userState.asked[chat] = append(userState.asked[chat], now)
	userState.global = append(userState.global, now)
	userState.Unlock()

	email, ok := registeredEmail(root, call)
	mailer := currentMailer(root)
	if ok && mailer == nil {
		return rich(utr(lang, "link.nomail"))
	}
	if !ok {
		return neutral // stessa risposta, per non rivelare chi è registrato
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return rich(utr(lang, "link.retry"))
	}
	code := fmt.Sprintf("%06d", number.Int64())
	content := sysopMail("", utr(lang, "mail.subject"), utr(lang, "mail.title"),
		utr(lang, "mail.intro", call, nodeSuffix(root)),
		[]mailRow{{Label: utr(lang, "mail.label"), Value: code}}, utr(lang, "mail.note"))
	if err := mailer.send(email, buildMessage(mailer.from, email, "", content)); err != nil {
		log.Printf("Telegram: codice di collegamento non spedito: %v", err)
		return rich(utr(lang, "link.mailfail"))
	}
	userState.Lock()
	userState.pending[chat] = pendingLink{Call: call, Digest: codeDigest(chat, code), Expires: now.Add(codeValidity), Lang: lang}
	userState.Unlock()
	return neutral
}

func telegramConfirmLink(root string, chat int64, code, lang string, cfg telegramConfig) string {
	userState.Lock()
	pending, ok := userState.pending[chat]
	if !ok || time.Now().After(pending.Expires) {
		delete(userState.pending, chat)
		userState.Unlock()
		return rich(utr(lang, "link.nopending"))
	}
	pending.Attempts++
	if pending.Attempts > codeAttempts {
		delete(userState.pending, chat)
		userState.Unlock()
		return rich(utr(lang, "link.attempts"))
	}
	if subtle.ConstantTimeCompare([]byte(codeDigest(chat, strings.TrimSpace(code))), []byte(pending.Digest)) != 1 {
		userState.pending[chat] = pending
		userState.Unlock()
		return rich(utr(lang, "link.wrong"))
	}
	delete(userState.pending, chat)
	userState.Unlock()

	usersFile.Lock()
	defer usersFile.Unlock()
	next := []telegramUser{}
	var watches []string
	userLang := pending.Lang
	for _, user := range readTelegramUsers(root) {
		switch {
		case user.Chat == chat:
			watches = user.Watches // la chat cambia nominativo: si tengono gli allarmi
			if userLangIndex(user.Lang) >= 0 {
				userLang = user.Lang
			}
		case strings.EqualFold(user.Call, pending.Call):
			watches = append(watches, user.Watches...) // il nominativo passa a una nuova chat
		default:
			next = append(next, user)
		}
	}
	if len(watches) > maxUserWatches {
		watches = watches[:maxUserWatches]
	}
	next = append(next, telegramUser{Call: pending.Call, Chat: chat, LinkedAt: time.Now().UTC(), Watches: watches, Lang: userLang})
	if err := writeTelegramUsers(root, next); err != nil {
		return rich(utr(lang, "link.savefail"))
	}
	// Benvenuto nella lingua dell'utente: conferma, come si usa il bot e subito i comandi disponibili.
	return rich(utr(userLang, "link.done", esc(pending.Call)), "", utr(userLang, "link.welcome"), "", strings.TrimPrefix(telegramUserHelpFor(cfg, userLang), richMark))
}

func telegramUserWatchEdit(root string, user telegramUser, action, value string) string {
	lang := user.lang()
	call := normalizeWatch(value)
	usersFile.Lock()
	defer usersFile.Unlock()
	users := readTelegramUsers(root)
	for i := range users {
		if users[i].Chat != user.Chat {
			continue
		}
		switch action {
		case "allarmi":
			if len(users[i].Watches) == 0 {
				return rich(utr(lang, "w.none"))
			}
			lines := []string{utr(lang, "w.list"), ""}
			for _, item := range users[i].Watches {
				lines = append(lines, "• <b>"+esc(item)+"</b>")
			}
			return rich(lines...)
		case "allarme":
			if call == "" {
				return rich(utr(lang, "w.usage"))
			}
			for _, item := range users[i].Watches {
				if item == call {
					return rich(utr(lang, "w.already", esc(call)))
				}
			}
			if len(users[i].Watches) >= maxUserWatches {
				return rich(utr(lang, "w.max", maxUserWatches))
			}
			next := append(append([]string{}, users[i].Watches...), call)
			if err := validateWatches(next); err != nil {
				return rich("⚠️ " + esc(err.Error()))
			}
			users[i].Watches = next
		case "rimuovi":
			next := []string{}
			for _, item := range users[i].Watches {
				if item != call {
					next = append(next, item)
				}
			}
			if len(next) == len(users[i].Watches) {
				return rich(utr(lang, "w.notin", esc(call)))
			}
			users[i].Watches = next
		}
		if err := writeTelegramUsers(root, users); err != nil {
			return rich(utr(lang, "w.savefail"))
		}
		if action == "allarme" {
			return rich(utr(lang, "w.added", esc(call)))
		}
		return rich(utr(lang, "w.removed", esc(call)))
	}
	return rich(utr(lang, "w.nochat"))
}

// userAlertAllowed limita gli avvisi per chat a un numero ragionevole all'ora.
func userAlertAllowed(chat int64, now time.Time) bool {
	userState.Lock()
	defer userState.Unlock()
	userState.alerts[chat] = recent(userState.alerts[chat], time.Hour, now)
	if len(userState.alerts[chat]) >= userAlertsHour {
		return false
	}
	userState.alerts[chat] = append(userState.alerts[chat], now)
	return true
}
