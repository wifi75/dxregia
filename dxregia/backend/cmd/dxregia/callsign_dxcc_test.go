package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Usa la tabella dei prefissi di DXSpider che sta nel repository (engine/data), se c'è.
func TestPartnerFlagsForCallsignsWithoutMainPrefix(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "engine", "data", "prefix_data.pl"))
	if err != nil {
		t.Skip("tabella dei prefissi non disponibile")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "data", "prefix_data.pl"), source, 0o644); err != nil {
		t.Fatal(err)
	}
	directory := dxccDirectory{root: root, entries: map[int]dxccEntry{}}
	expected := map[string]string{
		"N4ZKF-1": "us", "W1WRA-2": "us", "K1AX-11": "us", "N2WQ-1": "us",
		"M0KGX-3": "gb", "G3ABC-1": "gb", "PA4JJ-3": "nl", "EA3LF-6": "es", "LU9DA-4": "ar", "IU3WJQ-7": "it", "DL1ABC-2": "de", "VE9SC-1": "ca",
	}
	for call, iso := range expected {
		if got, want := partnerFlag(directory, presence{}, call), flagOf(iso); got != want {
			t.Errorf("%s: bandiera %q, attesa %q", call, got, want)
		}
	}
}
