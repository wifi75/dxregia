package main

import (
	"regexp"
	"strings"
	"sync/atomic"
)

// Lingua delle notifiche per il sysop (email e Telegram). Le notifiche sono scritte in italiano nel codice; qui si traducono
// al momento dell'invio, così chi installa DXRegia le riceve nella sua lingua. Si imposta in Server di posta → Lingua delle notifiche.

var sysopLangValue atomic.Value // string

var sysopLangs = []string{"it", "en", "es", "de", "fr", "pt"}

func sysopLangIndex(lang string) int {
	for i, l := range sysopLangs {
		if l == lang {
			return i
		}
	}
	return 0
}

func setSysopLang(lang string) {
	lang = normalizeLang(lang)
	for _, l := range sysopLangs {
		if l == lang {
			sysopLangValue.Store(lang)
			return
		}
	}
	sysopLangValue.Store("it")
}

func currentSysopLang() string {
	if v, ok := sysopLangValue.Load().(string); ok && v != "" {
		return v
	}
	return "it"
}

// sysopDict: italiano, inglese, spagnolo, tedesco, francese, portoghese. «{}» è un valore che resta com'è.
var sysopDict = [][6]string{
	// Comuni
	{"Dettagli", "Details", "Detalles", "Details", "Détails", "Detalhes"},
	{"Messaggio", "Message", "Mensaje", "Nachricht", "Message", "Mensagem"},
	{"Notifica automatica di DXRegia per il sysop.", "Automatic DXRegia notification for the sysop.", "Notificación automática de DXRegia para el sysop.", "Automatische DXRegia-Benachrichtigung für den Sysop.", "Notification automatique de DXRegia pour le sysop.", "Notificação automática do DXRegia para o sysop."},
	{"NUOVO PARTNER", "NEW PARTNER", "NUEVO PARTNER", "NEUER PARTNER", "NOUVEAU PARTENAIRE", "NOVO PARCEIRO"},
	{"RIPRISTINATO", "RESTORED", "RESTABLECIDO", "WIEDERHERGESTELLT", "RÉTABLI", "RESTABELECIDO"},
	{"SCOLLEGATO", "DISCONNECTED", "DESCONECTADO", "GETRENNT", "DÉCONNECTÉ", "DESLIGADO"},
	{"DA CONTROLLARE", "TO CHECK", "A REVISAR", "PRÜFEN", "À VÉRIFIER", "A VERIFICAR"},
	{"IN ATTESA", "WAITING", "EN ESPERA", "WARTET", "EN ATTENTE", "EM ESPERA"},
	{"NUOVA RICHIESTA", "NEW REQUEST", "NUEVA SOLICITUD", "NEUE ANFRAGE", "NOUVELLE DEMANDE", "NOVO PEDIDO"},
	{"NUOVO UTENTE", "NEW USER", "NUEVO USUARIO", "NEUER BENUTZER", "NOUVEL UTILISATEUR", "NOVO UTILIZADOR"},
	{"RIEPILOGO", "SUMMARY", "RESUMEN", "ZUSAMMENFASSUNG", "RÉSUMÉ", "RESUMO"},
	{"PROVA", "TEST", "PRUEBA", "TEST", "TEST", "TESTE"},
	{"Indicativo", "Callsign", "Indicativo", "Rufzeichen", "Indicatif", "Indicativo"},
	{"Referente", "Contact person", "Persona de contacto", "Ansprechpartner", "Contact", "Contacto"},
	{"Email", "Email", "Correo", "E-Mail", "E-mail", "E-mail"},
	{"Paese", "Country", "País", "Land", "Pays", "País"},
	{"Nome", "Name", "Nombre", "Name", "Nom", "Nome"},
	{"Nodo", "Node", "Nodo", "Knoten", "Nœud", "Nó"},
	{"Nodo partner", "Partner node", "Nodo partner", "Partner-Knoten", "Nœud partenaire", "Nó parceiro"},
	{"Host e porta", "Host and port", "Host y puerto", "Host und Port", "Hôte et port", "Host e porta"},
	{"Lingua del portale", "Portal language", "Idioma del portal", "Portalsprache", "Langue du portail", "Idioma do portal"},
	{"italiano", "Italian", "italiano", "Italienisch", "italien", "italiano"},
	{"inglese", "English", "inglés", "Englisch", "anglais", "inglês"},
	{"spagnolo", "Spanish", "español", "Spanisch", "espagnol", "espanhol"},
	{"tedesco", "German", "alemán", "Deutsch", "allemand", "alemão"},
	{"francese", "French", "francés", "Französisch", "français", "francês"},
	{"portoghese", "Portuguese", "portugués", "Portugiesisch", "portugais", "português"},
	{"altro", "other", "otro", "andere", "autre", "outro"},
	// Richiesta dal portale
	{"DXRegia · nuova richiesta da {}", "DXRegia · new request from {}", "DXRegia · nueva solicitud de {}", "DXRegia · neue Anfrage von {}", "DXRegia · nouvelle demande de {}", "DXRegia · novo pedido de {}"},
	{"Nuova richiesta da {}", "New request from {}", "Nueva solicitud de {}", "Neue Anfrage von {}", "Nouvelle demande de {}", "Novo pedido de {}"},
	{"Hai ricevuto una richiesta dal portale. Puoi rispondere direttamente a questa email.", "You received a request from the portal. You can reply directly to this email.", "Has recibido una solicitud desde el portal. Puedes responder directamente a este correo.", "Du hast eine Anfrage über das Portal erhalten. Du kannst direkt auf diese E-Mail antworten.", "Tu as reçu une demande depuis le portail. Tu peux répondre directement à cet e-mail.", "Recebeu um pedido a partir do portal. Pode responder diretamente a este e-mail."},
	{"Tipo", "Type", "Tipo", "Art", "Type", "Tipo"},
	{"Messaggio al sysop", "Message to the sysop", "Mensaje al sysop", "Nachricht an den Sysop", "Message au sysop", "Mensagem ao sysop"},
	{"Richiesta di collegamento tra nodi", "Node link request", "Solicitud de enlace entre nodos", "Anfrage zur Knotenverbindung", "Demande de liaison entre nœuds", "Pedido de ligação entre nós"},
	{"Chi si collega a chi", "Who connects to whom", "Quién se conecta a quién", "Wer sich mit wem verbindet", "Qui se connecte à qui", "Quem liga a quem"},
	{"Chi si collega a chi:", "Who connects to whom:", "Quién se conecta a quién:", "Wer sich mit wem verbindet:", "Qui se connecte à qui :", "Quem liga a quem:"},
	{"Configurazione", "Setup", "Configuración", "Einrichtung", "Configuration", "Configuração"},
	{"non indicati: il partner si collega a noi", "not given: the partner connects to us", "no indicados: el partner se conecta a nosotros", "nicht angegeben: der Partner verbindet sich mit uns", "non indiqués : le partenaire se connecte à nous", "não indicados: o parceiro liga-se a nós"},
	{"Configurazione automatica avviata in DXRegia. Non devi fare niente: ti avviso quando il partner si collega.", "Automatic setup started in DXRegia. You do not have to do anything: I will tell you when the partner connects.", "Configuración automática iniciada en DXRegia. No tienes que hacer nada: te aviso cuando el partner se conecte.", "Automatische Einrichtung in DXRegia gestartet. Du musst nichts tun: ich melde mich, sobald sich der Partner verbindet.", "Configuration automatique lancée dans DXRegia. Tu n’as rien à faire : je te préviens quand le partenaire se connecte.", "Configuração automática iniciada no DXRegia. Não precisa de fazer nada: aviso quando o parceiro se ligar."},
	{"Non automatica: {}. Decidi tu.", "Not automatic: {}. It is up to you.", "No automática: {}. Decides tú.", "Nicht automatisch: {}. Du entscheidest.", "Pas automatique : {}. À toi de décider.", "Não automática: {}. Decide você."},
	{"la configurazione automatica è spenta (Richieste ricevute → casella «Configura da solo»)", "automatic setup is off (Requests received → «Set up by itself» box)", "la configuración automática está apagada (Solicitudes recibidas → casilla «Configurar solo»)", "die automatische Einrichtung ist aus (Eingegangene Anfragen → Kästchen «Selbst einrichten»)", "la configuration automatique est désactivée (Demandes reçues → case « Configurer seul »)", "a configuração automática está desligada (Pedidos recebidos → caixa «Configurar sozinho»)"},
	{"l’elenco dei partner non è leggibile", "the partner list cannot be read", "la lista de partners no se puede leer", "die Partnerliste ist nicht lesbar", "la liste des partenaires est illisible", "a lista de parceiros não é legível"},
	{"l’indicativo non ha il suffisso del nodo (esempio PA4JJ-3)", "the callsign has no node suffix (for example PA4JJ-3)", "el indicativo no tiene el sufijo del nodo (por ejemplo PA4JJ-3)", "das Rufzeichen hat kein Knoten-Suffix (zum Beispiel PA4JJ-3)", "l’indicatif n’a pas le suffixe du nœud (par exemple PA4JJ-3)", "o indicativo não tem o sufixo do nó (por exemplo PA4JJ-3)"},
	{"il nodo è già registrato tra i partner: non lo tocco", "the node is already registered as a partner: I leave it alone", "el nodo ya está registrado como partner: no lo toco", "der Knoten ist bereits als Partner registriert: ich lasse ihn unverändert", "le nœud est déjà enregistré comme partenaire : je n’y touche pas", "o nó já está registado como parceiro: não lhe toco"},
	{"raggiunto il limite di {} richieste automatiche in 24 ore", "the limit of {} automatic requests in 24 hours has been reached", "se alcanzó el límite de {} solicitudes automáticas en 24 horas", "das Limit von {} automatischen Anfragen in 24 Stunden ist erreicht", "la limite de {} demandes automatiques en 24 heures est atteinte", "foi atingido o limite de {} pedidos automáticos em 24 horas"},
	{"Si collega LUI al tuo nodo. Non ha indicato un indirizzo: tu non devi chiamarlo.", "HE connects to your node. He gave no address: you do not have to call him.", "ÉL se conecta a tu nodo. No indicó una dirección: tú no tienes que llamarlo.", "ER verbindet sich mit deinem Knoten. Er hat keine Adresse angegeben: du musst ihn nicht anrufen.", "LUI se connecte à ton nœud. Il n’a pas indiqué d’adresse : tu n’as pas à l’appeler.", "ELE liga-se ao seu nó. Não indicou um endereço: não precisa de o chamar."},
	{"Vuole che ti colleghi TU al suo nodo: ha indicato host, porta e la password del suo nodo. Il tuo nodo lo chiama da solo (se l’indirizzo è pubblico). Può collegarsi anche lui al tuo.", "He wants YOU to connect to his node: he gave host, port and his node password. Your node calls him by itself (if the address is public). He can connect to yours too.", "Quiere que TÚ te conectes a su nodo: indicó host, puerto y la contraseña de su nodo. Tu nodo lo llama solo (si la dirección es pública). Él también puede conectarse al tuyo.", "Er möchte, dass DU dich mit seinem Knoten verbindest: er hat Host, Port und das Passwort seines Knotens angegeben. Dein Knoten ruft ihn selbst an (wenn die Adresse öffentlich ist). Er kann sich auch mit deinem verbinden.", "Il veut que TU te connectes à son nœud : il a indiqué l’hôte, le port et le mot de passe de son nœud. Ton nœud l’appelle tout seul (si l’adresse est publique). Il peut aussi se connecter au tien.", "Quer que SEJA VOCÊ a ligar-se ao nó dele: indicou host, porta e a palavra-passe do nó. O seu nó chama-o sozinho (se o endereço for público). Ele também se pode ligar ao seu."},
	{"Ha indicato host e porta ma non la password del suo nodo: il tuo nodo prova a chiamarlo (4 tentativi in 2 ore, se l’indirizzo è pubblico) e poi si ferma. Può collegarsi anche lui al tuo nodo.", "He gave host and port but not his node password: your node tries to call him (4 attempts in 2 hours, if the address is public) and then stops. He can connect to your node too.", "Indicó host y puerto pero no la contraseña de su nodo: tu nodo intenta llamarlo (4 intentos en 2 horas, si la dirección es pública) y luego se detiene. Él también puede conectarse a tu nodo.", "Er hat Host und Port, aber nicht das Passwort seines Knotens angegeben: dein Knoten versucht ihn anzurufen (4 Versuche in 2 Stunden, wenn die Adresse öffentlich ist) und hört dann auf. Er kann sich auch mit deinem Knoten verbinden.", "Il a indiqué l’hôte et le port mais pas le mot de passe de son nœud : ton nœud essaie de l’appeler (4 essais en 2 heures, si l’adresse est publique) puis s’arrête. Il peut aussi se connecter à ton nœud.", "Indicou host e porta mas não a palavra-passe do nó: o seu nó tenta chamá-lo (4 tentativas em 2 horas, se o endereço for público) e depois para. Ele também se pode ligar ao seu nó."},
	// Avvisi sui partner
	{"DXRegia · {} di nuovo collegato", "DXRegia · {} connected again", "DXRegia · {} conectado de nuevo", "DXRegia · {} wieder verbunden", "DXRegia · {} de nouveau connecté", "DXRegia · {} ligado novamente"},
	{"Collegamento ripristinato", "Link restored", "Enlace restablecido", "Verbindung wiederhergestellt", "Liaison rétablie", "Ligação restabelecida"},
	{"Il nodo partner ha di nuovo una sessione DXSpider attiva.", "The partner node has an active DXSpider session again.", "El nodo partner tiene de nuevo una sesión DXSpider activa.", "Der Partner-Knoten hat wieder eine aktive DXSpider-Sitzung.", "Le nœud partenaire a de nouveau une session DXSpider active.", "O nó parceiro voltou a ter uma sessão DXSpider ativa."},
	{"DXRegia · {} scollegato", "DXRegia · {} disconnected", "DXRegia · {} desconectado", "DXRegia · {} getrennt", "DXRegia · {} déconnecté", "DXRegia · {} desligado"},
	{"Nodo partner scollegato", "Partner node disconnected", "Nodo partner desconectado", "Partner-Knoten getrennt", "Nœud partenaire déconnecté", "Nó parceiro desligado"},
	{"DXRegia non vede una sessione attiva per il partner indicato.", "DXRegia sees no active session for that partner.", "DXRegia no ve una sesión activa para ese partner.", "DXRegia sieht keine aktive Sitzung für diesen Partner.", "DXRegia ne voit pas de session active pour ce partenaire.", "O DXRegia não vê uma sessão ativa para esse parceiro."},
	{"Assenza rilevata dalle", "Absence detected since", "Ausencia detectada desde", "Abwesenheit festgestellt seit", "Absence détectée depuis", "Ausência detetada desde"},
	{"Durata rilevata", "Detected duration", "Duración detectada", "Festgestellte Dauer", "Durée constatée", "Duração detetada"},
	{"Ripristinato alle", "Restored at", "Restablecido a las", "Wiederhergestellt um", "Rétabli à", "Restabelecido às"},
	{"Ultimo esito disponibile", "Last known result", "Último resultado disponible", "Letztes bekanntes Ergebnis", "Dernier résultat disponible", "Último resultado disponível"},
	{"{} min", "{} min", "{} min", "{} Min.", "{} min", "{} min"},
	{"Nodo bloccato in DXSpider", "Node blocked in DXSpider", "Nodo bloqueado en DXSpider", "Knoten in DXSpider gesperrt", "Nœud bloqué dans DXSpider", "Nó bloqueado no DXSpider"},
	{"Sessione DXSpider assente. DXSpider non ha registrato una causa più precisa.", "No DXSpider session. DXSpider has not recorded a more precise cause.", "Sin sesión DXSpider. DXSpider no registró una causa más precisa.", "Keine DXSpider-Sitzung. DXSpider hat keine genauere Ursache protokolliert.", "Aucune session DXSpider. DXSpider n’a pas enregistré de cause plus précise.", "Sem sessão DXSpider. O DXSpider não registou uma causa mais precisa."},
	{"{}. DXSpider non ha registrato una causa più precisa.", "{}. DXSpider has not recorded a more precise cause.", "{}. DXSpider no registró una causa más precisa.", "{}. DXSpider hat keine genauere Ursache protokolliert.", "{}. DXSpider n’a pas enregistré de cause plus précise.", "{}. O DXSpider não registou uma causa mais precisa."},
	{"DXRegia · {} non si è ancora collegato", "DXRegia · {} has not connected yet", "DXRegia · {} aún no se ha conectado", "DXRegia · {} hat sich noch nicht verbunden", "DXRegia · {} ne s’est pas encore connecté", "DXRegia · {} ainda não se ligou"},
	{"Nessun collegamento dopo due giorni", "No connection after two days", "Ninguna conexión tras dos días", "Keine Verbindung nach zwei Tagen", "Aucune connexion après deux jours", "Nenhuma ligação após dois dias"},
	{"Il partner ha compilato il modulo, il tuo nodo è pronto in ingresso, ma dopo due giorni non si è ancora collegato: probabilmente non ha ancora configurato il suo nodo. Puoi scrivergli o togliere la scheda dai Nodi partner.", "The partner filled in the form and your node is ready for inbound, but after two days he has not connected yet: he probably has not set up his node. You can write to him or remove the card from Partner nodes.", "El partner rellenó el formulario y tu nodo está listo para la entrada, pero tras dos días aún no se ha conectado: probablemente no ha configurado su nodo. Puedes escribirle o quitar la ficha de Nodos partner.", "Der Partner hat das Formular ausgefüllt und dein Knoten ist für eingehende Verbindungen bereit, aber nach zwei Tagen hat er sich noch nicht verbunden: wahrscheinlich hat er seinen Knoten noch nicht eingerichtet. Du kannst ihm schreiben oder die Karte aus den Partner-Knoten entfernen.", "Le partenaire a rempli le formulaire et ton nœud est prêt en entrée, mais après deux jours il ne s’est pas encore connecté : il n’a probablement pas encore configuré son nœud. Tu peux lui écrire ou retirer la fiche des Nœuds partenaires.", "O parceiro preencheu o formulário e o seu nó está pronto à entrada, mas passados dois dias ainda não se ligou: provavelmente ainda não configurou o nó dele. Pode escrever-lhe ou retirar a ficha dos Nós parceiros."},
	{"Modulo compilato il", "Form filled in on", "Formulario rellenado el", "Formular ausgefüllt am", "Formulaire rempli le", "Formulário preenchido em"},
	{"Giorni trascorsi", "Days elapsed", "Días transcurridos", "Vergangene Tage", "Jours écoulés", "Dias decorridos"},
	{"DXRegia · nuovo partner collegato: {}", "DXRegia · new partner connected: {}", "DXRegia · nuevo partner conectado: {}", "DXRegia · neuer Partner verbunden: {}", "DXRegia · nouveau partenaire connecté : {}", "DXRegia · novo parceiro ligado: {}"},
	{"Nuovo partner collegato", "New partner connected", "Nuevo partner conectado", "Neuer Partner verbunden", "Nouveau partenaire connecté", "Novo parceiro ligado"},
	{"Un nuovo nodo partner è entrato nel tuo cluster. Non devi fare niente: ti avviso se si scollega.", "A new partner node has joined your cluster. You do not have to do anything: I will tell you if it disconnects.", "Un nuevo nodo partner ha entrado en tu clúster. No tienes que hacer nada: te aviso si se desconecta.", "Ein neuer Partner-Knoten ist deinem Cluster beigetreten. Du musst nichts tun: ich melde mich, wenn er sich trennt.", "Un nouveau nœud partenaire est entré dans ton cluster. Tu n’as rien à faire : je te préviens s’il se déconnecte.", "Um novo nó parceiro entrou no seu cluster. Não precisa de fazer nada: aviso se se desligar."},
	{"Primo collegamento", "First connection", "Primera conexión", "Erste Verbindung", "Première connexion", "Primeira ligação"},
	{"in uscita (il tuo nodo si è collegato a lui)", "outbound (your node connected to him)", "saliente (tu nodo se conectó a él)", "ausgehend (dein Knoten hat sich mit ihm verbunden)", "sortante (ton nœud s’est connecté à lui)", "de saída (o seu nó ligou-se a ele)"},
	{"in ingresso (lui si è collegato al tuo nodo)", "inbound (he connected to your node)", "entrante (él se conectó a tu nodo)", "eingehend (er hat sich mit deinem Knoten verbunden)", "entrante (il s’est connecté à ton nœud)", "de entrada (ele ligou-se ao seu nó)"},
	{"Il", "On", "El", "Am", "Le", "Em"},
	{"DXRegia · configurazione automatica non riuscita: {}", "DXRegia · automatic setup failed: {}", "DXRegia · la configuración automática falló: {}", "DXRegia · automatische Einrichtung fehlgeschlagen: {}", "DXRegia · la configuration automatique a échoué : {}", "DXRegia · a configuração automática falhou: {}"},
	{"Configurazione automatica non riuscita", "Automatic setup failed", "La configuración automática falló", "Automatische Einrichtung fehlgeschlagen", "La configuration automatique a échoué", "A configuração automática falhou"},
	{"La preparazione automatica di un partner si è fermata. Puoi correggere l’indicativo dalla scheda del partner oppure attendere il nuovo modulo.", "The automatic setup of a partner stopped. You can fix the callsign from the partner card or wait for the new form.", "La preparación automática de un partner se detuvo. Puedes corregir el indicativo desde la ficha del partner o esperar el nuevo formulario.", "Die automatische Einrichtung eines Partners ist stehen geblieben. Du kannst das Rufzeichen in der Partnerkarte korrigieren oder auf das neue Formular warten.", "La préparation automatique d’un partenaire s’est arrêtée. Tu peux corriger l’indicatif depuis la fiche du partenaire ou attendre le nouveau formulaire.", "A preparação automática de um parceiro parou. Pode corrigir o indicativo na ficha do parceiro ou aguardar o novo formulário."},
	{"Esito", "Result", "Resultado", "Ergebnis", "Résultat", "Resultado"},
	{"Cosa ho fatto", "What I did", "Qué hice", "Was ich getan habe", "Ce que j’ai fait", "O que fiz"},
	{"Ho scritto al richiedente chiedendo di inviare di nuovo il modulo con il nominativo del nodo e l’SSID.", "I wrote to the requester asking to submit the form again with the node callsign and SSID.", "Escribí al solicitante pidiéndole que envíe de nuevo el formulario con el indicativo del nodo y el SSID.", "Ich habe dem Absender geschrieben und ihn gebeten, das Formular erneut mit dem Rufzeichen des Knotens und der SSID zu senden.", "J’ai écrit au demandeur pour qu’il renvoie le formulaire avec l’indicatif du nœud et le SSID.", "Escrevi ao requerente a pedir que volte a enviar o formulário com o indicativo do nó e o SSID."},
	// Riepilogo giornaliero
	{"DXRegia · riepilogo del {}", "DXRegia · summary of {}", "DXRegia · resumen del {}", "DXRegia · Zusammenfassung vom {}", "DXRegia · résumé du {}", "DXRegia · resumo de {}"},
	{"Riepilogo giornaliero", "Daily summary", "Resumen diario", "Tägliche Zusammenfassung", "Résumé quotidien", "Resumo diário"},
	{"Lo stato del nodo alle {} UTC e i fatti delle ultime 24 ore. I dettagli sono in Diagnostica > Log DXSpider.", "The node status at {} UTC and the facts of the last 24 hours. Details are in Diagnostics > DXSpider log.", "El estado del nodo a las {} UTC y los hechos de las últimas 24 horas. Los detalles están en Diagnóstico > Registro DXSpider.", "Der Knotenstatus um {} UTC und die Ereignisse der letzten 24 Stunden. Details stehen unter Diagnose > DXSpider-Log.", "L’état du nœud à {} UTC et les faits des dernières 24 heures. Les détails sont dans Diagnostic > Journal DXSpider.", "O estado do nó às {} UTC e os factos das últimas 24 horas. Os detalhes estão em Diagnóstico > Registo DXSpider."},
	{"Nodi partner attivi", "Active partner nodes", "Nodos partner activos", "Aktive Partner-Knoten", "Nœuds partenaires actifs", "Nós parceiros ativos"},
	{"Non attivi", "Not active", "No activos", "Nicht aktiv", "Inactifs", "Não ativos"},
	{"nessuno", "none", "ninguno", "keine", "aucun", "nenhum"},
	{"{} su {}", "{} of {}", "{} de {}", "{} von {}", "{} sur {}", "{} de {}"},
	{"Spot e pacchetti PC92 scartati (24 ore)", "Spots and PC92 packets discarded (24 hours)", "Spots y paquetes PC92 descartados (24 horas)", "Verworfene Spots und PC92-Pakete (24 Stunden)", "Spots et paquets PC92 rejetés (24 heures)", "Spots e pacotes PC92 descartados (24 horas)"},
	{"Accessi respinti (24 ore)", "Rejected logins (24 hours)", "Accesos rechazados (24 horas)", "Abgewiesene Anmeldungen (24 Stunden)", "Connexions refusées (24 heures)", "Acessos rejeitados (24 horas)"},
	{"Riavvii automatici del motore (24 ore)", "Automatic engine restarts (24 hours)", "Reinicios automáticos del motor (24 horas)", "Automatische Neustarts des Motors (24 Stunden)", "Redémarrages automatiques du moteur (24 heures)", "Reinícios automáticos do motor (24 horas)"},
	// Nuovo utente dal web
	{"DXRegia · nuovo utente registrato dal web: {}", "DXRegia · new user registered on the web: {}", "DXRegia · nuevo usuario registrado en la web: {}", "DXRegia · neuer Benutzer im Web registriert: {}", "DXRegia · nouvel utilisateur inscrit sur le web : {}", "DXRegia · novo utilizador registado na web: {}"},
	{"Nuovo utente registrato dal web: {}", "New user registered on the web: {}", "Nuevo usuario registrado en la web: {}", "Neuer Benutzer im Web registriert: {}", "Nouvel utilisateur inscrit sur le web : {}", "Novo utilizador registado na web: {}"},
	{"Una persona si è registrata dal portale ed ha confermato la sua email: da ora può collegarsi al nodo e inviare spot. Non devi fare nulla. Non è un partner: i nodi partner arrivano come richiesta di collegamento. L'elenco è nel pannello sysop, Utenti → Utenti registrati.", "A person registered from the portal and confirmed their email: from now on they can connect to the node and send spots. You do not have to do anything. This is not a partner: partner nodes arrive as link requests. The list is in the sysop panel, Users → Registered users.", "Una persona se registró desde el portal y confirmó su correo: desde ahora puede conectarse al nodo y enviar spots. No tienes que hacer nada. No es un partner: los nodos partner llegan como solicitud de enlace. La lista está en el panel sysop, Usuarios → Usuarios registrados.", "Eine Person hat sich über das Portal registriert und ihre E-Mail bestätigt: ab jetzt kann sie sich mit dem Knoten verbinden und Spots senden. Du musst nichts tun. Das ist kein Partner: Partner-Knoten kommen als Verbindungsanfrage. Die Liste steht im Sysop-Panel unter Benutzer → Registrierte Benutzer.", "Une personne s’est inscrite depuis le portail et a confirmé son e-mail : elle peut désormais se connecter au nœud et envoyer des spots. Tu n’as rien à faire. Ce n’est pas un partenaire : les nœuds partenaires arrivent comme demande de liaison. La liste est dans le panneau sysop, Utilisateurs → Utilisateurs inscrits.", "Uma pessoa registou-se no portal e confirmou o e-mail: a partir de agora pode ligar-se ao nó e enviar spots. Não precisa de fazer nada. Não é um parceiro: os nós parceiros chegam como pedido de ligação. A lista está no painel sysop, Utilizadores → Utilizadores registados."},
	{"Località", "Location", "Localidad", "Ort", "Localité", "Localidade"},
	{"Programma che usa", "Software used", "Programa que usa", "Verwendete Software", "Logiciel utilisé", "Programa que usa"},
	// Prova della posta
	{"DXRegia · prova del server di posta", "DXRegia · mail server test", "DXRegia · prueba del servidor de correo", "DXRegia · Test des Mailservers", "DXRegia · test du serveur de messagerie", "DXRegia · teste do servidor de correio"},
	{"Il server di posta funziona", "The mail server works", "El servidor de correo funciona", "Der Mailserver funktioniert", "Le serveur de messagerie fonctionne", "O servidor de correio funciona"},
	{"Questo è un messaggio di prova inviato dal pannello di DXRegia. Se lo stai leggendo, le email ai partner e le notifiche del portale arriveranno correttamente.", "This is a test message sent from the DXRegia panel. If you are reading it, emails to partners and portal notifications will be delivered correctly.", "Este es un mensaje de prueba enviado desde el panel de DXRegia. Si lo estás leyendo, los correos a los partners y las notificaciones del portal llegarán correctamente.", "Dies ist eine Testnachricht aus dem DXRegia-Panel. Wenn du sie liest, kommen E-Mails an Partner und Portal-Benachrichtigungen korrekt an.", "Ceci est un message de test envoyé depuis le panneau DXRegia. Si tu le lis, les e-mails aux partenaires et les notifications du portail arriveront correctement.", "Esta é uma mensagem de teste enviada a partir do painel do DXRegia. Se a está a ler, os e-mails aos parceiros e as notificações do portal chegarão corretamente."},
	{"Server", "Server", "Servidor", "Server", "Serveur", "Servidor"},
	{"Mittente", "Sender", "Remitente", "Absender", "Expéditeur", "Remetente"},
	// Telegram: richiesta di collegamento e registrazione
	{"Richiesta di collegamento: {}", "Link request: {}", "Solicitud de enlace: {}", "Verbindungsanfrage: {}", "Demande de liaison : {}", "Pedido de ligação: {}"},
	{"Messaggio dal portale", "Message from the portal", "Mensaje del portal", "Nachricht vom Portal", "Message du portail", "Mensagem do portal"},
	{"Da: {}", "From: {}", "De: {}", "Von: {}", "De : {}", "De: {}"},
	{"Paese: {}", "Country: {}", "País: {}", "Land: {}", "Pays : {}", "País: {}"},
	{"Rispondi dall'email del sysop: la risposta arriva a chi ha scritto.", "Reply from the sysop email: the reply goes to the sender.", "Responde desde el correo del sysop: la respuesta llega a quien escribió.", "Antworte von der Sysop-E-Mail: die Antwort geht an den Absender.", "Réponds depuis l’e-mail du sysop : la réponse arrive à la personne qui a écrit.", "Responda a partir do e-mail do sysop: a resposta chega a quem escreveu."},
	{"Configurato in automatico: non devi fare niente. Ti avviso quando si collega.", "Set up automatically: you do not have to do anything. I will tell you when it connects.", "Configurado automáticamente: no tienes que hacer nada. Te aviso cuando se conecte.", "Automatisch eingerichtet: du musst nichts tun. Ich melde mich, wenn er sich verbindet.", "Configuré automatiquement : tu n’as rien à faire. Je te préviens quand il se connecte.", "Configurado automaticamente: não precisa de fazer nada. Aviso quando se ligar."},
	{"Non automatica: {}. Decidi tu in Rete → Richieste ricevute.", "Not automatic: {}. It is up to you in Network → Requests received.", "No automática: {}. Decides tú en Red → Solicitudes recibidas.", "Nicht automatisch: {}. Du entscheidest unter Netzwerk → Eingegangene Anfragen.", "Pas automatique : {}. À toi de décider dans Réseau → Demandes reçues.", "Não automática: {}. Decide você em Rede → Pedidos recebidos."},
	{"Da gestire in Rete → Richieste ricevute.", "To handle in Network → Requests received.", "Para gestionar en Red → Solicitudes recibidas.", "Zu bearbeiten unter Netzwerk → Eingegangene Anfragen.", "À traiter dans Réseau → Demandes reçues.", "Para tratar em Rede → Pedidos recebidos."},
	{"Nuovo utente registrato dal web", "New user registered on the web", "Nuevo usuario registrado en la web", "Neuer Benutzer im Web registriert", "Nouvel utilisateur inscrit sur le web", "Novo utilizador registado na web"},
	{"Una persona si è iscritta ed ha confermato l'email: da ora può collegarsi al nodo e inviare spot. Non devi fare nulla. Non è un partner: i nodi partner arrivano come «richiesta di collegamento».", "A person signed up and confirmed their email: from now on they can connect to the node and send spots. You do not have to do anything. This is not a partner: partner nodes arrive as a «link request».", "Una persona se inscribió y confirmó su correo: desde ahora puede conectarse al nodo y enviar spots. No tienes que hacer nada. No es un partner: los nodos partner llegan como «solicitud de enlace».", "Eine Person hat sich angemeldet und ihre E-Mail bestätigt: ab jetzt kann sie sich mit dem Knoten verbinden und Spots senden. Du musst nichts tun. Das ist kein Partner: Partner-Knoten kommen als «Verbindungsanfrage».", "Une personne s’est inscrite et a confirmé son e-mail : elle peut désormais se connecter au nœud et envoyer des spots. Tu n’as rien à faire. Ce n’est pas un partenaire : les nœuds partenaires arrivent comme « demande de liaison ».", "Uma pessoa inscreveu-se e confirmou o e-mail: a partir de agora pode ligar-se ao nó e enviar spots. Não precisa de fazer nada. Não é um parceiro: os nós parceiros chegam como «pedido de ligação»."},
	{"Nome: {}", "Name: {}", "Nombre: {}", "Name: {}", "Nom : {}", "Nome: {}"},
	{"Località: {}", "Location: {}", "Localidad: {}", "Ort: {}", "Localité : {}", "Localidade: {}"},
	{"Programma che usa: {}", "Software used: {}", "Programa que usa: {}", "Verwendete Software: {}", "Logiciel utilisé : {}", "Programa que usa: {}"},
	{"Lingua: {}", "Language: {}", "Idioma: {}", "Sprache: {}", "Langue : {}", "Idioma: {}"},
	{"Indicativo: {}", "Callsign: {}", "Indicativo: {}", "Rufzeichen: {}", "Indicatif : {}", "Indicativo: {}"},
	{"Elenco: pannello sysop → Utenti → Utenti registrati.", "List: sysop panel → Users → Registered users.", "Lista: panel sysop → Usuarios → Usuarios registrados.", "Liste: Sysop-Panel → Benutzer → Registrierte Benutzer.", "Liste : panneau sysop → Utilisateurs → Utilisateurs inscrits.", "Lista: painel sysop → Utilizadores → Utilizadores registados."},
}

