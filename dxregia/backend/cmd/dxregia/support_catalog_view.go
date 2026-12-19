package main

import (
	"encoding/json"
	"net/http"
)

// Il sysop deve poter leggere nel pannello tutti i problemi che il robot sa riconoscere e il testo che manda al partner, lingua per lingua.
// I testi sono quelli veri del catalogo, con i segnaposto ({call}, {node}, {host}, {port}…) che il robot riempie per ogni partner.

type supportCatalogItem struct {
	Code, Subject, Title, Intro string
	Steps                       []string
}

type supportCatalogView struct {
	Lang                                         string
	Languages                                    []string
	StepsTitle                                   string
	ResolvedSubject, ResolvedTitle, ResolvedText string
	Problems                                     []supportCatalogItem
}

func buildSupportCatalogView(lang string) supportCatalogView {
	lang = normalizeLang(lang)
	common := supportCommonFor(lang)
	view := supportCatalogView{Lang: lang, Languages: mailLanguages, StepsTitle: common.StepsTitle,
		ResolvedSubject: common.ResolvedSubject, ResolvedTitle: common.ResolvedTitle, ResolvedText: common.ResolvedText}
	for _, code := range supportProblems {
		if text, ok := supportTextFor(lang, code); ok {
			view.Problems = append(view.Problems, supportCatalogItem{Code: code, Subject: text.Subject, Title: text.Title, Intro: text.Intro, Steps: text.Steps})
		}
	}
	return view
}

func registerSupportCatalogView(mux *http.ServeMux, auth *sysopAuth) {
	if auth == nil {
		return
	}
	mux.HandleFunc("GET /api/support-robot/catalog", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(buildSupportCatalogView(r.URL.Query().Get("lang")))
	})
}
