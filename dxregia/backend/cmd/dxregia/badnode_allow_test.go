package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAllowBadNodeRemovesItFromBothListsAndKeepsAnImmuneBackup(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "local_data")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	base := "bless( {\n  name => 'badnode',\n  'OH8X-10' => 1258730778,\n  VE9SC => 1,\n}, 'DXHash' )\n"
	if err := os.WriteFile(filepath.Join(dir, "badnode"), []byte(base), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "badnode.local"), []byte("# mio\nVE9SC-3\nKK3ZZ-5\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := allowBadNode(root, "ve9sc-3", time.Now()); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "badnode"))
	l, _ := os.ReadFile(filepath.Join(dir, "badnode.local"))
	if strings.Contains(string(b), "VE9SC") || !strings.Contains(string(b), "OH8X-10") {
		t.Fatalf("base list: %s", b)
	}
	if strings.Contains(string(l), "VE9SC") || !strings.Contains(string(l), "KK3ZZ-5") || !strings.Contains(string(l), "# mio") {
		t.Fatalf("local list: %s", l)
	}
	if listedAsBad(root, "VE9SC-3") || !listedAsBad(root, "KK3ZZ-5") {
		t.Fatal("only the accepted node is freed")
	}
	// la copia sta in badlist-backups e nessun file nella cartella degli elenchi puo' essere letto come elenco attivo
	copies, _ := filepath.Glob(filepath.Join(dir, "badlist-backups", "*dxregia-allow-VE9SC-3*"))
	if len(copies) != 2 {
		t.Fatalf("expected a backup of each list: %v", copies)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "badnode") && e.Name() != "badnode" && e.Name() != "badnode.local" && e.Name() != "badlist-backups" {
			t.Fatalf("stray file the engine could read: %s", e.Name())
		}
	}
	// un nodo non presente non cambia nulla ma non da' errore
	if err := allowBadNode(root, "F4NEW-2", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := allowBadNode(root, "bad call", time.Now()); err == nil {
		t.Fatal("invalid callsign")
	}
}
