package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocatorHelpers(t *testing.T) {
	if got := squareOf(45.5, 12.3); got != "JN65" {
		t.Fatalf("squareOf = %s", got)
	}
	lat, lon, ok := squareCenter("JN65")
	if !ok || lat != 45.5 || lon != 13 {
		t.Fatalf("squareCenter = %v %v %v", lat, lon, ok)
	}
	for in, want := range map[string]string{"iu3abc-1": "IU3ABC", "IU3ABC/P": "IU3ABC", "EA8/IU3ABC": "IU3ABC", "??": ""} {
		if got := baseCall(in); got != want {
			t.Fatalf("baseCall(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLocatorProviders(t *testing.T) {
	ham := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/login"):
			w.Write([]byte(`{"token":"tok","expiresIn":3600}`))
		case strings.Contains(r.URL.Path, "/callbook/IU3ABC"):
			if r.Header.Get("Authorization") != "Bearer tok" {
				w.WriteHeader(401)
				return
			}
			w.Write([]byte(`{"location":{"grid":"jn55wk","lat":45.6,"lon":11.8}}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer ham.Close()
	qrzSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.RawQuery
		switch {
		case strings.Contains(q, "username="):
			w.Write([]byte(`<QRZDatabase><Session><Key>k1</Key></Session></QRZDatabase>`))
		case strings.Contains(q, "callsign=IU3ABC"):
			w.Write([]byte(`<QRZDatabase><Callsign><call>IU3ABC</call><grid>JN55</grid></Callsign></QRZDatabase>`))
		default:
			w.Write([]byte(`<QRZDatabase><Session><Key>k1</Key><Error>Not found: X</Error></Session></QRZDatabase>`))
		}
	}))
	defer qrzSrv.Close()
	oldH, oldQ := hamqthBase, qrzBase
	hamqthBase, qrzBase = ham.URL, qrzSrv.URL+"/"
	defer func() { hamqthBase, qrzBase = oldH, oldQ }()

	l := &locatorStore{}
	set := locatorSettings{HamQTHCall: "A", HamQTHPassword: "p", QRZUser: "u", QRZPassword: "p"}
	e, err := l.hamqth(context.Background(), set, "IU3ABC")
	if err != nil || e.Grid != "JN55WK" || e.Source != "HamQTH" {
		t.Fatalf("hamqth %+v %v", e, err)
	}
	if _, err := l.hamqth(context.Background(), set, "NOPE"); err != errLocatorNotFound {
		t.Fatalf("hamqth miss: %v", err)
	}
	e, err = l.qrz(context.Background(), set, "IU3ABC")
	if err != nil || e.Grid != "JN55" || e.Source != "QRZ" {
		t.Fatalf("qrz %+v %v", e, err)
	}
	if _, err := l.qrz(context.Background(), set, "NOPE"); err != errLocatorNotFound {
		t.Fatalf("qrz miss: %v", err)
	}
}
