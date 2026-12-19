package main

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Diagnosi attiva di un partner scollegato che noi dovremmo chiamare. Il log di DXSpider da solo non basta: scrive «Connected»
// anche verso un indirizzo che non esiste, perché lo scrive all'avvio della chiamata. Qui si controlla davvero, passo per passo,
// dove si ferma la strada fino al nodo, così il messaggio al partner dice una cosa vera.

const (
	diagNoHost    = "no-host"         // nessun host indicato: ci chiama lui
	diagDNS       = "dns"             // il nome non si risolve
	diagPrivate   = "private"         // l'indirizzo è privato: da fuori non si raggiunge
	diagCDN       = "cdn-proxy"       // l'indirizzo è di un proxy (Cloudflare) che non inoltra il telnet
	diagRefused   = "port-refused"    // l'indirizzo risponde ma la porta è chiusa
	diagTimeout   = "port-timeout"    // nessuna risposta: firewall o porta non aperta sul router
	diagNoPrompt  = "no-login-prompt" // la porta si apre ma non c'è un nodo DX Cluster che chiede il login
	diagReachable = "reachable"       // il nodo risponde: se non si collega, il problema è dopo (password, indicativo, blocco)
)

type partnerDiagnosis struct {
	Code   string
	Detail string // indirizzo e porta verificati, senza dati sensibili
}

type diagnosisProbe struct {
	lookup     func(ctx context.Context, host string) ([]netip.Addr, error)
	dial       func(ctx context.Context, address string) (net.Conn, error)
	promptWait time.Duration
}

func defaultDiagnosisProbe() diagnosisProbe {
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	return diagnosisProbe{
		lookup: func(ctx context.Context, host string) ([]netip.Addr, error) {
			return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		},
		dial: func(ctx context.Context, address string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp", address)
		},
		promptWait: 6 * time.Second,
	}
}

// Prefissi pubblicati da Cloudflare (https://www.cloudflare.com/ips/): dietro questi indirizzi il telnet non passa.
var cloudflarePrefixes = func() []netip.Prefix {
	var out []netip.Prefix
	for _, text := range []string{
		"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18", "108.162.192.0/18",
		"190.93.240.0/20", "188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
		"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
		"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32", "2a06:98c0::/29", "2c0f:f248::/32",
	} {
		out = append(out, netip.MustParsePrefix(text))
	}
	return out
}()

func isCloudflare(addr netip.Addr) bool {
	addr = addr.Unmap()
	for _, prefix := range cloudflarePrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func diagnosePartner(ctx context.Context, probe diagnosisProbe, host string, port int) partnerDiagnosis {
	host = strings.TrimSpace(host)
	if host == "" || host == noPartnerHost {
		return partnerDiagnosis{Code: diagNoHost}
	}
	target := net.JoinHostPort(host, strconv.Itoa(port))
	var addrs []netip.Addr
	if literal, err := netip.ParseAddr(host); err == nil {
		addrs = []netip.Addr{literal}
	} else if found, err := probe.lookup(ctx, host); err == nil {
		addrs = found
	}
	if len(addrs) == 0 {
		return partnerDiagnosis{Code: diagDNS, Detail: target}
	}
	var public []netip.Addr
	for _, addr := range addrs {
		if publicPartnerIP(addr.Unmap()) {
			public = append(public, addr.Unmap())
		}
	}
	if len(public) == 0 {
		return partnerDiagnosis{Code: diagPrivate, Detail: target}
	}
	allCDN := true
	for _, addr := range public {
		allCDN = allCDN && isCloudflare(addr)
	}
	// Si prova al massimo con tre indirizzi, prima gli IPv4.
	ordered := append([]netip.Addr{}, public...)
	for i, j := 0, 0; j < len(ordered); j++ {
		if ordered[j].Is4() {
			ordered[i], ordered[j] = ordered[j], ordered[i]
			i++
		}
	}
	if len(ordered) > 3 {
		ordered = ordered[:3]
	}
	var lastErr error
	for _, addr := range ordered {
		conn, err := probe.dial(ctx, net.JoinHostPort(addr.String(), strconv.Itoa(port)))
		if err != nil {
			lastErr = err
			continue
		}
		defer conn.Close()
		if hasLoginPrompt(conn, probe.promptWait) {
			return partnerDiagnosis{Code: diagReachable, Detail: target}
		}
		return partnerDiagnosis{Code: diagNoPrompt, Detail: target}
	}
	switch {
	case allCDN:
		return partnerDiagnosis{Code: diagCDN, Detail: target}
	case errors.Is(lastErr, syscall.ECONNREFUSED):
		return partnerDiagnosis{Code: diagRefused, Detail: target}
	default:
		return partnerDiagnosis{Code: diagTimeout, Detail: target}
	}
}

// hasLoginPrompt aspetta il «login:» che un DX Cluster manda appena ci si collega; ignora i byte di negoziazione telnet.
func hasLoginPrompt(conn net.Conn, wait time.Duration) bool {
	_ = conn.SetReadDeadline(time.Now().Add(wait))
	var seen strings.Builder
	buffer := make([]byte, 512)
	for seen.Len() < 4096 {
		n, err := conn.Read(buffer)
		for _, b := range buffer[:n] {
			if b >= 32 && b < 127 || b == '\n' {
				seen.WriteByte(b)
			}
		}
		text := strings.ToLower(seen.String())
		if strings.Contains(text, "login") || strings.Contains(text, "callsign") {
			return true
		}
		if err != nil {
			return false
		}
	}
	return false
}
