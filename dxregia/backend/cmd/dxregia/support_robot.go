package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"
)

// Robot di supporto ai partner: ogni giorno, agli orari scelti dal sysop (da 1 a 8), controlla i partner scollegati che noi
// dovremmo chiamare e ne diagnostica la causa (partner_diagnosis.go). È acceso di base e il sysop lo spegne dal pannello: scrive a persone esterne, ma con le regole di supportMailDue (mai due volte lo stesso problema in una settimana).

// supportMaxChecks è il numero massimo di controlli al giorno: oltre non serve (le email restano limitate dalle regole di supportMailDue).
const supportMaxChecks = 8

type supportRobotSettings struct {
	Enabled bool
	Hours   []int // orari UTC dei controlli giornalieri, 0-23, ordinati e senza doppioni (come backup e riepilogo giornaliero)
	Hour    *int  `json:",omitempty"` // vecchio formato con un solo orario: si legge e si converte in Hours, non si scrive più
}

// normalized converte il vecchio campo Hour, toglie i doppioni e ordina gli orari.
func (s supportRobotSettings) normalized() supportRobotSettings {
	if len(s.Hours) == 0 && s.Hour != nil {
		s.Hours = []int{*s.Hour}
	}
	s.Hour = nil
	seen := map[int]bool{}
	hours := make([]int, 0, len(s.Hours))
	for _, hour := range s.Hours {
		if !seen[hour] {
			seen[hour] = true
			hours = append(hours, hour)
		}
	}
	sort.Ints(hours)
	s.Hours = hours
	return s
}

func (s supportRobotSettings) valid() bool {
	if len(s.Hours) < 1 || len(s.Hours) > supportMaxChecks {
		return false
	}
	for _, hour := range s.Hours {
		if hour < 0 || hour > 23 {
			return false
		}
	}
	return true
}

type supportFinding struct {
	Code   string
	Detail string `json:",omitempty"`
	At     int64
}

// supportSent ricorda l'ultima email di problema mandata a un partner, per non ripeterla e per chiudere il giro quando torna in linea.
type supportSent struct {
	Code      string
	At        int64
	Reminders int  `json:",omitempty"` // richiami già mandati per questo stesso problema
	Resolved  bool `json:",omitempty"`
}

type supportRobotState struct {
	LastRun   string // data UTC dell'ultimo giro completato
	LastRunAt string `json:",omitempty"` // data e ora UTC dell'ultimo giro, per il pannello
	Day       string `json:",omitempty"` // giorno UTC a cui si riferisce Done
	Done      []int  `json:",omitempty"` // orari di oggi già serviti da un giro
	Findings  map[string]supportFinding
	Sent      map[string]supportSent `json:",omitempty"`
}

const (
	supportMinDown      = 6 * time.Hour      // un blocco di rete di chi funzionava prima può essere passeggero: si aspetta prima di scrivere
	supportOtherProblem = time.Hour          // se la causa cambia il robot riscrive subito (al controllo successivo), senza spam
	supportMaxReminders = 1                  // dopo la prima email, un solo richiamo: poi il robot smette e avvisa il sysop
	supportSameProblem  = 2 * 24 * time.Hour // se dopo due giorni lo stesso problema persiste, un richiamo (non prima: non si ripete la stessa email)
)

// supportTransient: le cause di rete che possono essere un guasto passeggero (porta chiusa, nessuna risposta, nodo che non parla).
func supportTransient(code string) bool {
	return code == diagRefused || code == diagTimeout || code == diagNoPrompt
}

// supportMailDue decide se a questo partner, per questo problema, si scrive oggi. Tutte le regole stanno qui, in un posto solo.
func supportMailDue(entry partner, health partnerHealth, sent supportSent, hasSent bool, code string, now time.Time) bool {
	if entry.Email == "" {
		return false
	}
	if _, ok := supportTextFor("it", code); !ok {
		return false
	}
	if health.Known && health.Up {
		return false
	}
	// Un errore di configurazione o di password si vede subito e non passa da solo: l'email parte al primo controllo, anche per chi
	// si è appena registrato. Aspettano solo i blocchi di rete di chi si era già collegato, che potrebbero essere un guasto passeggero.
	if entry.FirstConnectedAt != nil && supportTransient(code) && health.Known && now.Unix()-health.Since < int64(supportMinDown/time.Second) {
		return false
	}
	if hasSent {
		if sent.Code == code && sent.Reminders >= supportMaxReminders {
			return false
		}
		age := now.Sub(time.Unix(sent.At, 0))
		if age < supportOtherProblem || (sent.Code == code && age < supportSameProblem) {
			return false
		}
	}
	return true
}

