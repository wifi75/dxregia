package main

import (
	"strings"
	"testing"
)

func TestSysopDictionaryIsComplete(t *testing.T) {
	for _, row := range sysopDict {
		holes := strings.Count(row[0], "{}")
		for i, text := range row {
			if strings.TrimSpace(text) == "" {
				t.Errorf("manca la traduzione %d di %q", i, row[0])
			}
			if strings.Count(text, "{}") != holes {
				t.Errorf("segnaposto diversi nella traduzione %d di %q", i, row[0])
			}
		}
	}
}

func TestSysopTranslatesExactPatternsAndNestedValues(t *testing.T) {
	if got := sysopTrIn("en", "Riepilogo giornaliero"); got != "Daily summary" {
		t.Fatalf("testo fisso: %q", got)
	}
	if got := sysopTrIn("de", "DXRegia · PA4JJ-3 scollegato"); got != "DXRegia · PA4JJ-3 getrennt" {
		t.Fatalf("testo con valore: %q", got)
	}
	if got := sysopTrIn("fr", "Non automatica: il nodo è già registrato tra i partner: non lo tocco. Decidi tu."); !strings.Contains(got, "déjà enregistré") || !strings.Contains(got, "Pas automatique") {
		t.Fatalf("valore annidato non tradotto: %q", got)
	}
	if got := sysopTrIn("it", "Riepilogo giornaliero"); got != "Riepilogo giornaliero" {
		t.Fatalf("l'italiano non cambia: %q", got)
	}
	if got := sysopTrIn("en", "Testo che non conosco"); got != "Testo che non conosco" {
		t.Fatalf("un testo ignoto resta com'è: %q", got)
	}
}

func TestSysopMailUsesTheChosenLanguage(t *testing.T) {
	setSysopLang("es")
	defer setSysopLang("it")
	content := sysopMail("down", "DXRegia · PA4JJ-3 scollegato", "Nodo partner scollegato", "DXRegia non vede una sessione attiva per il partner indicato.", []mailRow{{"Nodo partner", "PA4JJ-3", false}}, "")
	if !strings.Contains(content.Subject, "desconectado") || !strings.Contains(content.Text, "Nodo partner desconectado") {
		t.Fatalf("email non in spagnolo: %q / %q", content.Subject, content.Text)
	}
}
