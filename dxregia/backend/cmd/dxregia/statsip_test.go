package main

import (
	"net/http/httptest"
	"testing"
)

func TestStatsIPBehindProxy(t *testing.T) {
	r := httptest.NewRequest("GET", "/spots", nil)
	r.RemoteAddr = "192.168.1.1:5555"
	r.Header.Set("X-Forwarded-For", "8.8.8.8:4444")
	if got := statsIP(r); got != "8.8.8.8" {
		t.Fatal(got)
	}
	r.Header.Set("X-Forwarded-For", "[2001:db8::1]:443")
	if got := statsIP(r); got != "2001:db8::1" {
		t.Fatal(got)
	}
	r.RemoteAddr = "100.64.0.5:1"
	r.Header.Set("X-Forwarded-For", "9.9.9.9")
	if got := statsIP(r); got != "9.9.9.9" {
		t.Fatal(got)
	}
}
