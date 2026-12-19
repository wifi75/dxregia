package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSupportRobotRunsOncePerDayAtTheChosenHour(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 19, h, m, 0, 0, time.UTC) }
	on := supportRobotSettings{Enabled: true, Hours: []int{9}}
	today := supportRobotState{LastRun: "2026-12-19"}
	yesterday := supportRobotState{LastRun: "2026-12-18"}
	for _, c := range []struct {
		name  string
		s     supportRobotSettings
		state supportRobotState
		now   time.Time
		want  bool
	}{
		{"prima dell'ora scelta", on, yesterday, at(8, 59), false},
		{"all'ora scelta", on, yesterday, at(9, 0), true},
		{"dopo l'ora scelta se il nodo era spento", on, yesterday, at(15, 30), true},
		{"già fatto oggi", on, today, at(15, 30), false},
		{"mai fatto", on, supportRobotState{}, at(9, 1), true},
		{"spento", supportRobotSettings{Hours: []int{9}}, yesterday, at(12, 0), false},
		{"ora scelta diversa", supportRobotSettings{Enabled: true, Hours: []int{18}}, yesterday, at(12, 0), false},
	} {
		if got := c.s.due(c.state, c.now); got != c.want {
			t.Errorf("%s: %v, atteso %v", c.name, got, c.want)
		}
	}
}

func TestSupportRobotDiagnosesOnlyPartnersNobodyIsLookingAfter(t *testing.T) {
	root := t.TempDir()
	mk := func(call, host string, blocked bool) partner {
		return partner{partnerDetails: partnerDetails{Call: call, Host: host, Port: 7300}, Provisioning: "Abilitato in Mojo", Blocked: blocked}
	}
	partners := map[string]partner{
		"N2KI":     mk("N2KI", "ok.example.org", false),     // collegato: non si tocca
		"IZ0AWG-6": mk("IZ0AWG-6", "cf.example.org", false), // dietro Cloudflare
		"HB9HJI-2": mk("HB9HJI-2", noPartnerHost, false),    // ci chiama lui
		"W1WRA-2":  mk("W1WRA-2", "ok.example.org", true),   // bloccato dal sysop: si lascia stare
		"LU9DA-4":  mk("LU9DA-4", "ok.example.org", false),  // bloccato in DXSpider
	}
	snapshot := presence{
		PartnerConnect: true,
		Channels:       []presenceChannel{{Call: "N2KI", Kind: "node", State: "normal"}},
		LockedPartners: map[string]bool{"LU9DA-4": true},
	}
	hosts := map[string][]string{"ok.example.org": {"93.184.216.34"}, "cf.example.org": {"104.21.76.102"}}
	// La nostra rete funziona (i tre indirizzi di controllo rispondono); i nodi dei partner rifiutano.
	refused := func(address string) (net.Conn, error) {
		if strings.HasPrefix(address, "1.1.1.1:") || strings.HasPrefix(address, "9.9.9.9:") || strings.HasPrefix(address, "8.8.8.8:") {
			client, server := net.Pipe()
			server.Close()
			return client, nil
		}
		return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}
	}
	now := time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC)

	if !runSupportRobot(context.Background(), root, probeWith(hosts, refused), partners, snapshot, now, nil) {
		t.Fatal("il giro doveva riuscire")
	}
	state := readSupportRobotState(root)
	if state.LastRun != "2026-12-19" || len(state.Findings) != 2 {
		t.Fatalf("stato: %+v", state)
	}
	if state.Findings["IZ0AWG-6"].Code != diagCDN || state.Findings["HB9HJI-2"].Code != diagNoHost {
		t.Fatalf("esiti: %+v", state.Findings)
	}
}

func TestSupportRobotWaitsWhenOurOwnNetworkIsDown(t *testing.T) {
	root := t.TempDir()
	partners := map[string]partner{"IZ0AWG-6": {partnerDetails: partnerDetails{Call: "IZ0AWG-6", Host: "ok.example.org", Port: 7300}, Provisioning: "Abilitato in Mojo"}}
	down := func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: timeoutError{}} }
	probe := probeWith(map[string][]string{"ok.example.org": {"93.184.216.34"}}, down)
	if runSupportRobot(context.Background(), root, probe, partners, presence{PartnerConnect: true}, time.Now(), nil) {
		t.Fatal("senza rete nostra il giro non si dà per fatto")
	}
	if state := readSupportRobotState(root); state.LastRun != "" {
		t.Fatalf("niente stato salvato: %+v", state)
	}
	if runSupportRobot(context.Background(), root, probe, partners, presence{}, time.Now(), nil) {
		t.Fatal("senza lo stato del motore non si controlla niente")
	}
}

