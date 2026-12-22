package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Avvisi della configurazione automatica dei partner: al sysop quando un nuovo partner entra davvero, e a chi ha compilato
// il modulo quando la preparazione automatica non è riuscita (per non lasciarlo senza risposta).

type partnerNotices struct {
	Welcomed      map[string]time.Time // partner già segnalato al sysop come nuovo collegato
	FailureMailed map[string]time.Time // richiedente già avvisato del fallimento
	FailureWarned map[string]time.Time // sysop già avvisato del fallimento
	NoConnection  map[string]time.Time // sysop già avvisato: nessun collegamento dopo due giorni
	Seeded        bool                 // i partner già collegati prima di questa funzione non generano avvisi
}

func partnerNoticesPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-partner-notices.json")
}

func readPartnerNotices(root string) partnerNotices {
	var notices partnerNotices
	if data, err := os.ReadFile(partnerNoticesPath(root)); err == nil {
		_ = json.Unmarshal(data, &notices)
	}
	if notices.Welcomed == nil {
		notices.Welcomed = map[string]time.Time{}
	}
	if notices.FailureMailed == nil {
		notices.FailureMailed = map[string]time.Time{}
	}
	if notices.FailureWarned == nil {
		notices.FailureWarned = map[string]time.Time{}
	}
	if notices.NoConnection == nil {
		notices.NoConnection = map[string]time.Time{}
	}
	return notices
}

// autoFailed: la preparazione automatica si è fermata e resta da sistemare (non è semplicemente «in attesa»).
func autoFailed(entry partner) bool {
	if !notEnabledStatuses[entry.Provisioning] || entry.Provisioning == "In attesa di Mojo" {
		return false
	}
	for _, note := range entry.Notes {
		if note.Text == autoPartnerNote {
			return true
		}
	}
	return false
}

// advancePartnerNotices decide quali avvisi mandare. Ne manda al massimo uno per giro e segna come fatti solo quelli partiti.
func advancePartnerNotices(partners map[string]partner, notices *partnerNotices, prefs emailPreferences, sendSysop func(mailContent) error, sendRequester func(string, mailContent) error, now time.Time) bool {
	if !notices.Seeded {
		for call, entry := range partners {
			if entry.FirstConnectedAt != nil {
				notices.Welcomed[call] = now
			}
		}
		notices.Seeded = true
		return true
	}
	for call, entry := range partners {
		if call != entry.Call || entry.Blocked {
			continue
		}
		if autoFailed(entry) {
			if _, done := notices.FailureMailed[call]; !done && entry.Email != "" {
				if sendRequester(entry.Email, autoFailureMail(entry)) == nil {
					notices.FailureMailed[call] = now
				} else {
					log.Printf("Auto partner %s: email di fallimento non inviata", call)
				}
				return true
			}
			if _, done := notices.FailureWarned[call]; !done && prefs.PartnerRequests {
				if sendSysop(autoFailureSysopMail(entry)) == nil {
					notices.FailureWarned[call] = now
				}
				return true
			}
		}
		if entry.FirstConnectedAt == nil && prefs.PartnerRequests && !autoFailed(entry) && autoCreated(entry) && !entry.RegisteredAt.IsZero() && now.Sub(entry.RegisteredAt) >= noConnectionAfter {
			if _, done := notices.NoConnection[call]; !done {
				if sendSysop(noConnectionMail(entry, now)) == nil {
					notices.NoConnection[call] = now
				}
				return true
			}
		}
		if entry.FirstConnectedAt != nil && prefs.PartnerRequests {
			if _, done := notices.Welcomed[call]; !done {
				if sendSysop(newPartnerMail(entry)) == nil {
					notices.Welcomed[call] = now
				}
				return true
			}
		}
	}
	return false
}

// noConnectionAfter: tempo oltre il quale un partner configurato dal modulo che non si è mai collegato va segnalato al sysop.
const noConnectionAfter = 48 * time.Hour

