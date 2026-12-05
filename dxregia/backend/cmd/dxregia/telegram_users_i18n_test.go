package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

var (
	placeholderPattern = regexp.MustCompile(`%(?:\[\d+\])?[-+# 0-9.]*[a-zA-Z]`)
	indexPattern       = regexp.MustCompile(`\[\d+\]`)
	tagPattern         = regexp.MustCompile(`</?[a-z]+>`)
)

func sortedMatches(pattern *regexp.Regexp, text string, strip bool) string {
	found := pattern.FindAllString(text, -1)
	for i := range found {
		if strip {
			found[i] = indexPattern.ReplaceAllString(found[i], "")
		}
	}
	sort.Strings(found)
	return strings.Join(found, " ")
}

func TestUserTextsCompleteAndConsistent(t *testing.T) {
	for key, row := range userTexts {
		for i, text := range row {
			if strings.TrimSpace(text) == "" {
				t.Errorf("%s: manca la lingua %s", key, userLangs[i])
			}
		}
		wantVerbs := sortedMatches(placeholderPattern, row[0], true)
		wantTags := sortedMatches(tagPattern, row[0], false)
		for i := 1; i < len(row); i++ {
			if got := sortedMatches(placeholderPattern, row[i], true); got != wantVerbs {
				t.Errorf("%s/%s: segnaposto %q invece di %q", key, userLangs[i], got, wantVerbs)
			}
			if got := sortedMatches(tagPattern, row[i], false); got != wantTags {
				t.Errorf("%s/%s: tag %q invece di %q", key, userLangs[i], got, wantTags)
			}
		}
	}
}

func TestUserCommandKeysExist(t *testing.T) {
	for _, info := range userCommandList {
		row, ok := userTexts["cmd."+info.Name]
		if !ok {
			t.Errorf("manca la descrizione di /%s", info.Name)
			continue
		}
		if row[0] != info.Description {
			t.Errorf("/%s: il pannello dice %q, il catalogo %q", info.Name, info.Description, row[0])
		}
		if _, ok := userTexts["grp."+info.Group]; !ok {
			t.Errorf("manca il gruppo %s", info.Group)
		}
	}
	for _, kind := range digestOrder {
		if _, ok := userTexts["dk."+kind]; !ok {
			t.Errorf("manca il contenuto del rapporto %s", kind)
		}
	}
}

func TestNormUserLang(t *testing.T) {
	cases := map[string]string{"pt-BR": "pt", "zh_Hans": "zh", "EN": "en", "ja": "ja", "sv": "", "": "", "nl-BE": "nl"}
	for in, want := range cases {
		if got := normUserLang(in); got != want {
			t.Errorf("%q: %q invece di %q", in, got, want)
		}
	}
}

