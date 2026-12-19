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

type supportRobotState struct {
	LastRun  string // data UTC dell'ultimo giro completato
	Findings map[string]supportFinding
}

func supportRobotSettingsPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-support-robot.json")
}
func supportRobotStatePath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-support-robot-state.json")
}

func readSupportRobotSettings(root string) supportRobotSettings {
	settings := supportRobotSettings{Hour: 9} // le 9:00 UTC sono le 10:00 in Italia d'inverno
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
func runSupportRobot(ctx context.Context, root string, probe diagnosisProbe, partners map[string]partner, snapshot presence, now time.Time) bool {
	if !snapshot.PartnerConnect || !ourNetworkWorks(ctx, probe) {
		return false
	}
	state := supportRobotState{LastRun: now.UTC().Format("2006-01-02"), Findings: map[string]supportFinding{}}
	for _, call := range supportCandidates(partners, snapshot) {
		if ctx.Err() != nil {
			return false
		}
		entry := partners[call]
		diagnosis := diagnosePartner(ctx, probe, entry.Host, entry.Port)
		state.Findings[call] = supportFinding{Code: diagnosis.Code, Detail: diagnosis.Detail, At: now.Unix()}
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

var supportRobotRunning sync.Mutex

// processSupportRobot si chiama dal ciclo dei partner; il giro vero gira in disparte perché le prove di rete richiedono secondi.
func processSupportRobot(ctx context.Context, root string, partners map[string]partner, snapshot presence, now time.Time) {
	if !readSupportRobotSettings(root).due(readSupportRobotState(root), now) || !supportRobotRunning.TryLock() {
		return
	}
	go func() {
		defer supportRobotRunning.Unlock()
		runSupportRobot(ctx, root, defaultDiagnosisProbe(), partners, snapshot, now)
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
}
