package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReconnectQueuesOnlyDueMatchingPartner(t *testing.T) {
	root := t.TempDir()
	now := time.Now().UTC()
	entry := partner{
		partnerDetails: partnerDetails{Call: "Q3QQQ-2", Host: "node.example.org", Port: 7373},
		Provisioning:   "Abilitato in Mojo",
	}
	partners := map[string]partner{entry.Call: entry}
	plan := reconnectPlan{Host: entry.Host, Port: entry.Port, Password: "testPassword", LastAttempt: now.Add(-time.Minute)}
	if err := saveReconnect(root, entry.Call, plan); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "local_data", "dxregia-partners", entry.Call+".connect")
	snapshot := presence{PartnerConnect: true, At: now.Unix()}
	absent := func() {
		t.Helper()
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("unexpected queued connection")
		}
	}
	reconnectPartners(root, partners, snapshot, now)
	absent()
	later := now.Add(2 * time.Minute)
	changed := entry
	changed.Port = 7400
	partners[entry.Call] = changed
	reconnectPartners(root, partners, snapshot, later)
	absent()
	partners[entry.Call] = entry
	snapshot.Channels = []presenceChannel{{Call: entry.Call, Kind: "node", State: "normal"}}
	reconnectPartners(root, partners, snapshot, later)
	absent()
	snapshot.Channels = nil
	snapshot.LockedPartners = map[string]bool{entry.Call: true}
	reconnectPartners(root, partners, snapshot, later)
	absent()
	delete(snapshot.LockedPartners, entry.Call)
	reconnectPartners(root, partners, snapshot, later)
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "node.example.org\n7373\ntestPassword" {
		t.Fatal("expected queue entry for the registered endpoint")
	}
	saved, err := readReconnect(root, entry.Call)
	if err != nil || !saved.LastAttempt.Equal(later) {
		t.Fatal("retry timestamp not persisted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	reconnectPartners(root, partners, snapshot, later.Add(time.Second))
	absent()
}

func TestReconnectUsesLiveOutgoingReadinessAfterInboundFailure(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	entry := partner{
		partnerDetails: partnerDetails{Call: "N4ZKF-1", Host: "node.example.org", Port: 7300},
		Provisioning:   "Account Mojo esistente da verificare",
	}
	plan := reconnectPlan{Host: entry.Host, Port: entry.Port}
	if err := saveReconnect(root, entry.Call, plan); err != nil {
		t.Fatal(err)
	}
	partners := map[string]partner{entry.Call: entry}
	snapshot := presence{PartnerConnect: true, OutgoingReady: map[string]bool{}}
	reconnectPartners(root, partners, snapshot, now)
	path := filepath.Join(root, "local_data", "dxregia-partners", entry.Call+".connect")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("unexpected request without a verified local account: %v", err)
	}
	snapshot.OutgoingReady[entry.Call] = true
	if err := writePrivateJSON(inboundTestPath(root, entry.Call), now.Add(time.Minute).Unix()); err != nil {
		t.Fatal(err)
	}
	reconnectPartners(root, partners, snapshot, now)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("queued an outgoing connection during the inbound test: %v", err)
	}
	reconnectPartners(root, partners, snapshot, now.Add(2*time.Minute))
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "node.example.org\n7300\n" {
		t.Fatalf("expected outgoing retry without password: %q, %v", data, err)
	}
}

