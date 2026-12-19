package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)

type contactInput struct {
	partnerDetails
	Kind    string
	Message string
	// Software è il programma del nodo di chi chiede il collegamento (dxspider, cc, ar, other): serve al sysop per sapere cosa configurare.
	Software string `json:",omitempty"`
	Country  string `json:",omitempty"`
	// RemotePassword è la password che il nodo del richiedente chiede per collegarsi a lui. Non si salva nell'elenco delle richieste.
	RemotePassword string `json:",omitempty"`
}

// contactRetention è per quanto si conservano le richieste ricevute dal modulo di contatto.
const contactRetention = 180 * 24 * time.Hour

type contactRequest struct {
	contactInput
	ID         string
	ReceivedAt time.Time
	MailStatus string
	Auto       bool   `json:",omitempty"`
	AutoSkip   string `json:",omitempty"` // perché la configurazione automatica non è partita
	Direction  string `json:",omitempty"` // chi chiama chi, in parole: la password del nodo remoto non si conserva, quindi si scrive alla ricezione
	Handled    bool   `json:",omitempty"` // il sysop l'ha evasa (segnata a mano)
}

// contactReply è la risposta al modulo: se la configurazione automatica è partita contiene la scheda di collegamento.
type contactReply struct {
	Auto      bool
	Existing  bool   `json:",omitempty"` // il nodo è già registrato: nessuna richiesta creata
	Connected bool   `json:",omitempty"` // ... e si è già collegato almeno una volta
	Node      string `json:",omitempty"` // nominativo del nostro nodo
	Host      string `json:",omitempty"`
	Port      int    `json:",omitempty"`
	Call      string `json:",omitempty"` // accesso (login) di chi compila
	Password  string `json:",omitempty"`
}

func contactReplyFor(configPath, call, password string) contactReply {
	reply := contactReply{Auto: true, Call: call, Password: password}
	var node nodeConfig
	if data, err := os.ReadFile(configPath); err == nil && json.Unmarshal(data, &node) == nil {
		reply.Node, reply.Host, reply.Port = node.Node, node.AdvertisedHost, node.Port
	}
	return reply
}

