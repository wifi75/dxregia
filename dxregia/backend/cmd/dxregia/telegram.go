package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Telegram: un bot del sysop che invia avvisi e risponde a comandi. Il token resta in
// local_data (mai nel repository) e non viene mai restituito all'interfaccia.

type telegramCommand struct {
	Name        string
	Description string
	Action      string // text, stato, partner
	Text        string `json:",omitempty"`
}

type telegramConfig struct {
	Enabled  bool
	Token    string
	ChatIDs  []int64
	Commands []telegramCommand
	// Avvisi del nodo: si aggiungono a quelli per email, ciascuno col suo interruttore.
	NotifyDown, NotifyBack, NotifyRequest, NotifySummary bool
	// Messaggi automatici: ogni rapporto con la sua ora e i suoi giorni.
	Reports []telegramReport
}

type telegramBuiltin struct{ Name, Description, Action string }

var telegramBuiltins = []telegramBuiltin{
	{"aiuto", "Elenco dei comandi disponibili", "aiuto"},
	{"stato", "Stato del nodo e dei collegamenti", "stato"},
	{"partner", "Stato dei nodi partner", "partner"},
	{"spot", "Ultimi spot di un nominativo: /spot IU3WJQ", "spot"},
	{"novita", "Novità del ramo mojo di EA3CV", "novita"},
	{"statistiche", "Spot delle ultime 24 ore", "statistiche"},
	{"visite", "Visite al portale e Stati", "visite"},
	{"propagazione", "Indici solari e condizioni HF", "propagazione"},
	{"spedizioni", "Spedizioni DX annunciate", "spedizioni"},
	{"backup", "Ultimo backup e spazio su disco", "backup"},
	{"risorse", "Disco e memoria del server", "risorse"},
}

var (
	telegramTokenPattern = regexp.MustCompile(`^\d{6,12}:[A-Za-z0-9_-]{30,50}$`)
	telegramNamePattern  = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)
	telegramActions      = map[string]string{"text": "Risposta con un testo fisso", "stato": "Stato del nodo", "partner": "Stato dei nodi partner"}
)

func telegramConfigPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-telegram.json")
}

func readTelegramConfig(root string) (telegramConfig, error) {
	var cfg telegramConfig
	data, err := os.ReadFile(telegramConfigPath(root))
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &cfg)
	}
	return cfg, err
}

func isBuiltinTelegramName(name string) bool {
	for _, item := range telegramBuiltins {
		if item.Name == name {
			return true
		}
	}
	return false
}

func (c telegramConfig) validate() error {
	if c.Token != "" && !telegramTokenPattern.MatchString(c.Token) {
		return errors.New("Il token del bot non ha il formato di BotFather (numeri:lettere).")
	}
	if len(c.ChatIDs) > 5 {
		return errors.New("Puoi autorizzare al massimo 5 chat.")
	}
	for _, id := range c.ChatIDs {
		if id == 0 {
			return errors.New("Identificativo di chat non valido.")
		}
	}
	if err := validateReports(c.Reports); err != nil {
		return err
	}
	if len(c.Commands) > 30 {
		return errors.New("Puoi creare al massimo 30 comandi.")
	}
	seen := map[string]bool{}
	for _, command := range c.Commands {
		switch {
		case !telegramNamePattern.MatchString(command.Name):
			return errors.New("Il nome del comando usa solo minuscole, numeri e trattino basso (massimo 32).")
		case isBuiltinTelegramName(command.Name) || seen[command.Name]:
			return fmt.Errorf("Il comando /%s esiste già.", command.Name)
		case telegramActions[command.Action] == "":
			return errors.New("Azione del comando non riconosciuta.")
		case len(command.Description) > 100 || len(command.Text) > 1000:
			return errors.New("Descrizione o testo troppo lunghi.")
		case command.Action == "text" && strings.TrimSpace(command.Text) == "":
			return fmt.Errorf("Il comando /%s richiede un testo di risposta.", command.Name)
		}
		seen[command.Name] = true
	}
	return nil
}

var telegramHTTP = &http.Client{Timeout: 40 * time.Second}

type telegramReply struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

// telegramCall chiama l'API dei bot. Gli errori non contengono mai l'indirizzo, che include il token.
func telegramCall(ctx context.Context, token, method string, payload any) (json.RawMessage, error) {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("richiesta non valida")
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := telegramHTTP.Do(req)
	if err != nil {
		return nil, errors.New("Telegram non raggiungibile")
	}
	defer response.Body.Close()
	var reply telegramReply
	if json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&reply) != nil {
		return nil, errors.New("risposta di Telegram non valida")
	}
	if !reply.OK {
		if reply.Description == "" {
			reply.Description = "errore sconosciuto"
		}
		return nil, errors.New(reply.Description)
	}
	return reply.Result, nil
}

