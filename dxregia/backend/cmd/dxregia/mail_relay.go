package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Le email che il motore inoltra agli utenti (opzione «wantemail») passavano da sendmail, che con il servizio
// sandboxed non può scrivere nella coda di posta. Ora il motore chiama questo piccolo programma, che usa lo stesso
// server SMTP impostato nel pannello (Sistema › Server di posta).

const mailRelayName = "dxregia-mail-relay"

func mailRelayScriptPath(root string) string {
	return filepath.Join(root, "local_data", mailRelayName)
}

// installMailRelay scrive lo script che il motore trova e usa al posto di sendmail. Idempotente.
func installMailRelay(root string) error {
	if root == "" {
		return errors.New("radice Mojo non indicata")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	script := fmt.Sprintf("#!/bin/sh\nexec %s -mail-relay -setup-root %s \"$@\"\n", shellQuote(exe), shellQuote(root))
	path := mailRelayScriptPath(root)
	if current, err := os.ReadFile(path); err == nil && string(current) == script {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(script), 0o750); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// relayMessage legge il messaggio da input (righe terminate da una riga con il solo punto, come lo prepara il motore)
// e lo spedisce a ogni destinatario con il mittente del pannello.
func relayMessage(root string, recipients []string, input io.Reader) error {
	if len(recipients) == 0 {
		return errors.New("nessun destinatario")
	}
	mailer := currentMailer(root)
	if mailer == nil {
		return errors.New("server di posta non configurato nel pannello")
	}
	var message strings.Builder
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "." {
			break
		}
		if strings.HasPrefix(line, ".") {
			line = "." + line // dot-stuffing per il protocollo SMTP
		}
		message.WriteString(line + "\r\n")
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if message.Len() == 0 {
		return errors.New("messaggio vuoto")
	}
	var failed []string
	for _, to := range recipients {
		to = strings.TrimSpace(to)
		if to == "" || strings.ContainsAny(to, "\r\n <>") {
			failed = append(failed, to)
			continue
		}
		if err := mailer.send(to, message.String()); err != nil {
			failed = append(failed, to+": "+err.Error())
		}
	}
	if len(failed) > 0 {
		return errors.New("invio non riuscito: " + strings.Join(failed, "; "))
	}
	return nil
}