func autoCreated(entry partner) bool {
	for _, note := range entry.Notes {
		if note.Text == autoPartnerNote {
			return true
		}
	}
	return false
}

func noConnectionMail(entry partner, now time.Time) mailContent {
	rows := []mailRow{
		{"Nodo partner", entry.Call, false},
		{"Referente", entry.Contact, false},
		{"Email", entry.Email, false},
		{"Modulo compilato il", entry.RegisteredAt.UTC().Format("02/01/2006 15:04 UTC"), false},
		{"Giorni trascorsi", strconv.Itoa(int(now.Sub(entry.RegisteredAt)/(24*time.Hour))), false},
	}
	return sysopMail("waiting", "DXRegia · "+entry.Call+" non si è ancora collegato", "Nessun collegamento dopo due giorni",
		"Il partner ha compilato il modulo, il tuo nodo è pronto in ingresso, ma dopo due giorni non si è ancora collegato: probabilmente non ha ancora configurato il suo nodo. Puoi scrivergli o togliere la scheda dai Nodi partner.", rows, "")
}

func newPartnerMail(entry partner) mailContent {
	how := "in uscita (il tuo nodo si è collegato a lui)"
	if entry.FirstInboundAt != nil {
		how = "in ingresso (lui si è collegato al tuo nodo)"
	}
	rows := []mailRow{
		{"Nodo partner", entry.Call, false},
		{"Referente", entry.Contact, false},
		{"Host e porta", net.JoinHostPort(entry.Host, strconv.Itoa(entry.Port)), false},
		{"Primo collegamento", how, false},
	}
	if entry.FirstConnectedAt != nil {
		rows = append(rows, mailRow{"Il", entry.FirstConnectedAt.UTC().Format("02/01/2006 15:04:05 UTC"), false})
	}
	return sysopMail("new", "DXRegia · nuovo partner collegato: "+entry.Call, "Nuovo partner collegato",
		"Un nuovo nodo partner è entrato nel tuo cluster. Non devi fare niente: ti avviso se si scollega.", rows, "")
}

func autoFailureSysopMail(entry partner) mailContent {
	rows := []mailRow{
		{"Nodo", entry.Call, false}, {"Referente", entry.Contact, false}, {"Email", entry.Email, false},
		{"Esito", entry.Provisioning, false},
		{"Cosa ho fatto", "Ho scritto al richiedente chiedendo di inviare di nuovo il modulo con il nominativo del nodo e l’SSID.", false},
	}
	return sysopMail("failed", "DXRegia · configurazione automatica non riuscita: "+entry.Call, "Configurazione automatica non riuscita",
		"La preparazione automatica di un partner si è fermata. Puoi correggere l’indicativo dalla scheda del partner oppure attendere il nuovo modulo.", rows, "")
}

type autoFailureTexts struct{ Subject, Title, Intro, Auto string }