func TestSupportRobotSettingsAreOptionalAndValidated(t *testing.T) {
	root := t.TempDir()
	if s := readSupportRobotSettings(root); !s.Enabled || len(s.Hours) != 1 || s.Hours[0] != 9 {
		t.Fatalf("di base acceso alle 9 UTC: %+v", s)
	}
	auth := &sysopAuth{session: sessionHash("token"), expires: time.Now().Add(time.Hour), factorOK: true}
	mux := http.NewServeMux()
	registerSupportRobot(mux, root, auth)
	call := func(method, body string, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/support-robot", strings.NewReader(body))
		if method == http.MethodPut {
			r.Header.Set("Content-Type", "application/json")
		}
		if signedIn {
			r.AddCookie(&http.Cookie{Name: sysopCookie, Value: "token"})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if call(http.MethodPut, `{"Enabled":true,"Hour":18}`, false).Code != http.StatusUnauthorized || call(http.MethodGet, "", false).Code != http.StatusUnauthorized {
		t.Fatal("impostazioni accessibili senza accesso sysop")
	}
	for _, bad := range []string{`{"Enabled":true,"Hour":24}`, `{"Enabled":true,"Hour":-1}`, `{"Enabled":true,"Hours":[]}`, `{"Enabled":true,"Hours":[1,2,3,4,5,6,7,8,9]}`, `{"Enabled":true,"Hours":[9,25]}`, `{"Enabled":true,"Hour":9,"Extra":1}`, `not json`} {
		if call(http.MethodPut, bad, true).Code != http.StatusBadRequest {
			t.Fatalf("accettato: %s", bad)
		}
	}
	if call(http.MethodPut, `{"Enabled":true,"Hour":18}`, true).Code != http.StatusNoContent {
		t.Fatal("impostazioni valide rifiutate")
	}
	if call(http.MethodPut, `{"Enabled":false,"Hour":18}`, true).Code != http.StatusNoContent || readSupportRobotSettings(root).Enabled {
		t.Fatal("spegnerlo dal pannello deve restare spento")
	}
	call(http.MethodPut, `{"Enabled":true,"Hour":18}`, true)
	if s := readSupportRobotSettings(root); !s.Enabled || len(s.Hours) != 1 || s.Hours[0] != 18 {
		t.Fatalf("salvato: %+v", s)
	}
	if got := call(http.MethodGet, "", true); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"Hours":[18]`) {
		t.Fatalf("lettura: %d %s", got.Code, got.Body.String())
	}
}

// supportScenario prepara un nodo con la sua configurazione e un partner caduto da dieci ore, che il nodo deve chiamare.
func supportNow() time.Time { return time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC) }

func supportScenario(t *testing.T, now time.Time) (root string, partners map[string]partner, probe diagnosisProbe) {
	t.Helper()
	root = t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local"), 0o700); err != nil {
		t.Fatal(err)
	}
	config := `{"node":"IU3WJQ-7","sysop":"IU3WJQ","locator":"JN55","port":7373,"advertisedHost":"dxregia.example.org","email":"sysop@example.org"}`
	if err := os.WriteFile(filepath.Join(root, "local", "dxregia-node.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	first := now.Add(-3 * 24 * time.Hour)
	partners = map[string]partner{"IZ0AWG-6": {
		partnerDetails: partnerDetails{Call: "IZ0AWG-6", Host: "cf.example.org", Port: 7300, Email: "iz0awg@example.org", Lang: "de", Contact: "Mario"},
		Provisioning:   "Abilitato in Mojo", RegisteredAt: now.Add(-5 * 24 * time.Hour), FirstConnectedAt: &first,
	}}
	appendHealthEvents(root, healthEvent{Call: "IZ0AWG-6", At: now.Add(-20 * time.Hour).Unix(), Kind: 1, Out: true}, healthEvent{Call: "IZ0AWG-6", At: now.Add(-10 * time.Hour).Unix(), Kind: 0})
	dial := func(address string) (net.Conn, error) {
		if strings.HasPrefix(address, "1.1.1.1:") {
			client, server := net.Pipe()
			server.Close()
			return client, nil
		}
		return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}
	}
	return root, partners, probeWith(map[string][]string{"cf.example.org": {"104.21.76.102"}}, dial)
}

func TestSupportRobotMailsThePartnerOnceAndDoesNotRepeat(t *testing.T) {
	now := time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC)
	root, partners, probe := supportScenario(t, now)
	type mail struct{ call, kind, to, subject, text string }
	var sent []mail
	send := func(call, kind, to string, c mailContent) error {
		sent = append(sent, mail{call, kind, to, c.Subject, c.Text})
		return nil
	}
	snapshot := presence{PartnerConnect: true}
	run := func(at time.Time) { runSupportRobot(context.Background(), root, probe, partners, snapshot, at, send) }

	run(now)
	if len(sent) != 1 || sent[0].to != "iz0awg@example.org" || sent[0].kind != "support" {
		t.Fatalf("doveva partire una email al partner: %+v", sent)
	}
	if !strings.Contains(sent[0].subject, "Proxy") || !strings.Contains(sent[0].text, "Mario") || !strings.Contains(sent[0].text, "Hallo") {
		t.Fatalf("email non nella lingua del partner o senza il suo nome: %q", sent[0].subject)
	}
	run(now.Add(24 * time.Hour))
	if len(sent) != 1 {
		t.Fatalf("lo stesso problema non si ripete prima di due giorni: %d email", len(sent))
	}
	run(now.Add(3 * 24 * time.Hour))
	if len(sent) != 3 || sent[1].kind != "support" || sent[2].kind != "support-sysop" {
		t.Fatalf("dopo tre giorni, se persiste, serve un richiamo al partner e una nota al sysop: %+v", sent)
	}
	if sent[2].to == sent[1].to {
		t.Fatal("la nota va al sysop, non al partner")
	}
	if !strings.HasPrefix(sent[1].subject, "Erinnerung · ") || !strings.Contains(sent[1].text, "bereits geschrieben") {
		t.Fatalf("il richiamo deve dire che il problema persiste, nella lingua del partner: %q", sent[1].subject)
	}
	if strings.HasPrefix(sent[0].subject, "Erinnerung") {
		t.Fatal("la prima email non è un richiamo")
	}
	// un solo richiamo, poi basta: il robot non scrive più a quel partner per quel problema, nemmeno dopo settimane
	run(now.Add(5 * 24 * time.Hour))
	run(now.Add(30 * 24 * time.Hour))
	if len(sent) != 3 {
		t.Fatalf("dopo il richiamo il robot non scrive più: %d invii", len(sent))
	}
}

func TestSupportRobotStaysQuietWhenNothingCanBeSaid(t *testing.T) {
	now := time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC)
	count := func(mutate func(root string, partners map[string]partner)) int {
		root, partners, probe := supportScenario(t, now)
		mutate(root, partners)
		n := 0
		runSupportRobot(context.Background(), root, probe, partners, presence{PartnerConnect: true}, now, func(string, string, string, mailContent) error { n++; return nil })
		return n
	}
	for name, mutate := range map[string]func(string, map[string]partner){
		"senza indirizzo email": func(_ string, p map[string]partner) {
			e := p["IZ0AWG-6"]
			e.Email = ""
			p["IZ0AWG-6"] = e
		},
		"bloccato dal sysop": func(_ string, p map[string]partner) {
			e := p["IZ0AWG-6"]
			e.Blocked = true
			p["IZ0AWG-6"] = e
		},
		"configurazione del nodo mancante": func(root string, _ map[string]partner) { os.Remove(filepath.Join(root, "local", "dxregia-node.json")) },
	} {
		if n := count(mutate); n != 0 {
			t.Errorf("%s: sono partite %d email", name, n)
		}
	}
	if n := count(func(string, map[string]partner) {}); n != 1 {
		t.Fatalf("caso base: %d email", n)
	}
}

func TestSupportRobotSaysResolvedWhenThePartnerIsBack(t *testing.T) {
	now := time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC)
	root, partners, probe := supportScenario(t, now)
	var kinds []string
	send := func(call, kind, to string, c mailContent) error {
		kinds = append(kinds, kind)
		if kind == "support-resolved" && (!strings.Contains(c.Subject, "wieder verbunden") || to != "iz0awg@example.org") {
			t.Errorf("email di risoluzione sbagliata: %q a %s", c.Subject, to)
		}
		return nil
	}
	runSupportRobot(context.Background(), root, probe, partners, presence{PartnerConnect: true}, now, send)
	back := presence{PartnerConnect: true, Channels: []presenceChannel{{Call: "IZ0AWG-6", Kind: "node", State: "normal", Outbound: true}}}
	closeSupportCases(root, partners, presence{PartnerConnect: true}, now.Add(time.Minute), send) // ancora giù: niente
	closeSupportCases(root, partners, back, now.Add(2*time.Hour), send)
	closeSupportCases(root, partners, back, now.Add(3*time.Hour), send) // una volta sola
	if strings.Join(kinds, ",") != "support,support-resolved" {
		t.Fatalf("email inviate: %v", kinds)
	}
}

func TestConnectNowRefusesAPartnerWithoutAnAddress(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "local_data"), 0700); err != nil {
		t.Fatal(err)
	}
	partners := map[string]partner{
		"R1BLH-2": {partnerDetails: partnerDetails{Call: "R1BLH-2", Host: noPartnerHost, Port: 7300}, Provisioning: "Pronto in uscita"},
		"N2KI":    {partnerDetails: partnerDetails{Call: "N2KI", Host: "dxc.example.org", Port: 7300}, Provisioning: "Pronto in uscita"},
	}
	if err := savePartners(filepath.Join(root, ".dxregia-partners.json"), partners); err != nil {
		t.Fatal(err)
	}
	snapshot := presence{At: time.Now().Unix(), PartnerConnect: true, OutgoingReady: map[string]bool{"R1BLH-2": true, "N2KI": true}}
	if err := writePrivateJSON(filepath.Join(root, "local_data", "dxregia-presence.json"), snapshot); err != nil {
		t.Fatal(err)
	}
	auth := &sysopAuth{session: sessionHash("test"), expires: time.Now().Add(time.Hour), factorOK: true}
	mux := http.NewServeMux()
	if err := registerPartners(ctx, mux, root, auth); err != nil {
		t.Fatal(err)
	}
	connect := func(call string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/partners/"+call+"/connect", strings.NewReader(`""`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: sysopCookie, Value: "test"})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := connect("R1BLH-2"); code != http.StatusConflict {
		t.Fatalf("senza indirizzo non si chiama: %d", code)
	}
	if _, err := os.Stat(filepath.Join(root, "local_data", "dxregia-partners", "R1BLH-2.connect")); err == nil {
		t.Fatal("è stata accodata una chiamata a un indirizzo che non esiste")
	}
	if code := connect("N2KI"); code != http.StatusAccepted {
		t.Fatalf("un partner con indirizzo si chiama: %d", code)
	}
}

func TestSupportRobotRunsAtEveryChosenHourOfTheDay(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 19, h, m, 0, 0, time.UTC) }
	three := supportRobotSettings{Enabled: true, Hours: []int{6, 13, 21}}
	served := func(hours ...int) supportRobotState {
		return supportRobotState{LastRun: "2026-12-19", Day: "2026-12-19", Done: hours}
	}
	for _, c := range []struct {
		name  string
		state supportRobotState
		now   time.Time
		want  bool
	}{
		{"primo orario", supportRobotState{LastRun: "2026-12-18", Day: "2026-12-18", Done: []int{6, 13, 21}}, at(6, 0), true},
		{"primo orario già servito", served(6), at(12, 59), false},
		{"secondo orario", served(6), at(13, 0), true},
		{"secondo orario già servito", served(6, 13), at(20, 0), false},
		{"terzo orario", served(6, 13), at(21, 5), true},
		{"tutti serviti", served(6, 13, 21), at(23, 59), false},
		{"nodo spento tutto il giorno: un giro solo", supportRobotState{LastRun: "2026-12-18"}, at(22, 0), true},
	} {
		if got := three.due(c.state, c.now); got != c.want {
			t.Errorf("%s: %v, atteso %v", c.name, got, c.want)
		}
	}
}

func TestSupportRobotRunMarksEveryPassedHourAsServed(t *testing.T) {
	now := time.Date(2026, 12, 19, 14, 0, 0, 0, time.UTC)
	root, partners, probe := supportScenario(t, now)
	if err := writePrivateJSON(supportRobotSettingsPath(root), supportRobotSettings{Enabled: true, Hours: []int{21, 6, 13, 6}}); err != nil {
		t.Fatal(err)
	}
	if got := readSupportRobotSettings(root).Hours; len(got) != 3 || got[0] != 6 || got[1] != 13 || got[2] != 21 {
		t.Fatalf("orari ordinati e senza doppioni: %v", got)
	}
	runSupportRobot(context.Background(), root, probe, partners, presence{PartnerConnect: true}, now, nil)
	state := readSupportRobotState(root)
	if state.Day != "2026-12-19" || len(state.Done) != 2 || state.Done[0] != 6 || state.Done[1] != 13 {
		t.Fatalf("stato: %+v", state)
	}
	if readSupportRobotSettings(root).due(state, now.Add(time.Hour)) {
		t.Fatal("alle 15 non c'è altro da fare finché non arrivano le 21")
	}
	if !readSupportRobotSettings(root).due(state, time.Date(2026, 12, 19, 21, 0, 0, 0, time.UTC)) {
		t.Fatal("alle 21 deve partire il terzo giro")
	}
}

func TestSupportRobotReadsTheOldSingleHourFile(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(supportRobotSettingsPath(root)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(supportRobotSettingsPath(root), []byte(`{"Enabled":true,"Hour":18}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := readSupportRobotSettings(root); !s.Enabled || len(s.Hours) != 1 || s.Hours[0] != 18 || s.Hour != nil {
		t.Fatalf("il vecchio formato si converte: %+v", s)
	}
}

// Il server reale blocca la 443 verso i DNS pubblici ma lascia passare la 53: il robot non deve credersi senza rete.
func TestOurNetworkWorksWhenOnlyPort53IsOpen(t *testing.T) {
	dial := func(address string) (net.Conn, error) {
		if address == "9.9.9.9:53" {
			client, server := net.Pipe()
			server.Close()
			return client, nil
		}
		return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}
	}
	if !ourNetworkWorks(context.Background(), probeWith(nil, dial)) {
		t.Fatal("con la 53 aperta la rete funziona")
	}
	blocked := func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED} }
	if ourNetworkWorks(context.Background(), probeWith(nil, blocked)) {
		t.Fatal("con tutto chiuso la rete non funziona")
	}
}

