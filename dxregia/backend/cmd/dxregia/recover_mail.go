package main

// Email di recupero dei dati di collegamento: la password non si può rimandare (si conserva solo l'impronta), quindi il
// link, aperto dal proprietario dell'indirizzo registrato, ne fa generare una nuova.

type recoverTexts struct {
	Subject, Title, Intro, Button, Expiry, Ignore string
}

var recoverMailTexts = map[string]recoverTexts{
	"it": {
		Subject: "Recupera i dati di collegamento a {node}", Title: "Hai perso i dati di collegamento?",
		Intro:  "Per il nominativo {call} è stato chiesto di recuperare i dati di collegamento. Per sicurezza la password non si può rimandare: cliccando il pulsante il sistema ne sceglie una nuova, la mostra una volta e te la manda per email insieme agli altri dati. Quella vecchia smette di funzionare.",
		Button: "Genera una nuova password", Expiry: "Il link vale 1 ora e si usa una sola volta.",
		Ignore: "Se non sei stato tu, ignora questo messaggio: la password attuale resta valida.",
	},
	"en": {
		Subject: "Recover your connection details for {node}", Title: "Lost your connection details?",
		Intro:  "Someone asked to recover the connection details for the callsign {call}. For security the password cannot be sent again: by clicking the button the system chooses a new one, shows it once and emails it to you with the other details. The old one stops working.",
		Button: "Generate a new password", Expiry: "The link is valid for 1 hour and works once.",
		Ignore: "If it was not you, ignore this message: the current password stays valid.",
	},
	"es": {
		Subject: "Recupera tus datos de conexión a {node}", Title: "¿Has perdido tus datos de conexión?",
		Intro:  "Se ha pedido recuperar los datos de conexión del indicativo {call}. Por seguridad la contraseña no se puede reenviar: al pulsar el botón el sistema elige una nueva, la muestra una vez y te la envía por correo con los demás datos. La anterior deja de funcionar.",
		Button: "Generar una contraseña nueva", Expiry: "El enlace vale 1 hora y se usa una sola vez.",
		Ignore: "Si no has sido tú, ignora este mensaje: la contraseña actual sigue siendo válida.",
	},
	"de": {
		Subject: "Verbindungsdaten für {node} wiederherstellen", Title: "Verbindungsdaten verloren?",
		Intro:  "Für das Rufzeichen {call} wurde angefordert, die Verbindungsdaten wiederherzustellen. Aus Sicherheitsgründen kann das Passwort nicht erneut gesendet werden: Mit einem Klick auf den Button wählt das System ein neues, zeigt es einmal an und schickt es dir mit den übrigen Daten per E-Mail. Das alte funktioniert dann nicht mehr.",
		Button: "Neues Passwort erzeugen", Expiry: "Der Link gilt 1 Stunde und nur einmal.",
		Ignore: "Wenn du das nicht warst, ignoriere diese Nachricht: Das aktuelle Passwort bleibt gültig.",
	},
	"fr": {
		Subject: "Récupérez vos données de connexion à {node}", Title: "Données de connexion perdues ?",
		Intro:  "La récupération des données de connexion de l’indicatif {call} a été demandée. Par sécurité, le mot de passe ne peut pas être renvoyé : en cliquant sur le bouton, le système en choisit un nouveau, l’affiche une fois et vous l’envoie par e-mail avec les autres données. L’ancien cesse de fonctionner.",
		Button: "Générer un nouveau mot de passe", Expiry: "Le lien est valable 1 heure et ne sert qu’une fois.",
		Ignore: "Si ce n’était pas vous, ignorez ce message : le mot de passe actuel reste valable.",
	},
	"pt": {
		Subject: "Recupere os seus dados de ligação a {node}", Title: "Perdeu os dados de ligação?",
		Intro:  "Foi pedido para recuperar os dados de ligação do indicativo {call}. Por segurança a palavra-passe não pode ser reenviada: ao clicar no botão o sistema escolhe uma nova, mostra-a uma vez e envia-a por email com os restantes dados. A antiga deixa de funcionar.",
		Button: "Gerar uma nova palavra-passe", Expiry: "A ligação vale 1 hora e só pode ser usada uma vez.",
		Ignore: "Se não foi você, ignore esta mensagem: a palavra-passe atual continua válida.",
	},
}

func mailRecoverConfirm(lang, call, node, link string) mailContent {
	texts, ok := recoverMailTexts[normalizeLang(lang)]
	if !ok {
		texts = recoverMailTexts["en"]
	}
	s := textsFor(lang)
	v := mailValues(call, node, call, "", 0)
	return renderMail(fill(texts.Subject, v), mailBlocks{
		Preheader: fill(texts.Title, v), Title: texts.Title, Hello: fill(s.Hello, v), Intro: fill(texts.Intro, v),
		ButtonLabel: texts.Button, ButtonURL: link, Notice: texts.Expiry + " " + texts.Ignore,
		Tone: "info", Lang: lang, Footer: s.Footer, Auto: fill(s.AutoNote, v),
	})
}

// expiryNotice: l'avviso dei giorni vale solo alla prima registrazione; nel recupero (days = 0) resta la raccomandazione sulla password.
func expiryNotice(texts credentialTexts, days int) string {
	if days <= 0 {
		return texts.Secret
	}
	return replaceDays(texts.Expiry, days) + " " + texts.Secret
}
