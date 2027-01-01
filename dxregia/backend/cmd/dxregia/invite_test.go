package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInviteMailInEveryLanguage(t *testing.T) {
	node := nodeConfig{Node: "IU3WJQ-7", AdvertisedHost: "cluster.example.org", Port: 8000, Locator: "JN55te"}
	for _, lang := range mailLanguages {
		content := inviteMail(lang, node)
		if content.Subject == "" || !strings.Contains(content.Subject, "IU3WJQ-7") {
			t.Fatalf("%s: oggetto senza nodo: %q", lang, content.Subject)
		}
		for _, part := range []string{content.Text, content.HTML, content.Subject} {
			if strings.Contains(part, "{node}") {
				t.Fatalf("%s: segnaposto non sostituito", lang)
			}
		}
		for _, want := range []string{mailPortalURL + "collegati", "cluster.example.org", "8000", "JN55te", "PA4JJ-3"} {
			if !strings.Contains(content.Text, want) {
				t.Fatalf("%s: manca %q nel testo", lang, want)
			}
		}
		if !strings.Contains(content.HTML, "cid:"+mailIconID) {
			t.Fatalf("%s: manca l'icona", lang)
		}
	}
	if inviteMail("zh", node).Subject != inviteMail("en", node).Subject {
		t.Fatal("una lingua sconosciuta deve ricadere sull'inglese")
	}
}

func TestInviteSchedule(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 30, 0, 0, time.UTC) // domenica
	at := func(y int, m time.Month, d, h int) time.Time { return time.Date(y, m, d, h, 0, 0, 0, time.UTC) }
	cases := []struct {
		name string
		s    inviteSettings
		want time.Time
	}{
		{"domenica, ora già passata: la domenica dopo", inviteSettings{Every: "week", Day: 0, Hour: 10}, at(2027, 1, 17, 10)},
		{"domenica, ora ancora da venire: oggi", inviteSettings{Every: "week", Day: 0, Hour: 15}, at(2027, 1, 10, 15)},
		{"mercoledì", inviteSettings{Every: "week", Day: 3, Hour: 9}, at(2027, 1, 13, 9)},
		{"giorno 5 del mese già passato: il mese dopo", inviteSettings{Every: "month", Day: 5, Hour: 9}, at(2027, 2, 5, 9)},
		{"giorno 20 del mese: questo mese", inviteSettings{Every: "month", Day: 20, Hour: 9}, at(2027, 1, 20, 9)},
	}
	for _, c := range cases {
		if got := c.s.firstAt(now); !got.Equal(c.want) {
			t.Fatalf("%s: %v, atteso %v", c.name, got, c.want)
		}
	}
	// dopo un invio fatto proprio nel giorno scelto
	sent := at(2027, 1, 13, 9) // mercoledì
	for name, c := range map[string]struct {
		s    inviteSettings
		from time.Time
		want time.Time
	}{
		"week":            {inviteSettings{Every: "week", Day: 3, Hour: 9}, sent, at(2027, 1, 20, 9)},
		"2weeks":          {inviteSettings{Every: "2weeks", Day: 3, Hour: 9}, sent, at(2027, 1, 27, 9)},
		"month":           {inviteSettings{Every: "month", Day: 13, Hour: 9}, sent, at(2027, 2, 13, 9)},
		"month giorno 1":  {inviteSettings{Every: "month", Day: 1, Hour: 9}, at(2027, 2, 1, 9), at(2027, 3, 1, 9)},
		"month giorno 28": {inviteSettings{Every: "month", Day: 28, Hour: 9}, at(2027, 2, 28, 9), at(2027, 3, 28, 9)},
	} {
		if got := c.s.nextAfter(c.from); !got.Equal(c.want) {
			t.Fatalf("%s: %v, atteso %v", name, got, c.want)
		}
	}
	if !validInviteDay("month", 28) || validInviteDay("month", 29) || validInviteDay("month", 0) || !validInviteDay("week", 0) || validInviteDay("week", 7) {
		t.Fatal("giorni validi sbagliati")
	}
}

func TestInviteAPI(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o700); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	registerInvites(mux, root, &sysopAuth{session: sessionHash("s"), expires: time.Now().Add(time.Hour), factorOK: true})
	call := func(method, path, body string, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if signedIn {
			r.AddCookie(&http.Cookie{Name: sysopCookie, Value: "s"})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := call("GET", "/api/invite", "", false); w.Code != 401 {
		t.Fatalf("senza accesso: %d", w.Code)
	}
	if w := call("PUT", "/api/invite", `{"Enabled":true,"Every":"daily","Hour":10}`, true); w.Code != 400 {
		t.Fatalf("frequenza non valida: %d", w.Code)
	}
	if w := call("PUT", "/api/invite", `{"Enabled":true,"Every":"month","Day":15,"Hour":10,"Recipients":[{"Email":"Mario <m@example.org>"}]}`, true); w.Code != 400 {
		t.Fatalf("indirizzo con nome: %d", w.Code)
	}
	if w := call("PUT", "/api/invite", `{"Enabled":true,"Every":"month","Day":29,"Hour":10}`, true); w.Code != 400 {
		t.Fatalf("giorno del mese non valido: %d", w.Code)
	}
	if w := call("PUT", "/api/invite", `{"Enabled":true,"Every":"month","Day":15,"Hour":10,"Recipients":[{"Email":"A@Example.org","Lang":"de"},{"Email":"a@example.org","Lang":"it"},{"Email":"b@example.org","Lang":"xx"}]}`, true); w.Code != 204 {
		t.Fatalf("salvataggio: %d %s", w.Code, w.Body)
	}
	var saved struct {
		Enabled    bool
		Recipients []inviteRecipient
	}
	if err := json.Unmarshal(call("GET", "/api/invite", "", true).Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if !saved.Enabled || len(saved.Recipients) != 2 || saved.Recipients[0].Email != "a@example.org" || saved.Recipients[0].Lang != "de" || saved.Recipients[1].Lang != "en" {
		t.Fatalf("elenco salvato: %+v", saved.Recipients)
	}
	if saved.Recipients[0].NextAt.IsZero() || !saved.Recipients[0].NextAt.After(time.Now()) {
		t.Fatalf("il primo invio deve essere programmato più avanti: %v", saved.Recipients[0].NextAt)
	}
	if w := call("POST", "/api/invite/send", `{"Email":"a@example.org"}`, true); w.Code != 409 {
		t.Fatalf("senza server di posta: %d", w.Code)
	}
	if w := call("GET", "/api/invite/preview?lang=it", "", true); w.Code != 200 || !strings.Contains(w.Body.String(), "data:image/png;base64") {
		t.Fatalf("anteprima: %d", w.Code)
	}
}

func TestInviteGetWithoutLogReturnsEmptyLists(t *testing.T) {
	root := t.TempDir()
	mux := http.NewServeMux()
	registerInvites(mux, root, &sysopAuth{session: sessionHash("s"), expires: time.Now().Add(time.Hour), factorOK: true})
	request := httptest.NewRequest(http.MethodGet, "/api/invite", nil)
	request.AddCookie(&http.Cookie{Name: sysopCookie, Value: "s"})
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	body := recorder.Body.String()
	if recorder.Code != http.StatusOK || strings.Contains(body, `"Log":null`) || strings.Contains(body, `"Recipients":null`) {
		t.Fatalf("elenchi vuoti attesi, non null: %d %s", recorder.Code, body)
	}
}