func registerContacts(ctx context.Context, mux *http.ServeMux, root string, auth *sysopAuth) error {
	if auth == nil {
		return nil
	}
	path := filepath.Join(root, ".dxregia-contacts.json")
	config := filepath.Join(root, "local", "dxregia-node.json")
	mailer := func() *contactMailer { return currentMailer(root) }
	var requests []contactRequest
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &requests); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	var lock sync.Mutex
	// Le richieste contengono email e messaggi di estranei: si tengono per il tempo utile a rispondere, poi si cancellano.
	purge := func() {
		lock.Lock()
		defer lock.Unlock()
		kept := slices.DeleteFunc(slices.Clone(requests), func(item contactRequest) bool {
			// Anche quelle ancora «In coda»: restano in coda solo se la posta è stata tolta o le preferenze non si leggono, e i dati
			// di un estraneo non devono restare per sempre.
			return time.Since(item.ReceivedAt) > contactRetention
		})
		if len(kept) != len(requests) && saveContacts(path, kept) == nil {
			requests = kept
		}
	}
	purge()
	{
		go func() {
			timer := time.NewTicker(30 * time.Second)
			defer timer.Stop()
			for tick := 0; ; tick++ {
				select {
				case <-ctx.Done():
					return
				case <-timer.C:
					if tick%2880 == 2879 { // circa una volta al giorno
						purge()
					}
					// Ogni 5 minuti: le richieste di nodi che nel frattempo sono già partner si segnano da sole come evase.
					if tick%10 == 0 {
						lock.Lock()
						if settled, changed := settleRegisteredRequests(root, requests); changed && saveContacts(path, settled) == nil {
							requests = settled
						}
						lock.Unlock()
					}
					m := mailer()
					if m == nil {
						continue
					}
					lock.Lock()
					index := slices.IndexFunc(requests, func(item contactRequest) bool { return item.MailStatus == "In coda" })
					var item contactRequest
					if index >= 0 {
						item = requests[index]
					}
					lock.Unlock()
					if index < 0 {
						continue
					}
					prefs, err := readEmailPreferences(root)
					if err != nil {
						continue
					}
					status := m.notify(config, prefs, item)
					lock.Lock()
					// L'elenco può cambiare mentre l'email parte (ad esempio se il sysop elimina una richiesta).
					if at := slices.IndexFunc(requests, func(other contactRequest) bool { return other.ID == item.ID }); at >= 0 {
						requests[at].MailStatus = status
						if err := saveContacts(path, requests); err != nil {
							requests[at].MailStatus = "Esito email da verificare"
						}
					}
					lock.Unlock()
				}
			}
		}()
	}
	mux.HandleFunc("POST /api/contact", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return
		}
		var input contactInput
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || !input.valid() {
			http.Error(w, "Controlla indicativo, email, messaggio e, per il peering, host e porta.", http.StatusBadRequest)
			return
		}
		if !emailDomainExists(r.Context(), input.Email) {
			http.Error(w, "email-domain", http.StatusBadRequest)
			return
		}
		if input.Kind == "partner" {
			input.Call = nodeCallFromName(input.Call, input.Name)
			if !hasNodeSuffix(input.Call) {
				// Senza suffisso è l'indicativo dell'utente, non quello del nodo: la richiesta sarebbe inutilizzabile.
				http.Error(w, "Scrivi l'indicativo completo del nodo con il suffisso, ad esempio VE9SC-1.", http.StatusBadRequest)
				return
			}
		}
		remotePassword := input.RemotePassword
		input.RemotePassword = ""
		lock.Lock()
		defer lock.Unlock()
		now := time.Now().UTC()
		// Nodo già registrato: gli si dice subito, senza creare una richiesta, senza email al sysop e senza altro traffico.
		// Se non si è mai collegato, le istruzioni esistenti ripartono verso l'indirizzo registrato (una volta al giorno).
		if input.Kind == "partner" {
			// Una richiesta doppia mentre la prima è ancora in coda non deve sovrascriverla: la password mostrata alla prima
			// persona smetterebbe di valere. Si tratta come «già registrato».
			if _, queued := os.Stat(filepath.Join(root, "local_data", "dxregia-partners", strings.ToUpper(strings.TrimSpace(input.Call))+".auto.json")); queued == nil {
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(contactReply{Existing: true})
				return
			}
			if entry, registered := registeredPartner(root, input.Call); registered {
				if entry.FirstConnectedAt == nil && mailer() != nil {
					resendToRegisteredPartner(root, input.Call, now)
				}
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(contactReply{Existing: true, Connected: entry.FirstConnectedAt != nil})
				return
			}
		}
		today := 0
		for _, item := range requests {
			if now.Sub(item.ReceivedAt) < 24*time.Hour {
				today++
			}
		}
		if len(requests) >= 1000 || today >= 40 {
			http.Error(w, "Il modulo ha raggiunto il limite di invii. Riprova più tardi.", http.StatusTooManyRequests)
			return
		}
		id, err := randomToken()
		if err != nil {
			http.Error(w, "Richiesta non registrata.", http.StatusInternalServerError)
			return
		}
		item := contactRequest{contactInput: input, ID: id, ReceivedAt: now, MailStatus: "SMTP non configurato"}
		if input.Kind == "partner" {
			asked := input
			asked.RemotePassword = remotePassword
			item.Direction = partnerDirection(asked)
		}
		reply := contactReply{}
		if mailer() != nil {
			item.MailStatus = "In coda"
			if input.Kind == "partner" && !autoPartnerAvailable(root, input.Call, now) {
				// Nodo già registrato (password dimenticata o richiesta doppia): non si cambia nulla e non si mostra niente; se è il
				// caso, le istruzioni già esistenti ripartono solo verso l'indirizzo registrato, una volta al giorno.
				resendToRegisteredPartner(root, input.Call, now)
			}
			if input.Kind == "partner" {
				item.AutoSkip = autoPartnerSkipReason(root, input.Call, now)
			}
			if input.Kind == "partner" && item.AutoSkip == "" {
				// La password per collegarsi a noi la crea il server e la vede subito chi compila: con la sua scheda di configurazione.
				if password, err := randomToken(); err == nil && queueAutoPartnerFull(root, input.partnerDetails, remotePassword, password, input.Software) == nil {
					item.Auto = true
					reply = contactReplyFor(config, input.Call, password)
				}
			}
		}
		if err := saveContacts(path, append(requests, item)); err != nil {
			http.Error(w, "Richiesta non registrata. Riprova.", http.StatusInternalServerError)
			return
		}
		requests = append(requests, item)
		go notifyTelegramRequest(root, item)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(reply)
	})
	// Controllo mentre si compila il modulo: dice solo se il nodo è già registrato (e si è già collegato), niente altro.
	// Limite globale contro chi prova indicativi a raffica.
	var checkLock sync.Mutex
	var checkWindow time.Time
	checkCount := 0
	mux.HandleFunc("GET /api/partner-check", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		call := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("call")))
		if len(call) > 12 || !hasNodeSuffix(call) {
			http.Error(w, "Indicativo non valido.", http.StatusBadRequest)
			return
		}
		checkLock.Lock()
		if time.Since(checkWindow) > time.Minute {
			checkWindow, checkCount = time.Now(), 0
		}
		checkCount++
		limited := checkCount > 60
		checkLock.Unlock()
		if limited {
			http.Error(w, "Troppi controlli. Riprova tra un minuto.", http.StatusTooManyRequests)
			return
		}
		reply := contactReply{}
		if entry, registered := registeredPartner(root, call); registered {
			reply = contactReply{Existing: true, Connected: entry.FirstConnectedAt != nil}
		} else if _, queued := os.Stat(filepath.Join(root, "local_data", "dxregia-partners", call+".auto.json")); queued == nil {
			reply = contactReply{Existing: true}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(reply)
	})
	mux.HandleFunc("DELETE /api/contact-requests/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		id := r.PathValue("id")
		lock.Lock()
		defer lock.Unlock()
		at := slices.IndexFunc(requests, func(item contactRequest) bool { return item.ID == id })
		if at < 0 {
			http.Error(w, "Richiesta non trovata.", http.StatusNotFound)
			return
		}
		remaining := slices.Concat(requests[:at:at], requests[at+1:])
		if err := saveContacts(path, remaining); err != nil {
			http.Error(w, "Impossibile eliminare la richiesta.", http.StatusInternalServerError)
			return
		}
		requests = remaining
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("PUT /api/contact-requests/{id}/handled", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		var input struct{ Handled bool }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&input) != nil {
			http.Error(w, "Richiesta non valida.", http.StatusBadRequest)
			return
		}
		id := r.PathValue("id")
		lock.Lock()
		defer lock.Unlock()
		at := slices.IndexFunc(requests, func(item contactRequest) bool { return item.ID == id })
		if at < 0 {
			http.Error(w, "Richiesta non trovata.", http.StatusNotFound)
			return
		}
		updated := slices.Clone(requests)
		updated[at].Handled = input.Handled
		if err := saveContacts(path, updated); err != nil {
			http.Error(w, "Impossibile salvare.", http.StatusInternalServerError)
			return
		}
		requests = updated
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/contact-requests", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		lock.Lock()
		defer lock.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(requests)
	})
	return nil
}