// supportHealth è computeHealth con una correzione: ogni riavvio del servizio (anche un aggiornamento) azzera «da quando è giù»,
// e il robot non scriverebbe mai. Per l'email conta da quando il partner non si collega davvero: l'ultima volta che l'abbiamo visto
// collegato o, se non si è mai collegato, da quando è registrato.
func supportHealth(entry partner, events []healthEvent, call string, now time.Time) partnerHealth {
	health := computeHealth(events, call, now)
	if health.Known && !health.Up {
		if last := lastConnectedAt(events, call); last > 0 {
			health.Since = last
		} else if !entry.RegisteredAt.IsZero() {
			health.Since = entry.RegisteredAt.Unix()
		}
	}
	return health
}

// supportSender manda un messaggio a un indirizzo e lo archivia nello storico delle email ai partner.
type supportSender func(call, kind, to string, content mailContent) error

// supportOwnNode legge i dati del nostro nodo che servono a chi deve chiamarci.
func supportOwnNode(root string) (node nodeConfig, ok bool) {
	data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json"))
	if err != nil || json.Unmarshal(data, &node) != nil || node.validate() != nil {
		return nodeConfig{}, false
	}
	return node, true
}

func supportContextFor(entry partner, node nodeConfig) supportContext {
	return supportContext{Call: entry.Call, Node: node.Node, Name: entry.Contact, Host: entry.Host, Port: entry.Port, OurHost: node.AdvertisedHost, OurPort: node.Port}
}

func supportRobotSettingsPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-support-robot.json")
}
func supportRobotStatePath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-support-robot-state.json")
}

func readSupportRobotSettings(root string) supportRobotSettings {
	settings := supportRobotSettings{Enabled: true, Hours: []int{9}} // acceso di base: il sysop lo spegne dal pannello. Le 9:00 UTC sono le 10:00 in Italia d'inverno
	if data, err := os.ReadFile(supportRobotSettingsPath(root)); err == nil {
		var saved supportRobotSettings
		if json.Unmarshal(data, &saved) == nil {
			settings = saved.normalized()
		}
	}
	if !settings.valid() {
		settings.Hours = []int{9}
	}
	return settings
}

func readSupportRobotState(root string) supportRobotState {
	var state supportRobotState
	if data, err := os.ReadFile(supportRobotStatePath(root)); err == nil {
		_ = json.Unmarshal(data, &state)
	}
	return state
}

// servedToday dice se l'orario hour di oggi ha già avuto il suo giro. Lo stato scritto dalle versioni con un solo orario (senza Day)
// vale per tutti gli orari già passati quel giorno.
func (state supportRobotState) servedToday(today string, hour int) bool {
	if state.Day == "" {
		return state.LastRun == today
	}
	return state.Day == today && slices.Contains(state.Done, hour)
}

// due: il robot è acceso e c'è un orario scelto già passato che oggi (UTC) non ha ancora avuto il suo giro. Se il nodo era spento
// a quell'ora, il giro si fa appena riparte, una volta sola per tutti gli orari passati nel frattempo.
func (s supportRobotSettings) due(state supportRobotState, now time.Time) bool {
	now = now.UTC()
	if !s.Enabled {
		return false
	}
	today := now.Format("2006-01-02")
	for _, hour := range s.Hours {
		if now.Hour() >= hour && !state.servedToday(today, hour) {
			return true
		}
	}
	return false
}

// ourNetworkWorks evita di dare la colpa ai partner quando è il nostro nodo a non avere rete.
func ourNetworkWorks(ctx context.Context, probe diagnosisProbe) bool {
	// Molti server bloccano la 443 verso gli indirizzi dei DNS pubblici ma lasciano passare la 53 o la 80: basta che una prova riesca.
	for _, address := range []string{"1.1.1.1:443", "9.9.9.9:443", "8.8.8.8:443", "1.1.1.1:53", "9.9.9.9:53", "8.8.8.8:53", "1.1.1.1:80"} {
		if conn, err := probe.dial(ctx, address); err == nil {
			conn.Close()
			return true
		}
	}
	return false
}

