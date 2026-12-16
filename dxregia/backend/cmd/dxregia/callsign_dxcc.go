package main

import (
	"bufio"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Riconoscimento del paese (codice DXCC) di un nominativo con la tabella completa dei prefissi di DXSpider (prefix_data.pl):
// la sezione %pre lega ogni prefisso (o «=NOMINATIVO» esatto) a un indice, la sezione %prefix_loc lega l'indice al DXCC.
// Serve alle bandiere dei nodi non collegati: il prefisso «principale» di un paese non basta (USA: K, N, W, AA…; Inghilterra: G, M, 2E…).

var (
	prefixToIndex  = regexp.MustCompile(`^\s*'([^']+)'\s*=>\s*'([0-9]+)'`)
	indexToDXCC    = regexp.MustCompile(`^\s*([0-9]+)\s*=>\s*bless\(\s*\{[^}]*\bdxcc\s*=>\s*([0-9]+)`)
	callsignTables sync.Map // percorso → *callsignTable
)

type callsignTable struct {
	loaded   time.Time
	modified time.Time
	byPrefix map[string]int // prefisso o «=NOMINATIVO» → DXCC
}

func loadCallsignTable(path string) *callsignTable {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if cached, ok := callsignTables.Load(path); ok {
		if table := cached.(*callsignTable); table.modified.Equal(info.ModTime()) {
			return table
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	indexes := map[string]int{}
	pending := map[string]string{} // prefisso → indice, finché non si conosce il DXCC dell'indice
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if m := indexToDXCC.FindStringSubmatch(line); m != nil {
			if code, err := strconv.Atoi(m[2]); err == nil {
				indexes[m[1]] = code
			}
			continue
		}
		if m := prefixToIndex.FindStringSubmatch(line); m != nil {
			pending[strings.ToUpper(m[1])] = m[2]
		}
	}
	table := &callsignTable{loaded: time.Now(), modified: info.ModTime(), byPrefix: make(map[string]int, len(pending))}
	for prefix, index := range pending {
		if code, ok := indexes[index]; ok {
			table.byPrefix[prefix] = code
		}
	}
	callsignTables.Store(path, table)
	return table
}

// callsignDXCC dà il DXCC di un nominativo (anche con SSID, per esempio N2WQ-1), o 0 se non lo riconosce.
func callsignDXCC(root, call string) int {
	if root == "" {
		return 0
	}
	table := loadCallsignTable(spotDataPath(root, "prefix_data.pl"))
	if table == nil || len(table.byPrefix) == 0 {
		return 0
	}
	base := strings.ToUpper(strings.SplitN(strings.TrimSpace(call), "-", 2)[0])
	if code, ok := table.byPrefix["="+base]; ok {
		return code
	}
	for length := len(base); length > 0; length-- {
		if code, ok := table.byPrefix[base[:length]]; ok {
			return code
		}
	}
	return 0
}
