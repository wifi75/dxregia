package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// locatorRoot prepara una cartella del nodo con la ricerca attiva e la fotografia della rete appena scritta.
func locatorRoot(t *testing.T, enabled bool, channels ...presenceChannel) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o700); err != nil {
		t.Fatal(err)
	}
	settings, _ := json.Marshal(locatorSettings{Enabled: enabled, HamQTHCall: "A", HamQTHPassword: "p"})
	if err := os.WriteFile(locatorSettingsPath(root), settings, 0o600); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := json.Marshal(presence{At: time.Now().Unix(), Channels: channels})
	if err := os.WriteFile(filepath.Join(root, "local_data", "dxregia-presence.json"), snapshot, 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLocatorHelpers(t *testing.T) {
	if got := squareOf(45.5, 12.3); got != "JN65" {
		t.Fatalf("squareOf = %s", got)
	}
	lat, lon, ok := squareCenter("JN65")
	if !ok || lat != 45.5 || lon != 13 {
		t.Fatalf("squareCenter = %v %v %v", lat, lon, ok)
	}
	for in, want := range map[string]string{"iu3abc-1": "IU3ABC", "IU3ABC/P": "IU3ABC", "EA8/IU3ABC": "IU3ABC", "??": ""} {
		if got := baseCall(in); got != want {
			t.Fatalf("baseCall(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLocatorProviders(t *testing.T) {
	ham := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.RawQuery
		switch {
		case strings.Contains(q, "u=A"):
			w.Write([]byte(`<HamQTH><session><session_id>sid</session_id></session></HamQTH>`))
		case strings.Contains(q, "callsign=IU3ABC"):
			w.Write([]byte(`<HamQTH><search><grid>jn55wk</grid></search></HamQTH>`))
		default:
			w.Write([]byte(`<HamQTH><session><error>Callsign not found</error></session></HamQTH>`))
		}
	}))
	defer ham.Close()
	qrzSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.RawQuery
		switch {
		case strings.Contains(q, "username="):
			w.Write([]byte(`<QRZDatabase><Session><Key>k1</Key></Session></QRZDatabase>`))
		case strings.Contains(q, "callsign=IU3ABC"):
			w.Write([]byte(`<QRZDatabase><Callsign><call>IU3ABC</call><grid>JN55</grid></Callsign></QRZDatabase>`))
		default:
			w.Write([]byte(`<QRZDatabase><Session><Key>k1</Key><Error>Not found: X</Error></Session></QRZDatabase>`))
		}
	}))
	defer qrzSrv.Close()
	oldH, oldQ := hamqthBase, qrzBase
	hamqthBase, qrzBase = ham.URL, qrzSrv.URL+"/"
	defer func() { hamqthBase, qrzBase = oldH, oldQ }()

	l := &locatorStore{}
	set := locatorSettings{HamQTHCall: "A", HamQTHPassword: "p", QRZUser: "u", QRZPassword: "p"}
	e, err := l.hamqth(context.Background(), set, "IU3ABC")
	if err != nil || e.Grid != "JN55WK" || e.Source != "HamQTH" {
		t.Fatalf("hamqth %+v %v", e, err)
	}
	if _, err := l.hamqth(context.Background(), set, "NOPE"); err != errLocatorNotFound {
		t.Fatalf("hamqth miss: %v", err)
	}
	e, err = l.qrz(context.Background(), set, "IU3ABC")
	if err != nil || e.Grid != "JN55" || e.Source != "QRZ" {
		t.Fatalf("qrz %+v %v", e, err)
	}
	if _, err := l.qrz(context.Background(), set, "NOPE"); err != errLocatorNotFound {
		t.Fatalf("qrz miss: %v", err)
	}
}

