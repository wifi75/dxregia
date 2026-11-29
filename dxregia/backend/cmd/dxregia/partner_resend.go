package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Seconda richiesta per un nodo già registrato (password dimenticata, richiesta doppia, o qualcuno che prova ad approfittarne).
// Regole di sicurezza: la richiesta non cambia mai la scheda né la password, e non mostra mai niente a chi compila.
// Si rimanda l'email con la password già esistente SOLO all'indirizzo già registrato (mai a quello scritto nel modulo),
// al massimo una volta ogni 24 ore per nodo. Chi non è il proprietario dell'indirizzo registrato non riceve niente.

const resendEvery = 24 * time.Hour

func resendMarkerPath(root, call string) string {
	return filepath.Join(root, "local_data", "dxregia-partners", call+".resend-at")
}

// resendToRegisteredPartner mette in coda l'email delle istruzioni per un nodo già abilitato. Restituisce true se l'ha accodata.
func resendToRegisteredPartner(root, call string, now time.Time) bool {
	call = strings.ToUpper(strings.TrimSpace(call))
	if !callsign.MatchString(call) || len(call) > 12 {
		return false
	}
	var partners map[string]partner
	data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json"))
	if err != nil || json.Unmarshal(data, &partners) != nil {
		return false
	}
	entry, ok := partners[call]
	if !ok || entry.Provisioning != "Abilitato in Mojo" || entry.Email == "" {
		return false
	}
	if marker, err := os.ReadFile(resendMarkerPath(root, call)); err == nil {
		if at, err := time.Parse(time.RFC3339, strings.TrimSpace(string(marker))); err == nil && now.Sub(at) < resendEvery {
			return false
		}
	}
	password := readInboundPassword(root, call)
	if password == "" {
		return false
	}
	job, err := preparePartnerMail(root, entry) // l'indirizzo è quello della scheda, non quello del modulo
	if err != nil {
		return false
	}
	job.Password = password
	if err := writePartnerMail(filepath.Join(root, "local_data", "dxregia-partners", call+".mail.json"), job); err != nil {
		log.Printf("Resend partner instructions %s: %v", call, err)
		return false
	}
	if err := os.WriteFile(resendMarkerPath(root, call), []byte(now.UTC().Format(time.RFC3339)), 0600); err != nil {
		log.Printf("Resend marker %s: %v", call, err)
	}
	return true
}
