package main

import (
	"os"
	"strings"
	"testing"
)

func TestInstallMailRelayWritesScript(t *testing.T) {
	root := t.TempDir()
	if err := installMailRelay(root); err != nil {
		t.Fatal(err)
	}
	if err := installMailRelay(root); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(mailRelayScriptPath(root))
	if err != nil {
		t.Fatal(err)
	}
	data := string(raw)
	if !strings.Contains(data, "-mail-relay") || !strings.Contains(data, "'"+root+"'") {
		t.Fatalf("script inatteso: %q", data)
	}
}

func TestRelayMessageNeedsMailerAndRecipients(t *testing.T) {
	root := t.TempDir()
	if err := relayMessage(root, nil, strings.NewReader("a\r\n.\r\n")); err == nil {
		t.Fatal("senza destinatari deve fallire")
	}
	if err := relayMessage(root, []string{"a@example.org"}, strings.NewReader("a\r\n.\r\n")); err == nil || !strings.Contains(err.Error(), "non configurato") {
		t.Fatalf("senza server di posta deve dirlo: %v", err)
	}
}
