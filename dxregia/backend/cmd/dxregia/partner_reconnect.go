package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const reconnectDelay = 2 * time.Minute

// Un partner che non ha indicato la password del suo nodo si prova con pochi tentativi spaziati: se il nodo non risponde,
// il collegamento in uscita si sospende da solo (Disabled) e resta solo quello in ingresso. Niente tentativi continui.
// I tentativi sono ravvicinati all'inizio e poi si diradano, ma durano circa due giorni: il partner configura il suo nodo solo dopo aver
// letto l'email con le istruzioni, anche ore dopo la richiesta, e la chiamata deve trovarlo pronto senza che il sysop debba premere nulla.
var probeDelays = []time.Duration{2 * time.Minute, 10 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour, 3 * time.Hour, 4 * time.Hour,
	6 * time.Hour, 6 * time.Hour, 6 * time.Hour, 6 * time.Hour, 6 * time.Hour}

const probeMaxAttempts = 13

// probeDelay è l'attesa prima del tentativo successivo a quello già fatto (Attempts); il primo parte subito.
func probeDelay(attempts int) time.Duration {
	if attempts <= 0 {
		return 0
	}
	if attempts > len(probeDelays) {
		attempts = len(probeDelays)
	}
	return probeDelays[attempts-1]
}

type reconnectPlan struct {
	Host          string
	Port          int
	Password      string
	LastAttempt   time.Time
	AutoProvision bool `json:",omitempty"`
	Disabled      bool `json:",omitempty"`
	Probe         bool `json:",omitempty"`
	Attempts      int  `json:",omitempty"`
	// ArmUntil: dopo «Connetti ora» il piano resta spento, ma se entro questa scadenza il nodo risulta davvero collegato
	// in uscita (lo abbiamo chiamato noi) si accende da solo e, se la sessione cade, il nodo viene richiamato.
	ArmUntil time.Time `json:",omitempty"`
}

// armWindow è il tempo che «Connetti ora» ha per riuscire: oltre, un collegamento non è più il suo risultato.
const armWindow = 30 * time.Minute

// armReconnectOnConnect prepara l'accensione della chiamata automatica dopo una chiamata a mano. Un piano già acceso
// non si tocca; altrimenti se ne scrive uno spento con la password usata, che si accende solo se la connessione riesce.
func armReconnectOnConnect(root string, entry partner, password string, now time.Time) error {
	plan, err := readReconnect(root, entry.Call)
	if err == nil && !plan.Disabled && plan.Host == entry.Host && plan.Port == entry.Port {
		return nil
	}
	armed := reconnectPlan{Host: entry.Host, Port: entry.Port, Password: password, Disabled: true, ArmUntil: now.Add(armWindow)}
	if err == nil {
		armed.LastAttempt, armed.AutoProvision = plan.LastAttempt, plan.AutoProvision
	}
	return saveReconnect(root, entry.Call, armed)
}

func connectedOutbound(snapshot presence, call string) bool {
	for _, channel := range snapshot.Channels {
		if channel.Kind == "node" && channel.Call == call && channel.State == "normal" && channel.Outbound {
			return true
		}
	}
	return false
}

func reconnectPath(root, call string) string {
	return filepath.Join(root, "local_data", "dxregia-partners", call+".reconnect.json")
}

func readReconnect(root, call string) (reconnectPlan, error) {
	var plan reconnectPlan
	data, err := os.ReadFile(reconnectPath(root, call))
	if err == nil {
		err = json.Unmarshal(data, &plan)
	}
	return plan, err
}

func saveReconnect(root, call string, plan reconnectPlan) error {
	path := reconnectPath(root, call)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".reconnect-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(plan)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (p reconnectPlan) eligible(entry partner, state string, snapshot presence) bool {
	if p.Disabled || !partnerOutgoingReady(entry, snapshot) || p.Host != entry.Host || p.Port != entry.Port ||
		!peerPasswordPattern.MatchString(p.Password) {
		return false
	}
	return state == "Disconnesso" || state == "Collegamento non confermato" || state == "Avvio non riuscito" || state == "Account Mojo non abilitato"
}

func (p reconnectPlan) due(entry partner, state string, snapshot presence, now time.Time) bool {
	delay := reconnectDelay
	if p.Probe {
		delay = probeDelay(p.Attempts)
	}
	return p.eligible(entry, state, snapshot) && !now.Before(p.LastAttempt.Add(delay))
}

