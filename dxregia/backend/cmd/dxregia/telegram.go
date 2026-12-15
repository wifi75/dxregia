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
	"strings"
	"sync"
	"time"
	"unicode/utf8"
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
	// MuteRegistration: spegne l'avviso «nuova registrazione utente» (acceso di fabbrica, quindi si salva lo spegnimento).
	MuteRegistration bool
	// NotifyUpstream: avviso immediato quando EA3CV pubblica novità sul ramo mojo.
	NotifyUpstream bool
	// UsersEnabled: gli utenti registrati sul nodo possono collegare la propria chat (spento di default).
	UsersEnabled bool
	// BotName: nome pubblico del bot (senza @), per il collegamento nel portale.
	BotName string
	// UserCommands: comandi degli utenti spenti o con descrizione propria (assenti = attivi di fabbrica).
	UserCommands map[string]userCommandSetting
	// Watches: nominativi (o prefissi con *) di cui avvisare appena vengono spottati.
	Watches []string
	// Messaggi automatici: ogni rapporto con la sua ora e i suoi giorni.
	Reports []telegramReport
}

type telegramBuiltin struct{ Name, Description, Action string }

// Nome inglese → azione interna (italiana). I nomi italiani restano validi come alias.
var telegramBuiltinAlias = map[string]string{"help": "aiuto", "status": "stato", "partners": "partner", "news": "novita", "stats": "statistiche",
	"visits": "visite", "propagation": "propagazione", "expeditions": "spedizioni", "resources": "risorse", "alert": "allarme", "alerts": "allarmi", "remove": "rimuovi", "online": "collegati"}

var telegramBuiltins = []telegramBuiltin{
	{"help", "Elenco dei comandi disponibili", "aiuto"},
	{"status", "Stato del nodo e dei collegamenti", "stato"},
	{"partners", "Stato dei nodi partner", "partner"},
	{"online", "Chi è collegato: telnet e web, con bandiera e nominativo", "collegati"},
	{"spot", "Ultimi spot di un nominativo: /spot IU3WJQ", "spot"},
	{"news", "Novità del ramo mojo di EA3CV", "novita"},
	{"stats", "Spot delle ultime 24 ore", "statistiche"},
	{"visits", "Visite al portale e Stati", "visite"},
	{"propagation", "Indici solari e condizioni HF", "propagazione"},
	{"expeditions", "Spedizioni DX annunciate", "spedizioni"},
	{"backup", "Ultimo backup e spazio su disco", "backup"},
	{"resources", "Disco e memoria del server", "risorse"},
	{"alert", "Avvisami quando un nominativo viene spottato: /alert IU3WJQ", "allarme"},
	{"alerts", "Elenco dei nominativi seguiti", "allarmi"},
	{"remove", "Smetti di seguire un nominativo: /remove IU3WJQ", "rimuovi"},
}

