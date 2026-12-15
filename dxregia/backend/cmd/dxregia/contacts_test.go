package main

import "testing"

func TestPartnerRequestWithoutHostGetsPlaceholder(t *testing.T) {
	c := contactInput{Kind: "partner", partnerDetails: partnerDetails{Call: "PA4JJ-3", Name: "Nodo", Email: "a@example.org"}}
	if !c.valid() || c.Host != noPartnerHost || publicPartnerHost(c.Host) {
		t.Fatalf("host facoltativo non gestito: %+v", c.partnerDetails)
	}
	withPass := contactInput{Kind: "partner", RemotePassword: "abc123", partnerDetails: partnerDetails{Call: "PA4JJ-3", Name: "Nodo", Email: "a@example.org"}}
	if withPass.valid() {
		t.Fatal("la password del nodo remoto senza host non ha senso")
	}
}