func reconnectPartners(root string, partners map[string]partner, snapshot presence, now time.Time) {
	if !snapshot.PartnerConnect {
		return
	}
	for call, entry := range partners {
		if _, locked := snapshot.LockedPartners[call]; locked || entry.Blocked {
			continue
		}
		if !entry.partnerDetails.validate() || call != entry.Call || inboundTestUntil(root, call).After(now) {
			continue
		}
		plan, err := readReconnect(root, call)
		if err == nil && plan.Disabled && !plan.ArmUntil.IsZero() {
			// «Connetti ora» è riuscito: da qui in poi, se il collegamento cade, il nodo si richiama da solo.
			// Scaduta la finestra senza collegamento, il piano resta spento.
			expired := !now.Before(plan.ArmUntil)
			if expired || connectedOutbound(snapshot, call) {
				plan.ArmUntil = time.Time{}
				plan.Disabled = expired
				if saveReconnect(root, call, plan) != nil {
					continue
				}
			}
		}
		if err == nil && plan.Probe && plan.Disabled && plan.Attempts == 4 && entry.FirstConnectedAt == nil {
			// Esauriti col vecchio limite di quattro tentativi in 42 minuti: il partner non era ancora pronto. Si riprende col nuovo calendario.
			plan.Disabled = false
			if saveReconnect(root, call, plan) != nil {
				continue
			}
		}
		if err != nil || plan.Disabled || plan.Host != entry.Host || plan.Port != entry.Port {
			continue
		}
		if plan.AutoProvision && entry.Provisioning == "" && !partnerOutgoingReady(entry, snapshot) {
			if err := queueOutgoingPartner(root, call); err != nil {
				log.Printf("Queue outgoing partner %s: %v", call, err)
			}
			continue
		}
		if !plan.due(entry, currentConnection(root, call, snapshot), snapshot, now) {
			continue
		}
		plan.LastAttempt = now
		if plan.Probe {
			plan.Attempts++
			plan.Disabled = plan.Attempts >= probeMaxAttempts
		}
		if err := saveReconnect(root, call, plan); err != nil {
			log.Printf("Save reconnect schedule for %s: %v", call, err)
			continue
		}
		if err := queueConnection(root, entry, plan.Password); err != nil {
			log.Printf("Queue reconnect for %s: %v", call, err)
		}
	}
}

func canConnectPartner(status string) bool {
	return status == "Abilitato in Mojo" || status == "Pronto in uscita"
}

func partnerOutgoingReady(entry partner, snapshot presence) bool {
	if snapshot.OutgoingReady != nil {
		return snapshot.OutgoingReady[entry.Call]
	}
	return canConnectPartner(entry.Provisioning)
}

func inboundTestPath(root, call string) string {
	return filepath.Join(root, "local_data", "dxregia-partners", call+".inbound-test")
}

func inboundTestUntil(root, call string) time.Time {
	if len(call) > 12 || !callsign.MatchString(call) {
		return time.Time{}
	}
	data, err := os.ReadFile(inboundTestPath(root, call))
	if err != nil {
		return time.Time{}
	}
	seconds, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}

const inboundTestWindow = 5 * time.Minute
const inboundTestInterval = 30 * time.Minute

func inboundAutoPath(root, call string) string {
	return filepath.Join(root, "local_data", "dxregia-partners", call+".inbound-auto.json")
}

func inboundAutoNext(root, call string) (time.Time, error) {
	var next time.Time
	data, err := os.ReadFile(inboundAutoPath(root, call))
	if err == nil {
		err = json.Unmarshal(data, &next)
	}
	return next, err
}

func hasInboundSession(snapshot presence, call string) bool {
	for _, channel := range snapshot.Channels {
		if channel.Call == call && channel.Kind == "node" && !channel.Outbound {
			return true
		}
	}
	return false
}

func runAutomaticInboundTests(root string, partners map[string]partner, snapshot presence, now time.Time) {
	if !snapshot.PartnerConnect {
		return
	}
	for call, entry := range partners {
		if len(call) > 12 || !callsign.MatchString(call) || !partnerInboundEnabled(root, entry, snapshot) || hasInboundSession(snapshot, call) {
			continue
		}
		if _, locked := snapshot.LockedPartners[call]; locked {
			continue
		}
		next, err := inboundAutoNext(root, call)
		if err != nil || next.After(now) || inboundTestUntil(root, call).After(now) {
			continue
		}
		if err := writePrivateJSON(inboundTestPath(root, call), now.Add(inboundTestWindow).Unix()); err != nil {
			log.Printf("Open automatic inbound window for %s: %v", call, err)
			continue
		}
		if err := writePrivateJSON(inboundAutoPath(root, call), now.Add(inboundTestInterval)); err != nil {
			log.Printf("Schedule automatic inbound window for %s: %v", call, err)
		}
	}
}

func validPartnerIPCall(call string) bool {
	return len(call) <= 12 && callsign.MatchString(call)
}

func partnerInboundIPPath(root, call string) string {
	return filepath.Join(root, "local_data", "dxregia-partners", call+".inbound-ip")
}

func partnerInboundIP(root, call string) string {
	if !validPartnerIPCall(call) {
		return ""
	}
	var address string
	if data, err := os.ReadFile(partnerInboundIPPath(root, call)); err == nil {
		_ = json.Unmarshal(data, &address)
	}
	return address
}

func partnerInboundEnabled(root string, entry partner, snapshot presence) bool {
	return entry.Provisioning == "Abilitato in Mojo" ||
		(snapshot.canSetInboundIP(entry.Call) && partnerInboundIP(root, entry.Call) != "")
}

func (p presence) canSetInboundIP(call string) bool {
	if p.InboundIPReady != nil {
		return p.InboundIPReady[call]
	}
	return p.CCInboundReset[call]
}
