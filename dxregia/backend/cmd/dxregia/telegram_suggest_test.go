package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// /suggest: senza testo spiega a cosa serve, con il testo risponde grazie e dopo 3 invii all'ora rifiuta.
func TestUserSuggestion(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".dxregia-registrations.json"), []byte(`{"IU3XYZ":{"Call":"IU3XYZ","Email":"a@example.org","Status":"Registrato"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeTelegramUsers(root, []telegramUser{{Call: "IU3XYZ", Chat: 77, Lang: "en"}}); err != nil {
		t.Fatal(err)
	}
	ask := func(text string) string { return telegramUserAnswer(root, 77, text, "en") }
	if got := ask("/suggest"); !strings.Contains(got, "Suggestions") || !strings.Contains(got, "/suggest your text") {
		t.Fatalf("usage: %s", got)
	}
	for i := 0; i < 3; i++ {
		if got := ask("/suggest add a map of the spots"); !strings.Contains(got, "Thank you") {
			t.Fatalf("send %d: %s", i, got)
		}
	}
	if got := ask("/suggerimento ancora uno"); !strings.Contains(got, "try again in an hour") {
		t.Fatalf("limit: %s", got)
	}
}
