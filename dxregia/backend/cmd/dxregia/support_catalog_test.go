package main

import (
	"strings"
	"testing"
)

func TestSupportCatalogIsCompleteInEveryLanguage(t *testing.T) {
	c := supportContext{Call: "IZ0AWG-6", Node: "IU3WJQ-7", Name: "Mario", Host: "dxc.example.org", Port: 7300, OurHost: "dxregia.example.org", OurPort: 7373, Seen: "IZ0AWG"}
	for _, lang := range mailLanguages {
		common := supportCommonFor(lang)
		if common.StepsTitle == "" || common.TestedAt == "" || common.ResolvedSubject == "" || common.ResolvedTitle == "" || common.ResolvedText == "" {
			t.Errorf("%s: testi comuni incompleti: %+v", lang, common)
		}
		for _, code := range supportProblems {
			text, ok := supportTextFor(lang, code)
			if !ok || text.Subject == "" || text.Title == "" || text.Intro == "" || len(text.Steps) != 3 {
				t.Fatalf("%s/%s: voce mancante o incompleta: %+v", lang, code, text)
			}
			mail, ok := mailSupportProblem(lang, code, c, "19/12/2026 09:05 UTC")
			if !ok {
				t.Fatalf("%s/%s: nessuna email", lang, code)
			}
			for _, part := range []string{mail.Subject, mail.Text, mail.HTML} {
				if strings.Contains(part, "{") || strings.Contains(part, "}") {
					t.Errorf("%s/%s: segnaposto non sostituito in %q", lang, code, part[:min(len(part), 80)])
				}
			}
			if !strings.Contains(mail.Text, "IZ0AWG-6") || strings.Contains(strings.ToLower(mail.Text), "password:") && code != diagNoHost && code != diagPasswordTimeout {
				t.Errorf("%s/%s: contenuto inatteso", lang, code)
			}
			// L'indirizzo che serve a chi deve chiamarci è il nostro; per gli altri è il loro.
			want := "dxc.example.org"
			if callsUs(code) {
				want = "dxregia.example.org"
			}
			if !strings.Contains(mail.Text, want) {
				t.Errorf("%s/%s: manca %s", lang, code, want)
			}
		}
		resolved := mailSupportResolved(lang, c)
		if strings.Contains(resolved.Subject+resolved.Text, "{") || !strings.Contains(resolved.Subject, "IZ0AWG-6") {
			t.Errorf("%s: email di risoluzione sbagliata: %q", lang, resolved.Subject)
		}
	}
}

func TestSupportCatalogCoversEveryDiagnosisThatNeedsAnAction(t *testing.T) {
	for _, code := range []string{diagNoHost, diagDNS, diagPrivate, diagCDN, diagRefused, diagTimeout, diagNoPrompt, diagPasswordRejected, diagPasswordTimeout, diagWrongCallsign} {
		if _, ok := supportTextFor("it", code); !ok {
			t.Errorf("manca %s", code)
		}
	}
	// Un nodo che risponde non ha un messaggio: senza il motivo del rifiuto non si può dire cosa correggere.
	if _, ok := mailSupportProblem("it", diagReachable, supportContext{Call: "N2KI"}, ""); ok {
		t.Fatal("diagReachable non deve produrre email")
	}
	// Lingua sconosciuta: inglese.
	if text, _ := supportTextFor("zh", diagCDN); !strings.Contains(text.Title, "Cloudflare proxy") || strings.Contains(text.Intro, "il tuo") {
		t.Fatalf("ripiego sbagliato: %+v", text)
	}
}

func TestSupportCatalogStepsWorkOnTheWebPageToo(t *testing.T) {
	// I passi si leggono sia nell'email sia sulla pagina pubblica: non devono rimandare a «questa email».
	for _, lang := range mailLanguages {
		for _, code := range supportProblems {
			text, _ := supportTextFor(lang, code)
			for _, step := range text.Steps {
				lower := strings.ToLower(step)
				for _, banned := range []string{"questa email", "this email", "este correo", "este e-mail", "diese e-mail", "cet e-mail"} {
					if strings.Contains(lower, banned) {
						t.Errorf("%s/%s: il passo rimanda all'email: %q", lang, code, step)
					}
				}
			}
		}
	}
}