func telegramSend(ctx context.Context, token string, chat int64, text string) error {
	if len(text) > 4000 {
		text = text[:4000]
	}
	_, err := telegramCall(ctx, token, "sendMessage", map[string]any{"chat_id": chat, "text": text})
	return err
}

type telegramUpdate struct {
	UpdateID int64 `json:"update_id"`
	Message  *struct {
		Text string `json:"text"`
		Chat struct {
			ID        int64  `json:"id"`
			Type      string `json:"type"`
			Title     string `json:"title"`
			FirstName string `json:"first_name"`
			Username  string `json:"username"`
		} `json:"chat"`
	} `json:"message"`
}

func telegramUpdates(ctx context.Context, token string, offset int64, wait int) ([]telegramUpdate, error) {
	result, err := telegramCall(ctx, token, "getUpdates", map[string]any{"offset": offset, "timeout": wait, "allowed_updates": []string{"message"}})
	if err != nil {
		return nil, err
	}
	var updates []telegramUpdate
	if json.Unmarshal(result, &updates) != nil {
		return nil, errors.New("risposta di Telegram non valida")
	}
	return updates, nil
}

func telegramNodeCall(root string) string {
	var node nodeConfig
	if data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json")); err == nil {
		_ = json.Unmarshal(data, &node)
	}
	return node.Node
}

