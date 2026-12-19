package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeEngineLog scrive nel log di debug del motore le righe di fase del login: «DXRegia session N incoming CALL IP fase 0».
func writeEngineLog(t *testing.T, root string, lines map[time.Time][3]string) {
	t.Helper()
	perFile := map[string]*strings.Builder{}
	n := 100
	for at, l := range lines {
		path := filepath.Join(root, "local_data", "debug", fmt.Sprintf("%04d", at.UTC().Year()), fmt.Sprintf("%03d.dat", at.UTC().YearDay()))
		if perFile[path] == nil {
			perFile[path] = &strings.Builder{}
		}
		n++
		fmt.Fprintf(perFile[path], "%d^(connect) DXRegia session %d incoming %s %s %s 0\n", at.Unix(), n, l[0], l[1], l[2])
	}
	for path, body := range perFile {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func runRobotWithLogs(t *testing.T, lines func(now time.Time) map[time.Time][3]string) (sent []string, finding supportFinding) {
	t.Helper()
	now := time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC)
	root, partners, probe := supportScenario(t, now)
	writeEngineLog(t, root, lines(now))
	send := func(call, kind, to string, c mailContent) error {
		sent = append(sent, c.Subject+"\n"+c.Text)
		return nil
	}
	runSupportRobot(context.Background(), root, probe, partners, presence{PartnerConnect: true}, now, send)
	return sent, readSupportRobotState(root).Findings["IZ0AWG-6"]
}

func TestSupportRobotReadsRejectedPasswordFromTheEngineLog(t *testing.T) {
	// Il nome passa da Cloudflare (la prova di rete direbbe «proxy»), ma i log mostrano che il partner arriva fino a noi e sbaglia la password.
	sent, finding := runRobotWithLogs(t, func(now time.Time) map[time.Time][3]string {
		return map[time.Time][3]string{
			now.Add(-3 * time.Hour):  {"IZ0AWG-6", "87.1.2.3", "password-rejected"},
			now.Add(-2 * time.Hour):  {"IZ0AWG-6", "87.1.2.3", "password-rejected"},
			now.Add(-30 * time.Hour): {"IZ0AWG-6", "87.1.2.3", "password-timeout"}, // vecchio: prima dell'ultimo collegamento
			now.Add(-time.Hour):      {"R9ZZZ-1", "5.5.5.5", "password-rejected"},  // nodo non registrato: ignorato
		}
	})
	if finding.Code != diagPasswordRejected || finding.Detail != "2" {
		t.Fatalf("diagnosi: %+v", finding)
	}
	if len(sent) != 1 || !strings.Contains(sent[0], "Passwort") || !strings.Contains(sent[0], "IU3WJQ-7") || strings.Contains(sent[0], "Cloudflare") {
		t.Fatalf("email: %q", sent)
	}
}

func TestSupportRobotIgnoresLogErrorsOlderThanTheLastConnection(t *testing.T) {
	// Ha sbagliato la password ieri, poi ha sistemato e si è collegato (-20h): l'errore è storia, resta la prova di rete.
	_, finding := runRobotWithLogs(t, func(now time.Time) map[time.Time][3]string {
		return map[time.Time][3]string{now.Add(-30 * time.Hour): {"IZ0AWG-6", "87.1.2.3", "password-rejected"}}
	})
	if finding.Code != diagCDN {
		t.Fatalf("doveva restare la prova di rete: %+v", finding)
	}
}

func TestSupportRobotCatchesAWrongCallsignOnlyWhenRepeated(t *testing.T) {
	// Si presenta come IZ0AWG (senza SSID): una volta sola può essere una persona, tre volte è lo script.
	once, finding := runRobotWithLogs(t, func(now time.Time) map[time.Time][3]string {
		return map[time.Time][3]string{now.Add(-2 * time.Hour): {"IZ0AWG", "87.1.2.3", "password-rejected"}}
	})
	if finding.Code == diagWrongCallsign {
		t.Fatalf("un solo tentativo non basta: %+v", finding)
	}
	_ = once
	sent, finding := runRobotWithLogs(t, func(now time.Time) map[time.Time][3]string {
		return map[time.Time][3]string{
			now.Add(-4 * time.Hour): {"IZ0AWG", "87.1.2.3", "password-rejected"},
			now.Add(-3 * time.Hour): {"IZ0AWG", "87.1.2.3", "password-rejected"},
			now.Add(-2 * time.Hour): {"IZ0AWG", "87.1.2.3", "password-timeout"},
		}
	})
	if finding.Code != diagWrongCallsign || finding.Detail != "IZ0AWG" {
		t.Fatalf("diagnosi: %+v", finding)
	}
	if len(sent) != 1 || !strings.Contains(sent[0], "IZ0AWG,") && !strings.Contains(sent[0], "IZ0AWG ") {
		t.Fatalf("email: %q", sent)
	}
}

func TestSupportLogsWithoutDebugFolderChangeNothing(t *testing.T) {
	now := time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC)
	if found := scanSupportLogs(t.TempDir(), map[string]partner{"IZ0AWG-6": {}}, now); len(found) != 0 {
		t.Fatalf("senza log non c'è nulla da trovare: %+v", found)
	}
	if got := diagnoseFromLogs(nil, 0); got.Code != "" {
		t.Fatalf("senza dati nessuna diagnosi: %+v", got)
	}
}
