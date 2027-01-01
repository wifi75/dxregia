package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Inviti ai sysop di altri nodi: il sysop sceglie a chi scrivere, ogni quanto e a che ora (UTC). L'email è sempre la stessa, preparata
// in inviteMail; si manda solo agli indirizzi che il sysop mette nell'elenco, al massimo una volta per periodo a ciascuno.

const (
	inviteMaxRecipients = 200
	inviteDailyLimit    = 20 // invii al giorno, a mano e automatici insieme: protegge il server di posta e la reputazione del mittente
	inviteLogKeep       = 100
)

type inviteRecipient struct {
	Email    string
	Lang     string
	NextAt   time.Time
	LastSent time.Time `json:",omitempty"`
}

type inviteSettings struct {
	Enabled    bool
	Every      string // week, 2weeks, month
	Day        int    // giorno: con «week» e «2weeks» il giorno della settimana (0 domenica … 6 sabato), con «month» il giorno del mese (1-28)
	Hour       int    // ora UTC
	Recipients []inviteRecipient
}

type inviteLogEntry struct {
	Email, Lang, Status string
	At                  time.Time
	Auto                bool
}

var inviteLock sync.Mutex
var inviteRunning sync.Mutex

func inviteSettingsPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-invite.json")
}
func inviteLogPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-invite-log.json")
}

func validInviteEvery(every string) bool {
	return every == "week" || every == "2weeks" || every == "month"
}

func readInviteSettings(root string) inviteSettings {
	settings := inviteSettings{Every: "month", Hour: 10}
	if data, err := os.ReadFile(inviteSettingsPath(root)); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	if !validInviteEvery(settings.Every) {
		settings.Every = "month"
	}
	if settings.Hour < 0 || settings.Hour > 23 {
		settings.Hour = 10
	}
	if !validInviteDay(settings.Every, settings.Day) {
		settings.Day = 1
	}
	if settings.Recipients == nil {
		settings.Recipients = []inviteRecipient{}
	}
	return settings
}

func readInviteLog(root string) []inviteLogEntry {
	var entries []inviteLogEntry
	if data, err := os.ReadFile(inviteLogPath(root)); err == nil {
		_ = json.Unmarshal(data, &entries)
	}
	return entries
}

func appendInviteLog(root string, entry inviteLogEntry) {
	entries := append(readInviteLog(root), entry)
	if len(entries) > inviteLogKeep {
		entries = entries[len(entries)-inviteLogKeep:]
	}
	if err := writePrivateJSON(inviteLogPath(root), entries); err != nil {
		fmt.Fprintf(os.Stderr, "Invite log: %v\n", err)
	}
}

// inviteSentToday conta gli invii delle ultime 24 ore.
func inviteSentToday(root string, now time.Time) int {
	count := 0
	for _, entry := range readInviteLog(root) {
		if now.Sub(entry.At) < 24*time.Hour && strings.HasPrefix(entry.Status, "Inviato") {
			count++
		}
	}
	return count
}

func validInviteDay(every string, day int) bool {
	if every == "month" {
		return day >= 1 && day <= 28 // fino al 28: esiste in ogni mese
	}
	return day >= 0 && day <= 6
}

// inviteSlotAfter è il primo giorno e ora scelti che cadono dopo `t`: il giorno della settimana, oppure il giorno del mese.
func inviteSlotAfter(t time.Time, every string, day, hour int) time.Time {
	t = t.UTC()
	start := t.Truncate(24 * time.Hour).Add(time.Duration(hour) * time.Hour)
	if every == "month" {
		at := time.Date(t.Year(), t.Month(), day, hour, 0, 0, 0, time.UTC)
		if !at.After(t) {
			at = time.Date(t.Year(), t.Month()+1, day, hour, 0, 0, 0, time.UTC)
		}
		return at
	}
	at := start.AddDate(0, 0, (day-int(start.Weekday())+7)%7)
	if !at.After(t) {
		at = at.AddDate(0, 0, 7)
	}
	return at
}

// inviteFirstAt è il primo invio di un indirizzo appena aggiunto: la prossima volta che capita il giorno e l'ora scelti.
func (s inviteSettings) firstAt(now time.Time) time.Time {
	return inviteSlotAfter(now, s.Every, s.Day, s.Hour)
}

