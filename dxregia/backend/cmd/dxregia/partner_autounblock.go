package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Nodo già presente in DXSpider e bloccato. Chi compila il modulo non deve ricevere una scheda a metà e il sysop non deve
// premere nulla: se il nodo NON è in una lista di blocco (badnode) la configurazione automatica lo sblocca, abilita l'ingresso
// e rimanda l'email con la password. Se è in una lista di blocco non si tocca: è una scelta del sysop (o dell'elenco di base),
// e un modulo pubblico non deve poterla aggirare.
//
// Fasi, ricordate nel file <nominativo>.autounblock: unlock → enable → done (oppure bad / failed).

const (
	stageUnlock = "unlock"
	stageEnable = "enable"
	stageDone   = "done"
	stageBad    = "bad"
	stageFailed = "failed"
)

func autoUnblockPath(root, call string) string {
	return filepath.Join(root, "local_data", "dxregia-partners", call+".autounblock")
}

func readStage(root, call string) string {
	data, _ := os.ReadFile(autoUnblockPath(root, call))
	return strings.TrimSpace(string(data))
}

func writeStage(root, call, stage string) {
	if err := os.WriteFile(autoUnblockPath(root, call), []byte(stage), 0600); err != nil {
		log.Printf("Auto partner %s: fase non salvata: %v", call, err)
	}
}

// listedAsBad dice se il nodo (o il suo nominativo senza SSID) è in una lista di blocco dei nodi, di base o locale.
func listedAsBad(root, call string) bool {
	call = strings.ToUpper(call)
	base := strings.SplitN(call, "-", 2)[0]
	for _, name := range []string{"badnode", "badnode.local", "badspotter", "badspotter.local"} {
		data, err := os.ReadFile(filepath.Join(root, "local_data", name))
		if err != nil {
			continue
		}
		list := parseBadDX(string(data))
		if _, ok := list[call]; ok {
			return true
		}
		if _, ok := list[base]; ok {
			return true
		}
	}
	return false
}

// advanceAutoUnblock porta avanti di un passo i partner creati dal modulo che si sono fermati su un nodo bloccato.
// Va chiamata con il blocco dei partner già preso, dopo readProvisioningResults. Restituisce true se ha cambiato le schede.
func advanceAutoUnblock(root, path string, partners map[string]partner, now time.Time) bool {
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	changed := false
	for call, entry := range partners {
		if call != entry.Call || !autoCreated(entry) || entry.Blocked {
			continue // un nodo bloccato dal sysop non si sblocca mai da solo
		}
		data, _ := os.ReadFile(filepath.Join(dir, call+".result"))
		result := strings.TrimSpace(string(data))
		stage := readStage(root, call)
		switch {
		case result == lockedPartnerStatus && stage == "":
			if listedAsBad(root, call) {
				writeStage(root, call, stageBad)
				entry.Notes = append(entry.Notes, partnerNote{Text: "Il nodo è in una lista di blocco: non è stato sbloccato in automatico. Decidi tu se sbloccarlo.", At: now.UTC()})
				partners[call] = entry
				changed = true
				continue
			}
			if err := queueOutgoingPartnerProvision(root, call, "unlock-outgoing:"); err != nil {
				log.Printf("Auto partner %s: sblocco non accodato: %v", call, err)
				continue
			}
			writeStage(root, call, stageUnlock)
			entry.Notes = append(entry.Notes, partnerNote{Text: "Nodo bloccato in DXSpider ma non in lista di blocco: sbloccato in automatico.", At: now.UTC()})
			partners[call] = entry
			changed = true
		case stage == stageUnlock && result == "Pronto in uscita":
			password := readInboundPassword(root, call)
			var err error
			if password == "" {
				password, err = queuePartnerWithPassword(root, call, "")
			} else {
				err = queuePartnerProvision(root, call, password)
			}
			if err != nil || password == "" {
				log.Printf("Auto partner %s: ingresso non accodato: %v", call, err)
				writeStage(root, call, stageFailed)
				continue
			}
			job, err := preparePartnerMail(root, entry)
			if err == nil {
				job.Password = password
				err = writePartnerMail(filepath.Join(dir, call+".mail.json"), job)
			}
			if err != nil {
				log.Printf("Auto partner %s: email delle istruzioni non preparata: %v", call, err)
			}
			writeStage(root, call, stageEnable)
		case stage == stageEnable && result == "Abilitato in Mojo":
			writeStage(root, call, stageDone)
		case (stage == stageUnlock || stage == stageEnable) && result != "" && result != "Pronto in uscita" && result != "Abilitato in Mojo" && result != lockedPartnerStatus:
			writeStage(root, call, stageFailed) // un esito inatteso: la scheda resta al sysop con il suo messaggio
		}
	}
	if changed {
		if err := savePartners(path, partners); err != nil {
			log.Printf("Auto partner: schede non salvate: %v", err)
		}
	}
	return changed
}
