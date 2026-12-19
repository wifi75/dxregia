package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// La pagina pubblica di supporto mostra gli stessi problemi e le stesse soluzioni delle email del robot: un catalogo solo.
// Non contiene dati di nessun partner: al posto dei loro valori ci sono segnaposto (HOST, PORT, CALL); i dati del nostro nodo sono quelli già pubblici nel portale.

type supportGuideItem struct {
	Code, Title, Intro string
	Steps              []string
}

type supportGuide struct {
	Lang       string
	StepsTitle string
	Problems   []supportGuideItem
}

func buildSupportGuide(lang string, node nodeConfig) supportGuide {
	values := supportContext{Call: "CALL", Node: node.Node, Name: "", Host: "HOST", Port: 0, OurHost: node.AdvertisedHost, OurPort: node.Port}.values()
	values["port"], values["seen"] = "PORT", "MYCALL"
	if node.AdvertisedHost == "" {
		values["ourhost"], values["ourport"] = "HOST", "PORT"
	}
	if node.Node == "" {
		values["node"] = "NODE"
	}
	guide := supportGuide{Lang: normalizeLang(lang), StepsTitle: supportCommonFor(lang).StepsTitle}
	if guide.Lang == "" {
		guide.Lang = "en"
	}
	for _, code := range supportProblems {
		text, ok := supportTextFor(lang, code)
		if !ok {
			continue
		}
		item := supportGuideItem{Code: code, Title: fill(text.Title, values), Intro: fill(text.Intro, values)}
		for _, step := range text.Steps {
			item.Steps = append(item.Steps, fill(step, values))
		}
		guide.Problems = append(guide.Problems, item)
	}
	return guide
}

func registerSupportGuide(mux *http.ServeMux, root string) {
	mux.HandleFunc("GET /api/support-guide", func(w http.ResponseWriter, r *http.Request) {
		var node nodeConfig
		if root != "" {
			node, _ = supportOwnNode(root)
		}
		body, err := json.Marshal(buildSupportGuide(r.URL.Query().Get("lang"), node))
		if err != nil {
			http.Error(w, "Guida non disponibile.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", 300))
		w.Write(body)
	})
}