// inviteNextAfter è il prossimo invio dopo uno fatto in `from`: il giorno e l'ora scelti della settimana, delle due settimane o del mese dopo.
func (s inviteSettings) nextAfter(from time.Time) time.Time {
	switch s.Every {
	case "week":
		from = from.AddDate(0, 0, 6)
	case "2weeks":
		from = from.AddDate(0, 0, 13)
	default:
		from = from.AddDate(0, 0, 27)
	}
	return inviteSlotAfter(from, s.Every, s.Day, s.Hour)
}

// schedule ricalcola le date: dopo un cambio di giorno, ora o frequenza valgono subito le nuove.
func (s *inviteSettings) schedule(now time.Time) {
	for i := range s.Recipients {
		if s.Recipients[i].LastSent.IsZero() {
			s.Recipients[i].NextAt = s.firstAt(now)
		} else {
			s.Recipients[i].NextAt = s.nextAfter(s.Recipients[i].LastSent)
		}
	}
}

func readInviteNode(root string) nodeConfig {
	var node nodeConfig
	if data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json")); err == nil {
		_ = json.Unmarshal(data, &node)
	}
	return node
}

// processInvites manda al massimo un invito per giro, se il sysop ha acceso l'invio automatico e ne è l'ora.
func processInvites(root string, now time.Time) {
	inviteLock.Lock()
	defer inviteLock.Unlock()
	settings := readInviteSettings(root)
	if !settings.Enabled || len(settings.Recipients) == 0 {
		return
	}
	index := -1
	for i, recipient := range settings.Recipients {
		if !recipient.NextAt.IsZero() && !recipient.NextAt.After(now) {
			index = i
			break
		}
	}
	if index < 0 || inviteSentToday(root, now) >= inviteDailyLimit {
		return
	}
	mailer := currentMailer(root)
	if mailer == nil {
		return
	}
	recipient := &settings.Recipients[index]
	err := mailer.sendContent(recipient.Email, inviteMail(recipient.Lang, readInviteNode(root)))
	entry := inviteLogEntry{Email: recipient.Email, Lang: recipient.Lang, At: now, Auto: true, Status: "Inviato"}
	if err != nil {
		entry.Status = "Non inviato: " + err.Error()
		recipient.NextAt = now.Add(time.Hour)
	} else {
		recipient.LastSent = now
		recipient.NextAt = settings.nextAfter(now)
	}
	appendInviteLog(root, entry)
	if err := writePrivateJSON(inviteSettingsPath(root), settings); err != nil {
		fmt.Fprintf(os.Stderr, "Invite settings: %v\n", err)
	}
}

// cleanInviteAddress accetta solo un indirizzo semplice (niente nome, niente più indirizzi).
func cleanInviteAddress(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	address, err := mail.ParseAddress(raw)
	if err != nil || address.Address != raw || strings.ContainsAny(raw, "\r\n<>,;") || len(raw) > 254 {
		return "", false
	}
	return strings.ToLower(raw), true
}

func cleanInviteLang(lang string) string {
	if lang = normalizeLang(lang); slices.Contains(mailLanguages, lang) {
		return lang
	}
	return "en"
}

// invitePreview dà il testo dell'email per l'anteprima nel pannello: l'icona incorporata diventa un'immagine in linea.
func invitePreview(root, lang string) mailContent {
	content := inviteMail(lang, readInviteNode(root))
	content.HTML = strings.ReplaceAll(content.HTML, "cid:"+mailIconID, "data:image/png;base64,"+base64.StdEncoding.EncodeToString(mailIcon))
	return content
}

