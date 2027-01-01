package main

import "strconv"

// Email di invito che il sysop manda ad altri sysop per proporre il collegamento tra nodi: spiega in breve cosa è DXRegia, come ci si
// registra, che si può stare in ingresso o in uscita e che il sistema manda da solo la configurazione adatta al programma del partner.

type inviteTexts struct {
	Subject, Title, Hello, Intro, Button     string
	DataTitle, LNode, LHost, LPort, LLocator string
	StepsTitle                               string
	Steps, Points                            [3]string
	AfterTitle, After, Auto                  string
}

var inviteTextsByLang = map[string]inviteTexts{
	"it": {
		Subject: "{node}: il tuo nodo è benvenuto nel nostro cluster DX", Title: "Collega il tuo nodo a {node}", Hello: "Ciao,",
		Intro:  "{node} è un cluster DX per radioamatori basato su DXSpider Mojo e gestito con DXRegia, un pannello web che automatizza il lavoro del nodo: registrazioni, password, controllo dei collegamenti e assistenza. Ci farebbe piacere collegarci al tuo nodo.",
		Button: "Registra il tuo nodo", DataTitle: "Il nostro nodo", LNode: "Nodo", LHost: "Indirizzo (host)", LPort: "Porta", LLocator: "Locatore",
		StepsTitle: "Come collegarti",
		Steps: [3]string{
			"Apri la pagina del pulsante e compila il modulo: programma del tuo nodo, nominativo del nodo con SSID (per esempio PA4JJ-3) ed email valida.",
			"Scegli il collegamento: in ingresso (il tuo nodo chiama il nostro) oppure in uscita (il nostro nodo chiama il tuo: indichi host e porta).",
			"Ricevi subito i dati di accesso, con una password generata per il tuo nodo, sulla pagina e per email.",
		},
		Points: [3]string{
			"La configurazione è automatica e si adatta al tuo sistema: per DXSpider ricevi uno script di connessione pronto, per CC Cluster, AR-Cluster e altri programmi i dati da inserire.",
			"Quando il tuo nodo si collega ricevi una conferma. Se il collegamento non parte, il sistema ti scrive nella tua lingua con la causa trovata e come correggerla.",
			"La registrazione è automatica: di norma non devi aspettare nessuna approvazione.",
		},
		AfterTitle: "Domande?", After: "Rispondi a questa email: la leggo io.",
		Auto: "Invito inviato dal sysop di {node}. Se non vuoi riceverne altri, rispondi a questa email e ti tolgo dall’elenco.",
	},
	"en": {
		Subject: "{node}: your node is welcome on our DX cluster", Title: "Link your node to {node}", Hello: "Hello,",
		Intro:  "{node} is a DX cluster for radio amateurs based on DXSpider Mojo and run with DXRegia, a web panel that automates the work of a node: registrations, passwords, connection checks and support. We would be glad to link with your node.",
		Button: "Register your node", DataTitle: "Our node", LNode: "Node", LHost: "Address (host)", LPort: "Port", LLocator: "Locator",
		StepsTitle: "How to connect",
		Steps: [3]string{
			"Open the page behind the button and fill in the form: your node software, your node callsign with SSID (for example PA4JJ-3) and a valid email address.",
			"Choose the link: inbound (your node connects to ours) or outbound (our node connects to yours: you give host and port).",
			"You get the access details straight away, with a password generated for your node, on the page and by email.",
		},
		Points: [3]string{
			"The configuration is automatic and fits your system: for DXSpider you get a ready connect script, for CC Cluster, AR-Cluster and other software you get the details to enter.",
			"When your node connects you receive a confirmation. If the link does not come up, the system writes to you in your language with the cause it found and how to fix it.",
			"Registration is automatic: normally you do not wait for any approval.",
		},
		AfterTitle: "Questions?", After: "Just reply to this email: I read it myself.",
		Auto: "Invitation sent by the sysop of {node}. If you do not want to receive another one, reply to this email and I will remove you from the list.",
	},
	"es": {
		Subject: "{node}: tu nodo es bienvenido en nuestro clúster DX", Title: "Enlaza tu nodo con {node}", Hello: "Hola,",
		Intro:  "{node} es un clúster DX para radioaficionados basado en DXSpider Mojo y gestionado con DXRegia, un panel web que automatiza el trabajo del nodo: registros, contraseñas, control de los enlaces y asistencia. Nos encantaría enlazar con tu nodo.",
		Button: "Registra tu nodo", DataTitle: "Nuestro nodo", LNode: "Nodo", LHost: "Dirección (host)", LPort: "Puerto", LLocator: "Locator",
		StepsTitle: "Cómo conectarte",
		Steps: [3]string{
			"Abre la página del botón y rellena el formulario: programa de tu nodo, indicativo del nodo con SSID (por ejemplo PA4JJ-3) y un correo válido.",
			"Elige el enlace: de entrada (tu nodo llama al nuestro) o de salida (nuestro nodo llama al tuyo: indicas host y puerto).",
			"Recibes al momento los datos de acceso, con una contraseña generada para tu nodo, en la página y por correo.",
		},
		Points: [3]string{
			"La configuración es automática y se adapta a tu sistema: para DXSpider recibes un script de conexión listo, para CC Cluster, AR-Cluster y otros programas los datos que debes introducir.",
			"Cuando tu nodo se conecta recibes una confirmación. Si el enlace no arranca, el sistema te escribe en tu idioma con la causa encontrada y cómo corregirla.",
			"El registro es automático: normalmente no tienes que esperar ninguna aprobación.",
		},
		AfterTitle: "¿Preguntas?", After: "Responde a este correo: lo leo yo.",
		Auto: "Invitación enviada por el sysop de {node}. Si no quieres recibir más, responde a este correo y te quito de la lista.",
	},
	"de": {
		Subject: "{node}: Dein Knoten ist in unserem DX-Cluster willkommen", Title: "Verbinde Deinen Knoten mit {node}", Hello: "Hallo,",
		Intro:  "{node} ist ein DX-Cluster für Funkamateure auf Basis von DXSpider Mojo und wird mit DXRegia betrieben, einem Web-Panel, das die Arbeit eines Knotens automatisiert: Registrierung, Passwörter, Verbindungskontrolle und Support. Wir würden uns freuen, mit Deinem Knoten zu verbinden.",
		Button: "Knoten registrieren", DataTitle: "Unser Knoten", LNode: "Knoten", LHost: "Adresse (Host)", LPort: "Port", LLocator: "Locator",
		StepsTitle: "So verbindest Du Dich",
		Steps: [3]string{
			"Öffne die Seite hinter dem Knopf und fülle das Formular aus: Software Deines Knotens, Rufzeichen des Knotens mit SSID (zum Beispiel PA4JJ-3) und eine gültige E-Mail-Adresse.",
			"Wähle die Verbindung: eingehend (Dein Knoten ruft unseren an) oder ausgehend (unser Knoten ruft Deinen an: Du gibst Host und Port an).",
			"Die Zugangsdaten mit einem für Deinen Knoten erzeugten Passwort bekommst Du sofort, auf der Seite und per E-Mail.",
		},
		Points: [3]string{
			"Die Konfiguration ist automatisch und passt zu Deinem System: für DXSpider bekommst Du ein fertiges Verbindungsskript, für CC Cluster, AR-Cluster und andere Programme die einzutragenden Daten.",
			"Wenn sich Dein Knoten verbindet, bekommst Du eine Bestätigung. Startet die Verbindung nicht, schreibt Dir das System in Deiner Sprache die gefundene Ursache und wie Du sie behebst.",
			"Die Registrierung ist automatisch: normalerweise wartest Du auf keine Freigabe.",
		},
		AfterTitle: "Fragen?", After: "Antworte einfach auf diese E-Mail: ich lese sie selbst.",
		Auto: "Einladung vom Sysop von {node}. Wenn Du keine weitere erhalten möchtest, antworte auf diese E-Mail und ich nehme Dich aus der Liste.",
	},
	"fr": {
		Subject: "{node} : ton nœud est le bienvenu dans notre cluster DX", Title: "Relie ton nœud à {node}", Hello: "Bonjour,",
		Intro:  "{node} est un cluster DX pour radioamateurs basé sur DXSpider Mojo et géré avec DXRegia, un panneau web qui automatise le travail du nœud : inscriptions, mots de passe, contrôle des liaisons et assistance. Nous serions ravis de nous relier à ton nœud.",
		Button: "Inscris ton nœud", DataTitle: "Notre nœud", LNode: "Nœud", LHost: "Adresse (hôte)", LPort: "Port", LLocator: "Locator",
		StepsTitle: "Comment te connecter",
		Steps: [3]string{
			"Ouvre la page du bouton et remplis le formulaire : logiciel de ton nœud, indicatif du nœud avec SSID (par exemple PA4JJ-3) et une adresse e-mail valide.",
			"Choisis la liaison : entrante (ton nœud appelle le nôtre) ou sortante (notre nœud appelle le tien : tu indiques hôte et port).",
			"Tu reçois tout de suite les données d’accès, avec un mot de passe généré pour ton nœud, sur la page et par e-mail.",
		},
		Points: [3]string{
			"La configuration est automatique et s’adapte à ton système : pour DXSpider tu reçois un script de connexion prêt, pour CC Cluster, AR-Cluster et d’autres logiciels les données à saisir.",
			"Quand ton nœud se connecte tu reçois une confirmation. Si la liaison ne démarre pas, le système t’écrit dans ta langue avec la cause trouvée et comment la corriger.",
			"L’inscription est automatique : en général tu n’attends aucune validation.",
		},
		AfterTitle: "Des questions ?", After: "Réponds simplement à cet e-mail : je le lis moi-même.",
		Auto: "Invitation envoyée par le sysop de {node}. Si tu ne veux plus en recevoir, réponds à cet e-mail et je te retire de la liste.",
	},
	"pt": {
		Subject: "{node}: o seu nó é bem-vindo no nosso cluster DX", Title: "Ligue o seu nó a {node}", Hello: "Olá,",
		Intro:  "{node} é um cluster DX para radioamadores baseado em DXSpider Mojo e gerido com DXRegia, um painel web que automatiza o trabalho do nó: registos, palavras-passe, controlo das ligações e assistência. Teríamos muito gosto em ligar ao seu nó.",
		Button: "Registe o seu nó", DataTitle: "O nosso nó", LNode: "Nó", LHost: "Endereço (host)", LPort: "Porta", LLocator: "Locator",
		StepsTitle: "Como se ligar",
		Steps: [3]string{
			"Abra a página do botão e preencha o formulário: programa do seu nó, indicativo do nó com SSID (por exemplo PA4JJ-3) e um e-mail válido.",
			"Escolha a ligação: de entrada (o seu nó chama o nosso) ou de saída (o nosso nó chama o seu: indica host e porta).",
			"Recebe logo os dados de acesso, com uma palavra-passe gerada para o seu nó, na página e por e-mail.",
		},
		Points: [3]string{
			"A configuração é automática e adapta-se ao seu sistema: para DXSpider recebe um script de ligação pronto, para CC Cluster, AR-Cluster e outros programas os dados a introduzir.",
			"Quando o seu nó se liga recebe uma confirmação. Se a ligação não arrancar, o sistema escreve-lhe na sua língua com a causa encontrada e como corrigi-la.",
			"O registo é automático: normalmente não espera por nenhuma aprovação.",
		},
		AfterTitle: "Dúvidas?", After: "Responda a este e-mail: leio eu mesmo.",
		Auto: "Convite enviado pelo sysop de {node}. Se não quiser receber mais, responda a este e-mail e retiro-o da lista.",
	},
}

