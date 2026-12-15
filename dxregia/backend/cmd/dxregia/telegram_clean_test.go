package main

import (
	"strings"
	"testing"
)

func TestCleanMailBodyDropsDecorationsAndFooter(t *testing.T) {
	text := "Nuova richiesta da N2WQ-2\n==========================\nHai ricevuto una richiesta.\n\n\n\nIndicativo: N2WQ-2\n--------\nNotifica automatica di DXRegia per il sysop.\n"
	got := cleanMailBody(text)
	if strings.Contains(got, "====") || strings.Contains(got, "----") || strings.Contains(got, "Notifica automatica") || strings.Contains(got, "\n\n\n") {
		t.Fatalf("testo non pulito: %q", got)
	}
	if !strings.Contains(got, "Indicativo: N2WQ-2") {
		t.Fatalf("il contenuto utile deve restare: %q", got)
	}
}
