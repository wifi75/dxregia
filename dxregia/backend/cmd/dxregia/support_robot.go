package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Robot di supporto ai partner: una volta al giorno, all'ora scelta dal sysop, controlla i partner scollegati che noi
// dovremmo chiamare e ne diagnostica la causa (partner_diagnosis.go). È facoltativo e spento di base, perché scrive a persone esterne.

type supportRobotSettings struct {
	Enabled bool
	Hour    int // ora UTC, 0-23 (come backup e riepilogo giornaliero)
}

func (s supportRobotSettings) valid() bool { return s.Hour >= 0 && s.Hour <= 23 }

type supportFinding struct {
	Code   string
	Detail string `json:",omitempty"`
	At     int64
}

// supportSent ricorda l'ultima email di problema mandata a un partner, per non ripeterla e per chiudere il giro quando torna in linea.
type supportSent struct {
	Code     string
	At       int64
	Resolved bool `json:",omitempty"`
}

type supportRobotState struct {
	LastRun  string // data UTC dell'ultimo giro completato
	Findings map[string]supportFinding
	Sent     map[string]supportSent `json:",omitempty"`
}

const (
	supportMinDown      = 6 * time.Hour      // una caduta più breve non merita un'email
	supportNewPartner   = 24 * time.Hour     // chi si è appena registrato ha il tempo di configurare il suo nodo
	supportOtherProblem = 24 * time.Hour     // un problema diverso dal precedente si può dire dopo un giorno
	supportSameProblem  = 7 * 24 * time.Hour // lo stesso problema non si ripete prima di una settimana
)

// supportMailDue decide se a questo partner, per questo problema, si scrive oggi. Tutte le regole stanno qui, in un posto solo.
func supportMailDue(entry partner, health partnerHealth, sent supportSent, hasSent bool, code string, now time.Time) bool {
	if entry.Email == "" {
		return false
	}
	if _, ok := supportTextFor("it", code); !ok {
		return false
	}
	if entry.FirstConnectedAt == nil && now.Sub(entry.RegisteredAt) < supportNewPartner {
		return false
	}
	if health.Known && (health.Up || now.Unix()-health.Since < int64(supportMinDown/time.Second)) {
		return false
	}
	if hasSent {
		age := now.Sub(time.Unix(sent.At, 0))
		if age < supportOtherProblem || (sent.Code == code && age < supportSameProblem) {
			return false
		}
	}
	return true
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
	settings := supportRobotSettings{Enabled: true, Hour: 9} // acceso di base: il sysop lo spegne dal pannello. // le 9:00 UTC sono le 10:00 in Italia d'inverno
	if data, err := os.ReadFile(supportRobotSettingsPath(root)); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	if !settings.valid() {
		settings.Hour = 9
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

// due: il robot è acceso, l'ora scelta è passata e oggi (UTC) non ha ancora fatto il giro. Se il nodo era spento all'ora
// scelta, il giro si fa appena riparte, una volta sola.
func (s supportRobotSettings) due(state supportRobotState, now time.Time) bool {
	now = now.UTC()
	return s.Enabled && now.Hour() >= s.Hour && state.LastRun != now.Format("2006-01-02")
}

// ourNetworkWorks evita di dare la colpa ai partner quando è il nostro nodo a non avere rete.
func ourNetworkWorks(ctx context.Context, probe diagnosisProbe) bool {
	for _, address := range []string{"1.1.1.1:443", "9.9.9.9:443", "8.8.8.8:443"} {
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
	state := supportRobotState{LastRun: now.UTC().Format("2006-01-02"), Findings: map[string]supportFinding{}, Sent: previous.Sent}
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
		if !supportMailDue(entry, computeHealth(events, call, now), sent, hasSent, diagnosis.Code, now) {
			continue
		}
		context := supportContextFor(entry, node)
		if diagnosis.Code == diagWrongCallsign {
			context.Seen = diagnosis.Detail
		}
		content, ok := mailSupportProblem(entry.Lang, diagnosis.Code, context, now.UTC().Format("02/01/2006 15:04 UTC"))
		if !ok {
			continue
		}
		if err := send(call, "support", entry.Email, content); err != nil {
			log.Printf("Support robot: email a %s non inviata: %v", call, err)
			continue
		}
		state.Sent[call] = supportSent{Code: diagnosis.Code, At: now.Unix()}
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
			if send(call, "support-resolved", entry.Email, mailSupportResolved(entry.Lang, supportContextFor(entry, node))) != nil {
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
			json.NewEncoder(w).Encode(struct {
				supportRobotSettings
				LastRun  string
				Findings map[string]supportFinding
			}{readSupportRobotSettings(root), readSupportRobotState(root).LastRun, readSupportRobotState(root).Findings})
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return
		}
		var settings supportRobotSettings
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&settings) != nil || decoder.Decode(new(any)) != io.EOF || !settings.valid() {
			http.Error(w, "Scegli un'ora da 0 a 23 (UTC).", http.StatusBadRequest)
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
