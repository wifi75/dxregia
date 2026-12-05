package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Allarmi su Telegram: il sysop sceglie nominativi (o prefissi con asterisco) e il nodo avvisa appena uno viene spottato,
// anche a portale chiuso. Più l'avviso immediato sulle novità di EA3CV, che si accende dal pannello.

var telegramWatchPattern = regexp.MustCompile(`^[A-Z0-9/]{2,15}\*?$`)

const maxTelegramWatches = 20

func normalizeWatch(value string) string { return strings.ToUpper(strings.TrimSpace(value)) }

func validateWatches(list []string) error {
	if len(list) > maxTelegramWatches {
		return fmt.Errorf("Puoi seguire al massimo %d nominativi.", maxTelegramWatches)
	}
	seen := map[string]bool{}
	for _, item := range list {
		if item != normalizeWatch(item) || !telegramWatchPattern.MatchString(item) || seen[item] {
			return errors.New("Nominativo da seguire non valido o ripetuto: usa lettere e numeri, con * finale per un prefisso (per esempio K1* o 3Y0K).")
		}
		seen[item] = true
	}
	return nil
}

func watchMatches(list []string, call string) bool {
	call = strings.ToUpper(call)
	for _, item := range list {
		if prefix, ok := strings.CutSuffix(item, "*"); ok {
			if strings.HasPrefix(call, prefix) {
				return true
			}
		} else if call == item {
			return true
		}
	}
	return false
}

// telegramWatchEdit gestisce /allarme, /allarmi e /rimuovi.
func telegramWatchEdit(root, action, value string) string {
	cfg, err := readTelegramConfig(root)
	if err != nil {
		return "Impossibile leggere la configurazione."
	}
	call := normalizeWatch(value)
	switch action {
	case "allarmi":
		head := "<b>🎯 Allarmi attivi</b>"
		if len(cfg.Watches) == 0 {
			return rich(head, "", "Nessun nominativo seguito. Scrivi <code>/allarme IU3WJQ</code> (o <code>/allarme K1*</code> per un prefisso).")
		}
		lines := []string{head, ""}
		for _, item := range cfg.Watches {
			lines = append(lines, "• <b>"+esc(item)+"</b>")
		}
		return rich(append(lines, "", "Per toglierne uno: <code>/rimuovi IU3WJQ</code>")...)
	case "allarme":
		if call == "" {
			return rich("🎯 Scrivi un nominativo, per esempio: <code>/allarme IU3WJQ</code> oppure <code>/allarme K1*</code>")
		}
		for _, item := range cfg.Watches {
			if item == call {
				return rich("🎯 <b>" + esc(call) + "</b> è già tra gli allarmi.")
			}
		}
		next := append(append([]string{}, cfg.Watches...), call)
		if err := validateWatches(next); err != nil {
			return rich("⚠️ " + esc(err.Error()))
		}
		cfg.Watches = next
	case "rimuovi":
		next := []string{}
		for _, item := range cfg.Watches {
			if item != call {
				next = append(next, item)
			}
		}
		if len(next) == len(cfg.Watches) {
			return rich("🎯 <b>" + esc(call) + "</b> non era tra gli allarmi.")
		}
		cfg.Watches = next
	}
	_ = os.MkdirAll(filepath.Dir(telegramConfigPath(root)), 0o700)
	if err := writePrivateJSON(telegramConfigPath(root), cfg); err != nil {
		return "Impossibile salvare."
	}
	if action == "allarme" {
		return rich("✅ Ti avviso quando <b>" + esc(call) + "</b> viene spottato.")
	}
	return rich("✅ <b>" + esc(call) + "</b> tolto dagli allarmi.")
}

// runTelegramWatches controlla gli spot ogni 30 secondi e manda un solo messaggio per giro.
func runTelegramWatches(ctx context.Context, root string) {
	seen := map[string]bool{}
	primed := false
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		cfg, err := readTelegramConfig(root)
		users := []telegramUser{}
		if cfg.UsersEnabled {
			users = readTelegramUsers(root)
		}
		if err != nil || !cfg.Enabled || cfg.Token == "" || (len(cfg.Watches) == 0 && len(users) == 0) {
			primed = false
			continue
		}
		now := time.Now().UTC()
		var fresh, all []publicSpot
		for _, path := range spotArchivePaths(root, now) {
			rows, err := readSpotTail(path, 600, 512<<10)
			if err != nil {
				continue
			}
			for _, spot := range rows {
				if seen[spot.Cursor] || now.Unix()-spot.At > 900 {
					continue
				}
				seen[spot.Cursor] = true
				all = append(all, spot)
				if len(cfg.ChatIDs) > 0 && watchMatches(cfg.Watches, spot.Call) {
					fresh = append(fresh, spot)
				}
			}
		}
		if len(seen) > 20000 {
			seen = map[string]bool{}
		}
		if !primed {
			// Al primo giro (o dopo una pausa) gli spot già presenti non si segnalano.
			primed = true
			continue
		}
		for _, user := range users {
			var mine []publicSpot
			for _, spot := range all {
				if watchMatches(user.Watches, spot.Call) {
					mine = append(mine, spot)
				}
			}
			if _, ok := registeredEmail(root, user.Call); ok && (len(mine) > 0 || user.BatchHours > 0) {
				userDeliver(ctx, cfg.Token, user, mine, now)
			}
		}
		if len(fresh) == 0 {
			continue
		}
		sort.Slice(fresh, func(i, j int) bool { return fresh[i].At < fresh[j].At })
		if !telegramBroadcast(ctx, root, spotAlertText(fresh)) {
			log.Printf("Telegram: allarme spot non inviato")
		}
	}
}

// runUpstreamWatch avvisa appena il ramo mojo di EA3CV ha novità, se il sysop ha acceso l'avviso.
func runUpstreamWatch(ctx context.Context, root string) {
	ticker := time.NewTicker(20 * time.Minute)
	defer ticker.Stop()
	first := time.After(2 * time.Minute)
	for {
		select {
		case <-ctx.Done():
			return
		case <-first:
		case <-ticker.C:
		}
		cfg, err := readTelegramConfig(root)
		if err != nil || !cfg.Enabled || !cfg.NotifyUpstream || cfg.Token == "" || len(cfg.ChatIDs) == 0 {
			continue
		}
		if text, news := telegramUpstream(ctx, root, false); news && text != "" {
			telegramBroadcast(ctx, root, text)
		}
	}
}

// spotAlertText è il messaggio di allarme: al massimo otto spot, in ordine di arrivo.
func spotAlertText(spots []publicSpot) string { return spotAlertTextL(spots, "it") }

func spotAlertTextL(spots []publicSpot, lang string) string {
	sort.Slice(spots, func(i, j int) bool { return spots[i].At < spots[j].At })
	lines := []string{utr(lang, "al.title"), ""}
	for i, spot := range spots {
		if i == 8 {
			lines = append(lines, utr(lang, "al.more", len(spots)-8))
			break
		}
		line := fmt.Sprintf("<b>%s</b> · %.1f kHz (%s) · %s", esc(spot.Call), spot.Frequency, analyticsBand(spot.Frequency), utr(lang, "by", esc(spot.Spotter)))
		if comment := strings.TrimSpace(spot.Comment); comment != "" {
			if len(comment) > 60 {
				comment = comment[:60] + "…"
			}
			line += "\n      <i>" + esc(comment) + "</i>"
		}
		lines = append(lines, line)
	}
	return rich(lines...)
}