var autoFailureByLang = map[string]autoFailureTexts{
	"it": {"DXRegia · configurazione non completata per %s", "Non siamo riusciti a configurare il tuo nodo da soli",
		"L’indicativo %s esiste già come utente su questo cluster, quindi non si può usare per un nodo. Invia di nuovo il modulo «Collega il mio nodo» scrivendo nel campo «Indicativo del nodo» il nominativo del tuo nodo con l’SSID (per esempio %s-3). Se ti serve aiuto, rispondi a questa email.", "Messaggio automatico di DXRegia."},
	"en": {"DXRegia · setup not completed for %s", "We could not set up your node automatically",
		"The callsign %s already exists as a user on this cluster, so it cannot be used for a node. Please send the “Link my node” form again, writing your node callsign with its SSID in the “Node callsign” field (for example %s-3). If you need help, just reply to this email.", "Automatic message from DXRegia."},
	"es": {"DXRegia · configuración no completada para %s", "No hemos podido configurar tu nodo automáticamente",
		"El indicativo %s ya existe como usuario en este clúster, así que no se puede usar para un nodo. Envía de nuevo el formulario «Enlazar mi nodo» escribiendo en «Indicativo del nodo» el de tu nodo con el SSID (por ejemplo %s-3). Si necesitas ayuda, responde a este correo.", "Mensaje automático de DXRegia."},
	"de": {"DXRegia · Einrichtung für %s nicht abgeschlossen", "Wir konnten deinen Knoten nicht automatisch einrichten",
		"Das Rufzeichen %s existiert in diesem Cluster bereits als Benutzer und kann daher nicht für einen Knoten verwendet werden. Bitte sende das Formular «Meinen Knoten verbinden» erneut und gib im Feld «Rufzeichen des Knotens» das Rufzeichen deines Knotens mit SSID an (zum Beispiel %s-3). Antworte auf diese E-Mail, wenn du Hilfe brauchst.", "Automatische Nachricht von DXRegia."},
	"fr": {"DXRegia · configuration non terminée pour %s", "Nous n’avons pas pu configurer votre nœud automatiquement",
		"L’indicatif %s existe déjà comme utilisateur sur ce cluster, il ne peut donc pas servir pour un nœud. Renvoyez le formulaire « Relier mon nœud » en indiquant dans « Indicatif du nœud » celui de votre nœud avec le SSID (par exemple %s-3). Si vous avez besoin d’aide, répondez à cet e-mail.", "Message automatique de DXRegia."},
	"pt": {"DXRegia · configuração não concluída para %s", "Não conseguimos configurar o seu nó automaticamente",
		"O indicativo %s já existe como utilizador neste cluster, por isso não pode ser usado para um nó. Envie de novo o formulário «Ligar o meu nó» escrevendo em «Indicativo do nó» o do seu nó com o SSID (por exemplo %s-3). Se precisar de ajuda, responda a este e-mail.", "Mensagem automática do DXRegia."},
}

func autoFailureMail(entry partner) mailContent {
	lang := normalizeLang(entry.Lang)
	texts, ok := autoFailureByLang[lang]
	if !ok {
		lang, texts = "en", autoFailureByLang["en"]
	}
	base := strings.SplitN(entry.Call, "-", 2)[0]
	s := textsFor(lang)
	return renderMail(fmt.Sprintf(texts.Subject, entry.Call), mailBlocks{
		Preheader: texts.Title, Title: texts.Title, Intro: fmt.Sprintf(texts.Intro, base, base),
		Tone: "info", Lang: lang, Footer: s.Footer, Auto: texts.Auto,
	})
}

func processPartnerNotices(root string, now time.Time) {
	prefs, err := readEmailPreferences(root)
	if err != nil {
		return
	}
	var partners map[string]partner
	data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json"))
	if err != nil || json.Unmarshal(data, &partners) != nil {
		return
	}
	notices := readPartnerNotices(root)
	var node nodeConfig
	if data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json")); err == nil {
		_ = json.Unmarshal(data, &node)
	}
	destination := prefs.destination(node.Email)
	mailer := currentMailer(root)
	// Gli avvisi sui partner nuovi vanno anche su Telegram, se l'interruttore delle richieste è acceso.
	emailWanted := prefs.PartnerRequests
	telegramWanted := telegramWants(root, "request")
	prefs.PartnerRequests = emailWanted || telegramWanted
	sendSysop := func(content mailContent) error {
		delivered := false
		if emailWanted && mailer != nil && destination != "" && mailer.sendContent(destination, content) == nil {
			delivered = true
		}
		if telegramWanted && telegramNotify(root, "request", telegramMailText(content)) {
			delivered = true
		}
		if !delivered {
			return fmt.Errorf("avviso non consegnato")
		}
		return nil
	}
	sendRequester := func(to string, content mailContent) error {
		if mailer == nil {
			return fmt.Errorf("SMTP non configurato")
		}
		return mailer.sendContent(to, content)
	}
	if advancePartnerNotices(partners, &notices, prefs, sendSysop, sendRequester, now) {
		if err := writePrivateJSON(partnerNoticesPath(root), notices); err != nil {
			log.Printf("Save partner notices: %v", err)
		}
	}
}
