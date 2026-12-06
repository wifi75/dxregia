package main

import (
	"fmt"
	"strings"
)

// Email di conferma della registrazione, nella lingua scelta da chi si registra (inglese per le altre).

type registerTexts struct {
	Subject, Title, Intro, Button, Expiry, Ignore string
}

var registerMailTexts = map[string]registerTexts{
	"it": {
		Subject: "Conferma la registrazione su {node}", Title: "Conferma la tua registrazione",
		Intro:  "Questa è una email di conferma della registrazione. Hai chiesto di registrare l’indicativo {call} per inviare spot sul cluster. Conferma che l’indirizzo è tuo cliccando il pulsante: finché non confermi non viene registrato nulla. Subito dopo il clic riceverai una seconda email con i dati di collegamento e la password, scelta dal sistema.",
		Button: "Conferma la registrazione", Expiry: "Il link vale 24 ore e si usa una sola volta.",
		Ignore: "Se non sei stato tu, ignora questo messaggio: senza la conferma non viene registrato nulla.",
	},
	"en": {
		Subject: "Confirm your registration on {node}", Title: "Confirm your registration",
		Intro:  "This is a registration confirmation email. You asked to register the callsign {call} so you can send spots on the cluster. Confirm the address is yours by clicking the button: nothing is registered until you do. Right after the click you will receive a second email with your connection details and the password, chosen by the system.",
		Button: "Confirm registration", Expiry: "The link is valid for 24 hours and works once.",
		Ignore: "If it was not you, ignore this message: nothing is registered without the confirmation.",
	},
	"es": {
		Subject: "Confirma tu registro en {node}", Title: "Confirma tu registro",
		Intro:  "Este es un correo de confirmación de registro. Has pedido registrar el indicativo {call} para enviar spots en el clúster. Confirma que la dirección es tuya pulsando el botón: hasta que confirmes no se registra nada. Justo después recibirás un segundo correo con los datos de conexión y la contraseña, elegida por el sistema.",
		Button: "Confirmar el registro", Expiry: "El enlace vale 24 horas y se usa una sola vez.",
		Ignore: "Si no has sido tú, ignora este mensaje: sin la confirmación no se registra nada.",
	},
	"de": {
		Subject: "Bestätige deine Registrierung auf {node}", Title: "Bestätige deine Registrierung",
		Intro:  "Dies ist eine E-Mail zur Bestätigung der Registrierung. Du hast darum gebeten, das Rufzeichen {call} zu registrieren, um Spots im Cluster zu senden. Bestätige mit einem Klick auf den Button, dass die Adresse dir gehört: Bis dahin wird nichts registriert. Direkt danach erhältst du eine zweite E-Mail mit den Verbindungsdaten und dem vom System gewählten Passwort.",
		Button: "Registrierung bestätigen", Expiry: "Der Link gilt 24 Stunden und nur einmal.",
		Ignore: "Wenn du das nicht warst, ignoriere diese Nachricht: Ohne Bestätigung wird nichts registriert.",
	},
	"fr": {
		Subject: "Confirmez votre inscription sur {node}", Title: "Confirmez votre inscription",
		Intro:  "Ceci est un e-mail de confirmation d’inscription. Vous avez demandé d’enregistrer l’indicatif {call} pour envoyer des spots sur le cluster. Confirmez que l’adresse est la vôtre en cliquant sur le bouton : tant que vous ne confirmez pas, rien n’est enregistré. Juste après, vous recevrez un second e-mail avec vos données de connexion et le mot de passe choisi par le système.",
		Button: "Confirmer l’inscription", Expiry: "Le lien est valable 24 heures et ne sert qu’une fois.",
		Ignore: "Si ce n’était pas vous, ignorez ce message : sans confirmation, rien n’est enregistré.",
	},
	"pt": {
		Subject: "Confirme o seu registo em {node}", Title: "Confirme o seu registo",
		Intro:  "Este é um email de confirmação de registo. Pediu para registar o indicativo {call} para enviar spots no cluster. Confirme que o endereço é seu clicando no botão: enquanto não confirmar, nada é registado. Logo a seguir receberá um segundo email com os dados de ligação e a palavra-passe, escolhida pelo sistema.",
		Button: "Confirmar o registo", Expiry: "A ligação vale 24 horas e só pode ser usada uma vez.",
		Ignore: "Se não foi você, ignore esta mensagem: sem a confirmação nada é registado.",
	},
}

