package main

import (
	"strings"
	"testing"
)

func TestMailWithoutSpiderScriptForOtherSoftware(t *testing.T) {
	job := partnerMail{Call: "N2WQ-1", LocalNode: "IU3WJQ-7", Host: "h.example.org", Port: 7300, Password: "abc", Lang: "en", Software: "cc"}
	msg := mailInstructions("en", job, "Rudy")
	if strings.Contains(msg.Text, "connect telnet") || !strings.Contains(msg.Text, "does not run DXSpider") {
		t.Fatalf("lo script DXSpider non deve esserci per CC Cluster: %q", msg.Text)
	}
	job.Software = "dxspider"
	if !strings.Contains(mailInstructions("en", job, "Rudy").Text, "connect telnet") {
		t.Fatal("per DXSpider lo script resta")
	}
}