// noPartnerHost segna un partner che non ha indicato un indirizzo: ci chiama lui, noi non lo chiamiamo.
const noPartnerHost = "non-indicato.invalid"

func (c *contactInput) valid() bool {
	c.Lang = normalizeLang(c.Lang)
	c.Country = strings.ToUpper(strings.TrimSpace(c.Country))
	if c.Country != "" && !countryCode.MatchString(c.Country) {
		return false
	}
	c.Message = strings.TrimSpace(c.Message)
	if c.RemotePassword != "" && (c.Kind != "partner" || !peerPasswordPattern.MatchString(c.RemotePassword)) {
		return false
	}
	if len(c.Message) > 3000 || c.Kind != "message" && c.Kind != "partner" {
		return false
	}
	if c.Kind == "message" {
		if c.Message == "" {
			return false
		}
		c.Host, c.Port, c.Name = "", 0, ""
		test := c.partnerDetails
		test.Host, test.Port = "localhost", 1
		if !test.validate() || test.Email == "" {
			return false
		}
		c.Call, c.Contact, c.Email = test.Call, test.Contact, test.Email
		return true
	}
	// Host e porta sono facoltativi: senza, il partner si collega a noi e il nostro nodo non lo chiama mai. Un indirizzo segnaposto
	// .invalid non è raggiungibile (publicPartnerHost lo scarta), così non parte nessun tentativo di connessione in uscita.
	if strings.TrimSpace(c.Host) == "" && c.Port == 0 {
		c.Host, c.Port = noPartnerHost, 7300
		if c.RemotePassword != "" {
			return false
		}
	}
	c.Software = strings.ToLower(strings.TrimSpace(c.Software))
	if c.Software == "" {
		c.Software = "dxspider"
	}
	if c.Software != "dxspider" && c.Software != "cc" && c.Software != "ar" && c.Software != "other" {
		return false
	}
	return c.partnerDetails.validate() && c.Email != "" && c.Name != ""
}

