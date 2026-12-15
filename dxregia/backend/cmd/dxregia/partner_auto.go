package main

import (
	"fmt"
	"encoding/json"
	"io"
	"net"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Configurazione automatica: quando un partner chiede il collegamento dal modulo Contatti, il nodo
// crea la scheda, abilita l'accesso in ingresso e gli manda le istruzioni. Non tocca mai un nodo già
// registrato e non sostituisce un account Mojo esistente: in quei casi la richiesta resta al sysop.

const autoPartnerNote = "Configurato automaticamente dal modulo Contatti."

type autoPartnerSettings struct {
	Enabled    bool
	DailyLimit int
}

func autoPartnerPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-autopartner.json")
}

func readAutoPartner(root string) autoPartnerSettings {
	settings := autoPartnerSettings{Enabled: true, DailyLimit: 10}
	if data, err := os.ReadFile(autoPartnerPath(root)); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	if settings.DailyLimit < 1 || settings.DailyLimit > 100 {
		settings.DailyLimit = 10
	}
	return settings
}

func writeAutoPartner(root string, settings autoPartnerSettings) error {
	dir := filepath.Dir(autoPartnerPath(root))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".autopartner-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(settings)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), autoPartnerPath(root))
}

// reservedBlocks sono gli intervalli che non sono Internet pubblica: rete locale «this», documentazione, test, riservati,
// broadcast e le forme IPv6 che contengono un indirizzo IPv4 (traduzione NAT64, 6to4, Teredo, IPv4 compatibile, SIIT).
var reservedBlocks = func() []*net.IPNet {
	var blocks []*net.IPNet
	for _, cidr := range []string{"0.0.0.0/8", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
		"64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/32", "2001:db8::/32", "2002::/16", "::/96", "::ffff:0:0:0/96", "fec0::/10"} {
		_, block, _ := net.ParseCIDR(cidr)
		blocks = append(blocks, block)
	}
	return blocks
}()

// partnerHostLookup risolve i nomi: si cambia nei test.
var partnerHostLookup = net.LookupIP

// publicPartnerHost dice se l'indirizzo è pubblico. La configurazione automatica fa collegare il nodo a un indirizzo scritto da
// un estraneo nel modulo: per non usarla come scorciatoia verso la rete interna si collega solo a indirizzi pubblici.
func publicPartnerHost(host string) bool {
	addrs := []net.IP{net.ParseIP(host)}
	if addrs[0] == nil {
		found, err := partnerHostLookup(host)
		if err != nil || len(found) == 0 {
			return false
		}
		addrs = found
	}
	for _, ip := range addrs {
		if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return false
		}
		if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1]&0xC0 == 64 { // 100.64.0.0/10, rete condivisa degli operatori
			return false
		}
		for _, block := range reservedBlocks {
			if block.Contains(ip) {
				return false
			}
		}
	}
	return true
}

// nodeCallFromName usa il nome del nodo quando è l'indicativo con un SSID (PA4JJ e «pa4jj-3»): chi compila il modulo scrive
// spesso il proprio nominativo, che in Mojo è già un utente, mentre il nodo è quello con l'SSID. Solo quel caso preciso.
func nodeCallFromName(call, name string) string {
	call = strings.ToUpper(strings.TrimSpace(call))
	name = strings.ToUpper(strings.TrimSpace(name))
	if call != "" && !strings.Contains(call, "-") && strings.HasPrefix(name, call+"-") && len(name) <= 12 && callsign.MatchString(name) {
		return name
	}
	return call
}

// queueAutoPartner mette in coda i dati del nodo: li raccoglie il processo dei partner entro pochi secondi.
func queueAutoPartner(root string, details partnerDetails) error {
	return queueAutoPartnerWith(root, details, "", "")
}

// autoPartnerAvailable dice se la richiesta verrà configurata in automatico: funzione attiva, nodo non ancora registrato e
// limite giornaliero non raggiunto. Serve a mostrare la password a chi compila solo quando funzionerà davvero.
func autoPartnerAvailable(root, call string, now time.Time) bool {
	return autoPartnerSkipReason(root, call, now) == ""
}

// autoPartnerSkipReason spiega in italiano perché una richiesta non viene configurata da sola; vuoto se verrà configurata.
func autoPartnerSkipReason(root, call string, now time.Time) string {
	settings := readAutoPartner(root)
	if !settings.Enabled {
		return "la configurazione automatica è spenta (Richieste ricevute → casella «Configura da solo»)"
	}
	var partners map[string]partner
	if data, err := os.ReadFile(filepath.Join(root, ".dxregia-partners.json")); err == nil {
		if json.Unmarshal(data, &partners) != nil {
			return "l’elenco dei partner non è leggibile"
		}
	}
	if !hasNodeSuffix(strings.ToUpper(strings.TrimSpace(call))) {
		return "l’indicativo non ha il suffisso del nodo (esempio PA4JJ-3)"
	}
	if _, exists := partners[strings.ToUpper(strings.TrimSpace(call))]; exists {
		return "il nodo è già registrato tra i partner: non lo tocco"
	}
	today := 0
	for _, entry := range partners {
		for _, note := range entry.Notes {
			if note.Text == autoPartnerNote && now.Sub(note.At) < 24*time.Hour {
				today++
			}
		}
	}
	if today >= settings.DailyLimit {
		return fmt.Sprintf("raggiunto il limite di %d richieste automatiche in 24 ore", settings.DailyLimit)
	}
	return ""
}