// supportCandidates sono i partner che nessuno vede collegati e che il sysop non ha bloccato di proposito.
func supportCandidates(partners map[string]partner, snapshot presence) []string {
	connected := map[string]bool{}
	for _, channel := range snapshot.Channels {
		if channel.Kind == "node" {
			connected[channel.Call] = true
		}
	}
	var calls []string
	for call, entry := range partners {
		if _, locked := snapshot.LockedPartners[call]; locked || entry.Blocked || connected[call] ||
			!entry.partnerDetails.validate() || entry.Call != call || entry.Provisioning == lockedPartnerStatus {
			continue
		}
		calls = append(calls, call)
	}
	sortStrings(calls)
	return calls
}

func sortStrings(list []string) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j] < list[j-1]; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

// runSupportRobot fa un giro: diagnostica ogni partner scollegato e salva l'esito. Restituisce false se non ha potuto
// farlo (nostra rete assente): in quel caso non si segna come fatto e si riprova più tardi.
func runSupportRobot(ctx context.Context, root string, probe diagnosisProbe, partners map[string]partner, snapshot presence, now time.Time, send supportSender) bool {
	if !snapshot.PartnerConnect || !ourNetworkWorks(ctx, probe) {
		return false
	}
	previous := readSupportRobotState(root)
	today := now.UTC().Format("2006-01-02")
	var done []int
	for _, hour := range readSupportRobotSettings(root).Hours {
		if now.UTC().Hour() >= hour {
			done = append(done, hour)
		}
	}
	state := supportRobotState{LastRun: today, LastRunAt: now.UTC().Format("02/01/2006 15:04 UTC"), Day: today, Done: done, Findings: map[string]supportFinding{}, Sent: previous.Sent}
	if state.Sent == nil {
		state.Sent = map[string]supportSent{}
	}
	node, haveNode := supportOwnNode(root)
	events := readHealthEvents(root)
	candidates := supportCandidates(partners, snapshot)
	logs := scanSupportLogs(root, partners, now)
	for _, call := range candidates {
		if ctx.Err() != nil {
			return false
		}
		entry := partners[call]
		diagnosis := diagnosePartner(ctx, probe, entry.Host, entry.Port)
		// Se i log mostrano che il partner arriva fino a noi e sbaglia password o nominativo, la causa è quella: è più precisa della prova di rete.
		if fromLog := diagnoseFromLogs(logs[call], lastConnectedAt(events, call)); fromLog.Code != "" {
			diagnosis = fromLog
		}
		state.Findings[call] = supportFinding{Code: diagnosis.Code, Detail: diagnosis.Detail, At: now.Unix()}
		if send == nil || !haveNode || (diagnosis.Code == diagNoHost && node.AdvertisedHost == "") {
			continue
		}
		sent, hasSent := state.Sent[call]
		if !supportMailDue(entry, supportHealth(entry, events, call, now), sent, hasSent, diagnosis.Code, now) {
			continue
		}
		context := supportContextFor(entry, node)
		context.Again = hasSent && sent.Code == diagnosis.Code
		if diagnosis.Code == diagWrongCallsign {
			context.Seen = diagnosis.Detail
		}
		content, ok := mailSupportProblem(supportLang(entry), diagnosis.Code, context, now.UTC().Format("02/01/2006 15:04 UTC"))
		if !ok {
			continue
		}
		if err := send(call, "support", entry.Email, content); err != nil {
			log.Printf("Support robot: email a %s non inviata: %v", call, err)
			continue
		}
		reminders := 0
		if context.Again {
			reminders = sent.Reminders + 1
		}
		state.Sent[call] = supportSent{Code: diagnosis.Code, At: now.Unix(), Reminders: reminders}
		if reminders >= supportMaxReminders {
			tellSysopRobotStopped(root, node, call, diagnosis.Code, send)
		}
	}
	err := os.MkdirAll(filepath.Dir(supportRobotStatePath(root)), 0700)
	if err == nil {
		err = writePrivateJSON(supportRobotStatePath(root), state)
	}
	if err != nil {
		log.Printf("Support robot: %v", err)
		return false
	}
	return true
}

// tellSysopRobotStopped avvisa il sysop che il robot ha scritto due volte (email e richiamo) e non scriverà più per questo problema:
// da qui in poi decide lui se contattare il partner in un altro modo o toglierlo.
func tellSysopRobotStopped(root string, node nodeConfig, call, code string, send supportSender) {
	prefs, err := readEmailPreferences(root)
	if err != nil {
		return
	}
	to := prefs.destination(node.Email)
	if to == "" {
		return
	}
	_ = send(call, "support-sysop", to, mailSupportSysopNote(call, code))
}

