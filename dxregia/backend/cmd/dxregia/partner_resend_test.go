package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResendGoesOnlyToTheRegisteredAddressAndOncePerDay(t *testing.T) {
	root := autoRoot(t)
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	details := autoDetails("F4REG-2") // email registrata: anna@example.org
	partners := map[string]partner{"F4REG-2": {partnerDetails: details, Provisioning: "Abilitato in Mojo"}}
	if err := savePartners(filepath.Join(root, ".dxregia-partners.json"), partners); err != nil {
		t.Fatal(err)
	}
	password := "0123456789abcdef0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(dir, "F4REG-2.inbound"), []byte(password), 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if !resendToRegisteredPartner(root, "f4reg-2", now) {
		t.Fatal("the registered node must get its instructions again")
	}
	job, err := os.ReadFile(filepath.Join(dir, "F4REG-2.mail.json"))
	if err != nil || !strings.Contains(string(job), "anna@example.org") || !strings.Contains(string(job), password) {
		t.Fatalf("mail to the address on the card with the existing password: %s %v", job, err)
	}
	if resendToRegisteredPartner(root, "F4REG-2", now.Add(23*time.Hour)) {
		t.Fatal("at most one resend per day")
	}
	if !resendToRegisteredPartner(root, "F4REG-2", now.Add(25*time.Hour)) {
		t.Fatal("after a day it works again")
	}
	if resendToRegisteredPartner(root, "F4NEW-2", now) {
		t.Fatal("an unknown node gets nothing")
	}
	// Nodo non abilitato, o senza password conservata: niente.
	partners["F4OFF-2"] = partner{partnerDetails: autoDetails("F4OFF-2"), Provisioning: "Account Mojo esistente da verificare"}
	if err := savePartners(filepath.Join(root, ".dxregia-partners.json"), partners); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "F4OFF-2.inbound"), []byte(password), 0600)
	if resendToRegisteredPartner(root, "F4OFF-2", now) {
		t.Fatal("a node that is not enabled gets nothing")
	}
	if resendToRegisteredPartner(root, "not a call", now) {
		t.Fatal("invalid callsign")
	}
}

func TestPartnerAlertsStaySilentForANewPartnerThatNeverConnected(t *testing.T) {
	root := autoRoot(t)
	now := time.Now()
	fresh := partner{partnerDetails: autoDetails("F4NEW-2"), Notes: []partnerNote{{Text: autoPartnerNote}}}
	manual := partner{partnerDetails: autoDetails("F4HAN-2")}
	partners := map[string]partner{"F4NEW-2": fresh, "F4HAN-2": manual}
	// un tentativo in uscita già avvenuto: prima di questa correzione bastava a far partire l'avviso «scollegato»
	for _, call := range []string{"F4NEW-2", "F4HAN-2"} {
		if err := saveReconnect(root, call, reconnectPlan{Host: "node.example.org", Port: 7300, LastAttempt: now.Add(-time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	prefs := emailPreferences{PartnerDown: true, PartnerDownMinutes: 1}
	sent := []string{}
	send := func(c mailContent) error { sent = append(sent, c.Subject); return nil }
	outages := map[string]partnerOutage{}
	snapshot := presence{PartnerConnect: true}
	advancePartnerAlerts(root, snapshot, now, prefs, partners, outages, send)
	advancePartnerAlerts(root, snapshot, now.Add(10*time.Minute), prefs, partners, outages, send)
	for _, subject := range sent {
		if strings.Contains(subject, "F4NEW-2") {
			t.Fatalf("a partner created from the form that never connected must not trigger «scollegato»: %v", sent)
		}
	}
}

func TestSysopMailsLookDifferentPerKind(t *testing.T) {
	seen := map[string]string{}
	for kind := range sysopKinds {
		m := sysopMail(kind, "DXRegia · prova", "Titolo", "Testo", nil, "")
		if !strings.Contains(m.Subject, sysopKinds[kind].Icon) || !strings.Contains(m.HTML, sysopKinds[kind].Badge) {
			t.Fatalf("%s: icon in subject and badge in body expected: %q", kind, m.Subject)
		}
		key := sysopKinds[kind].Tone + sysopKinds[kind].Icon
		if other, dup := seen[key]; dup {
			t.Fatalf("%s and %s look the same", kind, other)
		}
		seen[key] = kind
	}
	if sysopKinds["down"].Tone == sysopKinds["new"].Tone || sysopKinds["down"].Tone == sysopKinds["waiting"].Tone {
		t.Fatal("disconnected must not share its colour with connected or waiting")
	}
}
