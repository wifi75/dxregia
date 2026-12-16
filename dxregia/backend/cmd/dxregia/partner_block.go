package main

import (
	"os"
	"path/filepath"
	"time"
)

// Blocco di emergenza di un nodo partner. Il pannello scrive <NODO>.block con «1» (blocca) o «0» (riattiva); il motore mette l'account
// in lockout di DXSpider, così non entra più né in ingresso né in uscita, e chiude subito la sessione. La scheda e la password restano.

const blockedState = "Bloccato dal sysop"

func blockPath(root, call string) string {
	return filepath.Join(root, "local_data", "dxregia-partners", call+".block")
}

func queueBlock(root, call string, blocked bool) error {
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	value := "0"
	if blocked {
		value = "1"
	}
	tmp, err := os.CreateTemp(dir, ".block-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(value)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), blockPath(root, call))
}

// setPartnerBlocked cambia il blocco della scheda e accoda l'ordine per il motore. Chi chiama salva poi l'elenco dei partner.
func setPartnerBlocked(root string, entry *partner, blocked bool, now time.Time) error {
	if err := queueBlock(root, entry.Call, blocked); err != nil {
		return err
	}
	entry.Blocked = blocked
	text := "Il sysop ha riattivato il nodo."
	if blocked {
		at := now.UTC()
		entry.BlockedAt = &at
		text = "Il sysop ha bloccato il nodo: sessione chiusa e accesso negato finché non lo riattivi."
	} else {
		entry.BlockedAt = nil
	}
	entry.Notes = append(entry.Notes, partnerNote{Text: text, At: now.UTC()})
	return nil
}
