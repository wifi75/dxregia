package main

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"
)

type contactMailer struct {
	address, host, from, user, password string
	startTLS                            bool
}

func loadContactMailer() (*contactMailer, error) {
	address := os.Getenv("DXREGIA_SMTP_ADDRESS")
	if address == "" {
		return nil, nil
	}
	host, _, err := net.SplitHostPort(address)
	from := os.Getenv("DXREGIA_SMTP_FROM")
	sender, fromErr := mail.ParseAddress(from)
	if err != nil || host == "" || fromErr != nil || sender.Address != from {
		return nil, errors.New("invalid DXRegia SMTP address or sender")
	}
	mode := os.Getenv("DXREGIA_SMTP_TLS")
	if mode != "" && mode != "implicit" && mode != "starttls" {
		return nil, errors.New("DXREGIA_SMTP_TLS must be implicit or starttls")
	}
	return &contactMailer{
		address: address, host: host, from: from, startTLS: mode == "starttls",
		user: os.Getenv("DXREGIA_SMTP_USER"), password: os.Getenv("DXREGIA_SMTP_PASSWORD"),
	}, nil
}

func (m *contactMailer) notify(config string, prefs emailPreferences, request contactRequest) string {
	data, err := os.ReadFile(config)
	var node nodeConfig
	if err != nil || json.Unmarshal(data, &node) != nil {
		return "Profilo del nodo non disponibile"
	}
	kind := "Messaggio al sysop"
	if request.Kind == "partner" {
		kind = "Richiesta di collegamento tra nodi"
	}
	rows := []mailRow{{"Tipo", kind, false}, {"Indicativo", request.Call, false}, {"Referente", request.Contact, false},
		{"Email", request.Email, false}, {"Paese", request.Country, false}, {"Lingua del portale", strings.ToUpper(normalizeLang(request.Lang)), false}}
	if request.Kind == "partner" {
		rows = append(rows, mailRow{"Nodo", request.Name, false}, mailRow{"Host e porta", hostAndPort(request.Host, request.Port), false},
			mailRow{"Chi si collega a chi", cmpOr(request.Direction, partnerDirection(request.contactInput)), false})
		if !request.Auto && request.AutoSkip != "" {
			rows = append(rows, mailRow{"Configurazione", "Non automatica: " + request.AutoSkip + ". Decidi tu.", false})
		}
		if request.Auto {
			rows = append(rows, mailRow{"Configurazione", "Configurazione automatica avviata in DXRegia. Non devi fare niente: ti avviso quando il partner si collega.", false})
		}
	}
	content := sysopMail("request", "DXRegia · nuova richiesta da "+request.Call, "Nuova richiesta da "+request.Call,
		"Hai ricevuto una richiesta dal portale. Puoi rispondere direttamente a questa email.", rows, request.Message)
	to := prefs.destination(node.Email)
	notifySysop := (request.Kind == "partner" && prefs.PartnerRequests) || (request.Kind != "partner" && prefs.PortalMessages)
	status := "Notifica al sysop disattivata"
	if notifySysop {
		if to == "" {
			return "Manca l’email del sysop"
		}
		if err := m.send(to, buildMessage(m.from, to, request.Email, content)); err != nil {
			return "Invio non riuscito"
		}
		status = "Notifica inviata al sysop"
	}
	// Ricevuta per chi ha scritto, nella sua lingua. Un errore qui non invalida la notifica al sysop.
	ack := mailRequestReceived(request.Lang, node.Node, request)
	_ = m.send(request.Email, buildMessage(m.from, request.Email, node.Email, ack))
	return status
}

func (m *contactMailer) send(to, message string) error {
	config := &tls.Config{ServerName: m.host, MinVersion: tls.VersionTLS12}
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	var conn net.Conn
	var err error
	if m.startTLS {
		conn, err = dialer.Dial("tcp", m.address)
	} else {
		conn, err = tls.DialWithDialer(dialer, "tcp", m.address, config)
	}
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return err
	}
	defer client.Close()
	if m.startTLS {
		if err := client.StartTLS(config); err != nil {
			return err
		}
	}
	if m.user != "" {
		if err := client.Auth(smtp.PlainAuth("", m.user, m.password, m.host)); err != nil {
			return err
		}
	}
	if err := client.Mail(m.from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write([]byte(message)); err != nil {
		return err
	}
	return body.Close()
}

func hostAndPort(host string, port int) string {
	if host == noPartnerHost {
		return "non indicati: il partner si collega a noi"
	}
	return fmt.Sprintf("%s:%d", host, port)
}

// partnerDirection dice al sysop, a parole, chi chiama chi: è la prima cosa che vuole sapere di una richiesta di collegamento.
// Il partner può sempre collegarsi lui al nostro nodo: l'accesso in ingresso viene abilitato in ogni caso.
func partnerDirection(request contactInput) string {
	switch {
	case request.Host == noPartnerHost || strings.TrimSpace(request.Host) == "":
		return "Si collega LUI al tuo nodo. Non ha indicato un indirizzo: tu non devi chiamarlo."
	case request.RemotePassword != "":
		return "Vuole che ti colleghi TU al suo nodo: ha indicato host, porta e la password del suo nodo. Il tuo nodo lo chiama da solo (se l’indirizzo è pubblico). Può collegarsi anche lui al tuo."
	default:
		return "Ha indicato host e porta ma non la password del suo nodo: il tuo nodo prova a chiamarlo (4 tentativi in 2 ore, se l’indirizzo è pubblico) e poi si ferma. Può collegarsi anche lui al tuo nodo."
	}
}

func cmpOr(first, second string) string {
	if first != "" {
		return first
	}
	return second
}