func telegramStatus(root string) string {
	snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
	if !snapshot.PartnerConnect {
		return "Stato Mojo non disponibile."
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
	return fmt.Sprintf("Nodo %s\nNodi partner collegati: %d\nUtenti collegati: %d", telegramNodeCall(root), nodes, users)
}

func telegramPartners(root string) string {
	var partners map[string]partner
	data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json"))
	if err != nil || json.Unmarshal(data, &partners) != nil || len(partners) == 0 {
		return "Nessun nodo partner configurato."
	}
	snapshot := readPresence(filepath.Join(root, "local_data", "dxregia-presence.json"))
	calls := make([]string, 0, len(partners))
	for call := range partners {
		calls = append(calls, call)
	}
	sort.Strings(calls)
	lines := make([]string, 0, len(calls))
	for _, call := range calls {
		lines = append(lines, call+": "+currentConnection(root, call, snapshot))
	}
	return strings.Join(lines, "\n")
}

func telegramHelp(cfg telegramConfig) string {
	lines := []string{"Comandi disponibili:"}
	for _, item := range telegramBuiltins {
		lines = append(lines, "/"+item.Name+" – "+item.Description)
	}
	for _, command := range cfg.Commands {
		description := command.Description
		if description == "" {
			description = telegramActions[command.Action]
		}
		lines = append(lines, "/"+command.Name+" – "+description)
	}
	return strings.Join(lines, "\n")
}

// telegramAnswer sceglie la risposta; chi non è autorizzato non riceve nulla.
func telegramAnswer(root string, cfg telegramConfig, text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "/") {
		return ""
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	if at := strings.Index(name, "@"); at >= 0 {
		name = name[:at]
	}
	action, reply := name, ""
	if name == "start" {
		action = "aiuto"
	}
	for _, command := range cfg.Commands {
		if command.Name == name {
			action, reply = command.Action, command.Text
		}
	}
	switch action {
	case "aiuto":
		return telegramHelp(cfg)
	case "stato":
		return telegramStatus(root)
	case "partner":
		return telegramPartners(root)
	case "spot":
		if len(fields) < 2 {
			return telegramSpotsOf(root, "", time.Now())
		}
		return telegramSpotsOf(root, fields[1], time.Now())
	case "novita":
		text, _ := telegramUpstream(context.Background(), root, true)
		return text
	case "statistiche", "visite", "propagazione", "spedizioni", "backup", "risorse":
		text, _ := telegramReportText(context.Background(), root, action)
		return text
	case "text":
		return reply
	}
	return "Comando sconosciuto. Scrivi /aiuto per l'elenco."
}

func authorizedChat(cfg telegramConfig, id int64) bool {
	for _, allowed := range cfg.ChatIDs {
		if allowed == id {
			return true
		}
	}
	return false
}

func runTelegramBot(ctx context.Context, root string) {
	var offset int64
	var lastToken, lastProblem string
	log.Printf("Telegram: ascolto dei comandi avviato")
	defer log.Printf("Telegram: ascolto dei comandi fermato")
	for ctx.Err() == nil {
		cfg, err := readTelegramConfig(root)
		if err != nil || !cfg.Enabled || cfg.Token == "" || len(cfg.ChatIDs) == 0 {
			offset, lastToken = 0, ""
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
			continue
		}
		if cfg.Token != lastToken {
			offset, lastToken = 0, cfg.Token
		}
		updates, err := telegramUpdates(ctx, cfg.Token, offset, 25)
		if err != nil {
			if err.Error() != lastProblem {
				lastProblem = err.Error()
				log.Printf("Telegram: lettura dei messaggi non riuscita: %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(15 * time.Second):
			}
			continue
		}
		lastProblem = ""
		for _, update := range updates {
			offset = update.UpdateID + 1
			if update.Message == nil {
				continue
			}
			if !authorizedChat(cfg, update.Message.Chat.ID) {
				log.Printf("Telegram: messaggio ignorato da una chat non autorizzata (%d)", update.Message.Chat.ID)
				continue
			}
			if answer := telegramAnswer(root, cfg, update.Message.Text); answer != "" {
				if err := telegramSend(ctx, cfg.Token, update.Message.Chat.ID, answer); err != nil {
					log.Printf("Telegram: risposta non inviata: %v", err)
				}
			}
		}
	}
}

type telegramView struct {
	Enabled  bool
	TokenSet bool
	TokenEnd string
	ChatIDs  []int64
	Commands []telegramCommand
	Builtins []telegramBuiltin
	Actions  map[string]string
	NotifyDown, NotifyBack, NotifyRequest, NotifySummary bool
	Reports     []telegramReport
	ReportKinds []telegramKind
}

func registerTelegram(ctx context.Context, mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	go runTelegramBot(ctx, root)
	go runTelegramReports(ctx, root)
	guard := func(w http.ResponseWriter, r *http.Request) bool {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return false
		}
		return true
	}
	mux.HandleFunc("GET /api/telegram", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		cfg, err := readTelegramConfig(root)
		if err != nil {
			http.Error(w, "Impossibile leggere la configurazione Telegram.", http.StatusInternalServerError)
			return
		}
		view := telegramView{Enabled: cfg.Enabled, TokenSet: cfg.Token != "", ChatIDs: cfg.ChatIDs, Commands: cfg.Commands, Builtins: telegramBuiltins, Actions: telegramActions,
			NotifyDown: cfg.NotifyDown, NotifyBack: cfg.NotifyBack, NotifyRequest: cfg.NotifyRequest, NotifySummary: cfg.NotifySummary, Reports: cfg.Reports, ReportKinds: telegramReportKinds}
		if view.Reports == nil {
			view.Reports = []telegramReport{}
		}
		if view.ChatIDs == nil {
			view.ChatIDs = []int64{}
		}
		if view.Commands == nil {
			view.Commands = []telegramCommand{}
		}
		if len(cfg.Token) >= 4 {
			view.TokenEnd = cfg.Token[len(cfg.Token)-4:]
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(view)
	})
	mux.HandleFunc("PUT /api/telegram", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return
		}
		var next telegramConfig
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&next) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Configurazione Telegram non valida.", http.StatusBadRequest)
			return
		}
		current, err := readTelegramConfig(root)
		if err != nil {
			http.Error(w, "Impossibile leggere la configurazione Telegram.", http.StatusInternalServerError)
			return
		}
		next.Token = strings.TrimSpace(next.Token)
		if next.Token == "" {
			next.Token = current.Token
		}
		for i := range next.Commands {
			next.Commands[i].Name = strings.ToLower(strings.TrimSpace(next.Commands[i].Name))
		}
		if err := next.validate(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if next.Enabled && (next.Token == "" || len(next.ChatIDs) == 0) {
			http.Error(w, "Per attivare il bot servono il token e almeno una chat autorizzata.", http.StatusBadRequest)
			return
		}
		if err := os.MkdirAll(filepath.Dir(telegramConfigPath(root)), 0700); err != nil || writePrivateJSON(telegramConfigPath(root), next) != nil {
			http.Error(w, "Impossibile salvare la configurazione Telegram.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/telegram/test", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		cfg, err := readTelegramConfig(root)
		if err != nil || cfg.Token == "" || len(cfg.ChatIDs) == 0 {
			http.Error(w, "Salva prima il token e una chat autorizzata.", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		for _, chat := range cfg.ChatIDs {
			if err := telegramSend(ctx, cfg.Token, chat, "DXRegia"+nodeSuffix(root)+": messaggio di prova riuscito."); err != nil {
				http.Error(w, "Invio non riuscito: "+err.Error(), http.StatusBadGateway)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Invia subito un rapporto alle chat autorizzate, per provarlo dal pannello.
	mux.HandleFunc("POST /api/telegram/report", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		kind := r.URL.Query().Get("kind")
		if !isReportKind(kind) {
			http.Error(w, "Rapporto non riconosciuto.", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
		defer cancel()
		text, _ := telegramReportText(ctx, root, kind)
		if kind == "novita" {
			text, _ = telegramUpstream(ctx, root, true)
		}
		if !telegramBroadcast(ctx, root, "DXRegia"+nodeSuffix(root)+" · "+kind+"\n"+text) {
			http.Error(w, "Invio non riuscito: salva prima il token e una chat autorizzata e attiva il bot.", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Cerca le chat che hanno scritto al bot: il sysop scrive «ciao» e prende l'identificativo qui.
	mux.HandleFunc("POST /api/telegram/chats", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		cfg, err := readTelegramConfig(root)
		if err != nil || cfg.Token == "" {
			http.Error(w, "Salva prima il token del bot.", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		updates, err := telegramUpdates(ctx, cfg.Token, 0, 0)
		if err != nil {
			http.Error(w, "Ricerca non riuscita: "+err.Error(), http.StatusBadGateway)
			return
		}
		type found struct {
			ID   int64
			Name string
		}
		seen := map[int64]bool{}
		list := []found{}
		for _, update := range updates {
			if update.Message == nil || seen[update.Message.Chat.ID] {
				continue
			}
			seen[update.Message.Chat.ID] = true
			chat := update.Message.Chat
			name := chat.Title
			if name == "" {
				name = strings.TrimSpace(chat.FirstName + " @" + chat.Username)
			}
			list = append(list, found{chat.ID, name})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})
}

func nodeSuffix(root string) string {
	if call := telegramNodeCall(root); call != "" {
		return " " + call
	}
	return ""
}

// telegramNotify invia un avviso alle chat autorizzate se il bot è attivo e l'avviso di quel tipo è acceso.
// Restituisce true solo se almeno una chat l'ha ricevuto. kind: down, back, request, summary.
func telegramNotify(root, kind, text string) bool {
	cfg, err := readTelegramConfig(root)
	if err != nil || !cfg.Enabled || cfg.Token == "" || len(cfg.ChatIDs) == 0 {
		return false
	}
	if !cfg.wants(kind) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	sent := false
	for _, chat := range cfg.ChatIDs {
		if err := telegramSend(ctx, cfg.Token, chat, text); err != nil {
			log.Printf("Telegram: avviso %s non inviato: %v", kind, err)
			continue
		}
		sent = true
	}
	return sent
}

func (c telegramConfig) wants(kind string) bool {
	switch kind {
	case "down":
		return c.NotifyDown
	case "back":
		return c.NotifyBack
	case "request":
		return c.NotifyRequest
	case "summary":
		return c.NotifySummary
	}
	return false
}

// telegramWants dice se un avviso di quel tipo andrebbe a Telegram (bot attivo e interruttore acceso).
func telegramWants(root, kind string) bool {
	cfg, err := readTelegramConfig(root)
	return err == nil && cfg.Enabled && cfg.Token != "" && len(cfg.ChatIDs) > 0 && cfg.wants(kind)
}

// telegramMailText ricava il testo dell'avviso dal contenuto già preparato per l'email.
func telegramMailText(content mailContent) string {
	text := strings.TrimSpace(content.Subject + "\n\n" + content.Text)
	if len(text) > 1500 {
		text = text[:1500] + "…"
	}
	return text
}

func notifyTelegramRequest(root string, request contactRequest) {
	kind := "Messaggio al sysop"
	if request.Kind == "partner" {
		kind = "Richiesta di collegamento tra nodi"
	}
	lines := []string{"DXRegia · nuova richiesta", kind, "Indicativo: " + request.Call, "Referente: " + request.Contact}
	if request.Country != "" {
		lines = append(lines, "Paese: "+request.Country)
	}
	if request.Kind == "partner" {
		lines = append(lines, fmt.Sprintf("Nodo: %s (%s:%d)", request.Name, request.Host, request.Port))
	}
	if message := strings.TrimSpace(request.Message); message != "" {
		if len(message) > 500 {
			message = message[:500] + "…"
		}
		lines = append(lines, "", message)
	}
	telegramNotify(root, "request", strings.Join(lines, "\n"))
}
