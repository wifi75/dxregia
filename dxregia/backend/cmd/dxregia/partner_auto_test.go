package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func autoRoot(t *testing.T) string {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local"), 0700); err != nil {
		t.Fatal(err)
	}
	node := `{"node":"IU3WJQ-7","sysop":"IU3WJQ","locator":"JN55TE","port":8000,"advertisedHost":"cluster.example.org","email":"sysop@example.org"}`
	if err := os.WriteFile(filepath.Join(root, "local", "dxregia-node.json"), []byte(node), 0600); err != nil {
		t.Fatal(err)
	}
	return root
}

func autoDetails(call string) partnerDetails {
	return partnerDetails{Call: call, Name: "node", Contact: "Anna", Email: "anna@example.org", Host: "node.example.org", Port: 7300, Lang: "fr"}
}

func TestNodeCallFromName(t *testing.T) {
	cases := []struct{ call, name, want string }{
		{"PA4JJ", "pa4jj-3", "PA4JJ-3"},
		{"pa4jj", " PA4JJ-12 ", "PA4JJ-12"},
		{"PA4JJ-3", "PA4JJ-3", "PA4JJ-3"},
		{"PA4JJ", "Il nodo di Jan", "PA4JJ"},
		{"PA4JJ", "PA4JJ-99", "PA4JJ"},
		{"PA4JJ", "PA4JJX-3", "PA4JJ"},
		{"N2KI", "", "N2KI"},
	}
	for _, c := range cases {
		if got := nodeCallFromName(c.call, c.name); got != c.want {
			t.Errorf("%q + %q = %q, atteso %q", c.call, c.name, got, c.want)
		}
	}
}

func TestAutoPartnerCreatesCardEnablesAccessAndQueuesMail(t *testing.T) {
	root := autoRoot(t)
	path := filepath.Join(root, ".dxregia-partners.json")
	partners := map[string]partner{}
	if err := queueAutoPartner(root, autoDetails("F4ABC-2")); err != nil {
		t.Fatal(err)
	}
	processAutoPartners(root, path, partners, true, time.Now())
	entry, ok := partners["F4ABC-2"]
	if !ok || entry.Provisioning != "In attesa di Mojo" || entry.Lang != "fr" || len(entry.Notes) != 1 {
		t.Fatalf("partner not registered: %+v", entry)
	}
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	for _, name := range []string{"F4ABC-2.enable", "F4ABC-2.mail.json", "F4ABC-2.inbound"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "F4ABC-2.auto.json")); err == nil {
		t.Error("the request must be consumed")
	}
}

func TestAutoPartnerWithPasswordAlsoConnectsOutAndNeverKeepsTheRequest(t *testing.T) {
	stubLookup(t, "93.184.216.34")
	root := autoRoot(t)
	path := filepath.Join(root, ".dxregia-partners.json")
	partners := map[string]partner{}
	if err := queueAutoPartnerWith(root, autoDetails("F4ABC-2"), "secret123", ""); err != nil {
		t.Fatal(err)
	}
	processAutoPartners(root, path, partners, true, time.Now())
	plan, err := readReconnect(root, "F4ABC-2")
	if err != nil || plan.Password != "secret123" || plan.Host != "node.example.org" || plan.Port != 7300 || plan.Disabled {
		t.Fatalf("outgoing plan not saved: %+v %v", plan, err)
	}
	if _, err := os.Stat(filepath.Join(root, "local_data", "dxregia-partners", "F4ABC-2.auto.json")); err == nil {
		t.Error("the queued request holds the password and must be deleted")
	}
	if err := queueAutoPartnerWith(root, autoDetails("F4ABC-3"), "non valida!", ""); err == nil {
		t.Error("a password with symbols must be refused")
	}
	processAutoPartners(root, path, map[string]partner{}, true, time.Now())
	if _, err := readReconnect(root, "F4ABC-3"); err == nil {
		t.Error("no outgoing plan without a password")
	}
}

func TestAutoPartnerUsesThePasswordShownToTheRequester(t *testing.T) {
	root := autoRoot(t)
	path := filepath.Join(root, ".dxregia-partners.json")
	partners := map[string]partner{}
	shown := "abcdef0123456789abcdef0123456789"
	if err := queueAutoPartnerWith(root, autoDetails("F4SHW-2"), "", shown); err != nil {
		t.Fatal(err)
	}
	if err := queueAutoPartnerWith(root, autoDetails("F4BAD-2"), "", "corta"); err == nil {
		t.Fatal("a too short password must be refused")
	}
	processAutoPartners(root, path, partners, true, time.Now())
	data, err := os.ReadFile(filepath.Join(root, "local_data", "dxregia-partners", "F4SHW-2.inbound"))
	if err != nil || string(data) != shown {
		t.Fatalf("the stored inbound password must be the one shown: %q %v", data, err)
	}
	if _, err := readReconnect(root, "F4SHW-2"); err == nil {
		t.Error("inbound first: no outgoing attempts without the node's own password")
	}
}

