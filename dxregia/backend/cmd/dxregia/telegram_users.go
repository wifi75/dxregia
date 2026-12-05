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

// Elenco dei comandi di un utente collegato; per il resto il bot tace come con chi non è autorizzato.
func telegramUserHelp(linked bool) string {
	if !linked {
		return rich("<b>📡 DXRegia</b>", "",
			"Puoi collegare questa chat al tuo nominativo registrato sul nodo, per seguire i tuoi nominativi e consultare spot e statistiche.", "",
			"1. Scrivi <code>/collega IU3XYZ</code> con il tuo nominativo registrato.",
			"2. Ti arriva un codice per email, all'indirizzo della registrazione.",
			"3. Scrivi <code>/codice 123456</code> con quel codice.")
	}
	return rich("<b>📖 Comandi</b>", "",
		"/spot — ultimi spot di un nominativo: /spot IU3WJQ",
		"/allarme — avvisami quando un nominativo viene spottato",
		"/allarmi — nominativi che segui",
		"/rimuovi — smetti di seguire un nominativo",
		"/statistiche — spot delle ultime 24 ore",
		"/propagazione — indici solari e condizioni HF",
		"/spedizioni — spedizioni DX annunciate",
		"/scollega — scollega questa chat")
}

// telegramUserAnswer risponde a una chat non autorizzata come sysop. Restituisce "" se non va risposto.
func telegramUserAnswer(root string, chat int64, text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "/") {
		return ""
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	if at := strings.Index(name, "@"); at >= 0 {
		name = name[:at]
	}
	arg := ""
	args := fields[1:]
	if len(args) > 0 {
		arg = args[0]
	}
	cfg, _ := readTelegramConfig(root)
	user, linked := telegramUserByChat(root, chat)
	switch name {
	case "start", "aiuto":
		if linked {
			return telegramUserHelpFor(cfg)
		}
		return telegramUserHelp(false)
	case "collega":
		return telegramRequestLink(root, chat, arg)
	case "codice":
		return telegramConfirmLink(root, chat, arg)
	}
	if !linked {
		return rich("🔒 Prima collega questa chat: scrivi <code>/collega IU3XYZ</code> con il tuo nominativo registrato.")
	}
	known := false
	for _, info := range userCommandList {
		known = known || info.Name == name
	}
	if known && !userCmdOn(cfg, name) {
		return rich("Comando non disponibile su questo nodo. Scrivi /aiuto per l'elenco.")
	}
	switch name {
	case "spot":
		return telegramSpotsOf(root, arg, time.Now())
	case "statistiche":
		return telegramSpotStats(root, time.Now())
	case "propagazione":
		return telegramSolar(root)
	case "spedizioni":
		return telegramDXpeditions(root)
	case "allarme", "allarmi", "rimuovi":
		return telegramUserWatchEdit(root, user, name, arg)
	case "impostazioni", "bande", "silenzio", "avvisi", "rapporto", "oggi", "ultimi":
		return telegramUserPrefs(root, user, name, args)
	case "scollega":
		if telegramUnlink(root, chat) {
			return rich("✅ Chat scollegata. I tuoi allarmi sono stati cancellati.")
		}
		return rich("⚠️ Non è stato possibile scollegare la chat.")
	}
	return rich("Comando non disponibile. Scrivi /aiuto per l'elenco.")
}

func telegramRequestLink(root string, chat int64, call string) string {
	neutral := rich("📧 Se il nominativo è registrato sul nodo, ti è arrivato un codice per email (vale 10 minuti). Scrivi <code>/codice 123456</code>.")
	call = strings.ToUpper(strings.TrimSpace(call))
	if !userCall.MatchString(call) {
		return rich("Scrivi il tuo nominativo registrato, per esempio: <code>/collega IU3XYZ</code>")
	}
	now := time.Now()
	userState.Lock()
	userState.asked[chat] = recent(userState.asked[chat], time.Hour, now)
	userState.global = recent(userState.global, time.Hour, now)
	if len(userState.asked[chat]) >= codesPerChatHour || len(userState.global) >= codesPerHour {
		userState.Unlock()
		return rich("⏳ Troppe richieste: riprova tra un'ora.")
	}
	userState.asked[chat] = append(userState.asked[chat], now)
	userState.global = append(userState.global, now)
	userState.Unlock()

	email, ok := registeredEmail(root, call)
	mailer := currentMailer(root)
	if ok && mailer == nil {
		return rich("⚠️ Il nodo non può spedire email: il collegamento non è disponibile.")
	}
	if !ok {
		return neutral // stessa risposta, per non rivelare chi è registrato
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return rich("⚠️ Riprova tra poco.")
	}
	code := fmt.Sprintf("%06d", number.Int64())
	content := sysopMail("", "DXRegia · codice per Telegram", "Collega Telegram",
		"Qualcuno ha chiesto di collegare una chat Telegram al nominativo "+call+" sul nodo"+nodeSuffix(root)+". Se sei stato tu, scrivi al bot il codice qui sotto.",
		[]mailRow{{Label: "Codice", Value: code}}, "Il codice vale 10 minuti. Se non sei stato tu, ignora questo messaggio: senza il codice non viene collegato nulla.")
	if err := mailer.send(email, buildMessage(mailer.from, email, "", content)); err != nil {
		log.Printf("Telegram: codice di collegamento non spedito: %v", err)
		return rich("⚠️ Non è stato possibile spedire l'email. Riprova più tardi.")
	}
	userState.Lock()
	userState.pending[chat] = pendingLink{Call: call, Digest: codeDigest(chat, code), Expires: now.Add(codeValidity)}
	userState.Unlock()
	return neutral
}