func TestAutomaticInboundWindowsRemainEnabled(t *testing.T) {
	root := t.TempDir()
	call := "N4ZKF-1"
	now := time.Now().Truncate(time.Second)
	partners := map[string]partner{call: {Provisioning: "Abilitato in Mojo"}}
	if err := os.MkdirAll(filepath.Dir(inboundAutoPath(root, call)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := writePrivateJSON(inboundAutoPath(root, call), now); err != nil {
		t.Fatal(err)
	}
	snapshot := presence{PartnerConnect: true}
	runAutomaticInboundTests(root, partners, snapshot, now)
	if until := inboundTestUntil(root, call); !until.Equal(now.Add(inboundTestWindow)) {
		t.Fatalf("unexpected first inbound window: %v", until)
	}
	due := now.Add(inboundTestInterval)
	snapshot.Channels = []presenceChannel{{Call: call, Kind: "node", State: "normal"}}
	runAutomaticInboundTests(root, partners, snapshot, due)
	if next, err := inboundAutoNext(root, call); err != nil || !next.Equal(due) {
		t.Fatalf("incoming session altered the saved schedule: %v, %v", next, err)
	}
	if until := inboundTestUntil(root, call); until.After(due) {
		t.Fatalf("opened another window during an incoming session: %v", until)
	}
	snapshot.Channels = nil
	runAutomaticInboundTests(root, partners, snapshot, due)
	if next, err := inboundAutoNext(root, call); err != nil || !next.Equal(due.Add(inboundTestInterval)) {
		t.Fatalf("schedule did not continue after disconnection: %v, %v", next, err)
	}
}

func TestProbeStopsAfterFewAttempts(t *testing.T) {
	plan := reconnectPlan{Host: "n.example.org", Port: 7300, Probe: true}
	now := time.Now()
	entry := partner{partnerDetails: partnerDetails{Call: "PA4JJ-3", Host: "n.example.org", Port: 7300}, Provisioning: "Pronto in uscita"}
	snap := presence{}
	if !plan.due(entry, "Disconnesso", snap, now) {
		t.Fatal("il primo tentativo deve partire")
	}
	plan.LastAttempt, plan.Attempts = now, 1
	if plan.due(entry, "Disconnesso", snap, now.Add(time.Minute)) || !plan.due(entry, "Disconnesso", snap, now.Add(probeDelay(1))) {
		t.Fatal("il secondo tentativo parte dopo due minuti")
	}
	plan.Attempts = 3
	if plan.due(entry, "Disconnesso", snap, now.Add(20*time.Minute)) || !plan.due(entry, "Disconnesso", snap, now.Add(30*time.Minute)) {
		t.Fatal("il quarto tentativo parte dopo mezz'ora")
	}
	var total time.Duration
	for attempt := 1; attempt < probeMaxAttempts; attempt++ {
		total += probeDelay(attempt)
	}
	if total < 36*time.Hour || total > 60*time.Hour {
		t.Fatalf("i tentativi devono coprire circa due giorni, non %v", total)
	}
	plan.Disabled = true
	if plan.due(entry, "Disconnesso", snap, now.Add(24*time.Hour)) {
		t.Fatal("dopo l'ultimo tentativo non si riprova")
	}
}

func TestProbeExhaustedByOldLimitResumes(t *testing.T) {
	root := t.TempDir()
	entry := partner{partnerDetails: partnerDetails{Call: "IK6XMI-6", Host: "n.example.org", Port: 7300}, Provisioning: "Pronto in uscita"}
	old := reconnectPlan{Host: "n.example.org", Port: 7300, Probe: true, Attempts: 4, Disabled: true, LastAttempt: time.Now().Add(-5 * time.Hour)}
	if err := saveReconnect(root, "IK6XMI-6", old); err != nil {
		t.Fatal(err)
	}
	reconnectPartners(root, map[string]partner{"IK6XMI-6": entry}, presence{PartnerConnect: true, OutgoingReady: map[string]bool{"IK6XMI-6": true}}, time.Now())
	plan, _ := readReconnect(root, "IK6XMI-6")
	if plan.Disabled || plan.Attempts != 5 {
		t.Fatalf("i tentativi dovevano riprendere: %+v", plan)
	}
}

func TestManualConnectArmsAutomaticReconnectOnlyWhenItSucceeds(t *testing.T) {
	root := t.TempDir()
	now := time.Now().UTC()
	entry := partner{partnerDetails: partnerDetails{Call: "I3ITX-6", Host: "n.example.org", Port: 8000}, Provisioning: "Abilitato in Mojo"}
	partners := map[string]partner{entry.Call: entry}
	// Piano sospeso dal vecchio limite di tentativi: è il caso trovato sul server.
	old := reconnectPlan{Host: entry.Host, Port: entry.Port, Probe: true, Attempts: 4, Disabled: true, LastAttempt: now.Add(-48 * time.Hour)}
	if err := saveReconnect(root, entry.Call, old); err != nil {
		t.Fatal(err)
	}
	connected := presence{PartnerConnect: true, Channels: []presenceChannel{{Call: entry.Call, Kind: "node", State: "normal", Outbound: true}}}
	down := presence{PartnerConnect: true, OutgoingReady: map[string]bool{entry.Call: true}}

	if err := armReconnectOnConnect(root, entry, "pw1", now); err != nil {
		t.Fatal(err)
	}
	plan, _ := readReconnect(root, entry.Call)
	if !plan.Disabled || plan.Password != "pw1" || plan.ArmUntil.IsZero() {
		t.Fatalf("subito dopo il clic il piano resta spento ma pronto: %+v", plan)
	}
	// Il clic non basta: finché il nodo non è collegato davvero, non si richiama niente.
	reconnectPartners(root, partners, down, now.Add(time.Minute))
	if plan, _ = readReconnect(root, entry.Call); !plan.Disabled || plan.ArmUntil.IsZero() {
		t.Fatalf("senza collegamento il piano non si accende: %+v", plan)
	}
	// Un nodo che risulta collegato in ingresso non è il risultato della nostra chiamata.
	inbound := presence{PartnerConnect: true, Channels: []presenceChannel{{Call: entry.Call, Kind: "node", State: "normal"}}}
	reconnectPartners(root, partners, inbound, now.Add(2*time.Minute))
	if plan, _ = readReconnect(root, entry.Call); !plan.Disabled {
		t.Fatalf("un ingresso non accende la chiamata automatica: %+v", plan)
	}
	// La chiamata riesce: il piano si accende.
	reconnectPartners(root, partners, connected, now.Add(3*time.Minute))
	plan, _ = readReconnect(root, entry.Call)
	if plan.Disabled || !plan.ArmUntil.IsZero() || plan.Password != "pw1" {
		t.Fatalf("collegato in uscita: il piano doveva accendersi: %+v", plan)
	}
	// Un piano già acceso non viene riscritto da un secondo clic.
	plan.LastAttempt = now.Add(-time.Hour)
	if err := saveReconnect(root, entry.Call, plan); err != nil {
		t.Fatal(err)
	}
	if err := armReconnectOnConnect(root, entry, "altra", now); err != nil {
		t.Fatal(err)
	}
	if again, _ := readReconnect(root, entry.Call); again.Password != "pw1" || again.Disabled {
		t.Fatalf("un piano acceso non si tocca: %+v", again)
	}
}

func TestManualConnectThatFailsLeavesAutomaticReconnectOff(t *testing.T) {
	root := t.TempDir()
	now := time.Now().UTC()
	entry := partner{partnerDetails: partnerDetails{Call: "IZ0AWG-6", Host: "n.example.org", Port: 7300}, Provisioning: "Abilitato in Mojo"}
	if err := armReconnectOnConnect(root, entry, "", now); err != nil {
		t.Fatal(err)
	}
	// Passata la finestra, un collegamento qualunque non è più il risultato di quel clic.
	late := now.Add(armWindow + time.Minute)
	connected := presence{PartnerConnect: true, Channels: []presenceChannel{{Call: entry.Call, Kind: "node", State: "normal", Outbound: true}}}
	reconnectPartners(root, map[string]partner{entry.Call: entry}, connected, late)
	plan, _ := readReconnect(root, entry.Call)
	if !plan.Disabled || !plan.ArmUntil.IsZero() {
		t.Fatalf("scaduta la finestra il piano resta spento e senza scadenza: %+v", plan)
	}
}
