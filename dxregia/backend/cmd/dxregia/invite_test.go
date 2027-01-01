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
	now := time.Date(2027, 1, 10, 12, 30, 0, 0, time.UTC)
	if got := inviteFirstAt(now, 10); !got.Equal(time.Date(2027, 1, 11, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("ora già passata: %v", got)
	}
	if got := inviteFirstAt(now, 15); !got.Equal(time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)) {
		t.Fatalf("ora ancora da venire: %v", got)
	}
	for every, want := range map[string]time.Time{
		"week":   time.Date(2027, 1, 17, 10, 0, 0, 0, time.UTC),
		"2weeks": time.Date(2027, 1, 24, 10, 0, 0, 0, time.UTC),
		"month":  time.Date(2027, 2, 10, 10, 0, 0, 0, time.UTC),
	} {
		if got := inviteNextAfter(now, every, 10); !got.Equal(want) {
			t.Fatalf("%s: %v, atteso %v", every, got, want)
		}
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
	if w := call("PUT", "/api/invite", `{"Enabled":true,"Every":"month","Hour":10,"Recipients":[{"Email":"Mario <m@example.org>"}]}`, true); w.Code != 400 {
		t.Fatalf("indirizzo con nome: %d", w.Code)
	}
	if w := call("PUT", "/api/invite", `{"Enabled":true,"Every":"month","Hour":10,"Recipients":[{"Email":"A@Example.org","Lang":"de"},{"Email":"a@example.org","Lang":"it"},{"Email":"b@example.org","Lang":"xx"}]}`, true); w.Code != 204 {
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