func telegramConfirmLink(root string, chat int64, code string) string {
	userState.Lock()
	pending, ok := userState.pending[chat]
	if !ok || time.Now().After(pending.Expires) {
		delete(userState.pending, chat)
		userState.Unlock()
		return rich("Nessun codice in attesa: scrivi prima <code>/collega IU3XYZ</code>.")
	}
	pending.Attempts++
	if pending.Attempts > codeAttempts {
		delete(userState.pending, chat)
		userState.Unlock()
		return rich("⚠️ Troppi tentativi: richiedi un nuovo codice con /collega.")
	}
	if subtle.ConstantTimeCompare([]byte(codeDigest(chat, strings.TrimSpace(code))), []byte(pending.Digest)) != 1 {
		userState.pending[chat] = pending
		userState.Unlock()
		return rich("❌ Codice non corretto.")
	}
	delete(userState.pending, chat)
	userState.Unlock()

	usersFile.Lock()
	defer usersFile.Unlock()
	next := []telegramUser{}
	var watches []string
	for _, user := range readTelegramUsers(root) {
		switch {
		case user.Chat == chat:
			watches = user.Watches // la chat cambia nominativo: si tengono gli allarmi
		case strings.EqualFold(user.Call, pending.Call):
			watches = append(watches, user.Watches...) // il nominativo passa a una nuova chat
		default:
			next = append(next, user)
		}
	}
	if len(watches) > maxUserWatches {
		watches = watches[:maxUserWatches]
	}
	next = append(next, telegramUser{Call: pending.Call, Chat: chat, LinkedAt: time.Now().UTC(), Watches: watches})
	if err := writeTelegramUsers(root, next); err != nil {
		return rich("⚠️ Non è stato possibile salvare il collegamento.")
	}
	return rich("✅ Chat collegata a <b>"+esc(pending.Call)+"</b>.", "", "Prova <code>/allarme IU3WJQ</code> per seguire un nominativo. Scrivi /aiuto per l'elenco.")
}

func telegramUserWatchEdit(root string, user telegramUser, action, value string) string {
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
				return rich("🎯 Non segui nessun nominativo. Scrivi <code>/allarme IU3WJQ</code> (o <code>/allarme K1*</code> per un prefisso).")
			}
			lines := []string{"<b>🎯 I tuoi allarmi</b>", ""}
			for _, item := range users[i].Watches {
				lines = append(lines, "• <b>"+esc(item)+"</b>")
			}
			return rich(lines...)
		case "allarme":
			if call == "" {
				return rich("🎯 Scrivi un nominativo, per esempio: <code>/allarme IU3WJQ</code> oppure <code>/allarme K1*</code>")
			}
			for _, item := range users[i].Watches {
				if item == call {
					return rich("🎯 <b>" + esc(call) + "</b> è già tra i tuoi allarmi.")
				}
			}
			if len(users[i].Watches) >= maxUserWatches {
				return rich(fmt.Sprintf("⚠️ Puoi seguire al massimo %d nominativi.", maxUserWatches))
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
				return rich("🎯 <b>" + esc(call) + "</b> non era tra i tuoi allarmi.")
			}
			users[i].Watches = next
		}
		if err := writeTelegramUsers(root, users); err != nil {
			return rich("⚠️ Non è stato possibile salvare.")
		}
		if action == "allarme" {
			return rich("✅ Ti avviso quando <b>" + esc(call) + "</b> viene spottato.")
		}
		return rich("✅ <b>" + esc(call) + "</b> tolto dai tuoi allarmi.")
	}
	return rich("⚠️ Chat non collegata.")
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