func TestUserLanguageFlow(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	regs := `{"IU3XYZ":{"Call":"IU3XYZ","Email":"a@example.org","Status":"Registrato"}}`
	if err := os.WriteFile(filepath.Join(root, ".dxregia-registrations.json"), []byte(regs), 0o600); err != nil {
		t.Fatal(err)
	}
	const chat = int64(4242)
	// Prima del collegamento la lingua viene da Telegram.
	if got := telegramUserAnswer(root, chat, "/start", "de-AT"); !strings.Contains(got, "Rufzeichen") {
		t.Fatalf("guida in tedesco: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/start", "sv"); !strings.Contains(got, "nominativo") {
		t.Fatalf("lingua sconosciuta: italiano: %q", got)
	}
	userState.Lock()
	userState.pending[chat] = pendingLink{Call: "IU3XYZ", Digest: codeDigest(chat, "123456"), Expires: time.Now().Add(time.Minute), Lang: "fr"}
	userState.Unlock()
	if got := telegramUserAnswer(root, chat, "/codice 123456", "fr"); !strings.Contains(got, "Discussion liée") {
		t.Fatalf("collegamento in francese: %q", got)
	}
	if users := readTelegramUsers(root); len(users) != 1 || users[0].Lang != "fr" {
		t.Fatalf("la lingua va fissata nell'utente: %+v", users)
	}
	// Dopo il collegamento vale la lingua salvata, non quella dell'update.
	if got := telegramUserAnswer(root, chat, "/allarmi", "ja"); !strings.Contains(got, "Vous ne suivez") {
		t.Fatalf("lingua salvata: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/lang", "fr"); !strings.Contains(got, "Français") || !strings.Contains(got, "nl") {
		t.Fatalf("elenco lingue: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/lang xx", "fr"); !strings.Contains(got, "non reconnue") {
		t.Fatalf("lingua errata: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/lang es", "fr"); !strings.Contains(got, "Idioma establecido") {
		t.Fatalf("cambio lingua: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/impostazioni", ""); !strings.Contains(got, "Tus ajustes") {
		t.Fatalf("impostazioni in spagnolo: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/bande all", ""); !strings.Contains(got, "todas las bandas") {
		t.Fatalf("parola «all»: %q", got)
	}
	if got := telegramUserAnswer(root, chat, "/avvisi ahora", ""); !strings.Contains(got, "al instante") {
		t.Fatalf("parola «ahora»: %q", got)
	}
	help := telegramUserHelpFor(telegramConfig{}, "ru")
	if !strings.Contains(help, "/lang") || !strings.Contains(help, "Команды") {
		t.Fatalf("elenco comandi in russo: %q", help)
	}
	// Il sysop continua a vedere l'italiano.
	if got := spotAlertText([]publicSpot{{Call: "K1ABC", Frequency: 14074, Spotter: "IU3WJQ", At: 1}}); !strings.Contains(got, "Allarme spot") || !strings.Contains(got, "da IU3WJQ") {
		t.Fatalf("testo del sysop: %q", got)
	}
}

func TestUserLegacyLinkGetsLanguage(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	regs := `{"IU3XYZ":{"Call":"IU3XYZ","Email":"a@example.org","Status":"Registrato"}}`
	if err := os.WriteFile(filepath.Join(root, ".dxregia-registrations.json"), []byte(regs), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeTelegramUsers(root, []telegramUser{{Call: "IU3XYZ", Chat: 9}}); err != nil {
		t.Fatal(err)
	}
	if got := telegramUserAnswer(root, 9, "/allarmi", "pt-BR"); !strings.Contains(got, "Não segue") {
		t.Fatalf("utente senza lingua: %q", got)
	}
	if users := readTelegramUsers(root); users[0].Lang != "pt" {
		t.Fatalf("lingua non fissata: %+v", users)
	}
}

var oldItalianCommands = []string{"collega", "codice", "allarme", "allarmi", "rimuovi", "bande", "avvisi", "silenzio", "rapporto", "oggi", "ultimi", "impostazioni", "scollega", "statistiche", "propagazione", "spedizioni", "aiuto", "lingua"}

func TestCommandNamesEnglishWithItalianAliases(t *testing.T) {
	for _, old := range oldItalianCommands {
		en, ok := userCmdEnglish[old]
		if !ok || en == old {
			t.Errorf("/%s non ha un nome inglese", old)
			continue
		}
		if userCmdInternal(old) != old || userCmdInternal(en) != old {
			t.Errorf("/%s e /%s devono arrivare allo stesso comando", old, en)
		}
	}
	for _, kind := range digestOrder {
		if digestKindInternal(kind) != kind || digestKindInternal(digestKindEnglish[kind]) != kind {
			t.Errorf("contenuto %s senza alias", kind)
		}
	}
}

func TestUserMenuHasOnlyEnglishNames(t *testing.T) {
	old := map[string]bool{}
	for _, name := range oldItalianCommands {
		old[name] = true
	}
	for _, lang := range userLangs {
		for _, item := range userMenu(telegramConfig{}, lang) {
			if old[item[0]] {
				t.Errorf("%s: il menu contiene il nome italiano /%s", lang, item[0])
			}
		}
		if got := len(userMenu(telegramConfig{}, lang)); got != len(userCommandList)+2 {
			t.Errorf("%s: %d voci", lang, got)
		}
	}
}

func TestCatalogMentionsNoItalianCommandNames(t *testing.T) {
	pattern := regexp.MustCompile(`/(` + strings.Join(oldItalianCommands, "|") + `)`)
	for key, row := range userTexts {
		for i, text := range row {
			if m := pattern.FindString(text); m != "" {
				t.Errorf("%s/%s cita %s", key, userLangs[i], m)
			}
		}
	}
	if m := pattern.FindString(telegramUserHelpFor(telegramConfig{}, "it")); m != "" {
		t.Errorf("l'aiuto cita %s", m)
	}
}

func TestEnglishAndItalianCommandsBothWork(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".dxregia-registrations.json"), []byte(`{"IU3XYZ":{"Call":"IU3XYZ","Email":"a@example.org","Status":"Registrato"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeTelegramUsers(root, []telegramUser{{Call: "IU3XYZ", Chat: 5, Lang: "en"}}); err != nil {
		t.Fatal(err)
	}
	ask := func(text string) string { return telegramUserAnswer(root, 5, text, "en") }
	if got := ask("/alert K1*"); !strings.Contains(got, "K1*") {
		t.Fatal(got)
	}
	if got := ask("/allarmi"); !strings.Contains(got, "K1*") {
		t.Fatal(got)
	}
	if got := ask("/alerts"); !strings.Contains(got, "K1*") {
		t.Fatal(got)
	}
	if got := ask("/remove K1*"); !strings.Contains(got, "removed") {
		t.Fatal(got)
	}
	if got := ask("/notify now"); !strings.Contains(got, "right away") {
		t.Fatal(got)
	}
	if got := ask("/avvisi 3h"); !strings.Contains(got, "3 h") {
		t.Fatal(got)
	}
	if got := ask("/bands all"); !strings.Contains(got, "all bands") {
		t.Fatal(got)
	}
	if got := ask("/bande tutte"); !strings.Contains(got, "all bands") {
		t.Fatal(got)
	}
	if got := ask("/report 08:00 alerts propagation expeditions stats"); !strings.Contains(got, "alerts, propagation, expeditions, stats") {
		t.Fatal(got)
	}
	if users := readTelegramUsers(root); len(users[0].DigestKinds) != 4 || users[0].DigestKinds[0] != "allarmi" {
		t.Fatalf("i contenuti si salvano con il nome interno: %+v", users[0].DigestKinds)
	}
	if got := ask("/rapporto 09:00 allarmi spedizioni"); !strings.Contains(got, "alerts, expeditions") {
		t.Fatal(got)
	}
	if got := ask("/quiet 23-7"); !strings.Contains(got, "23") {
		t.Fatal(got)
	}
	if got := ask("/silenzio off"); !strings.Contains(got, "removed") {
		t.Fatal(got)
	}
	if got := ask("/settings"); !strings.Contains(got, "Your settings") || !strings.Contains(got, "/bands") {
		t.Fatal(got)
	}
	if got := ask("/help"); !strings.Contains(got, "/expeditions") {
		t.Fatal(got)
	}
	if got := ask("/unlink"); !strings.Contains(got, "unlinked") {
		t.Fatal(got)
	}
	if got := telegramUserAnswer(root, 5, "/link", "en"); !strings.Contains(got, "/link IU3XYZ") {
		t.Fatalf("senza callsign: %q", got)
	}
}
