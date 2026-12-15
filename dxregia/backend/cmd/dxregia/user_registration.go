package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/big"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// Registrazione degli utenti dal portale. Chi vuole inviare spot indica nominativo, email e dati personali;
// riceve un'email con un link e, solo cliccandolo, il nominativo viene registrato in DXSpider in automatico, senza
// attendere il sysop. La password la sceglie il sistema (non la persona): si genera alla conferma, si salva solo come
// hash bcrypt, si mostra una volta nella pagina e si spedisce per email. Il collegamento Telnet chiede poi la password.

const (
	registrationTTL      = 24 * time.Hour
	registrationsPerDay  = 40
	registrationsPerCall = 3
	registrationMax      = 5000
)

var (
	userCall     = regexp.MustCompile(`^[0-9]?[A-Z]{1,2}[0-9]{1,5}[A-Z]{1,8}$`)
	userPassword = regexp.MustCompile(`^[\x21-\x7e]{8,72}$`)
)

type registerSettings struct {
	Enabled   bool
	PublicURL string
	// UnusedDays: giorni dalla registrazione entro cui ci si deve collegare almeno una volta, poi la registrazione si elimina da sola.
	UnusedDays int `json:",omitempty"`
}

// unusedDays è il valore in uso: 2 giorni se il sysop non ha scelto altro.
func (s registerSettings) unusedDays() int {
	if s.UnusedDays < 1 || s.UnusedDays > 30 {
		return 2
	}
	return s.UnusedDays
}

func registerSettingsPath(root string) string {
	return filepath.Join(root, "local", "dxregia-register.json")
}

func readRegisterSettings(root string) registerSettings {
	var settings registerSettings
	if data, err := os.ReadFile(registerSettingsPath(root)); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	if _, ok := cleanPublicURL(settings.PublicURL); !ok {
		settings.Enabled = false
	}
	return settings
}

// cleanPublicURL accetta solo l'indirizzo del sito (schema e host): è la base dei link nelle email.
func cleanPublicURL(raw string) (string, bool) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.User != nil {
		return "", false
	}
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && (parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1")) {
		return "", false
	}
	return parsed.Scheme + "://" + parsed.Host, true
}

// passwordAlphabet non contiene caratteri che si confondono (0/O, 1/l/I): la password si legge e si digita senza errori.
const passwordAlphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func newUserPassword() (string, error) {
	const length = 14
	out := make([]byte, length)
	limit := big.NewInt(int64(len(passwordAlphabet)))
	for i := range out {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		out[i] = passwordAlphabet[n.Int64()]
	}
	return string(out), nil
}

// validClusterKind: i tipi di sistema tra cui sceglie chi si registra.
func validClusterKind(kind string) bool {
	switch kind {
	case "logger", "dxspider", "cc", "ar":
		return true
	}
	return false
}

// advertisedConnection è l'indirizzo e la porta Telnet del nodo, se il sysop li ha impostati.
func advertisedConnection(root string) (string, int) {
	data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json"))
	var node nodeConfig
	if err == nil && json.Unmarshal(data, &node) == nil && node.validate() == nil && node.AdvertisedHost != "" {
		return node.AdvertisedHost, node.Port
	}
	return "", 0
}

type registrationProfile struct {
	Name, QTH, Locator string
}

func (p *registrationProfile) normalize() bool {
	p.Name, p.QTH = strings.TrimSpace(p.Name), strings.TrimSpace(p.QTH)
	p.Locator = strings.ToUpper(strings.TrimSpace(p.Locator))
	if *p == (registrationProfile{}) {
		return true // requests submitted by earlier versions lack profile fields
	}
	validText := func(value string) bool {
		return len(value) > 0 && len(value) <= 100 && !strings.ContainsAny(value, "^|{}") && strings.IndexFunc(value, unicode.IsControl) < 0
	}
	return validText(p.Name) && validText(p.QTH) && locator.MatchString(p.Locator)
}

