package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Cosa dicono i log del motore su un partner che prova a collegarsi a noi. Il motore scrive una riga per ogni fase del login
// («DXRegia session N incoming CALL IP password-rejected 0»): da lì si capisce se il partner sbaglia la password, non la manda,
// o si presenta con un nominativo diverso da quello registrato.

const (
	diagPasswordRejected = "password-rejected" // arriva fino a noi ma la password è sbagliata
	diagPasswordTimeout  = "password-missing"  // manda il nominativo ma poi non manda la password
	diagWrongCallsign    = "wrong-callsign"    // si presenta con un altro nominativo (per esempio senza l'SSID)
)

const (
	supportLogWindow    = 72 * time.Hour
	supportWrongCallMin = 3 // un solo tentativo con un altro nominativo può essere una persona: servono tentativi ripetuti
)

var supportLogLine = regexp.MustCompile(`^([0-9]{9,12})\^\(connect\) DXRegia session [0-9]+ incoming ([A-Z0-9/-]{2,16}) \S+ (password-rejected|password-timeout) [0-9]+$`)

type supportLogFinding struct {
	Rejected, Missing         int
	LastRejected, LastMissing int64
	OtherCall                 string // nominativo usato al posto di quello registrato
	OtherCount                int
	OtherLast                 int64
}

// scanSupportLogs legge i log di debug degli ultimi giorni, una riga alla volta, senza tenerli in memoria.
func scanSupportLogs(root string, partners map[string]partner, now time.Time) map[string]*supportLogFinding {
	bases := map[string]string{}
	for call := range partners {
		bases[baseCall(call)] = call
	}
	found := map[string]*supportLogFinding{}
	since := now.Add(-supportLogWindow).Unix()
	for day := now.UTC().Add(-supportLogWindow); !day.After(now.UTC().Add(24 * time.Hour)); day = day.Add(24 * time.Hour) {
		path := filepath.Join(root, "local_data", "debug", fmt.Sprintf("%04d", day.Year()), fmt.Sprintf("%03d.dat", day.YearDay()))
		file, err := os.Open(path)
		if err != nil {
			continue
		}
		reader := bufio.NewReaderSize(file, 256<<10)
		for {
			line, err := reader.ReadString('\n')
			if strings.Contains(line, "DXRegia session") && strings.Contains(line, " incoming ") {
				if m := supportLogLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
					at, _ := strconv.ParseInt(m[1], 10, 64)
					if at >= since {
						noteSupportLog(found, partners, bases, m[2], m[3], at)
					}
				}
			}
			if err != nil {
				break
			}
		}
		file.Close()
	}
	return found
}

func noteSupportLog(found map[string]*supportLogFinding, partners map[string]partner, bases map[string]string, call, stage string, at int64) {
	owner := call
	if _, ok := partners[call]; !ok {
		registered, ok := bases[baseCall(call)]
		if !ok {
			return
		}
		owner = registered
	}
	finding := found[owner]
	if finding == nil {
		finding = &supportLogFinding{}
		found[owner] = finding
	}
	if call != owner {
		finding.OtherCall, finding.OtherCount, finding.OtherLast = call, finding.OtherCount+1, max(finding.OtherLast, at)
		return
	}
	if stage == "password-rejected" {
		finding.Rejected, finding.LastRejected = finding.Rejected+1, max(finding.LastRejected, at)
	} else {
		finding.Missing, finding.LastMissing = finding.Missing+1, max(finding.LastMissing, at)
	}
}

// lastConnectedAt è l'ultima volta che il partner è risultato collegato (0 se mai).
func lastConnectedAt(events []healthEvent, call string) int64 {
	var last int64
	for _, event := range events {
		if event.Call == call && event.Kind == 1 && event.At > last {
			last = event.At
		}
	}
	return last
}

// diagnoseFromLogs dà una causa solo se i log la mostrano e il partner non si è collegato dopo l'ultimo errore: se poi ha
// sistemato e si è collegato, quell'errore è storia. Altrimenti restituisce una stringa vuota.
func diagnoseFromLogs(finding *supportLogFinding, connectedAt int64) partnerDiagnosis {
	if finding == nil {
		return partnerDiagnosis{}
	}
	switch {
	case finding.LastRejected > connectedAt && finding.LastRejected >= finding.LastMissing:
		return partnerDiagnosis{Code: diagPasswordRejected, Detail: fmt.Sprintf("%d", finding.Rejected)}
	case finding.LastMissing > connectedAt:
		return partnerDiagnosis{Code: diagPasswordTimeout, Detail: fmt.Sprintf("%d", finding.Missing)}
	case finding.OtherCount >= supportWrongCallMin && finding.OtherLast > connectedAt:
		return partnerDiagnosis{Code: diagWrongCallsign, Detail: finding.OtherCall}
	}
	return partnerDiagnosis{}
}