func mailRegistrationConfirm(lang, call, node, link string) mailContent {
	texts, ok := registerMailTexts[normalizeLang(lang)]
	if !ok {
		texts = registerMailTexts["en"]
	}
	s := textsFor(lang)
	v := mailValues(call, node, call, "", 0)
	return renderMail(fill(texts.Subject, v), mailBlocks{
		Preheader: fill(texts.Title, v), Title: texts.Title, Hello: fill(s.Hello, v), Intro: fill(texts.Intro, v),
		ButtonLabel: texts.Button, ButtonURL: link, Notice: texts.Expiry + " " + texts.Ignore,
		Tone: "info", Lang: lang, Footer: s.Footer, Auto: fill(s.AutoNote, v),
	})
}

// Email con i dati di collegamento, spedita dopo la conferma: il sistema ha già registrato il nominativo e scelto la password.
type credentialTexts struct {
	Subject, Title, Intro, DataTitle, LServer, LPort, LLogin, LPassword                  string
	StepsTitle, Step1, Step2, ScriptTitle, ScriptNote, Expiry, Secret, Other string
}

var credentialMailTexts = map[string]credentialTexts{
	"it": {
		Subject: "I tuoi dati di collegamento a {node}", Title: "Sei registrato",
		Intro:     "{node} è un cluster DX che accetta le registrazioni in automatico: non devi aspettare il sysop. Il nominativo {call} è già abilitato e la password è stata scelta dal sistema.",
		DataTitle: "Dati di collegamento", LServer: "Server", LPort: "Porta", LLogin: "Accesso (nominativo)", LPassword: "Password",
		StepsTitle: "Come collegarti", Step1: "Nel tuo logger o con un programma Telnet aggiungi il server e la porta qui sopra.", Step2: "All’accesso scrivi il nominativo e, quando richiesta, la password.",
		ScriptTitle: "Per chi usa DXSpider (sysop di un nodo)", ScriptNote: "Salvalo nella cartella /spider/connect del tuo nodo, con il nome in minuscolo del nodo che ti accoglie ({file}); poi dalla console scrivi: connect {file}.",
		Expiry: "Collegati entro {days} giorni: le registrazioni mai usate vengono eliminate in automatico. Dopo il primo collegamento la registrazione resta attiva e non viene tolta, nemmeno se hai problemi di collegamento.",
		Secret: "Conserva questa email: la password è personale, non condividerla.",
		Other: "Nel tuo {cluster} aggiungi un collegamento Telnet verso il server e la porta qui sopra, con il tuo nominativo come accesso e la password; poi collegati.",
	},
	"en": {
		Subject: "Your connection details for {node}", Title: "You are registered",
		Intro:     "{node} is a DX cluster that accepts registrations automatically: you do not have to wait for the sysop. The callsign {call} is already enabled and the password was chosen by the system.",
		DataTitle: "Connection details", LServer: "Server", LPort: "Port", LLogin: "Login (callsign)", LPassword: "Password",
		StepsTitle: "How to connect", Step1: "In your logger or a Telnet program, add the server and port above.", Step2: "At the login prompt type your callsign and, when asked, the password.",
		ScriptTitle: "For DXSpider users (node sysops)", ScriptNote: "Save it in your node's /spider/connect folder, named in lowercase after the node that hosts you ({file}); then from the console type: connect {file}.",
		Expiry: "Connect within {days} days: registrations that are never used are removed automatically. After your first connection the registration stays active and is never removed, even if you have connection problems.",
		Secret: "Keep this email: the password is personal, do not share it.",
		Other: "In your {cluster}, add a Telnet link to the server and port above, with your callsign as login and the password, then connect.",
	},
	"es": {
		Subject: "Tus datos de conexión a {node}", Title: "Ya estás registrado",
		Intro:     "{node} es un clúster DX que acepta los registros automáticamente: no tienes que esperar al sysop. El indicativo {call} ya está habilitado y la contraseña la ha elegido el sistema.",
		DataTitle: "Datos de conexión", LServer: "Servidor", LPort: "Puerto", LLogin: "Acceso (indicativo)", LPassword: "Contraseña",
		StepsTitle: "Cómo conectarte", Step1: "En tu programa o con un cliente Telnet añade el servidor y el puerto de arriba.", Step2: "Al iniciar escribe tu indicativo y, cuando lo pida, la contraseña.",
		ScriptTitle: "Para usuarios de DXSpider (sysops de un nodo)", ScriptNote: "Guárdalo en la carpeta /spider/connect de tu nodo, con el nombre en minúsculas del nodo que te recibe ({file}); luego en la consola escribe: connect {file}.",
		Expiry: "Conéctate en {days} días: los registros que nunca se usan se eliminan automáticamente. Tras la primera conexión el registro sigue activo y no se elimina, aunque tengas problemas de conexión.",
		Secret: "Guarda este correo: la contraseña es personal, no la compartas.",
		Other: "En tu {cluster} añade un enlace Telnet al servidor y puerto de arriba, con tu indicativo como acceso y la contraseña; luego conéctate.",
	},
	"de": {
		Subject: "Deine Verbindungsdaten für {node}", Title: "Du bist registriert",
		Intro:     "{node} ist ein DX-Cluster, der Registrierungen automatisch annimmt: Du musst nicht auf den Sysop warten. Das Rufzeichen {call} ist bereits freigeschaltet, das Passwort hat das System gewählt.",
		DataTitle: "Verbindungsdaten", LServer: "Server", LPort: "Port", LLogin: "Login (Rufzeichen)", LPassword: "Passwort",
		StepsTitle: "So verbindest du dich", Step1: "Füge in deinem Logbuchprogramm oder Telnet-Client den Server und den Port von oben hinzu.", Step2: "Gib beim Login dein Rufzeichen und, wenn gefragt, das Passwort ein.",
		ScriptTitle: "Für DXSpider-Nutzer (Node-Sysops)", ScriptNote: "Speichere es im Ordner /spider/connect deines Nodes, kleingeschrieben nach dem aufnehmenden Node benannt ({file}); gib dann in der Konsole ein: connect {file}.",
		Expiry: "Verbinde dich innerhalb von {days} Tagen: Nie genutzte Registrierungen werden automatisch gelöscht. Nach der ersten Verbindung bleibt die Registrierung aktiv und wird nie entfernt, auch nicht bei Verbindungsproblemen.",
		Secret: "Bewahre diese E-Mail auf: Das Passwort ist persönlich, gib es nicht weiter.",
		Other: "Füge in deinem {cluster} eine Telnet-Verbindung zu Server und Port von oben hinzu, mit deinem Rufzeichen als Login und dem Passwort, und verbinde dich.",
	},
	"fr": {
		Subject: "Vos données de connexion à {node}", Title: "Vous êtes inscrit",
		Intro:     "{node} est un cluster DX qui accepte les inscriptions automatiquement : inutile d’attendre le sysop. L’indicatif {call} est déjà activé et le mot de passe a été choisi par le système.",
		DataTitle: "Données de connexion", LServer: "Serveur", LPort: "Port", LLogin: "Identifiant (indicatif)", LPassword: "Mot de passe",
		StepsTitle: "Comment vous connecter", Step1: "Dans votre logiciel ou un client Telnet, ajoutez le serveur et le port ci-dessus.", Step2: "À la connexion, saisissez votre indicatif puis, quand il est demandé, le mot de passe.",
		ScriptTitle: "Pour les utilisateurs de DXSpider (sysops de nœud)", ScriptNote: "Enregistrez-le dans le dossier /spider/connect de votre nœud, nommé en minuscules d’après le nœud qui vous accueille ({file}) ; puis, dans la console, tapez : connect {file}.",
		Expiry: "Connectez-vous dans les {days} jours : les inscriptions jamais utilisées sont supprimées automatiquement. Après la première connexion, l’inscription reste active et n’est jamais supprimée, même en cas de problème de connexion.",
		Secret: "Conservez cet e-mail : le mot de passe est personnel, ne le partagez pas.",
		Other: "Dans votre {cluster}, ajoutez une liaison Telnet vers le serveur et le port ci-dessus, avec votre indicatif comme identifiant et le mot de passe, puis connectez-vous.",
	},
	"pt": {
		Subject: "Os seus dados de ligação a {node}", Title: "Está registado",
		Intro:     "{node} é um cluster DX que aceita os registos automaticamente: não precisa de esperar pelo sysop. O indicativo {call} já está ativo e a palavra-passe foi escolhida pelo sistema.",
		DataTitle: "Dados de ligação", LServer: "Servidor", LPort: "Porta", LLogin: "Acesso (indicativo)", LPassword: "Palavra-passe",
		StepsTitle: "Como se ligar", Step1: "No seu logger ou num cliente Telnet adicione o servidor e a porta acima.", Step2: "No acesso escreva o indicativo e, quando pedida, a palavra-passe.",
		ScriptTitle: "Para utilizadores de DXSpider (sysops de um nó)", ScriptNote: "Guarde-o na pasta /spider/connect do seu nó, com o nome em minúsculas do nó que o recebe ({file}); depois na consola escreva: connect {file}.",
		Expiry: "Ligue-se em {days} dias: os registos nunca usados são eliminados automaticamente. Depois da primeira ligação o registo fica ativo e nunca é removido, mesmo com problemas de ligação.",
		Secret: "Guarde este email: a palavra-passe é pessoal, não a partilhe.",
		Other: "No seu {cluster} adicione uma ligação Telnet ao servidor e porta acima, com o indicativo como acesso e a palavra-passe; depois ligue-se.",
	},
}

