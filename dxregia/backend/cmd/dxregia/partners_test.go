package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

func TestRecordFirstConnections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "partners.json")
	partners := map[string]partner{"Q1QQQ-2": {}, "Q3QQQ-2": {}}
	now := time.Now().Unix()
	recordFirstConnections(path, partners, presence{At: now, Channels: []presenceChannel{
		{Call: "Q1QQQ-2", Kind: "node", State: "normal", Since: now - 30},
		{Call: "Q3QQQ-2", Kind: "node", State: "init", Since: now - 1},
	}})
	recordFirstConnections(path, partners, presence{At: now + 3, Channels: []presenceChannel{
		{Call: "Q1QQQ-2", Kind: "node", State: "normal", Since: now + 1},
	}})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]partner
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	first := saved["Q1QQQ-2"].FirstConnectedAt
	if first == nil || first.Unix() != now-30 || saved["Q3QQQ-2"].FirstConnectedAt != nil {
		t.Fatalf("unexpected first connections: %+v", saved)
	}
}

func TestDisableInboundRequestIsQueuedAsOutgoingOnly(t *testing.T) {
	root := t.TempDir()
	if err := queueOutgoingPartnerProvision(root, "LU9DA-4", "disable-inbound:"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-partners", "LU9DA-4.enable"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^disable-inbound:[0-9a-f]{48}$`).Match(data) {
		t.Fatalf("unexpected request: %q", data)
	}
	if err := queueOutgoingPartnerProvision(root, "LU9DA-4", "disable-inbound:"); err == nil {
		t.Fatal("a second request must not overwrite the queued one")
	}
}
