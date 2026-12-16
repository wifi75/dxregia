package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateReports(t *testing.T) {
	good := []telegramReport{{Kind: "novita", Enabled: true, Time: "08:30", Days: []int{1, 5}}}
	if err := validateReports(good); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string][]telegramReport{
		"tipo":      {{Kind: "shell", Time: "08:30"}},
		"ora":       {{Kind: "stato", Time: "25:00"}},
		"giorno":    {{Kind: "stato", Time: "08:30", Days: []int{7}}},
		"duplicato": {{Kind: "stato", Time: "08:30"}, {Kind: "stato", Time: "09:30"}},
	} {
		if validateReports(bad) == nil {
			t.Errorf("%s: accettato", name)
		}
	}
}

func TestReportDueOn(t *testing.T) {
	monday := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	report := telegramReport{Kind: "stato", Enabled: true, Time: "08:30", Days: []int{1}}
	if !report.dueOn(monday) {
		t.Error("lunedì alle 09:00 doveva essere dovuto")
	}
	if report.dueOn(monday.Add(-time.Hour)) {
		t.Error("prima dell'ora scelta non doveva partire")
	}
	if report.dueOn(monday.AddDate(0, 0, 1)) {
		t.Error("martedì non è un giorno scelto")
	}
	report.Enabled = false
	if report.dueOn(monday) {
		t.Error("un rapporto spento non parte")
	}
}

func TestTelegramSpotCommand(t *testing.T) {
	root := t.TempDir()
	now := time.Now().UTC()
	path := spotArchivePaths(root, now)[0]
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	line := fmt.Sprintf("14074.0^IU3WJQ^%d^CQ test^K1ABC^291^^^^^\n", now.Add(-time.Minute).Unix())
	if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := telegramSpotsOf(root, "iu3wjq", now); !strings.Contains(got, "K1ABC") || !strings.Contains(got, "14074.0") {
		t.Fatalf("risposta: %q", got)
	}
	if got := telegramSpotsOf(root, "XX1XX", now); !strings.Contains(got, "Nessuno spot") {
		t.Fatalf("risposta: %q", got)
	}
	if got := telegramSpotsOf(root, "", now); !strings.Contains(got, "/spot ") {
		t.Fatalf("risposta: %q", got)
	}
	if got := telegramSpotStats(root, now); !strings.Contains(got, "Totale: <b>1</b>") {
		t.Fatalf("statistiche: %q", got)
	}
}

func TestTelegramUpstreamNews(t *testing.T) {
	root := t.TempDir()
	body := `[{"sha":"aaaaaaaa11111111","commit":{"message":"Nuova funzione\n\ndettagli","author":{"date":"2026-12-03T10:00:00Z"}}},{"sha":"` + upstreamBaseline + `","commit":{"message":"vecchio","author":{"date":"2026-11-27T10:00:00Z"}}}]`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer server.Close()
	previous := upstreamCommitsURL
	upstreamCommitsURL = server.URL
	previousVersion := upstreamVersionURL
	upstreamVersionURL = server.URL + "/%s"
	defer func() { upstreamCommitsURL, upstreamVersionURL = previous, previousVersion }()
	text, news := telegramUpstream(context.Background(), root, false)
	if !news || !strings.Contains(text, "Nuova funzione") || !strings.Contains(text, "1 novità") {
		t.Fatalf("novità: %v %q", news, text)
	}
	if _, again := telegramUpstream(context.Background(), root, false); again {
		t.Fatal("la stessa novità non va segnalata due volte")
	}
	if text, _ := telegramUpstream(context.Background(), root, true); !strings.Contains(text, "Nuova funzione") {
		t.Fatalf("con il comando la novità va sempre mostrata: %q", text)
	}
	body = `[{"sha":"` + upstreamBaseline + `","commit":{"message":"x","author":{"date":"2026-11-27T10:00:00Z"}}}]`
	if text, news := telegramUpstream(context.Background(), root, false); news || !strings.Contains(text, "essuna novità") {
		t.Fatalf("nessuna novità: %v %q", news, text)
	}
}