type registration struct {
	registrationProfile
	Call        string
	Email       string
	Lang        string
	Hash        string `json:",omitempty"`
	TokenHash   string `json:",omitempty"`
	// Cluster è il tipo di sistema scelto da chi si registra (logger, dxspider, cc, ar): decide quale configurazione riceve.
	Cluster string `json:",omitempty"`
	RequestedAt time.Time
	ExpiresAt   time.Time
	ConfirmedAt *time.Time `json:",omitempty"`
	Status      string
	// AutoExpire: registrata con la regola «entro 2 giorni ti devi collegare»; Connected: si è collegata almeno una volta e non scade più.
	AutoExpire bool `json:",omitempty"`
	Connected  bool `json:",omitempty"`
	// Recupero dati: link a una nuova password (1 ora), spedito solo all'email registrata.
	ResetTokenHash string    `json:",omitempty"`
	ResetExpires   time.Time `json:",omitempty"`
	ResetAsked     time.Time `json:",omitempty"`
}

type registrationView struct {
	Call        string
	Email       string
	Lang        string
	Cluster     string `json:",omitempty"`
	Status      string
	RequestedAt time.Time
	ConfirmedAt *time.Time `json:",omitempty"`
	// Connected: si è collegato almeno una volta (non scade più). Deadline: entro quando deve collegarsi, se non l'ha ancora fatto.
	Connected bool       `json:",omitempty"`
	Deadline  *time.Time `json:",omitempty"`
}

const (
	regPending    = "Da confermare"
	regQueued     = "In attesa di Mojo"
	regDone       = "Registrato"
	regExpired    = "Scaduta"
	regRefused    = "Rifiutata"
	regRevokeWait = "Revoca in corso"
)

func tokenDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func saveRegistrations(path string, items map[string]registration) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".registrations-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(items)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func registrationQueueDir(root string) string {
	return filepath.Join(root, "local_data", "dxregia-users")
}

// registrationSender è chi spedisce le email di conferma. Nei test si sostituisce con uno che le raccoglie.
type registrationSender struct {
	send func(to, message string) error
	from string
}

var registrationMailer = func(root string) *registrationSender {
	m := currentMailer(root)
	if m == nil {
		return nil
	}
	return &registrationSender{send: m.send, from: m.from}
}

func settingsURL(root string) string { return readRegisterSettings(root).PublicURL }

func nodeCallOf(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json"))
	var node nodeConfig
	if err != nil || json.Unmarshal(data, &node) != nil || node.Node == "" {
		return "DXRegia"
	}
	return node.Node
}

// Chi si registra e non si collega mai entro i giorni impostati (predefinito 2) viene tolto in automatico.
// Chi si è collegato anche una sola volta non viene mai tolto da qui, qualunque problema abbia dopo.

// expireUnusedRegistrations segna chi si è collegato e revoca chi non l'ha fatto in tempo. Dice se ha cambiato qualcosa.
func expireUnusedRegistrations(root string, items map[string]registration, now time.Time, ttl time.Duration) bool {
	changed, loaded := false, false
	var callers []accessCaller
	for call, item := range items {
		if !item.AutoExpire || item.Connected || (item.Status != regDone && item.Status != regQueued) || item.ConfirmedAt == nil {
			continue
		}
		if !loaded {
			_, callers = buildAccess(readAccessLines(root, 4, now), 0, nil)
			loaded = true
		}
		used := false
		for _, caller := range callers {
			if strings.EqualFold(caller.Call, call) && caller.Last >= item.ConfirmedAt.Unix() {
				used = true
				break
			}
		}
		if used {
			item.Connected = true
			items[call] = item
			changed = true
			continue
		}
		if now.Sub(*item.ConfirmedAt) > ttl {
			dir := registrationQueueDir(root)
			if os.MkdirAll(dir, 0700) == nil && os.WriteFile(filepath.Join(dir, call+".revoke"), []byte("1"), 0600) == nil {
				delete(items, call)
				changed = true
			}
		}
	}
	return changed
}

// registrationRetention è per quanto si tengono email e dati di chi non ha mai completato la registrazione.
const registrationRetention = 30 * 24 * time.Hour

// expireRegistrations toglie le registrazioni mai completate dopo registrationRetention e dice se ne ha tolta qualcuna.
func expireRegistrations(items map[string]registration, now time.Time) bool {
	removed := false
	for call, item := range items {
		if item.Status != regDone && item.Status != regQueued && now.Sub(item.RequestedAt) > registrationRetention {
			delete(items, call)
			removed = true
		}
	}
	return removed
}