// Formato dalla documentazione di DXSpider (wiki.dxcluster.org, «Create a secure connection between nodes»): il file si chiama come il nodo remoto, in minuscolo, e la riga client indica quel nodo.
func replaceDays(text string, days int) string { return strings.ReplaceAll(text, "{days}", fmt.Sprint(days)) }

func connectScript(host string, port int, call, password, node string) string {
	return "timeout 15\nconnect telnet " + host + " " + fmt.Sprint(port) + "\n'ogin: ' '" + call + "'\n'assword:' '" + password + "'\nclient " + node + " telnet"
}

func mailRegistrationCredentials(lang, call, node, host string, port int, password, portal string, days int, cluster string) mailContent {
	texts, ok := credentialMailTexts[normalizeLang(lang)]
	if !ok {
		texts = credentialMailTexts["en"]
	}
	s := textsFor(lang)
	v := mailValues(call, node, call, host, port)
	if host == "" {
		host = portal
	}
	blocks := mailBlocks{
		Preheader: fill(texts.Title, v), Title: texts.Title, Hello: fill(s.Hello, v), Intro: fill(texts.Intro, v),
		DataTitle:  texts.DataTitle,
		Rows:       []mailRow{{texts.LServer, host, false}, {texts.LPort, fmt.Sprint(port), false}, {texts.LLogin, call, false}, {texts.LPassword, password, true}},
		StepsTitle: texts.StepsTitle, Steps: []string{texts.Step1, texts.Step2},
		Notice: expiryNotice(texts, days),
		Tone:   "ok", Lang: lang, Footer: s.Footer, Auto: fill(s.AutoNote, v),
	}
	switch cluster {
	case "dxspider":
		if host != "" && port > 0 {
			blocks.ScriptTitle, blocks.Script, blocks.ScriptNote = texts.ScriptTitle, connectScript(host, port, call, password, node), strings.ReplaceAll(texts.ScriptNote, "{file}", strings.ToLower(node))
		}
	case "cc", "ar":
		name := "CC Cluster"
		if cluster == "ar" {
			name = "AR-Cluster"
		}
		blocks.Steps = []string{strings.ReplaceAll(texts.Other, "{cluster}", name)}
	}
	return renderMail(fill(texts.Subject, v), blocks)
}
