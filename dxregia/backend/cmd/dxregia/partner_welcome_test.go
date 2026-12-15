package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func stubLookup(t *testing.T, ips ...string) {
	old := partnerHostLookup
	partnerHostLookup = func(host string) ([]net.IP, error) {
		if len(ips) == 0 {
			return nil, errors.New("no such host")
		}
		var out []net.IP
		for _, ip := range ips {
			out = append(out, net.ParseIP(ip))
		}
		return out, nil
	}
	t.Cleanup(func() { partnerHostLookup = old })
}

func TestPublicPartnerHost(t *testing.T) {
	stubLookup(t, "93.184.216.34")
	for host, want := range map[string]bool{
		"77.174.195.163": true, "2001:4860:4860::8888": true, "node.example.org": true,
		"127.0.0.1": false, "10.0.0.5": false, "192.168.1.2": false, "172.16.4.4": false, "169.254.1.1": false,
		"100.64.1.1": false, "0.0.0.0": false, "224.0.0.1": false, "::1": false, "fe80::1": false, "fd00::1": false,
	} {
		if got := publicPartnerHost(host); got != want {
			t.Errorf("%s: got %v, want %v", host, got, want)
		}
	}
	stubLookup(t, "93.184.216.34", "10.0.0.9")
	if publicPartnerHost("mixed.example.org") {
		t.Error("a name that also resolves to a private address must be refused")
	}
	stubLookup(t)
	if publicPartnerHost("missing.example.org") {
		t.Error("a name that does not resolve must be refused")
	}
}

func TestAutoPartnerConnectsOutToPublicHostsOnly(t *testing.T) {
	stubLookup(t, "93.184.216.34")
	root := autoRoot(t)
	path := filepath.Join(root, ".dxregia-partners.json")
	partners := map[string]partner{}
	private := autoDetails("F4PRI-2")
	private.Host = "192.168.1.50"
	requests := []struct {
		details  partnerDetails
		password string
	}{{autoDetails("F4NOP-2"), ""}, {autoDetails("F4PUB-2"), "secret123"}, {private, "secret123"}}
	for _, request := range requests {
		if err := queueAutoPartnerWith(root, request.details, request.password, ""); err != nil {
			t.Fatal(err)
		}
	}
	processAutoPartners(root, path, partners, true, time.Now())
	if probe, err := readReconnect(root, "F4NOP-2"); err != nil || !probe.Probe || probe.Disabled || probe.Password != "" {
		t.Errorf("without the node's password only a few spaced attempts are planned: %+v %v", probe, err)
	}
	plan, err := readReconnect(root, "F4PUB-2")
	if err != nil || plan.Disabled || plan.Password != "secret123" || plan.Host != "node.example.org" {
		t.Fatalf("a public node with a password is reconnected automatically: %+v %v", plan, err)
	}
	if _, err := readReconnect(root, "F4PRI-2"); err == nil {
		t.Error("never connect out automatically to a private address")
	}
	for _, call := range []string{"F4NOP-2", "F4PUB-2", "F4PRI-2"} {
		if _, ok := partners[call]; !ok {
			t.Errorf("%s: the inbound setup must still happen", call)
		}
	}
}

func TestPartnerNoticesWelcomeOnceAndSeedExisting(t *testing.T) {
	first := time.Now().Add(-time.Hour)
	partners := map[string]partner{
		"OLD-1": {partnerDetails: partnerDetails{Call: "OLD-1", Contact: "Old", Host: "o.example", Port: 7300}, FirstConnectedAt: &first},
		"NEW-2": {partnerDetails: partnerDetails{Call: "NEW-2", Contact: "Jan", Host: "n.example", Port: 7300}},
	}
	notices := readPartnerNotices(t.TempDir())
	var sysop []string
	sendSysop := func(c mailContent) error { sysop = append(sysop, c.Subject); return nil }
	sendRequester := func(string, mailContent) error { t.Fatal("no requester mail expected"); return nil }
	prefs := emailPreferences{PartnerRequests: true}
	now := time.Now()
	if !advancePartnerNotices(partners, &notices, prefs, sendSysop, sendRequester, now) || len(sysop) != 0 {
		t.Fatalf("the first run only seeds: %v", sysop)
	}
	if advancePartnerNotices(partners, &notices, prefs, sendSysop, sendRequester, now) || len(sysop) != 0 {
		t.Fatalf("nothing is new yet: %v", sysop)
	}
	connected := now
	entry := partners["NEW-2"]
	entry.FirstConnectedAt, entry.FirstInboundAt = &connected, &connected
	partners["NEW-2"] = entry
	if !advancePartnerNotices(partners, &notices, prefs, sendSysop, sendRequester, now) || len(sysop) != 1 || !strings.Contains(sysop[0], "NEW-2") {
		t.Fatalf("the new partner must be announced once: %v", sysop)
	}
	if advancePartnerNotices(partners, &notices, prefs, sendSysop, sendRequester, now) || len(sysop) != 1 {
		t.Fatalf("a partner is announced only once: %v", sysop)
	}
	// Con la notifica spenta non si manda niente e non si segna come fatto.
	partners["THIRD-3"] = partner{partnerDetails: partnerDetails{Call: "THIRD-3", Host: "t.example", Port: 7300}, FirstConnectedAt: &connected}
	if advancePartnerNotices(partners, &notices, emailPreferences{}, sendSysop, sendRequester, now) || len(sysop) != 1 {
		t.Fatalf("notifications off: %v", sysop)
	}
	if _, done := notices.Welcomed["THIRD-3"]; done {
		t.Fatal("must stay to notify when the preference is on again")
	}
}

