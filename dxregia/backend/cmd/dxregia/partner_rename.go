package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Rinomina di un nodo partner: serve a correggere un indicativo sbagliato. Si può fare solo finché il nodo non è
// stato abilitato in Mojo e non è collegato: dopo, l'indicativo vive anche nel motore e si elimina e si ricrea.

// notEnabledStatuses sono gli stati di un nodo che non è mai stato abilitato in Mojo: la preparazione è ancora in attesa o è fallita
// (tipico: l'indicativo scritto nel modulo è già un utente). Qui l'indicativo si può correggere e i file del tentativo si scartano.
var notEnabledStatuses = map[string]bool{
	"In attesa di Mojo": true, "Account Mojo esistente da verificare": true, "Indicativo gia registrato": true,
	"Richiesta non valida": true, "Indicativo riservato": true, "Abilitazione non riuscita": true,
}

// staleAttemptFiles sono i file del tentativo di preparazione fallito: contengono la password e la email preparate per
// l'indicativo sbagliato e non servono più.
var staleAttemptSuffixes = []string{".inbound", ".mail.json", ".result", ".enable", ".connect-result"}

func partnerRenameBlocker(root string, entry partner, snapshot presence) string {
	failed := notEnabledStatuses[entry.Provisioning]
	if entry.Provisioning != "" && !failed {
		return "Il nodo è già stato abilitato in DXSpider: per cambiare indicativo eliminalo e registralo di nuovo."
	}
	if state := currentConnection(root, entry.Call, snapshot); state == "Attivo" || state == "Collegamento in corso" {
		return "Il nodo è collegato: attendi che la sessione termini."
	}
	files, _ := filepath.Glob(filepath.Join(root, "local_data", "dxregia-partners", entry.Call+".*"))
	for _, file := range files {
		if failed && isStaleAttemptFile(file) {
			continue
		}
		if !strings.HasSuffix(file, ".reconnect.json") {
			return "Il nodo ha già dati di collegamento: per cambiare indicativo eliminalo e registralo di nuovo."
		}
	}
	return ""
}

func isStaleAttemptFile(file string) bool {
	for _, suffix := range staleAttemptSuffixes {
		if strings.HasSuffix(file, suffix) {
			return true
		}
	}
	return false
}

// renamePartner sposta la scheda e le credenziali salvate da from a to. Restituisce lo stato HTTP e il testo d'errore.
func renamePartner(root, path string, partners map[string]partner, from, to string, snapshot presence, now time.Time) (partner, int, string) {
	d := partnerDetails{Call: to, Host: "x.invalid", Port: 1}
	if !d.validate() {
		return partner{}, http.StatusBadRequest, "Indicativo non valido."
	}
	to = d.Call
	if !hasNodeSuffix(to) {
		// Rinominare non deve aggirare la regola del suffisso: un nodo con l'indicativo dell'utente non si crea nemmeno così.
		return partner{}, http.StatusBadRequest, "Il nuovo indicativo deve avere il suffisso del nodo, ad esempio VE9SC-1."
	}
	entry, ok := partners[from]
	if !ok || !callsign.MatchString(from) || len(from) > 12 {
		return partner{}, http.StatusNotFound, "Nodo non trovato."
	}
	if to == from {
		return partner{}, http.StatusBadRequest, "Il nuovo indicativo è uguale a quello attuale."
	}
	if _, exists := partners[to]; exists {
		return partner{}, http.StatusConflict, "Indicativo già registrato."
	}
	if reason := partnerRenameBlocker(root, entry, snapshot); reason != "" {
		return partner{}, http.StatusConflict, reason
	}
	oldFile, newFile := reconnectPath(root, from), reconnectPath(root, to)
	moved := false
	if _, err := os.Stat(oldFile); err == nil {
		if _, err := os.Stat(newFile); err == nil {
			return partner{}, http.StatusConflict, "Esistono già dati salvati per il nuovo indicativo."
		}
		if err := os.Rename(oldFile, newFile); err != nil {
			return partner{}, http.StatusInternalServerError, "Impossibile spostare le credenziali del nodo."
		}
		moved = true
	}
	renamed := entry
	renamed.Call = to
	if notEnabledStatuses[entry.Provisioning] {
		// Ripartenza pulita: i file del tentativo fallito sono dell'indicativo vecchio; il nodo si abilita di nuovo con il nuovo.
		renamed.Provisioning = ""
		for _, suffix := range staleAttemptSuffixes {
			_ = os.Remove(filepath.Join(root, "local_data", "dxregia-partners", from+suffix))
		}
	}
	renamed.Notes = append(append([]partnerNote{}, entry.Notes...), partnerNote{Text: "Indicativo cambiato da " + from + " a " + to + ".", At: now.UTC()})
	partners[to] = renamed
	delete(partners, from)
	if err := savePartners(path, partners); err != nil {
		partners[from] = entry
		delete(partners, to)
		if moved {
			_ = os.Rename(newFile, oldFile)
		}
		return partner{}, http.StatusInternalServerError, "Impossibile salvare l'anagrafica."
	}
	return renamed, http.StatusOK, ""
}