func saveContacts(path string, requests []contactRequest) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".contact-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(requests)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// registeredPartner dice se il nodo è già tra i partner, e restituisce la sua scheda.
func registeredPartner(root, call string) (partner, bool) {
	var partners map[string]partner
	if data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json")); err != nil || json.Unmarshal(data, &partners) != nil {
		return partner{}, false
	}
	entry, ok := partners[strings.ToUpper(strings.TrimSpace(call))]
	return entry, ok
}

// settleRegisteredRequests segna come evase le richieste di collegamento ancora aperte il cui nodo è già tra i partner: non c'è
// più nulla da decidere (configurato in automatico, collegato a mano o doppione di un nodo già presente).
func settleRegisteredRequests(root string, requests []contactRequest) ([]contactRequest, bool) {
	var partners map[string]partner
	if data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json")); err != nil || json.Unmarshal(data, &partners) != nil {
		return requests, false
	}
	settled, changed := slices.Clone(requests), false
	for i := range settled {
		if settled[i].Kind != "partner" || settled[i].Handled {
			continue
		}
		// Le richieste vecchie hanno spesso l'indicativo senza SSID (PA4JJ) e il nodo nel nome (PA4JJ-3): stessa regola del modulo.
		if _, registered := partners[nodeCallFromName(settled[i].Call, settled[i].Name)]; registered {
			settled[i].Handled, changed = true, true
		}
	}
	return settled, changed
}

// emailDomainCheck dice se il dominio di un indirizzo email esiste (ha server di posta o almeno un indirizzo). Si sostituisce nei test.
var emailDomainCheck = func(ctx context.Context, domain string) (exists bool, known bool) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	if mx, err := net.DefaultResolver.LookupMX(ctx, domain); err == nil && len(mx) > 0 {
		return true, true
	}
	_, err := net.DefaultResolver.LookupHost(ctx, domain)
	if err == nil {
		return true, true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
		return false, true
	}
	return false, false
}

// emailDomainExists respinge solo un dominio che certamente non esiste (per esempio gmial.com scritto male nel modulo): se il DNS non
// risponde per un guasto nostro, l'email passa, perché non si deve bloccare una registrazione per un problema che non è di chi la fa.
func emailDomainExists(ctx context.Context, address string) bool {
	at := strings.LastIndex(address, "@")
	if at < 0 {
		return false
	}
	exists, known := emailDomainCheck(ctx, strings.TrimSuffix(address[at+1:], "."))
	return exists || !known
}
