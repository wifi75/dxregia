package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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

func TestPartnerDirectionSaysWhoCallsWhom(t *testing.T) {
	none := contactInput{partnerDetails: partnerDetails{Host: noPartnerHost}}
	withPass := contactInput{RemotePassword: "abc", partnerDetails: partnerDetails{Host: "n.example.org"}}
	noPass := contactInput{partnerDetails: partnerDetails{Host: "n.example.org"}}
	for text, want := range map[string]string{partnerDirection(none): "Si collega LUI", partnerDirection(withPass): "ti colleghi TU", partnerDirection(noPass): "non la password"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q non contiene %q", text, want)
		}
	}
	if strings.Contains(partnerDirection(withPass), "abc") {
		t.Error("la password non deve comparire nell’email")
	}
}

func TestRegisteredPartnerIsRecognizedCaseInsensitively(t *testing.T) {
	root := t.TempDir()
	first := time.Now()
	data, _ := json.Marshal(map[string]partner{"PA4JJ-3": {partnerDetails: partnerDetails{Call: "PA4JJ-3"}, FirstConnectedAt: &first}})
	if err := os.WriteFile(filepath.Join(root, ".dxregia-partners.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if entry, ok := registeredPartner(root, " pa4jj-3 "); !ok || entry.FirstConnectedAt == nil {
		t.Fatal("un nodo già registrato e collegato va riconosciuto")
	}
	if _, ok := registeredPartner(root, "K1ABC-1"); ok {
		t.Fatal("un nodo nuovo non è registrato")
	}
}

func TestSettleRegisteredRequestsMarksOnlyKnownNodes(t *testing.T) {
	root := t.TempDir()
	data, _ := json.Marshal(map[string]partner{"N4ZKF-1": {partnerDetails: partnerDetails{Call: "N4ZKF-1"}}})
	if err := os.WriteFile(filepath.Join(root, ".dxregia-partners.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	requests := []contactRequest{
		{contactInput: contactInput{Kind: "partner", partnerDetails: partnerDetails{Call: "n4zkf-1"}}, ID: "a"},
		{contactInput: contactInput{Kind: "partner", partnerDetails: partnerDetails{Call: "K1NEW-2"}}, ID: "b"},
		{contactInput: contactInput{Kind: "message", partnerDetails: partnerDetails{Call: "N4ZKF-1"}}, ID: "c"},
	}
	settled, changed := settleRegisteredRequests(root, requests)
	if !changed || !settled[0].Handled || settled[1].Handled || settled[2].Handled || requests[0].Handled {
		t.Fatalf("solo la richiesta di un nodo già partner va segnata come evasa: %+v", settled)
	}
}

func TestSettleRegisteredRequestsUsesTheNodeNameWhenCallHasNoSSID(t *testing.T) {
	root := t.TempDir()
	data, _ := json.Marshal(map[string]partner{"PA4JJ-3": {partnerDetails: partnerDetails{Call: "PA4JJ-3"}}})
	if err := os.WriteFile(filepath.Join(root, ".dxregia-partners.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	old := contactRequest{contactInput: contactInput{Kind: "partner", partnerDetails: partnerDetails{Call: "PA4JJ", Name: "pa4jj-3"}}, ID: "x"}
	other := contactRequest{contactInput: contactInput{Kind: "partner", partnerDetails: partnerDetails{Call: "PA4JJ", Name: "Altro nodo"}}, ID: "y"}
	settled, changed := settleRegisteredRequests(root, []contactRequest{old, other})
	if !changed || !settled[0].Handled || settled[1].Handled {
		t.Fatalf("solo la richiesta con il nodo nel nome va riconosciuta: %+v", settled)
	}
}
