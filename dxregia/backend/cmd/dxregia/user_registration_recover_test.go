package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Recupero dei dati: solo il nominativo, risposta uguale per chi esiste e chi no, link all'email registrata, nuova password con Mojo (simulato).
func TestRecoverPasswordFlow(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local"), 0o755); err != nil {
		t.Fatal(err)
	}
	settings, _ := json.Marshal(registerSettings{Enabled: true, PublicURL: "https://dxregia.example.org"})
	if err := os.WriteFile(registerSettingsPath(root), settings, 0o600); err != nil {
		t.Fatal(err)
	}
	seed, _ := json.Marshal(map[string]registration{
		"IU3WJQ": {Call: "IU3WJQ", Email: "ham@example.org", Lang: "en", Cluster: "dxspider", Status: regDone, RequestedAt: time.Now().UTC()},
	})
	if err := os.WriteFile(filepath.Join(root, ".dxregia-registrations.json"), seed, 0o600); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var sent []string
	previous := registrationMailer
	registrationMailer = func(string) *registrationSender {
		return &registrationSender{from: "dx@example.org", send: func(to, message string) error {
			mu.Lock()
			sent = append(sent, to+"\n"+message)
			mu.Unlock()
			return nil
		}}
	}
	defer func() { registrationMailer = previous }()

	mux := http.NewServeMux()
	registerUsers(mux, root, &sysopAuth{})
	server := httptest.NewServer(mux)
	defer server.Close()
	post := func(path string, body any) (*http.Response, []byte) {
		encoded, _ := json.Marshal(body)
		response, err := http.Post(server.URL+path, "application/json", bytes.NewReader(encoded))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		data, _ := io.ReadAll(response.Body)
		return response, data
	}
	count := func() int { mu.Lock(); defer mu.Unlock(); return len(sent) }

	// Nominativo sconosciuto: stessa risposta, nessuna email.
	if response, _ := post("/api/register/recover", map[string]string{"Call": "IU3NOPE"}); response.StatusCode != http.StatusAccepted {
		t.Fatalf("unknown call → %d", response.StatusCode)
	}
	if response, _ := post("/api/register/recover", map[string]string{"Call": "bad call"}); response.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid call → %d", response.StatusCode)
	}
	time.Sleep(100 * time.Millisecond)
	if count() != 0 {
		t.Fatal("no email for an unknown callsign")
	}

	// Nominativo registrato: la risposta è identica e il link arriva all'email già registrata.
	if response, _ := post("/api/register/recover", map[string]string{"Call": "iu3wjq"}); response.StatusCode != http.StatusAccepted {
		t.Fatalf("known call → %d", response.StatusCode)
	}
	var message string
	for i := 0; i < 50 && message == ""; i++ {
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		if len(sent) > 0 {
			message = sent[0]
		}
		mu.Unlock()
	}
	if !strings.HasPrefix(message, "ham@example.org\n") {
		t.Fatalf("the link must go to the registered email, got %q", message)
	}
	link := regexp.MustCompile(`registrazione/conferma\?token=([0-9a-f]{48})`).FindStringSubmatch(decodedMessage(t, strings.SplitN(message, "\n", 2)[1]))
	if link == nil {
		t.Fatal("recovery link not found")
	}
	// Una seconda richiesta ravvicinata non manda un altro messaggio.
	post("/api/register/recover", map[string]string{"Call": "IU3WJQ"})
	time.Sleep(150 * time.Millisecond)
	if count() != 1 {
		t.Fatalf("a second request within 30 minutes must not send another email, sent %d", count())
	}

	// Mojo simulato: legge il file .reset e conferma.
	hashes := make(chan string, 1)
	go func() {
		queued := filepath.Join(registrationQueueDir(root), "IU3WJQ.reset")
		for i := 0; i < 100; i++ {
			if data, err := os.ReadFile(queued); err == nil {
				hashes <- string(data)
				_ = os.WriteFile(filepath.Join(registrationQueueDir(root), "IU3WJQ.result"), []byte("Registrato"), 0o600)
				_ = os.Remove(queued)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()
	response, data := post("/api/register/confirm", map[string]string{"Token": link[1]})
	var answer struct {
		Password string
		Days     int
		Host     string
	}
	if response.StatusCode != http.StatusOK || json.Unmarshal(data, &answer) != nil || len(answer.Password) < 12 || answer.Days != 0 {
		t.Fatalf("recover confirm → %d %s", response.StatusCode, data)
	}
	if bcrypt.CompareHashAndPassword([]byte(<-hashes), []byte(answer.Password)) != nil {
		t.Fatal("the queued hash must match the new password")
	}
	if count() != 2 || !strings.Contains(decodedMessage(t, strings.SplitN(sent[1], "\n", 2)[1]), answer.Password) {
		t.Fatal("the new credentials must be emailed")
	}
	// Il link vale una volta sola.
	if response, _ := post("/api/register/confirm", map[string]string{"Token": link[1]}); response.StatusCode != http.StatusNotFound {
		t.Fatalf("reused recovery link → %d", response.StatusCode)
	}
}