func registerUsers(mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	path := filepath.Join(root, ".dxregia-registrations.json")
	items := map[string]registration{}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &items)
	}
	var lock sync.Mutex
	save := func() {
		if err := saveRegistrations(path, items); err != nil {
			log.Printf("Save registrations: %v", err)
		}
	}
	// Email e dati di chi non ha mai completato la registrazione non servono: si cancellano dopo 30 giorni, all'avvio e poi
	// ogni giorno, perché il servizio può restare acceso per mesi.
	var sweep func()
	sweep = func() {
		lock.Lock()
		if expireRegistrations(items, time.Now()) {
			save()
		}
		lock.Unlock()
		time.AfterFunc(24*time.Hour, sweep)
	}
	sweep()
	var sweepUnused func()
	sweepUnused = func() {
		lock.Lock()
		if expireUnusedRegistrations(root, items, time.Now(), time.Duration(readRegisterSettings(root).unusedDays())*24*time.Hour) {
			save()
		}
		lock.Unlock()
		time.AfterFunc(time.Hour, sweepUnused)
	}
	sweepUnused()
	decode := func(w http.ResponseWriter, r *http.Request, into any) bool {
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return false
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if decoder.Decode(into) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Richiesta non valida.", http.StatusBadRequest)
			return false
		}
		return true
	}
	reply := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(value)
	}

	// Stato pubblico: serve al portale per mostrare o nascondere il pulsante «Registrati».
	mux.HandleFunc("GET /api/register/status", func(w http.ResponseWriter, r *http.Request) {
		settings := readRegisterSettings(root)
		status := struct {
			Enabled bool
			Host    string `json:",omitempty"`
			Port    int    `json:",omitempty"`
			Node    string `json:",omitempty"` // indicativo pubblico del nodo: il modulo dei partner lo scrive nei testi
		}{Enabled: settings.Enabled && registrationMailer(root) != nil}
		var node nodeConfig
		if data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json")); err == nil && json.Unmarshal(data, &node) == nil {
			status.Node = node.Node
		}
		if status.Enabled {
			status.Host, status.Port = advertisedConnection(root)
		}
		reply(w, status)
	})

	mux.HandleFunc("POST /api/register", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			registrationProfile
			Call, Email, Password, Lang, Website, Cluster string // Password si accetta e si ignora: le pagine già aperte la inviano ancora
		}
		if !decode(w, r, &input) {
			return
		}
		settings := readRegisterSettings(root)
		mailer := registrationMailer(root)
		if !settings.Enabled || mailer == nil {
			http.Error(w, "La registrazione non è disponibile.", http.StatusServiceUnavailable)
			return
		}
		if input.Website != "" { // campo trappola per i programmi automatici
			w.WriteHeader(http.StatusAccepted)
			return
		}
		call := strings.ToUpper(strings.TrimSpace(input.Call))
		email := strings.TrimSpace(input.Email)
		address, err := mail.ParseAddress(email)
		if !userCall.MatchString(call) || len(call) > 10 || err != nil || address.Address != email || len(email) > 254 || !input.registrationProfile.normalize() {
			http.Error(w, "Controlla indicativo, email e dati personali.", http.StatusBadRequest)
			return
		}
		cluster := strings.ToLower(strings.TrimSpace(input.Cluster))
		if cluster == "" {
			cluster = "logger"
		}
		if !validClusterKind(cluster) {
			http.Error(w, "Tipo di cluster non valido.", http.StatusBadRequest)
			return
		}
		lang := normalizeLang(input.Lang)
		if lang == "" {
			lang = "en"
		}
		token, err := randomToken()
		if err != nil {
			http.Error(w, "Richiesta non registrata.", http.StatusInternalServerError)
			return
		}
		lock.Lock()
		defer lock.Unlock()
		now := time.Now().UTC()
		recent, sameCall := 0, 0
		for _, item := range items {
			if now.Sub(item.RequestedAt) < 24*time.Hour {
				recent++
				if item.Call == call || strings.EqualFold(item.Email, email) {
					sameCall++
				}
			}
		}
		if existing, ok := items[call]; ok && existing.Status == regDone {
			http.Error(w, "Questo indicativo è già registrato.", http.StatusConflict)
			return
		}
		if len(items) >= registrationMax || recent >= registrationsPerDay || sameCall >= registrationsPerCall {
			http.Error(w, "Troppe richieste. Riprova più tardi.", http.StatusTooManyRequests)
			return
		}
		item := registration{registrationProfile: input.registrationProfile, Call: call, Email: email, Lang: lang, Cluster: cluster, TokenHash: tokenDigest(token),
			RequestedAt: now, ExpiresAt: now.Add(registrationTTL), Status: regPending}
		content := mailRegistrationConfirm(lang, call, nodeCallOf(root), settings.PublicURL+"/registrazione/conferma?token="+token)
		if err := mailer.send(email, buildMessage(mailer.from, email, "", content)); err != nil {
			log.Printf("Registration mail to %s: %v", email, err)
			http.Error(w, "Non riesco a inviare l'email di conferma. Riprova più tardi.", http.StatusBadGateway)
			return
		}
		items[call] = item
		save()
		w.WriteHeader(http.StatusAccepted)
	})

	// Recupero dei dati di collegamento: serve solo il nominativo. La risposta e sempre la stessa, esista o no, cosi non si scopre chi e registrato;
	// il link va solo all'email gia registrata. La password non si rimanda (se ne conserva solo l'impronta): il link ne fa generare una nuova.
	mux.HandleFunc("POST /api/register/recover", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Call, Lang, Website string }
		if !decode(w, r, &input) {
			return
		}
		settings := readRegisterSettings(root)
		mailer := registrationMailer(root)
		if !settings.Enabled || mailer == nil {
			http.Error(w, "Il recupero non è disponibile.", http.StatusServiceUnavailable)
			return
		}
		call := strings.ToUpper(strings.TrimSpace(input.Call))
		if !userCall.MatchString(call) || len(call) > 10 {
			http.Error(w, "Controlla l'indicativo.", http.StatusBadRequest)
			return
		}
		if input.Website != "" {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		token, err := randomToken()
		if err != nil {
			http.Error(w, "Richiesta non registrata.", http.StatusInternalServerError)
			return
		}
		lock.Lock()
		now := time.Now().UTC()
		asked := 0
		for _, item := range items {
			if now.Sub(item.ResetAsked) < 24*time.Hour {
				asked++
			}
		}
		item, ok := items[call]
		if ok && (item.Status == regDone || item.Status == regQueued) && item.Email != "" && asked < 60 && now.Sub(item.ResetAsked) > 30*time.Minute {
			item.ResetTokenHash, item.ResetExpires, item.ResetAsked = tokenDigest(token), now.Add(time.Hour), now
			items[call] = item
			save()
			lang := normalizeLang(input.Lang)
			if item.Lang != "" {
				lang = item.Lang
			}
			content := mailRecoverConfirm(lang, call, nodeCallOf(root), settings.PublicURL+"/registrazione/conferma?token="+token)
			// L'invio avviene dopo la risposta: i tempi sono uguali per nominativi registrati e non.
			go func(to string) {
				if err := mailer.send(to, buildMessage(mailer.from, to, "", content)); err != nil {
					log.Printf("Recovery mail to %s: %v", to, err)
				}
			}(item.Email)
		}
		lock.Unlock()
		w.WriteHeader(http.StatusAccepted)
	})

	// Conferma del recupero: nuova password al posto della vecchia, mostrata una volta e spedita per email.
	recoverConfirm := func(w http.ResponseWriter, digest string) bool {
		lock.Lock()
		call := ""
		for c, item := range items {
			if item.ResetTokenHash != "" && subtle.ConstantTimeCompare([]byte(item.ResetTokenHash), []byte(digest)) == 1 {
				call = c
				break
			}
		}
		if call == "" {
			lock.Unlock()
			return false
		}
		found := items[call]
		found.ResetTokenHash = "" // il link vale una volta sola
		items[call] = found
		save()
		if time.Now().After(found.ResetExpires) {
			lock.Unlock()
			http.Error(w, "Il link è scaduto. Richiedine uno nuovo.", http.StatusGone)
			return true
		}
		plain, err := newUserPassword()
		var hash []byte
		if err == nil {
			hash, err = bcrypt.GenerateFromPassword([]byte(plain), 10)
		}
		dir := registrationQueueDir(root)
		if err == nil {
			if err = os.MkdirAll(dir, 0700); err == nil {
				_ = os.Remove(filepath.Join(dir, call+".result"))
				err = os.WriteFile(filepath.Join(dir, call+".reset"), hash, 0600)
			}
		}
		lock.Unlock()
		if err != nil {
			http.Error(w, "Operazione non completata. Riprova.", http.StatusInternalServerError)
			return true
		}
		result := ""
		for attempt := 0; attempt < 14 && result == ""; attempt++ {
			time.Sleep(time.Second)
			if data, err := os.ReadFile(filepath.Join(dir, call+".result")); err == nil {
				result = strings.TrimSpace(string(data))
			}
		}
		if result != "Registrato" {
			http.Error(w, "Non è stato possibile cambiare la password. Richiedi un nuovo link più tardi.", http.StatusBadGateway)
			return true
		}
		host, port := advertisedConnection(root)
		answer := map[string]any{"Call": call, "Result": result, "Password": plain, "Host": host, "Port": port, "Days": 0, "Cluster": found.Cluster, "Node": nodeCallOf(root), "Recovered": true}
		if mailer := registrationMailer(root); mailer != nil {
			content := mailRegistrationCredentials(found.Lang, call, nodeCallOf(root), host, port, plain, settingsURL(root), 0, found.Cluster)
			if err := mailer.send(found.Email, buildMessage(mailer.from, found.Email, "", content)); err != nil {
				log.Printf("Credentials mail to %s: %v", found.Email, err)
			}
		}
		reply(w, answer)
		return true
	}

	mux.HandleFunc("POST /api/register/confirm", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Token string }
		if !decode(w, r, &input) {
			return
		}
		if len(input.Token) != 48 {
			http.Error(w, "Link non valido.", http.StatusBadRequest)
			return
		}
		digest := tokenDigest(input.Token)
		if recoverConfirm(w, digest) {
			return
		}
		lock.Lock()
		var found *registration
		for call, item := range items {
			if item.TokenHash != "" && subtle.ConstantTimeCompare([]byte(item.TokenHash), []byte(digest)) == 1 {
				snapshot := item
				found = &snapshot
				_ = call
				break
			}
		}
		if found == nil {
			lock.Unlock()
			http.Error(w, "Link non valido o già usato.", http.StatusNotFound)
			return
		}
		if time.Now().After(found.ExpiresAt) {
			found.Status, found.TokenHash, found.Hash = regExpired, "", ""
			items[found.Call] = *found
			save()
			lock.Unlock()
			http.Error(w, "Il link è scaduto. Ripeti la registrazione.", http.StatusGone)
			return
		}
		// Password scelta dal sistema alla conferma. Le richieste vecchie, con la password scelta a mano, mantengono quella.
		plain := ""
		if found.Hash == "" {
			generated, err := newUserPassword()
			var hash []byte
			if err == nil {
				hash, err = bcrypt.GenerateFromPassword([]byte(generated), 10)
			}
			if err != nil {
				lock.Unlock()
				http.Error(w, "Registrazione non completata. Riprova.", http.StatusInternalServerError)
				return
			}
			plain, found.Hash = generated, string(hash)
		}
		dir := registrationQueueDir(root)
		if err := os.MkdirAll(dir, 0700); err == nil {
			_ = os.Remove(filepath.Join(dir, found.Call+".result"))
			path := filepath.Join(dir, found.Call+".register")
			if found.registrationProfile == (registrationProfile{}) {
				err = os.WriteFile(path, []byte(found.Hash), 0600)
			} else {
				err = writePrivateJSON(path, struct {
					Hash string
					registrationProfile
				}{found.Hash, found.registrationProfile})
			}
			if err != nil {
				lock.Unlock()
				http.Error(w, "Registrazione non completata. Riprova.", http.StatusInternalServerError)
				return
			}
		} else {
			lock.Unlock()
			http.Error(w, "Registrazione non completata. Riprova.", http.StatusInternalServerError)
			return
		}
		now := time.Now().UTC()
		found.Status, found.TokenHash, found.ConfirmedAt, found.AutoExpire = regQueued, "", &now, true
		items[found.Call] = *found
		save()
		lock.Unlock()
		// Mojo elabora la coda ogni pochi secondi: si attende l'esito per mostrarlo subito.
		result := ""
		for attempt := 0; attempt < 14 && result == ""; attempt++ {
			time.Sleep(time.Second)
			if data, err := os.ReadFile(filepath.Join(dir, found.Call+".result")); err == nil {
				result = strings.TrimSpace(string(data))
			}
		}
		lock.Lock()
		current := items[found.Call]
		switch result {
		case "Registrato":
			current.Status, current.Hash = regDone, ""
		case "":
		default:
			current.Status, current.Hash = regRefused, ""
		}
		items[found.Call] = current
		save()
		lock.Unlock()
		answer := map[string]any{"Call": found.Call, "Result": result}
		if result == "Registrato" {
			go notifyTelegramRegistration(root, *found)
			go notifyEmailRegistration(root, *found)
		}
		// Registrato (o ancora in coda): la password si mostra una sola volta e si spedisce per email con i dati di collegamento.
		if plain != "" && (result == "Registrato" || result == "") {
			host, port := advertisedConnection(root)
			answer["Password"], answer["Host"], answer["Port"], answer["Days"], answer["Cluster"], answer["Node"] = plain, host, port, readRegisterSettings(root).unusedDays(), found.Cluster, nodeCallOf(root)
			if mailer := registrationMailer(root); mailer != nil {
				content := mailRegistrationCredentials(found.Lang, found.Call, nodeCallOf(root), host, port, plain, settingsURL(root), readRegisterSettings(root).unusedDays(), found.Cluster)
				if err := mailer.send(found.Email, buildMessage(mailer.from, found.Email, "", content)); err != nil {
					log.Printf("Credentials mail to %s: %v", found.Email, err)
				}
			}
		}
		reply(w, answer)
	})

	// Area sysop: impostazioni, elenco e revoca.
	mux.HandleFunc("GET /api/register/settings", func(w http.ResponseWriter, r *http.Request) {
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		settings := readRegisterSettings(root)
		raw := settings
		if data, err := os.ReadFile(registerSettingsPath(root)); err == nil {
			_ = json.Unmarshal(data, &raw)
		}
		reply(w, map[string]any{"Enabled": raw.Enabled, "PublicURL": raw.PublicURL, "UnusedDays": raw.unusedDays(), "SMTP": registrationMailer(root) != nil})
	})
	mux.HandleFunc("PUT /api/register/settings", func(w http.ResponseWriter, r *http.Request) {
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		var input registerSettings
		if !decode(w, r, &input) {
			return
		}
		clean, ok := cleanPublicURL(input.PublicURL)
		if !ok {
			http.Error(w, "Indirizzo del sito non valido: usa https://esempio.it senza percorso.", http.StatusBadRequest)
			return
		}
		input.PublicURL = clean
		if input.UnusedDays < 1 || input.UnusedDays > 30 {
			input.UnusedDays = 2
		}
		encoded, _ := json.Marshal(input)
		if err := writeNodeFile(registerSettingsPath(root), encoded); err != nil {
			http.Error(w, "Impossibile salvare le impostazioni.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/registrations", func(w http.ResponseWriter, r *http.Request) {
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		lock.Lock()
		views := make([]registrationView, 0, len(items))
		for _, item := range items {
			if item.Status == regPending && time.Now().After(item.ExpiresAt) {
				item.Status = regExpired
			}
			view := registrationView{Call: item.Call, Email: item.Email, Lang: item.Lang, Cluster: item.Cluster, Status: item.Status,
				RequestedAt: item.RequestedAt, ConfirmedAt: item.ConfirmedAt, Connected: item.Connected}
			if item.AutoExpire && !item.Connected && item.ConfirmedAt != nil && (item.Status == regDone || item.Status == regQueued) {
				deadline := item.ConfirmedAt.Add(time.Duration(readRegisterSettings(root).unusedDays()) * 24 * time.Hour)
				view.Deadline = &deadline
			}
			views = append(views, view)
		}
		lock.Unlock()
		sort.Slice(views, func(i, j int) bool { return views[i].RequestedAt.After(views[j].RequestedAt) })
		reply(w, views)
	})
	mux.HandleFunc("DELETE /api/registrations/{call}", func(w http.ResponseWriter, r *http.Request) {
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		call := strings.ToUpper(r.PathValue("call"))
		if !userCall.MatchString(call) {
			http.Error(w, "Indicativo non valido.", http.StatusBadRequest)
			return
		}
		lock.Lock()
		defer lock.Unlock()
		item, ok := items[call]
		if !ok {
			http.Error(w, "Registrazione non trovata.", http.StatusNotFound)
			return
		}
		if item.Status == regDone || item.Status == regQueued {
			dir := registrationQueueDir(root)
			if err := os.MkdirAll(dir, 0700); err != nil || os.WriteFile(filepath.Join(dir, call+".revoke"), []byte("1"), 0600) != nil {
				http.Error(w, "Revoca non riuscita.", http.StatusInternalServerError)
				return
			}
		}
		delete(items, call)
		save()
		w.WriteHeader(http.StatusNoContent)
	})
}
