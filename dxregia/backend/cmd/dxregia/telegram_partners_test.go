package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTelegramPartnersSplitsIncomingAndOutgoing(t *testing.T) {
	root := t.TempDir()
	partners := `{"W1WRA-2":{"Call":"W1WRA-2","Host":"coax.w1wra.net","Port":7300},"N4ZKF-1":{"Call":"N4ZKF-1","Host":"non-indicato.invalid","Port":7300}}`
	if err := os.WriteFile(filepath.Join(root, ".dxregia-partners.json"), []byte(partners), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveReconnect(root, "W1WRA-2", reconnectPlan{Host: "coax.w1wra.net", Port: 7300, Probe: true}); err != nil {
		t.Fatal(err)
	}
	text := telegramPartners(root)
	in, out := strings.Index(text, "IN INGRESSO"), strings.Index(text, "IN USCITA")
	if in < 0 || out < 0 || in > out {
		t.Fatalf("mancano le due sezioni: %q", text)
	}
	if strings.Index(text, "N4ZKF-1") < in || strings.Index(text, "N4ZKF-1") > out {
		t.Fatalf("N4ZKF-1 (si collega lui) deve stare in ingresso: %q", text)
	}
	if strings.Index(text, "W1WRA-2") < out {
		t.Fatalf("W1WRA-2 (lo chiama il tuo nodo) deve stare in uscita: %q", text)
	}
}