// Un riavvio del servizio azzera «da quando è giù»: il robot deve contare dall'ultima volta che il partner era collegato.
func TestSupportHealthCountsFromLastConnectionNotFromRestart(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	events := []healthEvent{
		{Call: "N2KI", At: now.Add(-60 * time.Hour).Unix(), Kind: healthUp},
		{Call: "N2KI", At: now.Add(-59 * time.Hour).Unix(), Kind: healthDown},
		{At: now.Add(-1 * time.Minute).Unix(), Kind: healthResumed},
		{Call: "N2KI", At: now.Add(-30 * time.Second).Unix(), Kind: healthDown},
	}
	health := supportHealth(partner{}, events, "N2KI", now)
	if now.Unix()-health.Since < int64(supportMinDown/time.Second) {
		t.Fatalf("giù da 60 ore, contato da %d secondi", now.Unix()-health.Since)
	}
}

func TestSupportMailGoesOutAtOnceForMistakesButWaitsForPossibleOutages(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	fresh := partner{partnerDetails: partnerDetails{Call: "N2KI", Email: "n2ki@example.org", Lang: "en"}, RegisteredAt: now.Add(-10 * time.Minute)}
	down := partnerHealth{Known: true, Since: now.Add(-time.Minute).Unix()}
	for _, code := range []string{diagPasswordRejected, diagWrongCallsign, diagNoHost, diagPrivate, diagDNS, diagCDN} {
		if !supportMailDue(fresh, down, supportSent{}, false, code, now) {
			t.Fatalf("%s: l'errore si dice subito, anche a chi si è appena registrato", code)
		}
	}
	before := now.Add(-time.Hour)
	used := fresh
	used.FirstConnectedAt = &before
	if supportMailDue(used, down, supportSent{}, false, diagTimeout, now) {
		t.Fatal("chi funzionava fino a un minuto fa potrebbe avere un guasto passeggero: si aspetta")
	}
	// se la causa cambia, il robot riscrive dopo un'ora; la stessa causa non si ripete prima di una settimana
	sent := supportSent{Code: diagPasswordRejected, At: now.Add(-2 * time.Hour).Unix()}
	if !supportMailDue(fresh, down, sent, true, diagWrongCallsign, now) {
		t.Fatal("causa cambiata: serve una nuova email")
	}
	if supportMailDue(fresh, down, sent, true, diagPasswordRejected, now) {
		t.Fatal("stessa causa: non si ripete subito")
	}
}