var (
	telegramTokenPattern = regexp.MustCompile(`^\d{6,12}:[A-Za-z0-9_-]{30,50}$`)
	telegramBotName      = regexp.MustCompile(`(?i)^[a-z][a-z0-9_]{1,28}bot$`)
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
		if item.Name == name || item.Action == name {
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
	if err := validateWatches(c.Watches); err != nil {
		return err
	}
	if err := validateUserCommands(c.UserCommands); err != nil {
		return err
	}
	if c.BotName != "" && !telegramBotName.MatchString(c.BotName) {
		return errors.New("Il nome del bot ha 5-32 caratteri (lettere, numeri, trattino basso) e finisce con «bot».")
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
	payload := map[string]any{"chat_id": chat}
	if strings.HasPrefix(text, richMark) {
		text = strings.TrimPrefix(text, richMark)
		payload["parse_mode"] = "HTML"
		payload["link_preview_options"] = map[string]any{"is_disabled": true}
	}
	if len(text) > 3900 {
		text = text[:3900]
	}
	payload["text"] = text
	_, err := telegramCall(ctx, token, "sendMessage", payload)
	return err
}

type telegramUpdate struct {
	UpdateID int64 `json:"update_id"`
	Message  *struct {
		Text string `json:"text"`
		From struct {
			LanguageCode string `json:"language_code"`
		} `json:"from"`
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
	if internal, ok := telegramBuiltinAlias[name]; ok {
		action = internal
	}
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
	case "collegati":
		return telegramOnline(root)
	case "spot":
		if len(fields) < 2 {
			return telegramSpotsOf(root, "", time.Now())
		}
		return telegramSpotsOf(root, fields[1], time.Now())
	case "allarme", "allarmi", "rimuovi":
		value := ""
		if len(fields) > 1 {
			value = fields[1]
		}
		return telegramWatchEdit(root, action, value)
	case "novita":
		text, _ := telegramUpstream(context.Background(), root, true)
		return text
	case "statistiche", "visite", "propagazione", "spedizioni", "backup", "risorse":
		text, _ := telegramReportText(context.Background(), root, action)
		return text
	case "text":
		return reply
	}
	return "Comando sconosciuto. Scrivi /help per l'elenco."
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
	var lastToken, lastProblem, menuKey string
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
		if cfg.Token != lastToken || menuKey != telegramMenuKey(cfg) {
			if cfg.Token != lastToken {
				offset = 0
			}
			lastToken, menuKey = cfg.Token, telegramMenuKey(cfg)
			telegramSetMenus(ctx, cfg)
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
				if cfg.UsersEnabled && update.Message.Chat.Type == "private" {
					if answer := telegramUserAnswer(root, update.Message.Chat.ID, update.Message.Text, update.Message.From.LanguageCode); answer != "" {
						if err := telegramSend(ctx, cfg.Token, update.Message.Chat.ID, answer); err != nil {
							log.Printf("Telegram: risposta non inviata: %v", err)
						}
					}
					continue
				}
				log.Printf("Telegram: messaggio ignorato da una chat non autorizzata")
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
	Enabled                                              bool
	TokenSet                                             bool
	TokenEnd                                             string
	ChatIDs                                              []int64
	Commands                                             []telegramCommand
	Builtins                                             []telegramBuiltin
	Actions                                              map[string]string
	NotifyDown, NotifyBack, NotifyRequest, NotifySummary bool
	Reports                                              []telegramReport
	ReportKinds                                          []telegramKind
	NotifyUpstream                                       bool
	MuteRegistration                                     bool
	Watches                                              []string
	UsersEnabled                                         bool
	BotName                                              string
	UserCommands                                         map[string]userCommandSetting
	UserCommandList                                      []userCommandView
	Users                                                []telegramUserView
}

type telegramUserView struct {
	Call     string
	LinkedAt time.Time
	Watches  int
}

func registerTelegram(ctx context.Context, mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	go runTelegramBot(ctx, root)
	go runTelegramReports(ctx, root)
	go runTelegramWatches(ctx, root)
	go runTelegramUserDigests(ctx, root)
	go runUpstreamWatch(ctx, root)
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
			NotifyDown: cfg.NotifyDown, NotifyBack: cfg.NotifyBack, NotifyRequest: cfg.NotifyRequest, NotifySummary: cfg.NotifySummary, MuteRegistration: cfg.MuteRegistration, Reports: cfg.Reports, ReportKinds: telegramReportKinds, NotifyUpstream: cfg.NotifyUpstream, Watches: cfg.Watches, UsersEnabled: cfg.UsersEnabled, BotName: cfg.BotName, UserCommands: cfg.UserCommands, UserCommandList: userCommandViews(), Users: []telegramUserView{}}
		for _, user := range readTelegramUsers(root) {
			view.Users = append(view.Users, telegramUserView{user.Call, user.LinkedAt, len(user.Watches)})
		}
		if view.Watches == nil {
			view.Watches = []string{}
		}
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
		for i := range next.Watches {
			next.Watches[i] = normalizeWatch(next.Watches[i])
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
	// Annuncio del sysop a tutti gli utenti con la chat collegata: senza Confirm risponde solo con il numero dei destinatari.
	mux.HandleFunc("POST /api/telegram/announce", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		var input struct {
			Text    string
			Confirm bool
		}
		if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&input) != nil {
			http.Error(w, "Richiesta non valida.", http.StatusBadRequest)
			return
		}
		text := strings.TrimSpace(input.Text)
		if text == "" || utf8.RuneCountInString(text) > 1000 {
			http.Error(w, "Scrivi un testo di al massimo 1000 caratteri.", http.StatusBadRequest)
			return
		}
		cfg, err := readTelegramConfig(root)
		if err != nil || !cfg.Enabled || !cfg.UsersEnabled || cfg.Token == "" {
			http.Error(w, "Attiva il bot e il collegamento degli utenti.", http.StatusBadRequest)
			return
		}
		users := readTelegramUsers(root)
		if input.Confirm && len(users) > 0 {
			announceLock.Lock()
			tooSoon := time.Since(lastAnnounce) < time.Minute
			if !tooSoon {
				lastAnnounce = time.Now()
			}
			announceLock.Unlock()
			if tooSoon {
				http.Error(w, "Hai appena inviato un annuncio: aspetta un minuto.", http.StatusTooManyRequests)
				return
			}
			go func() {
				message := "📢 " + text + "\n\n— " + nodeCallOf(root)
				for _, user := range users {
					ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					_ = telegramSend(ctx, cfg.Token, user.Chat, message)
					cancel()
					time.Sleep(80 * time.Millisecond) // ben sotto il limite di Telegram
				}
			}()
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"Recipients": len(users), "Sent": input.Confirm && len(users) > 0})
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
			if err := telegramSend(ctx, cfg.Token, chat, rich("✅ <b>DXRegia</b>"+esc(nodeSuffix(root))+" · prova riuscita", "", "Il bot è collegato: da questa chat puoi usare i comandi, scrivi /help.")); err != nil {
				http.Error(w, "Invio non riuscito: "+err.Error(), http.StatusBadGateway)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Pubblico: dice al portale se mostrare il collegamento al bot. Non rivela altro.
	mux.HandleFunc("GET /api/telegram/bot", func(w http.ResponseWriter, r *http.Request) {
		cfg, err := readTelegramConfig(root)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		name := ""
		if err == nil && cfg.Enabled && cfg.UsersEnabled && telegramBotName.MatchString(cfg.BotName) {
			name = cfg.BotName
		}
		json.NewEncoder(w).Encode(struct{ Name string }{name})
	})
	mux.HandleFunc("DELETE /api/telegram/users/{call}", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		if !telegramUnlinkCall(root, r.PathValue("call")) {
			http.Error(w, "Collegamento non trovato.", http.StatusNotFound)
			return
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
		if !telegramBroadcast(ctx, root, text) {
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
	if strings.HasPrefix(text, richMark) {
		emoji := map[string]string{"down": "🔴", "back": "🟢", "request": "📨", "summary": "📋", "registration": "🆕", "suggestion": "💡"}[kind]
		text = richMark + emoji + " " + strings.TrimPrefix(text, richMark)
	}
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
	case "registration":
		return !c.MuteRegistration
	case "suggestion":
		return true // chi scrive al sysop dal bot deve sempre arrivare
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
	body := cleanMailBody(content.Text)
	if len(body) > 1500 {
		body = body[:1500] + "…"
	}
	return rich("<b>"+esc(strings.TrimSpace(content.Subject))+"</b>", "", esc(body))
}

// telegramRule riconosce le righe di sole decorazioni (=====, -----) che stanno nelle email di testo e su Telegram sono rumore.
var telegramRule = regexp.MustCompile(`^[=\-_*~ ]{4,}$`)

// cleanMailBody toglie dal testo dell'email le righe decorative, la riga «Notifica automatica» e le righe vuote doppie.
func cleanMailBody(text string) string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, " \t")
		if telegramRule.MatchString(line) || strings.HasPrefix(strings.TrimSpace(line), "Notifica automatica di DXRegia") {
			continue
		}
		if line == "" && (len(out) == 0 || out[len(out)-1] == "") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// notifyTelegramRequest scrive su Telegram una nuova richiesta in modo che si capisca a colpo d'occhio chi è, cosa vuole
// (chi si collega a chi) e se serve il sysop o se il sistema ha già fatto tutto. Il testo esce nella lingua del sysop.
func notifyTelegramRequest(root string, request contactRequest) {
	_, _ = readEmailPreferences(root) // aggiorna la lingua delle notifiche
	tr := sysopTr
	if request.Kind != "partner" {
		lines := []string{"<b>" + tr("Messaggio dal portale") + "</b>", "", "🆔 " + tr("Da: <b>"+esc(request.Call)+"</b> · "+esc(request.Contact))}
		if request.Country != "" {
			lines = append(lines, "🌍 "+tr("Paese: "+esc(request.Country)))
		}
		if message := strings.TrimSpace(request.Message); message != "" {
			if len(message) > 500 {
				message = message[:500] + "…"
			}
			lines = append(lines, "", "💬 "+esc(message), "", "↩️ "+tr("Rispondi dall'email del sysop: la risposta arriva a chi ha scritto."))
		}
		telegramNotify(root, "request", rich(lines...))
		return
	}
	lines := []string{"<b>" + tr("Richiesta di collegamento: "+esc(request.Call)) + "</b>"}
	who := esc(request.Contact)
	if request.Country != "" {
		who += " · " + esc(request.Country)
	}
	lines = append(lines, "👤 "+who)
	node := esc(request.Name)
	if request.Software != "" {
		node += " · " + esc(tr(clusterKindName(request.Software)))
	}
	if request.Host != noPartnerHost && request.Host != "" {
		node += fmt.Sprintf(" · <code>%s:%d</code>", esc(request.Host), request.Port)
	}
	if strings.TrimSpace(node) != "" {
		lines = append(lines, "🖧 "+node)
	}
	direction := request.Direction
	if direction == "" {
		direction = partnerDirection(request.contactInput)
	}
	lines = append(lines, "", "🔀 "+esc(tr(direction)))
	switch {
	case request.Auto:
		lines = append(lines, "", "✅ "+tr("Configurato in automatico: non devi fare niente. Ti avviso quando si collega."))
	case request.AutoSkip != "":
		lines = append(lines, "", "⚠️ "+tr("Non automatica: "+esc(request.AutoSkip)+". Decidi tu in Rete → Richieste ricevute."))
	default:
		lines = append(lines, "", "⚠️ "+tr("Da gestire in Rete → Richieste ricevute."))
	}
	if message := strings.TrimSpace(request.Message); message != "" {
		if len(message) > 500 {
			message = message[:500] + "…"
		}
		lines = append(lines, "", "💬 "+esc(message))
	}
	telegramNotify(root, "request", rich(lines...))
}

// clusterKindName è il nome leggibile del sistema scelto da chi si registra o chiede il collegamento.
func clusterKindName(kind string) string {
	switch kind {
	case "dxspider":
		return "DXSpider"
	case "cc":
		return "CC Cluster"
	case "ar":
		return "AR-Cluster"
	case "logger":
		return "logger / Telnet"
	}
	return "altro"
}

// notifyTelegramRegistration avvisa il sysop che una persona si è registrata come utente del nodo (senza email né password).
func notifyTelegramRegistration(root string, item registration) {
	_, _ = readEmailPreferences(root) // aggiorna la lingua delle notifiche
	tr := sysopTr
	languages := map[string]string{"it": "italiano", "en": "inglese", "es": "spagnolo", "de": "tedesco", "fr": "francese", "pt": "portoghese"}
	language := languages[item.Lang]
	if language == "" {
		language = item.Lang
	}
	lines := []string{"<b>" + tr("Nuovo utente registrato dal web") + "</b>", "",
		tr("Una persona si è iscritta ed ha confermato l'email: da ora può collegarsi al nodo e inviare spot. Non devi fare nulla. Non è un partner: i nodi partner arrivano come «richiesta di collegamento»."), "",
		"🆔 " + tr("Indicativo: <b>"+esc(item.Call)+"</b>")}
	if item.Name != "" {
		lines = append(lines, "👤 "+tr("Nome: "+esc(item.Name)), "📍 "+tr("Località: "+esc(item.QTH)+" ("+esc(item.Locator)+")"))
	}
	lines = append(lines, "⚙️ "+tr("Programma che usa: "+esc(tr(clusterKindName(item.Cluster)))), "🌐 "+tr("Lingua: "+esc(tr(language))), "", tr("Elenco: pannello sysop → Utenti → Utenti registrati."))
	telegramNotify(root, "registration", rich(lines...))
}

var (
	announceLock sync.Mutex
	lastAnnounce time.Time
)