func TestReportNeeded(t *testing.T) {
	if partnersNeedAttention([]partnerRow{{Call: "IU3AAA", State: "Attivo"}, {Call: "IU3BBB", State: "Attivo"}}) {
		t.Error("tutti attivi: non serve")
	}
	if !partnersNeedAttention([]partnerRow{{Call: "IU3AAA", State: "Attivo"}, {Call: "IU3BBB", State: "Spento"}}) {
		t.Error("un nodo non attivo: serve")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{"Entries":[{"Call":"3Y0K","Entity":"Bouvet","Dates":"x"}]}`
	if err := os.WriteFile(filepath.Join(root, "local_data", "dxregia-adxo.json"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, needed := telegramReportText(context.Background(), root, "spedizioni"); !needed {
		t.Fatal("spedizione nuova: serve")
	}
	telegramSeenSet(root, "spedizioni", dxpeditionsSignature(root))
	if _, needed := telegramReportText(context.Background(), root, "spedizioni"); needed {
		t.Fatal("già comunicata: non serve")
	}
	if _, needed := telegramReportText(context.Background(), root, "backup"); needed {
		t.Fatal("senza gestore dei backup non serve")
	}
}

func TestTelegramWatches(t *testing.T) {
	if validateWatches([]string{"IU3WJQ", "K1*", "3Y0K"}) != nil {
		t.Fatal("elenco valido rifiutato")
	}
	for _, bad := range [][]string{{"iu3wjq"}, {"IU3 WJQ"}, {"A"}, {"IU3WJQ", "IU3WJQ"}} {
		if validateWatches(bad) == nil {
			t.Errorf("%v accettato", bad)
		}
	}
	if !watchMatches([]string{"K1*", "3Y0K"}, "k1abc") || !watchMatches([]string{"3Y0K"}, "3Y0K") || watchMatches([]string{"K1*"}, "W1AW") {
		t.Fatal("corrispondenze errate")
	}
	root := t.TempDir()
	if got := telegramWatchEdit(root, "allarme", "iu3wjq"); !strings.Contains(got, "IU3WJQ") {
		t.Fatal(got)
	}
	if got := telegramWatchEdit(root, "allarmi", ""); !strings.Contains(got, "IU3WJQ") {
		t.Fatal(got)
	}
	if got := telegramWatchEdit(root, "allarme", "IU3WJQ"); !strings.Contains(got, "già") {
		t.Fatal(got)
	}
	if got := telegramWatchEdit(root, "rimuovi", "IU3WJQ"); !strings.Contains(got, "tolto") {
		t.Fatal(got)
	}
	if got := telegramWatchEdit(root, "allarmi", ""); !strings.Contains(got, "Nessun") {
		t.Fatal(got)
	}
}

func TestTelegramUsersLinkAndWatches(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	regs := `{"IU3XYZ":{"Call":"IU3XYZ","Email":"a@example.org","Status":"Registrato"}}`
	if err := os.WriteFile(filepath.Join(root, ".dxregia-registrations.json"), []byte(regs), 0o600); err != nil {
		t.Fatal(err)
	}
	const chat = int64(777)
	if got := telegramUserAnswer(root, chat, "ciao", "it"); got != "" {
		t.Fatalf("testo senza barra: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/stato", "it"); !strings.Contains(got, "collega") {
		t.Fatalf("chat non collegata: %q", got)
	}
	neutral := telegramUserAnswer(root, chat, "/collega ZZ9ZZZ", "it")
	if !strings.Contains(neutral, "Se il nominativo è registrato") {
		t.Fatalf("risposta neutra: %q", neutral)
	}
	if got := telegramUserAnswer(root, chat, "/codice 123456", "it"); !strings.Contains(got, "Nessun codice") {
		t.Fatalf("codice senza richiesta: %q", got)
	}
	// Collegamento con codice noto.
	userState.Lock()
	userState.pending[chat] = pendingLink{Call: "IU3XYZ", Digest: codeDigest(chat, "123456"), Expires: time.Now().Add(time.Minute)}
	userState.Unlock()
	if got := telegramUserAnswer(root, chat, "/codice 000000", "it"); !strings.Contains(got, "non corretto") {
		t.Fatalf("codice errato: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/codice 123456", "it"); !strings.Contains(got, "collegata") {
		t.Fatalf("collegamento: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/stato", "it"); !strings.Contains(got, "non disponibile") {
		t.Fatalf("un utente non deve usare i comandi del sysop: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/backup", "it"); !strings.Contains(got, "non disponibile") {
		t.Fatalf("backup: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/allarme k1*", "it"); !strings.Contains(got, "K1*") {
		t.Fatalf("allarme: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/allarmi", "it"); !strings.Contains(got, "K1*") {
		t.Fatalf("elenco: %q", got)
	}
	if users := readTelegramUsers(root); len(users) != 1 || len(users[0].Watches) != 1 {
		t.Fatalf("utenti salvati: %+v", users)
	}
	if got := telegramUserAnswer(root, chat, "/rimuovi K1*", "it"); !strings.Contains(got, "tolto") {
		t.Fatalf("rimuovi: %q", got)
	}
	// Registrazione revocata: il collegamento decade.
	if err := os.WriteFile(filepath.Join(root, ".dxregia-registrations.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := telegramUserAnswer(root, chat, "/allarmi", "it"); !strings.Contains(got, "collega") {
		t.Fatalf("collegamento revocato: %q", got)
	}
	if len(readTelegramUsers(root)) != 0 {
		t.Fatal("il collegamento revocato doveva sparire")
	}
}

func TestTelegramUserAlertLimit(t *testing.T) {
	const chat = int64(4242)
	now := time.Now()
	for i := 0; i < userAlertsHour; i++ {
		if !userAlertAllowed(chat, now) {
			t.Fatalf("avviso %d rifiutato troppo presto", i)
		}
	}
	if userAlertAllowed(chat, now) {
		t.Fatal("il limite orario non ha funzionato")
	}
}

func TestTelegramBotName(t *testing.T) {
	for _, ok := range []string{"DXRegia_IU3WJQ_bot", "mio_bot", "DxBot"} {
		if !telegramBotName.MatchString(ok) {
			t.Errorf("%s rifiutato", ok)
		}
	}
	for _, bad := range []string{"", "bot", "1abc_bot", "nome senza bot", "x/../bot", "mio_bot_extra"} {
		if telegramBotName.MatchString(bad) {
			t.Errorf("%q accettato", bad)
		}
	}
}

func TestUserPrefs(t *testing.T) {
	u := telegramUser{QuietOn: true, QuietFrom: 23, QuietTo: 7, Bands: []string{"20m"}}
	at := func(h int) time.Time { return time.Date(2026, 1, 1, h, 0, 0, 0, time.UTC) }
	if !u.quiet(at(23)) || !u.quiet(at(3)) || u.quiet(at(12)) {
		t.Fatal("ore di silenzio")
	}
	if !u.bandOK(14074) || u.bandOK(7074) || !(telegramUser{}).bandOK(7074) {
		t.Fatal("filtro bande")
	}
	cfg := telegramConfig{UserCommands: map[string]userCommandSetting{"spot": {Off: true}}}
	if userCmdOn(cfg, "spot") || !userCmdOn(cfg, "oggi") {
		t.Fatal("comandi spenti")
	}
	if validateUserCommands(map[string]userCommandSetting{"x": {}}) == nil || validateUserCommands(map[string]userCommandSetting{"spot": {Description: "<b>"}}) == nil {
		t.Fatal("validazione")
	}
}
