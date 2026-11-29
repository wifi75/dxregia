package main

import (
	"strings"
	"testing"
)

func TestAdminIndexUsesTheAdminManifest(t *testing.T) {
	page := `<link rel="icon" href="/favicon.svg"><meta name="theme-color" content="#143a60"><link rel="apple-touch-icon" href="/apple-touch-icon.png"><link rel="manifest" href="/site.webmanifest"><meta name="apple-mobile-web-app-title" content="DXRegia">`
	out := string(adminIndex([]byte(page)))
	for _, want := range []string{`/admin.webmanifest`, `/admin-apple-touch-icon.png`, `DXRegia Admin`, `#b8650d`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in %s", want, out)
		}
	}
	if strings.Contains(out, "/site.webmanifest") {
		t.Fatal("the cluster manifest must not remain")
	}
}
