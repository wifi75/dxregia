package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSupportGuideIsPublicTranslatedAndHasNoPartnerData(t *testing.T) {
	root, _, _ := supportScenario(t, supportNow())
	mux := http.NewServeMux()
	registerSupportGuide(mux, root)
	get := func(lang string) supportGuide {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/support-guide?lang="+lang, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d", lang, w.Code)
		}
		var guide supportGuide
		if err := json.Unmarshal(w.Body.Bytes(), &guide); err != nil {
			t.Fatal(err)
		}
		return guide
	}
	for _, lang := range mailLanguages {
		guide := get(lang)
		if guide.Lang != lang || len(guide.Problems) != len(supportProblems) || guide.StepsTitle == "" {
			t.Fatalf("%s: %+v", lang, guide)
		}
		for _, problem := range guide.Problems {
			all := problem.Title + problem.Intro + strings.Join(problem.Steps, " ")
			if strings.ContainsAny(all, "{}") || len(problem.Steps) != 3 {
				t.Errorf("%s/%s: segnaposto non sostituito o passi mancanti: %q", lang, problem.Code, all)
			}
			if strings.Contains(all, "iz0awg") || strings.Contains(all, "IZ0AWG") || strings.Contains(all, "Mario") {
				t.Errorf("%s/%s: compaiono dati di un partner", lang, problem.Code)
			}
		}
		// L'indirizzo del nostro nodo è quello già pubblico; i valori del partner restano segnaposto.
		var noHost supportGuideItem
		for _, problem := range guide.Problems {
			if problem.Code == diagNoHost {
				noHost = problem
			}
		}
		if !strings.Contains(strings.Join(noHost.Steps, " "), "dxregia.example.org") {
			t.Errorf("%s: manca l'indirizzo del nostro nodo: %+v", lang, noHost)
		}
	}
	if guide := get("zh"); guide.Lang != "en" {
		t.Fatalf("lingua non supportata: inglese, trovato %s", guide.Lang)
	}
	// Senza configurazione del nodo la guida si legge lo stesso.
	empty := http.NewServeMux()
	registerSupportGuide(empty, t.TempDir())
	w := httptest.NewRecorder()
	empty.ServeHTTP(w, httptest.NewRequest("GET", "/api/support-guide?lang=it", nil))
	var bare supportGuide
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &bare) != nil || len(bare.Problems) != len(supportProblems) {
		t.Fatalf("guida senza nodo: %d", w.Code)
	}
	for _, problem := range bare.Problems {
		if strings.ContainsAny(problem.Title+problem.Intro+strings.Join(problem.Steps, " "), "{}") {
			t.Fatalf("segnaposto rimasto senza configurazione del nodo: %+v", problem)
		}
	}
}
