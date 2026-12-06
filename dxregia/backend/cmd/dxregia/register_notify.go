package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// notifyEmailRegistration avvisa il sysop via email che una persona si è registrata dal portale (mai la password).
// Si può spegnere dalle preferenze email; l'indirizzo è quello delle notifiche o, se vuoto, quello del profilo del nodo.
func notifyEmailRegistration(root string, item registration) {
	prefs, err := readEmailPreferences(root)
	if err != nil || !prefs.NewUsers {
		return
	}
	mailer := registrationMailer(root)
	if mailer == nil {
		return
	}
	var node nodeConfig
	if data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json")); err != nil || json.Unmarshal(data, &node) != nil {
		return
	}
	to := prefs.destination(node.Email)
	if to == "" {
		return
	}
	languages := map[string]string{"it": "italiano", "en": "inglese", "es": "spagnolo", "de": "tedesco", "fr": "francese", "pt": "portoghese"}
	language := languages[item.Lang]
	if language == "" {
		language = item.Lang
	}
	rows := []mailRow{{"Indicativo", item.Call, false}, {"Nome", item.Name, false}, {"Località", strings.TrimSpace(item.QTH + " " + item.Locator), false},
		{"Programma che usa", clusterKindName(item.Cluster), false}, {"Lingua del portale", language, false}}
	content := sysopMail("user", "DXRegia · nuovo utente registrato dal web: "+item.Call, "Nuovo utente registrato dal web: "+item.Call,
		"Una persona si è registrata dal portale ed ha confermato la sua email: da ora può collegarsi al nodo e inviare spot. Non devi fare nulla. Non è un partner: i nodi partner arrivano come richiesta di collegamento. L'elenco è nel pannello sysop, Utenti → Utenti registrati.", rows, "")
	if err := mailer.send(to, buildMessage(mailer.from, to, "", content)); err != nil {
		log.Printf("New user notification to %s: %v", to, err)
	}
}
