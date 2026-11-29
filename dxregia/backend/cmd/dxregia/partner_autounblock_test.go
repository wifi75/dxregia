package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func unblockSetup(t *testing.T, call string) (root, dir string, partners map[string]partner) {
	root = autoRoot(t)
	dir = filepath.Join(root, "local_data", "dxregia-partners")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	details := autoDetails(call)
	partners = map[string]partner{call: {partnerDetails: details, Notes: []partnerNote{{Text: autoPartnerNote}}}}
	must := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	must(call+".inbound", "0123456789abcdef0123456789abcdef0123456789abcdef")
	must(call+".result", lockedPartnerStatus)
	must(call+".mail.json", `{"Status":"Abilitazione non riuscita. Istruzioni non inviate."}`)
	return root, dir, partners
}

func TestAutoUnblockUnlocksThenEnablesInboundAndResendsTheMail(t *testing.T) {
	root, dir, partners := unblockSetup(t, "K1AX-11")
	path := filepath.Join(root, ".dxregia-partners.json")
	now := time.Now()
	if !advanceAutoUnblock(root, path, partners, now) {
		t.Fatal("a locked automatic partner must start the unlock")
	}
	data, err := os.ReadFile(filepath.Join(dir, "K1AX-11.enable"))
	if err != nil || !strings.HasPrefix(string(data), "unlock-outgoing:") {
		t.Fatalf("first step: unlock the account for outgoing use: %q %v", data, err)
	}
	if readStage(root, "K1AX-11") != stageUnlock {
		t.Fatal("stage must be remembered")
	}
	// Nulla da fare finché Mojo non risponde, e la stessa fase non si ripete.
	if advanceAutoUnblock(root, path, partners, now); strings.Contains(readStage(root, "K1AX-11"), "enable") {
		t.Fatal("no step without an answer")
	}
	// Mojo ha sbloccato il nodo (solo in uscita).
	_ = os.Remove(filepath.Join(dir, "K1AX-11.enable"))
	_ = os.WriteFile(filepath.Join(dir, "K1AX-11.result"), []byte("Pronto in uscita"), 0600)
	advanceAutoUnblock(root, path, partners, now)
	data, err = os.ReadFile(filepath.Join(dir, "K1AX-11.enable"))
	if err != nil || string(data) != "0123456789abcdef0123456789abcdef0123456789abcdef" {
		t.Fatalf("second step: enable the inbound access with the password already shown: %q %v", data, err)
	}
	mail, err := os.ReadFile(filepath.Join(dir, "K1AX-11.mail.json"))
	if err != nil || !strings.Contains(string(mail), "0123456789abcdef") || strings.Contains(string(mail), "non inviate") {
		t.Fatalf("the instructions mail must be prepared again: %s %v", mail, err)
	}
	if readStage(root, "K1AX-11") != stageEnable {
		t.Fatal("stage enable")
	}
	_ = os.Remove(filepath.Join(dir, "K1AX-11.enable"))
	_ = os.WriteFile(filepath.Join(dir, "K1AX-11.result"), []byte("Abilitato in Mojo"), 0600)
	advanceAutoUnblock(root, path, partners, now)
	if readStage(root, "K1AX-11") != stageDone {
		t.Fatal("done")
	}
}

func TestAutoUnblockNeverUnblocksANodeInABadList(t *testing.T) {
	root, dir, partners := unblockSetup(t, "K1AX-11")
	if err := os.WriteFile(filepath.Join(root, "local_data", "badnode.local"), []byte("K1AX-11\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".dxregia-partners.json")
	advanceAutoUnblock(root, path, partners, time.Now())
	if _, err := os.Stat(filepath.Join(dir, "K1AX-11.enable")); err == nil {
		t.Fatal("a node in a bad list must stay locked")
	}
	if readStage(root, "K1AX-11") != stageBad || len(partners["K1AX-11"].Notes) != 2 {
		t.Fatalf("the sysop must be told: %q %+v", readStage(root, "K1AX-11"), partners["K1AX-11"].Notes)
	}
}

func TestAutoUnblockIgnoresManualPartners(t *testing.T) {
	root, dir, partners := unblockSetup(t, "K1AX-11")
	entry := partners["K1AX-11"]
	entry.Notes = nil
	partners["K1AX-11"] = entry
	advanceAutoUnblock(root, filepath.Join(root, ".dxregia-partners.json"), partners, time.Now())
	if _, err := os.Stat(filepath.Join(dir, "K1AX-11.enable")); err == nil {
		t.Fatal("only partners created from the form are handled: a node the sysop added by hand is the sysop's decision")
	}
}
