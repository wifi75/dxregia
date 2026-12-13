package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// publicIndex aggiunge alla pagina pubblica ciò che serve a chi non esegue JavaScript (motori di ricerca,
// elenchi come dxcluster.info che verificano se l'indirizzo web è davvero un DX Cluster): titolo, descrizione
// e un blocco nascosto con il nome del nodo, l'indirizzo Telnet e gli ultimi spot. Chi usa il portale non lo vede.
func publicIndex(page []byte, root string) []byte {
	var node nodeConfig
	if data, err := os.ReadFile(filepath.Join(root, "local", "dxregia-node.json")); err == nil {
		_ = json.Unmarshal(data, &node)
	}
	if node.Node == "" {
		return page
	}
	esc := html.EscapeString
	telnet := ""
	if node.AdvertisedHost != "" && node.Port > 0 {
		telnet = node.AdvertisedHost + ":" + strconv.Itoa(node.Port)
	}
	var spots []publicSpot
	for _, path := range spotArchivePaths(root, time.Now()) {
		if len(spots) >= 15 {
			break
		}
		if rows, err := recentSpots(path, 15-len(spots)); err == nil {
			spots = append(spots, rows...)
		}
	}
	var block strings.Builder
	block.WriteString(`<section id="cluster-info" hidden><h1>DX Cluster ` + esc(node.Node) + `</h1>`)
	block.WriteString(`<p>DX Cluster node ` + esc(node.Node) + ` running DXSpider (DXRegia). Live DX spots, announcements, WWV and WCY.`)
	if telnet != "" {
		block.WriteString(` Telnet: ` + esc(telnet) + `.`)
	}
	block.WriteString(`</p>`)
	if len(spots) > 0 {
		block.WriteString(`<table><caption>Latest DX spots</caption><thead><tr><th>Spotter</th><th>Frequency kHz</th><th>DX</th><th>Comments</th><th>UTC</th></tr></thead><tbody>`)
		for _, spot := range spots {
			block.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%.1f</td><td>%s</td><td>%s</td><td>%s</td></tr>`,
				esc(spot.Spotter), spot.Frequency, esc(spot.Call), esc(spot.Comment), time.Unix(spot.At, 0).UTC().Format("15:04")))
		}
		block.WriteString(`</tbody></table>`)
	}
	block.WriteString(`</section>`)
	page = bytes.Replace(page, []byte(`<div id="app"></div>`), []byte(`<div id="app"></div>`+block.String()), 1)
	description := `DX Cluster node ` + node.Node + ` (DXSpider, DXRegia): live DX spots`
	if telnet != "" {
		description += `, Telnet ` + telnet
	}
	page = bytes.Replace(page, []byte(`</head>`), []byte(`<meta name="description" content="`+esc(description)+`"></head>`), 1)
	return bytes.Replace(page, []byte(`<title>DXRegia · Stato del nodo</title>`), []byte(`<title>DX Cluster `+esc(node.Node)+` · DXRegia · DX spots</title>`), 1)
}
