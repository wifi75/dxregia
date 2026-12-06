package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUnusedRegistrationsExpire(t *testing.T) {
	root := t.TempDir()
	now := time.Now().UTC()
	at := func(hours int) *time.Time { v := now.Add(-time.Duration(hours) * time.Hour); return &v }
	items := map[string]registration{
		"IU3OLD": {Call: "IU3OLD", Status: regDone, ConfirmedAt: at(60), AutoExpire: true},
		"IU3NEW": {Call: "IU3NEW", Status: regDone, ConfirmedAt: at(10), AutoExpire: true},
		"IU3LEG": {Call: "IU3LEG", Status: regDone, ConfirmedAt: at(500)},
		"IU3USD": {Call: "IU3USD", Status: regDone, ConfirmedAt: at(500), AutoExpire: true, Connected: true},
	}
	if !expireUnusedRegistrations(root, items, now, 48*time.Hour) {
		t.Fatal("an unused registration past the deadline must be removed")
	}
	if _, ok := items["IU3OLD"]; ok {
		t.Fatal("IU3OLD never connected within 2 days and must be removed")
	}
	for _, call := range []string{"IU3NEW", "IU3LEG", "IU3USD"} {
		if _, ok := items[call]; !ok {
			t.Fatalf("%s must be kept (recent, legacy or already connected)", call)
		}
	}
	if _, err := os.Stat(filepath.Join(registrationQueueDir(root), "IU3OLD.revoke")); err != nil {
		t.Fatal("the node must be told to revoke the removed registration")
	}
}