// inviteMail prepara l'email di invito nella lingua scelta (inglese se la lingua non è tra quelle supportate).
func inviteMail(lang string, node nodeConfig) mailContent {
	lang = normalizeLang(lang)
	texts, ok := inviteTextsByLang[lang]
	if !ok {
		lang = "en"
		texts = inviteTextsByLang["en"]
	}
	name := node.Node
	if name == "" {
		name = "DXRegia"
	}
	values := map[string]string{"node": name}
	rows := []mailRow{{texts.LNode, name, false}}
	if node.AdvertisedHost != "" {
		rows = append(rows, mailRow{texts.LHost, node.AdvertisedHost, false})
	}
	if node.Port > 0 {
		rows = append(rows, mailRow{texts.LPort, strconv.Itoa(node.Port), false})
	}
	if node.Locator != "" {
		rows = append(rows, mailRow{texts.LLocator, node.Locator, false})
	}
	steps := make([]string, 0, len(texts.Steps))
	for _, step := range texts.Steps {
		steps = append(steps, fill(step, values))
	}
	s := textsFor(lang)
	return renderMail(fill(texts.Subject, values), mailBlocks{
		Preheader: fill(texts.Title, values), Title: fill(texts.Title, values), Hello: texts.Hello, Intro: fill(texts.Intro, values),
		ButtonLabel: texts.Button, ButtonURL: mailPortalURL + "collegati",
		DataTitle: texts.DataTitle, Rows: rows,
		StepsTitle: texts.StepsTitle, Steps: steps, Checks: texts.Points[:],
		AfterTitle: texts.AfterTitle, After: texts.After,
		Tone: "info", Lang: lang, Footer: s.Footer, Auto: fill(texts.Auto, values),
	})
}
