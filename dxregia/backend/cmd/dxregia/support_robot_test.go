package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSupportRobotRunsOncePerDayAtTheChosenHour(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 19, h, m, 0, 0, time.UTC) }
	on := supportRobotSettings{Enabled: true, Hour: 9}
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
		{"spento", supportRobotSettings{Hour: 9}, yesterday, at(12, 0), false},
		{"ora scelta diversa", supportRobotSettings{Enabled: true, Hour: 18}, yesterday, at(12, 0), false},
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

	if !runSupportRobot(context.Background(), root, probeWith(hosts, refused), partners, snapshot, now) {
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
	if runSupportRobot(context.Background(), root, probe, partners, presence{PartnerConnect: true}, time.Now()) {
		t.Fatal("senza rete nostra il giro non si dà per fatto")
	}
	if state := readSupportRobotState(root); state.LastRun != "" {
		t.Fatalf("niente stato salvato: %+v", state)
	}
	if runSupportRobot(context.Background(), root, probe, partners, presence{}, time.Now()) {
		t.Fatal("senza lo stato del motore non si controlla niente")
	}
}

func TestSupportRobotSettingsAreOptionalAndValidated(t *testing.T) {
	root := t.TempDir()
	if s := readSupportRobotSettings(root); s.Enabled || s.Hour != 9 {
		t.Fatalf("di base spento alle 9 UTC: %+v", s)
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
	for _, bad := range []string{`{"Enabled":true,"Hour":24}`, `{"Enabled":true,"Hour":-1}`, `{"Enabled":true,"Hour":9,"Extra":1}`, `not json`} {
		if call(http.MethodPut, bad, true).Code != http.StatusBadRequest {
			t.Fatalf("accettato: %s", bad)
		}
	}
	if call(http.MethodPut, `{"Enabled":true,"Hour":18}`, true).Code != http.StatusNoContent {
		t.Fatal("impostazioni valide rifiutate")
	}
	if s := readSupportRobotSettings(root); !s.Enabled || s.Hour != 18 {
		t.Fatalf("salvato: %+v", s)
	}
	if got := call(http.MethodGet, "", true); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"Hour":18`) {
		t.Fatalf("lettura: %d %s", got.Code, got.Body.String())
	}
}