func TestPartnerNoticesAutoFailureWarnsRequesterAndSysopOnce(t *testing.T) {
	entry := partner{
		partnerDetails: partnerDetails{Call: "PA4JJ", Contact: "Jan", Email: "jan@example.nl", Host: "n.example", Port: 7300, Lang: "xx"},
		Provisioning:   "Account Mojo esistente da verificare",
		Notes:          []partnerNote{{Text: autoPartnerNote}},
	}
	partners := map[string]partner{"PA4JJ": entry}
	notices := readPartnerNotices(t.TempDir())
	notices.Seeded = true
	var requester, sysop []string
	sendRequester := func(to string, c mailContent) error { requester = append(requester, to+"|"+c.Subject); return nil }
	sendSysop := func(c mailContent) error { sysop = append(sysop, c.Subject); return nil }
	prefs := emailPreferences{PartnerRequests: true}
	now := time.Now()
	for i := 0; i < 4; i++ {
		advancePartnerNotices(partners, &notices, prefs, sendSysop, sendRequester, now)
	}
	if len(requester) != 1 || !strings.HasPrefix(requester[0], "jan@example.nl|") || !strings.Contains(requester[0], "setup not completed") {
		t.Fatalf("one English mail to the requester (unknown language falls back to English): %v", requester)
	}
	if len(sysop) != 1 || !strings.Contains(sysop[0], "non riuscita") {
		t.Fatalf("one warning to the sysop: %v", sysop)
	}
	// Ancora in attesa, o un nodo inserito a mano: nessun avviso.
	waiting := partners["PA4JJ"]
	waiting.Provisioning = "In attesa di Mojo"
	manual := partner{partnerDetails: partnerDetails{Call: "MAN-1", Email: "m@example.org", Host: "m.example", Port: 7300}, Provisioning: "Account Mojo esistente da verificare"}
	n2 := readPartnerNotices(t.TempDir())
	n2.Seeded = true
	if advancePartnerNotices(map[string]partner{"PA4JJ": waiting, "MAN-1": manual}, &n2, prefs, sendSysop, sendRequester, now) {
		t.Fatal("only failed automatic setups are reported")
	}
}

func TestPartnerNoticesNoConnectionAfterTwoDays(t *testing.T) {
	now := time.Now()
	auto := []partnerNote{{Text: autoPartnerNote}}
	partners := map[string]partner{
		"WAIT-1": {partnerDetails: partnerDetails{Call: "WAIT-1", Host: "w.example", Port: 7300}, RegisteredAt: now.Add(-47 * time.Hour), Notes: auto},
		"LATE-2": {partnerDetails: partnerDetails{Call: "LATE-2", Contact: "Jan", Email: "j@example.nl", Host: "l.example", Port: 7300}, RegisteredAt: now.Add(-49 * time.Hour), Notes: auto},
		"HAND-3": {partnerDetails: partnerDetails{Call: "HAND-3", Host: "h.example", Port: 7300}, RegisteredAt: now.Add(-90 * time.Hour)},
	}
	notices := readPartnerNotices(t.TempDir())
	notices.Seeded = true
	var sysop []string
	sendSysop := func(c mailContent) error { sysop = append(sysop, c.Subject); return nil }
	sendRequester := func(string, mailContent) error { return nil }
	prefs := emailPreferences{PartnerRequests: true}
	for i := 0; i < 3; i++ {
		advancePartnerNotices(partners, &notices, prefs, sendSysop, sendRequester, now)
	}
	if len(sysop) != 1 || !strings.Contains(sysop[0], "LATE-2") {
		t.Fatalf("only the automatic partner past two days, once: %v", sysop)
	}
}

func TestAutoFailureMailIsLocalised(t *testing.T) {
	for lang := range autoFailureByLang {
		mail := autoFailureMail(partner{partnerDetails: partnerDetails{Call: "PA4JJ", Lang: lang}})
		if mail.Subject == "" || !strings.Contains(mail.HTML+mail.Text, "PA4JJ-3") {
			t.Errorf("%s: mail incomplete: %q", lang, mail.Subject)
		}
	}
}

var _ = os.Stat
