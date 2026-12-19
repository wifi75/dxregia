package main

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"syscall"
	"testing"
	"time"
)

// listener risponde come un DXSpider («login: ») oppure resta muto; restituisce l'indirizzo locale da usare nella prova.
func diagListener(t *testing.T, greeting string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				if greeting != "" {
					c.Write([]byte("\xff\xfb\x01" + greeting))
				}
				time.Sleep(time.Second)
			}()
		}
	}()
	return l.Addr().String()
}

func probeWith(lookup map[string][]string, dial func(string) (net.Conn, error)) diagnosisProbe {
	return diagnosisProbe{
		lookup: func(_ context.Context, host string) ([]netip.Addr, error) {
			list, ok := lookup[host]
			if !ok {
				return nil, errors.New("no such host")
			}
			var out []netip.Addr
			for _, text := range list {
				out = append(out, netip.MustParseAddr(text))
			}
			return out, nil
		},
		dial:       func(_ context.Context, address string) (net.Conn, error) { return dial(address) },
		promptWait: 300 * time.Millisecond,
	}
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestDiagnosePartner(t *testing.T) {
	talking := diagListener(t, "login: ")
	silent := diagListener(t, "")
	toLocal := func(address string) func(string) (net.Conn, error) {
		return func(string) (net.Conn, error) { return net.Dial("tcp", address) }
	}
	fail := func(err error) func(string) (net.Conn, error) {
		return func(string) (net.Conn, error) { return nil, &net.OpError{Op: "dial", Err: err} }
	}
	hosts := map[string][]string{
		"ok.example.org":    {"93.184.216.34"},
		"lan.example.org":   {"192.168.1.50"},
		"cf.example.org":    {"104.21.76.102", "172.67.193.11", "2606:4700:3033::6815:4c66"},
		"mixed.example.org": {"104.21.76.102", "93.184.216.34"},
	}
	cases := []struct {
		name string
		host string
		dial func(string) (net.Conn, error)
		want string
	}{
		{"host non indicato", noPartnerHost, fail(syscall.ECONNREFUSED), diagNoHost},
		{"host vuoto", " ", fail(syscall.ECONNREFUSED), diagNoHost},
		{"nome che non si risolve", "ghost.example.org", fail(syscall.ECONNREFUSED), diagDNS},
		{"indirizzo privato", "lan.example.org", fail(syscall.ECONNREFUSED), diagPrivate},
		{"indirizzo IP privato scritto a mano", "10.0.0.5", fail(syscall.ECONNREFUSED), diagPrivate},
		{"proxy Cloudflare, porta non inoltrata", "cf.example.org", fail(syscall.ECONNREFUSED), diagCDN},
		{"porta chiusa", "ok.example.org", fail(syscall.ECONNREFUSED), diagRefused},
		{"nessuna risposta", "ok.example.org", fail(timeoutError{}), diagTimeout},
		{"porta aperta ma niente login", "ok.example.org", toLocal(silent), diagNoPrompt},
		{"nodo che risponde con il login", "ok.example.org", toLocal(talking), diagReachable},
		{"un indirizzo Cloudflare e uno normale: non è colpa del proxy", "mixed.example.org", fail(syscall.ECONNREFUSED), diagRefused},
	}
	for _, c := range cases {
		got := diagnosePartner(context.Background(), probeWith(hosts, c.dial), c.host, 7300)
		if got.Code != c.want {
			t.Errorf("%s: %s, atteso %s", c.name, got.Code, c.want)
		}
	}
}

func TestDiagnosePartnerTriesTheNextAddress(t *testing.T) {
	talking := diagListener(t, "Please enter your callsign: ")
	calls := 0
	dial := func(string) (net.Conn, error) {
		calls++
		if calls == 1 {
			return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}
		}
		return net.Dial("tcp", talking)
	}
	probe := probeWith(map[string][]string{"two.example.org": {"93.184.216.34", "93.184.216.35"}}, dial)
	if got := diagnosePartner(context.Background(), probe, "two.example.org", 7300); got.Code != diagReachable || calls != 2 {
		t.Fatalf("%+v dopo %d tentativi", got, calls)
	}
}

func TestIsCloudflare(t *testing.T) {
	for text, want := range map[string]bool{"104.21.76.102": true, "172.67.193.11": true, "2606:4700:3035::ac43:c10b": true, "93.184.216.34": false, "83.136.104.74": false} {
		if got := isCloudflare(netip.MustParseAddr(text)); got != want {
			t.Errorf("%s: %v", text, got)
		}
	}
}
