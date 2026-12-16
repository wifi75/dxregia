package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestBlockingPartnerQueuesOrderAndIsReversible(t *testing.T) {
	root := t.TempDir()
	entry := partner{partnerDetails: partnerDetails{Call: "R1BLH-2"}}
	now := time.Now()
	if err := setPartnerBlocked(root, &entry, true, now); err != nil || !entry.Blocked || entry.BlockedAt == nil {
		t.Fatalf("blocco non applicato: %v %+v", err, entry)
	}
	if data, err := os.ReadFile(blockPath(root, "R1BLH-2")); err != nil || string(data) != "1" {
		t.Fatalf("ordine di blocco mancante: %q %v", data, err)
	}
	if err := setPartnerBlocked(root, &entry, false, now); err != nil || entry.Blocked || entry.BlockedAt != nil {
		t.Fatalf("riattivazione non applicata: %v %+v", err, entry)
	}
	if data, _ := os.ReadFile(blockPath(root, "R1BLH-2")); string(data) != "0" {
		t.Fatalf("ordine di riattivazione mancante: %q", data)
	}
	if len(entry.Notes) != 2 || !strings.Contains(entry.Notes[0].Text, "bloccato") {
		t.Fatalf("note non registrate: %+v", entry.Notes)
	}
}

func TestBlockedPartnerIsSkippedByAutomations(t *testing.T) {
	root := t.TempDir()
	entry := partner{partnerDetails: partnerDetails{Call: "R1BLH-2", Host: "h.example.org", Port: 7300}, Blocked: true, Provisioning: "Pronto in uscita"}
	if err := saveReconnect(root, "R1BLH-2", reconnectPlan{Host: "h.example.org", Port: 7300, Probe: true}); err != nil {
		t.Fatal(err)
	}
	reconnectPartners(root, map[string]partner{"R1BLH-2": entry}, presence{PartnerConnect: true, OutgoingReady: map[string]bool{"R1BLH-2": true}}, time.Now())
	if _, err := os.Stat(root + "/local_data/dxregia-partners/R1BLH-2.connect"); err == nil {
		t.Fatal("un nodo bloccato non si deve richiamare")
	}
}