// closeSupportCases manda l'email «risolto» ai partner che avevamo avvisato e che ora sono collegati. Si controlla a ogni giro
// del ciclo (pochi secondi), non una volta al giorno: chi ha sistemato il problema lo sa subito.
func closeSupportCases(root string, partners map[string]partner, snapshot presence, now time.Time, send supportSender) {
	state := readSupportRobotState(root)
	node, haveNode := supportOwnNode(root)
	changed := false
	for call, sent := range state.Sent {
		entry, known := partners[call]
		if sent.Resolved || !known || !haveNode || !connectedNode(snapshot, call) {
			continue
		}
		if now.Sub(time.Unix(sent.At, 0)) < 30*24*time.Hour && entry.Email != "" {
			if send(call, "support-resolved", entry.Email, mailSupportResolved(supportLang(entry), supportContextFor(entry, node))) != nil {
				continue
			}
		}
		sent.Resolved = true
		state.Sent[call] = sent
		changed = true
	}
	if changed {
		_ = writePrivateJSON(supportRobotStatePath(root), state)
	}
}

func connectedNode(snapshot presence, call string) bool {
	for _, channel := range snapshot.Channels {
		if channel.Kind == "node" && channel.Call == call && channel.State == "normal" {
			return true
		}
	}
	return false
}

// defaultSupportSender usa il server di posta del nodo, archivia ogni messaggio nello storico e ne manda una copia al sysop.
func defaultSupportSender(root string) supportSender {
	mailer := currentMailer(root)
	if mailer == nil {
		return nil
	}
	return func(call, kind, to string, content mailContent) error {
		if err := archivePartnerDelivery(root, call, kind, to, "", content, mailer.sendContent); err != nil {
			return err
		}
		if prefs, err := readEmailPreferences(root); err == nil {
			node, _ := supportOwnNode(root)
			if copyTo := prefs.destination(node.Email); copyTo != "" && copyTo != to {
				copied := content
				copied.Subject = "Copia · " + content.Subject
				_ = mailer.sendContent(copyTo, copied)
			}
		}
		return nil
	}
}

var supportRobotRunning sync.Mutex

// processSupportRobot si chiama dal ciclo dei partner; il giro vero gira in disparte perché le prove di rete richiedono secondi.
func processSupportRobot(ctx context.Context, root string, partners map[string]partner, snapshot presence, now time.Time) {
	settings := readSupportRobotSettings(root)
	if !settings.Enabled {
		return
	}
	if send := defaultSupportSender(root); send != nil && snapshot.PartnerConnect {
		closeSupportCases(root, partners, snapshot, now, send)
	}
	if !settings.due(readSupportRobotState(root), now) || !supportRobotRunning.TryLock() {
		return
	}
	go func() {
		defer supportRobotRunning.Unlock()
		runSupportRobot(ctx, root, defaultDiagnosisProbe(), partners, snapshot, now, defaultSupportSender(root))
	}()
}

func registerSupportRobot(mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			state := readSupportRobotState(root)
			lastRun := state.LastRunAt
			if lastRun == "" {
				lastRun = state.LastRun
			}
			json.NewEncoder(w).Encode(struct {
				supportRobotSettings
				LastRun  string
				Findings map[string]supportFinding
			}{readSupportRobotSettings(root), lastRun, state.Findings})
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return
		}
		var settings supportRobotSettings
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&settings) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Richiesta non valida.", http.StatusBadRequest)
			return
		}
		if settings = settings.normalized(); !settings.valid() {
			http.Error(w, fmt.Sprintf("Scegli da 1 a %d controlli, ognuno con un'ora da 0 a 23 (UTC).", supportMaxChecks), http.StatusBadRequest)
			return
		}
		if err := os.MkdirAll(filepath.Dir(supportRobotSettingsPath(root)), 0700); err != nil || writePrivateJSON(supportRobotSettingsPath(root), settings) != nil {
			http.Error(w, "Impossibile salvare le impostazioni.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
	mux.HandleFunc("GET /api/support-robot", handler)
	mux.HandleFunc("PUT /api/support-robot", handler)
	registerSupportCatalogView(mux, auth)
}
