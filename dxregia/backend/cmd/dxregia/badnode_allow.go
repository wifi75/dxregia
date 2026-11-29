package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// allowBadNode toglie un nominativo dagli elenchi di blocco dei nodi (quello di base e quello locale), con una copia di
// sicurezza in local_data/badlist-backups (cartella che il motore non legge), e fa rileggere gli elenchi al motore.
// Serve quando il sysop decide di accettare un nodo che si trova in una lista di blocco.
func allowBadNode(root, call string, now time.Time) error {
	call = strings.ToUpper(strings.TrimSpace(call))
	if !callsign.MatchString(call) || len(call) > 12 {
		return fmt.Errorf("nominativo non valido")
	}
	base := strings.SplitN(call, "-", 2)[0]
	dir := filepath.Join(root, "local_data")
	backups := filepath.Join(dir, "badlist-backups")
	for _, name := range []string{"badnode", "badnode.local"} {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		entries := parseBadDX(string(data))
		_, hasCall := entries[call]
		_, hasBase := entries[base]
		if !hasCall && !hasBase {
			continue
		}
		if err := os.MkdirAll(backups, 0700); err != nil {
			return err
		}
		copyName := fmt.Sprintf("%s.dxregia-allow-%s.%d", name, call, now.Unix())
		if err := os.WriteFile(filepath.Join(backups, copyName), data, 0600); err != nil {
			return err
		}
		delete(entries, call)
		delete(entries, base)
		var out string
		if strings.Contains(string(data), "=>") {
			out = renderBadList("badnode", entries)
		} else {
			calls := make([]string, 0, len(entries))
			for c := range entries {
				calls = append(calls, c)
			}
			out = renderBadText(string(data), calls)
		}
		if err := writeNodeFile(path, []byte(out)); err != nil {
			return err
		}
	}
	// Il motore rilegge gli elenchi quando cambia badnode.local: lo si aggiorna sempre.
	local := filepath.Join(dir, "badnode.local")
	if _, err := os.Stat(local); err != nil {
		return os.WriteFile(local, nil, 0640)
	}
	return os.Chtimes(local, now.Add(time.Second), now.Add(time.Second))
}