func registerInvites(mux *http.ServeMux, root string, auth *sysopAuth) {
	if auth == nil {
		return
	}
	guard := func(w http.ResponseWriter, r *http.Request, body bool) bool {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return false
		}
		if body && r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return false
		}
		return true
	}
	mux.HandleFunc("GET /api/invite", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		inviteLock.Lock()
		settings, log := readInviteSettings(root), readInviteLog(root)
		inviteLock.Unlock()
		if log == nil {
			log = []inviteLogEntry{} // la pagina legge .length: un elenco vuoto non deve diventare null
		}
		slices.Reverse(log)
		if len(log) > 20 {
			log = log[:20]
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			inviteSettings
			Log       []inviteLogEntry
			Languages []string
			MailReady bool
			SentToday int
			Limit     int
		}{settings, log, mailLanguages, currentMailer(root) != nil, inviteSentToday(root, time.Now()), inviteDailyLimit})
	})
	mux.HandleFunc("GET /api/invite/preview", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(invitePreview(root, r.URL.Query().Get("lang")))
	})
	mux.HandleFunc("PUT /api/invite", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var input inviteSettings
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Richiesta non valida.", http.StatusBadRequest)
			return
		}
		if !validInviteEvery(input.Every) || input.Hour < 0 || input.Hour > 23 || !validInviteDay(input.Every, input.Day) || len(input.Recipients) > inviteMaxRecipients {
			http.Error(w, fmt.Sprintf("Scegli la frequenza, il giorno e un’ora da 0 a 23 (UTC); al massimo %d indirizzi.", inviteMaxRecipients), http.StatusBadRequest)
			return
		}
		inviteLock.Lock()
		defer inviteLock.Unlock()
		old := readInviteSettings(root)
		known := map[string]inviteRecipient{}
		for _, recipient := range old.Recipients {
			known[recipient.Email] = recipient
		}
		settings := inviteSettings{Enabled: input.Enabled, Every: input.Every, Day: input.Day, Hour: input.Hour, Recipients: []inviteRecipient{}}
		seen := map[string]bool{}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		for _, item := range input.Recipients {
			email, ok := cleanInviteAddress(item.Email)
			if !ok {
				http.Error(w, "Indirizzo email non valido: "+strings.TrimSpace(item.Email), http.StatusBadRequest)
				return
			}
			if seen[email] {
				continue
			}
			seen[email] = true
			recipient, existing := known[email]
			if !existing && !emailDomainExists(ctx, email) {
				http.Error(w, "Il dominio dell’indirizzo non esiste: "+email, http.StatusBadRequest)
				return
			}
			recipient.Email, recipient.Lang = email, cleanInviteLang(item.Lang)
			settings.Recipients = append(settings.Recipients, recipient)
		}
		settings.schedule(time.Now())
		if err := os.MkdirAll(filepath.Dir(inviteSettingsPath(root)), 0700); err != nil || writePrivateJSON(inviteSettingsPath(root), settings) != nil {
			http.Error(w, "Impossibile salvare le impostazioni.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/invite/send", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var input struct{ Email, Lang string }
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Richiesta non valida.", http.StatusBadRequest)
			return
		}
		email, ok := cleanInviteAddress(input.Email)
		if !ok {
			http.Error(w, "Indirizzo email non valido.", http.StatusBadRequest)
			return
		}
		if !emailDomainExists(r.Context(), email) {
			http.Error(w, "Il dominio dell’indirizzo non esiste.", http.StatusBadRequest)
			return
		}
		mailer := currentMailer(root)
		if mailer == nil {
			http.Error(w, "Configura prima il server di posta (Sistema › Server di posta).", http.StatusConflict)
			return
		}
		inviteLock.Lock()
		defer inviteLock.Unlock()
		now := time.Now()
		if inviteSentToday(root, now) >= inviteDailyLimit {
			http.Error(w, fmt.Sprintf("Raggiunto il limite di %d inviti in 24 ore.", inviteDailyLimit), http.StatusTooManyRequests)
			return
		}
		for _, entry := range readInviteLog(root) {
			if entry.Email == email && now.Sub(entry.At) < 24*time.Hour && strings.HasPrefix(entry.Status, "Inviato") {
				http.Error(w, "Hai già scritto a questo indirizzo nelle ultime 24 ore.", http.StatusConflict)
				return
			}
		}
		lang := cleanInviteLang(input.Lang)
		entry := inviteLogEntry{Email: email, Lang: lang, At: now, Status: "Inviato"}
		if err := mailer.sendContent(email, inviteMail(lang, readInviteNode(root))); err != nil {
			entry.Status = "Non inviato: " + err.Error()
			appendInviteLog(root, entry)
			http.Error(w, "Invio non riuscito: "+err.Error(), http.StatusBadGateway)
			return
		}
		appendInviteLog(root, entry)
		w.WriteHeader(http.StatusNoContent)
	})
}