type sysopPattern struct {
	re  *regexp.Regexp
	tr  [6]string
	cnt int
}

var (
	sysopExact   = map[string][6]string{}
	sysopPattens []sysopPattern
)

func init() {
	for _, row := range sysopDict {
		if !strings.Contains(row[0], "{}") {
			sysopExact[row[0]] = row
			continue
		}
		parts := strings.Split(row[0], "{}")
		quoted := make([]string, len(parts))
		for i, p := range parts {
			quoted[i] = regexp.QuoteMeta(p)
		}
		sysopPattens = append(sysopPattens, sysopPattern{re: regexp.MustCompile("(?s)^" + strings.Join(quoted, "(.*?)") + "$"), tr: row, cnt: len(parts) - 1})
	}
}

// sysopTr traduce nella lingua del sysop un testo scritto in italiano. Un testo che non è nel dizionario resta com'è.
func sysopTr(text string) string { return sysopTrIn(currentSysopLang(), text) }

func sysopTrIn(lang, text string) string {
	index := sysopLangIndex(lang)
	if index == 0 || text == "" {
		return text
	}
	if row, ok := sysopExact[text]; ok {
		return row[index]
	}
	for _, p := range sysopPattens {
		m := p.re.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		out := p.tr[index]
		for _, value := range m[1:] {
			out = strings.Replace(out, "{}", sysopTrIn(lang, value), 1)
		}
		return out
	}
	return text
}
