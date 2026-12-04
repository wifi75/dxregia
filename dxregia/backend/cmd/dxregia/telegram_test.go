package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTelegramConfigValidation(t *testing.T) {
	good := telegramConfig{Token: "123456789:AAEhBOweik6ad9r_QXMENQjcrGbqCr4K-bs", ChatIDs: []int64{42}, Commands: []telegramCommand{{Name: "ciao", Action: "text", Text: "Ciao"}}}
	if err := good.validate(); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*telegramConfig){
		"token":     func(c *telegramConfig) { c.Token = "abc" },
		"builtin":   func(c *telegramConfig) { c.Commands[0].Name = "stato" },
		"maiuscole": func(c *telegramConfig) { c.Commands[0].Name = "Ciao" },
		"azione":    func(c *telegramConfig) { c.Commands[0].Action = "shell" },
		"testo":     func(c *telegramConfig) { c.Commands[0].Text = " " },
		"chat":      func(c *telegramConfig) { c.ChatIDs = []int64{0} },
	} {
		bad := good
		bad.Commands = append([]telegramCommand(nil), good.Commands...)
		mutate(&bad)
		if bad.validate() == nil {
			t.Errorf("%s: configurazione non valida accettata", name)
		}
	}
}

func TestTelegramAnswerIgnoresPlainTextAndRunsCustomCommands(t *testing.T) {
	root := t.TempDir()
	cfg := telegramConfig{Commands: []telegramCommand{{Name: "freq", Action: "text", Text: "14074 FT8"}}}
	if telegramAnswer(root, cfg, "ciao a tutti") != "" {
		t.Fatal("un testo senza barra non deve avere risposta")
	}
	if got := telegramAnswer(root, cfg, "/freq@mio_bot"); got != "14074 FT8" {
		t.Fatalf("risposta: %q", got)
	}
	if got := telegramAnswer(root, cfg, "/start"); !strings.Contains(got, "/freq") {
		t.Fatalf("aiuto senza comandi propri: %q", got)
	}
	if got := telegramAnswer(root, cfg, "/sconosciuto"); !strings.Contains(got, "sconosciuto") {
		t.Fatalf("comando sconosciuto: %q", got)
	}
}

func TestTelegramConfigIsStoredPrivately(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := telegramConfig{Enabled: true, Token: "123456789:AAEhBOweik6ad9r_QXMENQjcrGbqCr4K-bs", ChatIDs: []int64{7}}
	if err := writePrivateJSON(telegramConfigPath(root), cfg); err != nil {
		t.Fatal(err)
	}
	back, err := readTelegramConfig(root)
	if err != nil || back.Token != cfg.Token || !authorizedChat(back, 7) || authorizedChat(back, 8) {
		t.Fatalf("lettura: %+v %v", back, err)
	}
}

func TestTelegramNotificationsNeedBotAndSwitch(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0700); err != nil {
		t.Fatal(err)
	}
	token := "123456789:AAEhBOweik6ad9r_QXMENQjcrGbqCr4K-bs"
	save := func(cfg telegramConfig) {
		if err := writePrivateJSON(telegramConfigPath(root), cfg); err != nil {
			t.Fatal(err)
		}
	}
	if telegramWants(root, "down") {
		t.Fatal("senza configurazione non si invia nulla")
	}
	save(telegramConfig{Enabled: true, Token: token, ChatIDs: []int64{1}, NotifyDown: true})
	if !telegramWants(root, "down") || telegramWants(root, "back") || telegramWants(root, "request") || telegramWants(root, "altro") {
		t.Fatal("ogni avviso segue solo il proprio interruttore")
	}
	save(telegramConfig{Enabled: false, Token: token, ChatIDs: []int64{1}, NotifyDown: true})
	if telegramWants(root, "down") || telegramNotify(root, "down", "x") {
		t.Fatal("con il bot spento non si invia")
	}
	save(telegramConfig{Enabled: true, Token: token, NotifyDown: true})
	if telegramWants(root, "down") {
		t.Fatal("senza chat autorizzate non si invia")
	}
}
