package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// effectsConfig sono gli effetti grafici di festa del portale pubblico: ognuno si accende o si spegne dal pannello.
type effectsConfig struct {
	Snow   bool // neve che cade
	Lights bool // luci di Natale lungo l'intestazione
	Santa  bool // Babbo Natale che cammina sul bordo della tabella
	Sleigh bool // slitta con la renna che attraversa il cielo
	// WireStyle è lo stile dei fili della mappa della rete: lo sceglie il sysop e vale per tutti.
	WireStyle string
}

var wireStyles = map[string]bool{"": true, "flow": true, "comet": true, "beam": true, "ripple": true, "dots": true, "neon": true}

func effectsPath(root string) string {
	return filepath.Join(root, "local_data", "dxregia-effects.json")
}

func readEffects(root string) effectsConfig {
	var cfg effectsConfig
	if data, err := os.ReadFile(effectsPath(root)); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	return cfg
}

func registerEffects(mux *http.ServeMux, root string, auth *sysopAuth) {
	if root == "" || auth == nil {
		return
	}
	var lock sync.Mutex
	mux.HandleFunc("GET /api/effects", func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		cfg := readEffects(root)
		lock.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache")
		_ = json.NewEncoder(w).Encode(cfg)
	})
	mux.HandleFunc("PUT /api/effects", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !auth.allowed(r) {
			http.Error(w, "Accesso sysop richiesto.", http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Formato non valido.", http.StatusUnsupportedMediaType)
			return
		}
		var next effectsConfig
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&next) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Effetti non validi.", http.StatusBadRequest)
			return
		}
		if !wireStyles[next.WireStyle] {
			http.Error(w, "Stile dei fili non valido.", http.StatusBadRequest)
			return
		}
		data, _ := json.Marshal(next)
		lock.Lock()
		defer lock.Unlock()
		path := effectsPath(root)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			http.Error(w, "Impossibile salvare gli effetti.", http.StatusInternalServerError)
			return
		}
		tmp, err := os.CreateTemp(filepath.Dir(path), ".effects-")
		if err == nil {
			_, err = tmp.Write(data)
			if closeErr := tmp.Close(); err == nil {
				err = closeErr
			}
			if err == nil {
				err = os.Rename(tmp.Name(), path)
			}
			if err != nil {
				os.Remove(tmp.Name())
			}
		}
		if err != nil {
			http.Error(w, "Impossibile salvare gli effetti.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})
}