func TestLocatorTickLooksUpPartnerNodesBeforeTelnetUsers(t *testing.T) {
	var mu sync.Mutex
	var searched []string
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ham := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.RawQuery
		if strings.Contains(q, "u=A") {
			w.Write([]byte(`<HamQTH><session><session_id>sid</session_id></session></HamQTH>`))
			return
		}
		mu.Lock()
		searched = append(searched, q)
		mu.Unlock()
		if strings.Contains(q, "callsign=IU3ABC") {
			w.Write([]byte(`<HamQTH><search><grid>jn55wk</grid></search></HamQTH>`))
			time.AfterFunc(50*time.Millisecond, cancel) // basta la prima ricerca: il giro si ferma e il test resta rapido
			return
		}
		w.Write([]byte(`<HamQTH><session><error>Callsign not found</error></session></HamQTH>`))
	}))
	defer ham.Close()
	old := hamqthBase
	hamqthBase = ham.URL
	defer func() { hamqthBase = old }()

	// Cinque utenti telnet non ancora noti, poi un nodo partner: il nodo non deve restare in fondo alla coda.
	channels := []presenceChannel{}
	for _, call := range []string{"K1AAA", "K1BBB", "K1CCC", "K1DDD", "K1EEE"} {
		channels = append(channels, presenceChannel{Call: call, Kind: "telnet"})
	}
	channels = append(channels, presenceChannel{Call: "IU3ABC-2", Kind: "node"})
	root := locatorRoot(t, true, channels...)

	l := &locatorStore{}
	l.tick(ctx, root, time.Now())

	mu.Lock()
	defer mu.Unlock()
	if len(searched) == 0 || !strings.Contains(searched[0], "callsign=IU3ABC") || strings.Contains(searched[0], "SSID") {
		t.Fatalf("the partner node must be searched first, without SSID: %v", searched)
	}
	l.mu.Lock()
	entry := l.cache["IU3ABC"]
	l.mu.Unlock()
	if entry.Grid != "JN55WK" || entry.Source != "HamQTH" {
		t.Fatalf("cache for the node base callsign = %+v", entry)
	}
}

func TestNetworkMapPlacesPartnerNodeAtItsLocator(t *testing.T) {
	root := locatorRoot(t, true,
		presenceChannel{Call: "IU3ABC-2", Kind: "node", State: "normal"},
		presenceChannel{Call: "K1AAA", Kind: "telnet"},
	)
	old := locators
	locators = &locatorStore{root: root, loaded: true, cache: map[string]locatorEntry{
		"IU3ABC": {Grid: "JN55WK", Lat: 45.3, Lon: 11.2, Source: "HamQTH", At: time.Now().Unix()},
	}}
	defer func() { locators = old }()
	wantLat, wantLon, _ := squareCenter("JN55")

	type reply struct {
		Channels []struct {
			Call           string
			Kind           string
			Grid           string
			PosLat, PosLon float64
		}
		Sources []string
	}
	fetch := func() reply {
		mux := http.NewServeMux()
		registerNetworkMap(mux, root)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/network-map", nil))
		var out reply
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("answer: %v %s", err, w.Body.String())
		}
		return out
	}

	out := fetch()
	if len(out.Channels) != 2 {
		t.Fatalf("channels = %+v", out.Channels)
	}
	node := out.Channels[0]
	if node.Call != "IU3ABC-2" || node.Kind != "node" || node.Grid != "JN55" || node.PosLat != wantLat || node.PosLon != wantLon {
		t.Fatalf("node = %+v, want grid JN55 at %v,%v", node, wantLat, wantLon)
	}
	if out.Channels[1].Grid != "" || len(out.Sources) != 1 || out.Sources[0] != "HamQTH" {
		t.Fatalf("telnet user without locator must stay at the country centre: %+v sources=%v", out.Channels[1], out.Sources)
	}
	// Il locator esatto (JN55WK) non esce mai: solo il quadrato di 4 caratteri.

	// Con la ricerca spenta la mappa non rivela nessuna posizione, anche se la cache è piena.
	settings, _ := json.Marshal(locatorSettings{Enabled: false, HamQTHCall: "A", HamQTHPassword: "p"})
	if err := os.WriteFile(locatorSettingsPath(root), settings, 0o600); err != nil {
		t.Fatal(err)
	}
	if off := fetch(); off.Channels[0].Grid != "" || len(off.Sources) != 0 {
		t.Fatalf("lookup disabled but the map shows %+v", off)
	}
}