// autoRequest è il file in coda: i dati del nodo e, se il nodo remoto la richiede, la password con cui collegarsi a lui.
// Il file è privato (0600) e si cancella appena letto; la password non finisce mai nell'elenco delle richieste.
type autoRequest struct {
	partnerDetails
	RemotePassword  string `json:",omitempty"` // password del nodo remoto, per collegarsi a lui
	InboundPassword string `json:",omitempty"` // password per collegarsi a noi, già mostrata a chi ha compilato il modulo
	Software        string `json:",omitempty"` // programma del nodo (dxspider, cc, ar, other)
}

var autoInboundPasswordPattern = regexp.MustCompile("^[A-Za-z0-9]{16,72}$")

func queueAutoPartnerWith(root string, details partnerDetails, remotePassword, inboundPassword string) error {
	return queueAutoPartnerFull(root, details, remotePassword, inboundPassword, "")
}

func queueAutoPartnerFull(root string, details partnerDetails, remotePassword, inboundPassword, software string) error {
	if !details.validate() || !hasNodeSuffix(details.Call) || !peerPasswordPattern.MatchString(remotePassword) ||
		inboundPassword != "" && !autoInboundPasswordPattern.MatchString(inboundPassword) {
		return os.ErrInvalid
	}
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(autoRequest{partnerDetails: details, RemotePassword: remotePassword, InboundPassword: inboundPassword, Software: software})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, details.Call+".auto.json"), data, 0600)
}

// processAutoPartners crea le schede dei partner in coda. Va chiamata con il blocco dei partner già preso.
func processAutoPartners(root, path string, partners map[string]partner, mailReady bool, now time.Time) {
	dir := filepath.Join(root, "local_data", "dxregia-partners")
	files, _ := filepath.Glob(filepath.Join(dir, "*.auto.json"))
	if len(files) == 0 {
		return
	}
	settings := readAutoPartner(root)
	changed := false
	for _, file := range files {
		data, err := os.ReadFile(file)
		_ = os.Remove(file) // ogni richiesta si elabora una sola volta
		var request autoRequest
		if err != nil || json.Unmarshal(data, &request) != nil || !request.partnerDetails.validate() || !hasNodeSuffix(request.partnerDetails.Call) || !peerPasswordPattern.MatchString(request.RemotePassword) ||
			request.InboundPassword != "" && !autoInboundPasswordPattern.MatchString(request.InboundPassword) {
			continue
		}
		details := request.partnerDetails
		if !settings.Enabled || !mailReady || details.Email == "" {
			continue
		}
		if _, exists := partners[details.Call]; exists {
			continue
		}
		today := 0
		for _, entry := range partners {
			for _, note := range entry.Notes {
				if note.Text == autoPartnerNote && now.Sub(note.At) < 24*time.Hour {
					today++
				}
			}
		}
		if today >= settings.DailyLimit {
			log.Printf("Auto partner: daily limit reached, %s left for the sysop", details.Call)
			continue
		}
		entry := partner{partnerDetails: details, Software: request.Software, RegisteredAt: now.UTC(), Provisioning: "In attesa di Mojo",
			Notes: []partnerNote{{Text: autoPartnerNote, At: now.UTC()}}}
		job, err := preparePartnerMail(root, entry)
		if err != nil {
			log.Printf("Auto partner %s: %v", details.Call, err)
			continue
		}
		password, err := queuePartnerWithPassword(root, details.Call, request.InboundPassword)
		if err != nil {
			log.Printf("Auto partner %s: %v", details.Call, err)
			continue
		}
		job.Password = password
		// Il nodo è pronto in ingresso subito. Il collegamento in uscita parte da solo (e riprova, anche dopo un riavvio) solo se chi
		// ha compilato il modulo ha indicato la password del suo nodo: altrimenti i tentativi continui verso un nodo non ancora
		// configurato sono inutili e disturbano. Solo verso indirizzi pubblici.
		// Senza la password del suo nodo si fanno pochi tentativi spaziati (Probe) e poi ci si ferma. Senza host non si chiama nessuno.
		if details.Host != noPartnerHost && publicPartnerHost(details.Host) {
			plan := reconnectPlan{Host: details.Host, Port: details.Port, Password: request.RemotePassword, Probe: request.RemotePassword == ""}
			if err := saveReconnect(root, details.Call, plan); err != nil {
				log.Printf("Auto partner %s credentials: %v", details.Call, err)
			}
		} else if details.Host != noPartnerHost {
			log.Printf("Auto partner %s: indirizzo non pubblico, nessun collegamento in uscita automatico", details.Call)
		}
		if err := writePartnerMail(filepath.Join(dir, details.Call+".mail.json"), job); err != nil {
			log.Printf("Auto partner %s mail: %v", details.Call, err)
		}
		partners[details.Call] = entry
		changed = true
	}
	if changed {
		if err := savePartners(path, partners); err != nil {
			log.Printf("Save auto partners: %v", err)
		}
	}
}

func registerAutoPartner(mux *http.ServeMux, root string, auth *sysopAuth) {
	if auth == nil {
		return
	}
	mux.HandleFunc("GET /api/auto-partner", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(readAutoPartner(root))
	})
	mux.HandleFunc("PUT /api/auto-partner", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Richiesta non valida.", http.StatusUnsupportedMediaType)
			return
		}
		var input autoPartnerSettings
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.DailyLimit < 1 || input.DailyLimit > 100 {
			http.Error(w, "Il limite giornaliero va da 1 a 100.", http.StatusBadRequest)
			return
		}
		if err := writeAutoPartner(root, input); err != nil {
			http.Error(w, "Impossibile salvare l’impostazione.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(readAutoPartner(root))
	})
}