func TestAutoPartnerAvailable(t *testing.T) {
	root := autoRoot(t)
	path := filepath.Join(root, ".dxregia-partners.json")
	now := time.Now()
	if !autoPartnerAvailable(root, "f4new-2", now) {
		t.Fatal("a new node is available by default")
	}
	partners := map[string]partner{"F4OLD-2": {partnerDetails: autoDetails("F4OLD-2")}}
	if err := savePartners(path, partners); err != nil {
		t.Fatal(err)
	}
	if autoPartnerAvailable(root, "F4OLD-2", now) {
		t.Fatal("an existing node is never configured automatically")
	}
	if err := writeAutoPartner(root, autoPartnerSettings{Enabled: false, DailyLimit: 10}); err != nil {
		t.Fatal(err)
	}
	if autoPartnerAvailable(root, "F4NEW-2", now) {
		t.Fatal("switched off")
	}
	if err := writeAutoPartner(root, autoPartnerSettings{Enabled: true, DailyLimit: 1}); err != nil {
		t.Fatal(err)
	}
	partners["F4TDY-2"] = partner{partnerDetails: autoDetails("F4TDY-2"), Notes: []partnerNote{{Text: autoPartnerNote, At: now}}}
	if err := savePartners(path, partners); err != nil {
		t.Fatal(err)
	}
	if autoPartnerAvailable(root, "F4NEW-2", now) {
		t.Fatal("daily limit reached")
	}
}

func TestAutoPartnerLeavesExistingDisabledAndLimitedRequestsToTheSysop(t *testing.T) {
	root := autoRoot(t)
	path := filepath.Join(root, ".dxregia-partners.json")
	partners := map[string]partner{"F4ABC-2": {partnerDetails: autoDetails("F4ABC-2")}}
	_ = queueAutoPartner(root, autoDetails("F4ABC-2"))
	processAutoPartners(root, path, partners, true, time.Now())
	if len(partners) != 1 || len(partners["F4ABC-2"].Notes) != 0 {
		t.Fatal("an existing node must never be touched")
	}

	_ = queueAutoPartner(root, autoDetails("G1AAA-1"))
	processAutoPartners(root, path, partners, false, time.Now())
	if _, ok := partners["G1AAA-1"]; ok {
		t.Fatal("without working mail there is nobody to send the password to")
	}

	if err := writeAutoPartner(root, autoPartnerSettings{Enabled: false, DailyLimit: 5}); err != nil {
		t.Fatal(err)
	}
	_ = queueAutoPartner(root, autoDetails("G1AAA-1"))
	processAutoPartners(root, path, partners, true, time.Now())
	if _, ok := partners["G1AAA-1"]; ok {
		t.Fatal("disabled setting ignored")
	}

	if err := writeAutoPartner(root, autoPartnerSettings{Enabled: true, DailyLimit: 1}); err != nil {
		t.Fatal(err)
	}
	_ = queueAutoPartner(root, autoDetails("G1AAA-1"))
	_ = queueAutoPartner(root, autoDetails("G2BBB-1"))
	processAutoPartners(root, path, partners, true, time.Now())
	auto := 0
	for _, entry := range partners {
		if len(entry.Notes) == 1 && entry.Notes[0].Text == autoPartnerNote {
			auto++
		}
	}
	if auto != 1 {
		t.Fatalf("daily limit not enforced: %d automatic partners", auto)
	}
}

func TestRemovePartnerFilesCleansUpAndAsksMojoToRevokeAccess(t *testing.T) {
	root := autoRoot(t)
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"N2KI.inbound", "N2KI.reconnect.json", "N2KI.mail.json", "N2KI.result", "N2KI-2.inbound"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := removePartnerFiles(root, "N2KI"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"N2KI.inbound", "N2KI.reconnect.json", "N2KI.mail.json", "N2KI.result"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s was not removed", name)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "N2KI-2.inbound")); err != nil {
		t.Error("another node with a similar callsign must not be touched")
	}
	if _, err := os.Stat(filepath.Join(dir, "N2KI.remove")); err != nil {
		t.Error("Mojo was not asked to revoke the account")
	}
}

func TestNewNodeNeedsItsSuffix(t *testing.T) {
	for call, want := range map[string]bool{"VE9SC-1": true, "PA4JJ-15": true, "VE9SC": false, "VE9SC-0": false, "VE9SC-16": false, "VE9SC-": false} {
		if hasNodeSuffix(call) != want {
			t.Errorf("%s: want %v", call, want)
		}
	}
	root := autoRoot(t)
	if queueAutoPartner(root, autoDetails("F4NOS")) == nil {
		t.Fatal("a node without suffix must not be queued")
	}
}
