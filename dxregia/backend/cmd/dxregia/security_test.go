package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSecurityHeadersAndHSTSBehindProxy(t *testing.T) {
	handler := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	request := httptest.NewRequest("GET", "/spots", nil)
	request.RemoteAddr = "127.0.0.1:5000"
	request.Header.Set("X-Forwarded-Proto", "https")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	for _, name := range []string{"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Permissions-Policy", "Strict-Transport-Security"} {
		if recorder.Header().Get(name) == "" {
			t.Errorf("missing header %s", name)
		}
	}
	if !strings.Contains(recorder.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("CSP must forbid framing")
	}
	// Un visitatore diretto che dichiara HTTPS non deve ottenere HSTS: l'intestazione si può falsificare.
	request.RemoteAddr = "203.0.113.9:5000"
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Header().Get("Strict-Transport-Security") != "" {
		t.Error("forwarded protocol must be ignored from untrusted clients")
	}
}

func TestClientIPOnlyTrustsLocalProxies(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "10.0.0.2:1"
	request.Header.Set("X-Forwarded-For", "192.0.2.1, 198.51.100.7")
	if got, known := clientIP(request); got != "198.51.100.7" || !known {
		t.Fatalf("behind a proxy only the address added by the proxy counts: %s", got)
	}
	request.RemoteAddr = "203.0.113.9:1"
	if got, known := clientIP(request); got != "203.0.113.9" || !known {
		t.Fatalf("spoofed header must be ignored: %s", got)
	}
}

func TestClientIPIgnoresSpoofableHeaders(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "10.0.0.2:1"
	request.Header.Set("CF-Connecting-IP", "198.51.100.7")
	request.Header.Set("X-Real-IP", "198.51.100.8")
	request.Header.Set("X-Forwarded-For", "203.0.113.5")
	if got, _ := clientIP(request); got != "203.0.113.5" {
		t.Fatalf("CF-Connecting-IP and X-Real-IP must be ignored by default: %s", got)
	}
	t.Setenv("DXREGIA_TRUST_CLOUDFLARE", "on")
	if got, _ := clientIP(request); got != "198.51.100.7" {
		t.Fatalf("CF-Connecting-IP is trusted only when enabled: %s", got)
	}
}

func TestClientIPReadsEveryForwardedForLine(t *testing.T) {
	// HAProxy aggiunge il proprio X-Forwarded-For come riga separata dopo quella scritta dal client.
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "10.0.0.2:1"
	request.Header.Add("X-Forwarded-For", "6.6.6.6")
	request.Header.Add("X-Forwarded-For", "203.0.113.50")
	if got, known := clientIP(request); got != "203.0.113.50" || !known {
		t.Fatalf("the line added by the proxy must win over the client's own: %s %v", got, known)
	}
	request.Header.Set("X-Forwarded-For", "not an address")
	request.Header.Add("X-Forwarded-For", "203.0.113.51")
	if got, known := clientIP(request); got != "203.0.113.51" || !known {
		t.Fatalf("junk in the client's line must not switch the limit off: %s %v", got, known)
	}
	request.Header.Del("X-Forwarded-For")
	if got, known := clientIP(request); got != "10.0.0.2" || known {
		t.Fatalf("a proxy that declares nothing leaves the visitor unknown: %s %v", got, known)
	}
}

func TestMailHeadersCannotCarryLineBreaks(t *testing.T) {
	crlf := "\r\n"
	message := buildMessage("a@b.test", "x@y.test"+crlf+"Bcc: evil@z.test", "r@y.test\nX: 1", mailContent{Subject: "s" + crlf + "Bcc: e@z.test", Text: "t", HTML: "h"})
	head := message[:strings.Index(message, crlf+crlf)]
	for _, line := range strings.Split(head, crlf) {
		if strings.HasPrefix(line, "Bcc:") || strings.HasPrefix(line, "X:") {
			t.Fatalf("header injected: %q", line)
		}
	}
}

func TestPublicPartnerHostRefusesReservedRanges(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "10.1.2.3", "0.1.2.3", "240.0.0.1", "198.18.0.5", "::1", "fd00::1", "2002:c0a8:101::1", "64:ff9b::7f00:1", "::ffff:10.0.0.1",
		"::7f00:1", "::a00:1", "::ffff:0:7f00:1", "fec0::1"} {
		if publicPartnerHost(host) {
			t.Errorf("%s must not count as public", host)
		}
	}
	for _, host := range []string{"8.8.8.8", "2606:4700:4700::1111", "::ffff:8.8.8.8"} {
		if !publicPartnerHost(host) {
			t.Errorf("%s is public", host)
		}
	}
}

func TestCrossSiteWritesAreRefused(t *testing.T) {
	cases := []struct {
		method, site, origin string
		want                 bool
	}{
		{"POST", "same-origin", "", false}, {"POST", "cross-site", "", true}, {"POST", "", "https://evil.example", true},
		{"POST", "", "http://dx.test", false}, {"GET", "cross-site", "", false}, {"POST", "none", "", false},
	}
	for _, c := range cases {
		request := httptest.NewRequest(c.method, "http://dx.test/api/contact", nil)
		if c.site != "" {
			request.Header.Set("Sec-Fetch-Site", c.site)
		}
		if c.origin != "" {
			request.Header.Set("Origin", c.origin)
		}
		if got := crossSite(request); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}

func TestRateLimitRefillsAndIsPerAddress(t *testing.T) {
	stats := &securityStats{buckets: map[string]*bucket{}}
	limit := rule{perMinute: 60, burst: 2}
	now := time.Now()
	if !stats.allow("form", "1.1.1.1", limit, now) || !stats.allow("form", "1.1.1.1", limit, now) {
		t.Fatal("burst must be allowed")
	}
	if stats.allow("form", "1.1.1.1", limit, now) {
		t.Fatal("third request must be refused")
	}
	if !stats.allow("form", "2.2.2.2", limit, now) {
		t.Fatal("another address has its own bucket")
	}
	if !stats.allow("form", "1.1.1.1", limit, now.Add(2*time.Second)) {
		t.Fatal("tokens must refill over time")
	}
}

func TestLoginDelayGrowsAndStops(t *testing.T) {
	if loginDelay(1) != time.Second || loginDelay(3) != 4*time.Second || loginDelay(50) != 30*time.Second {
		t.Fatalf("delays: %v %v %v", loginDelay(1), loginDelay(3), loginDelay(50))
	}
}

func TestProxyWithoutClientAddressIsNotRateLimited(t *testing.T) {
	request := httptest.NewRequest("POST", "/api/contact", nil)
	request.RemoteAddr = "10.0.0.2:1"
	if _, known := clientIP(request); known {
		t.Fatal("a proxy that does not forward the visitor address must not be treated as one visitor")
	}
}
