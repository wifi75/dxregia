package main

import "fmt"

// Catalogo del supporto automatico: per ogni problema che la diagnosi (partner_diagnosis.go) sa riconoscere con certezza,
// l'email che spiega al partner cosa non va e come si sistema, in sei lingue. Le stesse voci alimentano la pagina di supporto.
// Segnaposto: {call} {node} {name} (come nelle altre email), {host} {port} (l'indirizzo del partner che abbiamo provato),
// {ourhost} {ourport} (l'indirizzo del nostro nodo, per chi deve chiamarci lui).
// Il caso diagReachable non ha email: il nodo risponde, ma senza leggere il motivo del rifiuto non si può dire cosa correggere.

type supportText struct {
	Subject, Title, Intro string
	Steps                 []string
}

type supportCommon struct {
	StepsTitle, TestedAt                         string
	ResolvedSubject, ResolvedTitle, ResolvedText string
	AgainSubject, AgainText                      string // richiamo: il problema già segnalato persiste
}

// supportProblems è l'ordine in cui il catalogo si mostra nella pagina di supporto.
var supportProblems = []string{diagPasswordRejected, diagPasswordTimeout, diagWrongCallsign, diagNoHost, diagDNS, diagPrivate, diagCDN, diagRefused, diagTimeout, diagNoPrompt}

// callsUs dice se i dati utili al partner sono quelli del nostro nodo (a cui deve collegarsi) invece del suo indirizzo.
func callsUs(code string) bool {
	return code == diagNoHost || code == diagPasswordRejected || code == diagPasswordTimeout || code == diagWrongCallsign
}

func supportTextFor(lang, code string) (supportText, bool) {
	texts, ok := supportTexts[normalizeLang(lang)]
	if !ok {
		texts = supportTexts["en"]
	}
	text, ok := texts[code]
	return text, ok
}

func supportCommonFor(lang string) supportCommon {
	if common, ok := supportCommons[normalizeLang(lang)]; ok {
		return common
	}
	return supportCommons["en"]
}

var supportCommons = map[string]supportCommon{
	"it": {StepsTitle: "Cosa fare", TestedAt: "Controllo eseguito il",
		ResolvedSubject: "DXRegia · {call} è di nuovo collegato", ResolvedTitle: "Collegamento ripristinato",
		ResolvedText: "Il tuo nodo {call} è di nuovo collegato a {node}: il problema è risolto. Grazie per averlo sistemato!",
		AgainSubject: "Promemoria · ", AgainText: "Ti avevamo già scritto per questo problema e, dai nostri controlli, è ancora presente: probabilmente la correzione non è stata completata o il problema si è ripresentato. Ecco di nuovo cosa controllare. "},
	"en": {StepsTitle: "What to do", TestedAt: "Checked on",
		ResolvedSubject: "DXRegia · {call} is connected again", ResolvedTitle: "Connection restored",
		ResolvedText: "Your node {call} is connected to {node} again: the problem is solved. Thanks for fixing it!",
		AgainSubject: "Reminder · ", AgainText: "We already wrote to you about this problem and our checks show it is still there: the fix was probably not completed, or the problem came back. Here is what to check again. "},
	"es": {StepsTitle: "Qué hacer", TestedAt: "Revisión realizada el",
		ResolvedSubject: "DXRegia · {call} vuelve a estar conectado", ResolvedTitle: "Conexión restablecida",
		ResolvedText: "Tu nodo {call} vuelve a estar conectado a {node}: el problema está resuelto. ¡Gracias por arreglarlo!",
		AgainSubject: "Recordatorio · ", AgainText: "Ya te escribimos por este problema y nuestras comprobaciones muestran que sigue presente: probablemente la corrección no se completó o el problema ha vuelto. Esto es lo que debes revisar de nuevo. "},
	"de": {StepsTitle: "Was zu tun ist", TestedAt: "Geprüft am",
		ResolvedSubject: "DXRegia · {call} ist wieder verbunden", ResolvedTitle: "Verbindung wiederhergestellt",
		ResolvedText: "Dein Knoten {call} ist wieder mit {node} verbunden: das Problem ist behoben. Danke fürs Beheben!",
		AgainSubject: "Erinnerung · ", AgainText: "Wir haben dir wegen dieses Problems bereits geschrieben, und unsere Prüfungen zeigen, dass es weiterhin besteht: Die Korrektur wurde wohl nicht abgeschlossen oder das Problem ist zurück. Das ist noch einmal zu prüfen. "},
	"fr": {StepsTitle: "Que faire", TestedAt: "Vérification effectuée le",
		ResolvedSubject: "DXRegia · {call} est de nouveau connecté", ResolvedTitle: "Connexion rétablie",
		ResolvedText: "Ton nœud {call} est de nouveau connecté à {node} : le problème est résolu. Merci de l’avoir réglé !",
		AgainSubject: "Rappel · ", AgainText: "Nous t’avons déjà écrit à propos de ce problème et nos vérifications montrent qu’il persiste : la correction n’a probablement pas été terminée ou le problème est revenu. Voici de nouveau ce qu’il faut vérifier. "},
	"pt": {StepsTitle: "O que fazer", TestedAt: "Verificação feita em",
		ResolvedSubject: "DXRegia · {call} está novamente ligado", ResolvedTitle: "Ligação restabelecida",
		ResolvedText: "O teu nó {call} está novamente ligado a {node}: o problema ficou resolvido. Obrigado por o corrigires!",
		AgainSubject: "Lembrete · ", AgainText: "Já te escrevemos sobre este problema e as nossas verificações mostram que continua presente: a correção provavelmente não foi concluída ou o problema voltou. Eis de novo o que verificar. "},
}

var supportTexts = map[string]map[string]supportText{
	"it": {
		diagNoHost: {Subject: "DXRegia · {call}: il tuo nodo non si è ancora collegato a {node}", Title: "Il tuo nodo non è ancora collegato",
			Intro: "Non abbiamo un indirizzo a cui chiamare il tuo nodo, quindi deve essere il tuo nodo a collegarsi a {node}, e finora non vediamo nessuna connessione.",
			Steps: []string{"Sul tuo nodo configura il collegamento verso {ourhost}, porta {ourport}, come nodo DXSpider.",
				"Accedi con il nominativo {call} (con il suo SSID) e la password ricevuta nell’email di istruzioni.",
				"Avvia il collegamento e controlla che {node} compaia tra le connessioni attive."}},
		diagDNS: {Subject: "DXRegia · {call}: non troviamo l’indirizzo {host}", Title: "Il nome del tuo nodo non si risolve",
			Intro: "Dal nostro nodo il nome {host} non si risolve: non sappiamo a quale indirizzo chiamarti.",
			Steps: []string{"Controlla che il nome {host} esista e punti all’IP attuale del tuo nodo (con un DNS dinamico, che l’aggiornamento funzioni).",
				"Se il nome è sbagliato, scrivici quello corretto.",
				"Quando il nome risponde, il nostro nodo ti richiama da solo."}},
		diagPrivate: {Subject: "DXRegia · {call}: l’indirizzo {host} non è raggiungibile da Internet", Title: "L’indirizzo del tuo nodo è privato",
			Intro: "L’indirizzo di {host} appartiene a una rete locale: da Internet non si può raggiungere, quindi non riusciamo a chiamarti.",
			Steps: []string{"Usa il tuo indirizzo pubblico, oppure un nome DNS che punti all’IP pubblico del tuo router.",
				"Sul router apri la porta {port} (TCP) e inoltrala al computer del nodo.",
				"Scrivici il nuovo indirizzo."}},
		diagCDN: {Subject: "DXRegia · {call}: {host} passa da un proxy che blocca il telnet", Title: "Il tuo nome passa da un proxy Cloudflare",
			Intro: "Il nome {host} passa da un proxy Cloudflare, che inoltra solo il traffico web e non il telnet: per noi la porta {port} risulta chiusa.",
			Steps: []string{"Nel pannello DNS di Cloudflare imposta il record di {host} su «Solo DNS» (nuvola grigia).",
				"Controlla che la porta {port} sia aperta sul router verso il nodo.",
				"Appena il record punta direttamente al tuo IP, il nostro nodo ti richiama da solo."}},
		diagRefused: {Subject: "DXRegia · {call}: la porta {port} del tuo nodo è chiusa", Title: "La porta del tuo nodo è chiusa",
			Intro: "L’indirizzo {host} risponde, ma la porta {port} è chiusa: il tuo nodo non accetta collegamenti su quella porta.",
			Steps: []string{"Controlla che DXSpider sia in esecuzione e ascolti sulla porta {port}.",
				"Verifica che il firewall del computer non blocchi la porta {port}.",
				"Se la porta giusta è un’altra, scrivici il numero corretto."}},
		diagTimeout: {Subject: "DXRegia · {call}: il tuo nodo non risponde su {host}", Title: "Il tuo nodo non risponde",
			Intro: "Su {host}, porta {port}, non riceviamo nessuna risposta: di solito è un firewall o una porta non aperta sul router.",
			Steps: []string{"Apri sul router la porta {port} (TCP) e inoltrala al computer del nodo.",
				"Controlla che il firewall del computer e quello del provider non la blocchino.",
				"Verifica che l’IP pubblico non sia cambiato e che il nodo sia acceso."}},
		diagNoPrompt: {Subject: "DXRegia · {call}: sulla porta {port} non risponde un nodo DX Cluster", Title: "La porta non risponde come un DX Cluster",
			Intro: "La porta {port} di {host} si apre, ma non risponde un nodo DX Cluster che chiede il login: forse è la porta sbagliata o risponde un altro servizio.",
			Steps: []string{"Controlla qual è la porta telnet del tuo DXSpider (di solito 7300 o 8000).",
				"Verifica che sulla porta {port} non risponda un altro programma.",
				"Scrivici la porta giusta."}},
	},
	"en": {
		diagNoHost: {Subject: "DXRegia · {call}: your node has not connected to {node} yet", Title: "Your node is not connected yet",
			Intro: "We have no address to call your node at, so your node has to connect to {node}, and so far we see no connection.",
			Steps: []string{"On your node, set up the link to {ourhost}, port {ourport}, as a DXSpider node.",
				"Log in with the callsign {call} (with its SSID) and the password from the instructions email.",
				"Start the link and check that {node} shows up among your active connections."}},
		diagDNS: {Subject: "DXRegia · {call}: we cannot find the address {host}", Title: "Your node’s name does not resolve",
			Intro: "From our node the name {host} does not resolve: we do not know which address to call.",
			Steps: []string{"Check that the name {host} exists and points to your node’s current IP (with dynamic DNS, that the update works).",
				"If the name is wrong, write to us with the correct one.",
				"Once the name answers, our node calls you again by itself."}},
		diagPrivate: {Subject: "DXRegia · {call}: the address {host} cannot be reached from the Internet", Title: "Your node’s address is private",
			Intro: "The address of {host} belongs to a local network: it cannot be reached from the Internet, so we cannot call you.",
			Steps: []string{"Use your public address, or a DNS name that points to your router’s public IP.",
				"On the router, open port {port} (TCP) and forward it to the node’s computer.",
				"Write to us with the new address."}},
		diagCDN: {Subject: "DXRegia · {call}: {host} goes through a proxy that blocks telnet", Title: "Your name goes through a Cloudflare proxy",
			Intro: "The name {host} goes through a Cloudflare proxy, which only forwards web traffic and not telnet: for us port {port} looks closed.",
			Steps: []string{"In Cloudflare’s DNS panel set the record for {host} to “DNS only” (grey cloud).",
				"Check that port {port} is open on the router towards the node.",
				"As soon as the record points straight to your IP, our node calls you again by itself."}},
		diagRefused: {Subject: "DXRegia · {call}: port {port} on your node is closed", Title: "Your node’s port is closed",
			Intro: "The address {host} answers, but port {port} is closed: your node does not accept connections on that port.",
			Steps: []string{"Check that DXSpider is running and listening on port {port}.",
				"Make sure the computer’s firewall does not block port {port}.",
				"If the right port is a different one, write to us with the correct number."}},
		diagTimeout: {Subject: "DXRegia · {call}: your node does not answer on {host}", Title: "Your node does not answer",
			Intro: "On {host}, port {port}, we get no answer: it is usually a firewall or a port not opened on the router.",
			Steps: []string{"Open port {port} (TCP) on the router and forward it to the node’s computer.",
				"Check that neither the computer’s firewall nor your provider’s blocks it.",
				"Make sure your public IP has not changed and the node is switched on."}},
		diagNoPrompt: {Subject: "DXRegia · {call}: no DX Cluster node answers on port {port}", Title: "The port does not answer like a DX Cluster",
			Intro: "Port {port} of {host} opens, but no DX Cluster node asking for a login answers: it may be the wrong port, or another service is answering.",
			Steps: []string{"Check the telnet port of your DXSpider (usually 7300 or 8000).",
				"Make sure no other program answers on port {port}.",
				"Write to us with the right port."}},
	},
	"es": {
		diagNoHost: {Subject: "DXRegia · {call}: tu nodo todavía no se ha conectado a {node}", Title: "Tu nodo todavía no está conectado",
			Intro: "No tenemos una dirección a la que llamar a tu nodo, así que tu nodo debe conectarse a {node}, y hasta ahora no vemos ninguna conexión.",
			Steps: []string{"En tu nodo configura el enlace hacia {ourhost}, puerto {ourport}, como nodo DXSpider.",
				"Entra con el indicativo {call} (con su SSID) y la contraseña del correo de instrucciones.",
				"Inicia el enlace y comprueba que {node} aparece entre las conexiones activas."}},
		diagDNS: {Subject: "DXRegia · {call}: no encontramos la dirección {host}", Title: "El nombre de tu nodo no se resuelve",
			Intro: "Desde nuestro nodo el nombre {host} no se resuelve: no sabemos a qué dirección llamar.",
			Steps: []string{"Comprueba que el nombre {host} exista y apunte a la IP actual de tu nodo (con DNS dinámico, que la actualización funcione).",
				"Si el nombre es incorrecto, escríbenos el correcto.",
				"Cuando el nombre responda, nuestro nodo te vuelve a llamar solo."}},
		diagPrivate: {Subject: "DXRegia · {call}: la dirección {host} no es accesible desde Internet", Title: "La dirección de tu nodo es privada",
			Intro: "La dirección de {host} pertenece a una red local: no se puede alcanzar desde Internet, así que no podemos llamarte.",
			Steps: []string{"Usa tu dirección pública, o un nombre DNS que apunte a la IP pública de tu router.",
				"En el router abre el puerto {port} (TCP) y redirígelo al ordenador del nodo.",
				"Escríbenos la nueva dirección."}},
		diagCDN: {Subject: "DXRegia · {call}: {host} pasa por un proxy que bloquea el telnet", Title: "Tu nombre pasa por un proxy de Cloudflare",
			Intro: "El nombre {host} pasa por un proxy de Cloudflare, que solo reenvía tráfico web y no telnet: para nosotros el puerto {port} aparece cerrado.",
			Steps: []string{"En el panel DNS de Cloudflare pon el registro de {host} en «Solo DNS» (nube gris).",
				"Comprueba que el puerto {port} esté abierto en el router hacia el nodo.",
				"En cuanto el registro apunte directamente a tu IP, nuestro nodo te vuelve a llamar solo."}},
		diagRefused: {Subject: "DXRegia · {call}: el puerto {port} de tu nodo está cerrado", Title: "El puerto de tu nodo está cerrado",
			Intro: "La dirección {host} responde, pero el puerto {port} está cerrado: tu nodo no acepta conexiones en ese puerto.",
			Steps: []string{"Comprueba que DXSpider esté en marcha y escuche en el puerto {port}.",
				"Verifica que el cortafuegos del ordenador no bloquee el puerto {port}.",
				"Si el puerto correcto es otro, escríbenos el número correcto."}},
		diagTimeout: {Subject: "DXRegia · {call}: tu nodo no responde en {host}", Title: "Tu nodo no responde",
			Intro: "En {host}, puerto {port}, no recibimos ninguna respuesta: suele ser un cortafuegos o un puerto sin abrir en el router.",
			Steps: []string{"Abre en el router el puerto {port} (TCP) y redirígelo al ordenador del nodo.",
				"Comprueba que ni el cortafuegos del ordenador ni el del proveedor lo bloqueen.",
				"Verifica que la IP pública no haya cambiado y que el nodo esté encendido."}},
		diagNoPrompt: {Subject: "DXRegia · {call}: en el puerto {port} no responde un nodo DX Cluster", Title: "El puerto no responde como un DX Cluster",
			Intro: "El puerto {port} de {host} se abre, pero no responde un nodo DX Cluster que pida el login: quizá sea el puerto equivocado o responda otro servicio.",
			Steps: []string{"Comprueba cuál es el puerto telnet de tu DXSpider (normalmente 7300 u 8000).",
				"Verifica que en el puerto {port} no responda otro programa.",
				"Escríbenos el puerto correcto."}},
	},
	"de": {
		diagNoHost: {Subject: "DXRegia · {call}: dein Knoten hat sich noch nicht mit {node} verbunden", Title: "Dein Knoten ist noch nicht verbunden",
			Intro: "Wir haben keine Adresse, unter der wir deinen Knoten anrufen können. Dein Knoten muss sich also mit {node} verbinden, und bisher sehen wir keine Verbindung.",
			Steps: []string{"Richte auf deinem Knoten die Verbindung zu {ourhost}, Port {ourport}, als DXSpider-Knoten ein.",
				"Melde dich mit dem Rufzeichen {call} (mit SSID) und dem Passwort aus der Anleitungs-E-Mail an.",
				"Starte die Verbindung und prüfe, ob {node} unter den aktiven Verbindungen erscheint."}},
		diagDNS: {Subject: "DXRegia · {call}: wir finden die Adresse {host} nicht", Title: "Der Name deines Knotens wird nicht aufgelöst",
			Intro: "Von unserem Knoten aus wird der Name {host} nicht aufgelöst: wir wissen nicht, welche Adresse wir anrufen sollen.",
			Steps: []string{"Prüfe, ob der Name {host} existiert und auf die aktuelle IP deines Knotens zeigt (bei dynamischem DNS: ob die Aktualisierung funktioniert).",
				"Ist der Name falsch, schreib uns den richtigen.",
				"Sobald der Name antwortet, ruft unser Knoten dich von selbst wieder an."}},
		diagPrivate: {Subject: "DXRegia · {call}: die Adresse {host} ist aus dem Internet nicht erreichbar", Title: "Die Adresse deines Knotens ist privat",
			Intro: "Die Adresse von {host} gehört zu einem lokalen Netz: aus dem Internet ist sie nicht erreichbar, daher können wir dich nicht anrufen.",
			Steps: []string{"Verwende deine öffentliche Adresse oder einen DNS-Namen, der auf die öffentliche IP deines Routers zeigt.",
				"Öffne am Router den Port {port} (TCP) und leite ihn an den Rechner des Knotens weiter.",
				"Schreib uns die neue Adresse."}},
		diagCDN: {Subject: "DXRegia · {call}: {host} läuft über einen Proxy, der Telnet blockiert", Title: "Dein Name läuft über einen Cloudflare-Proxy",
			Intro: "Der Name {host} läuft über einen Cloudflare-Proxy, der nur Web-Verkehr und kein Telnet weiterleitet: für uns erscheint Port {port} geschlossen.",
			Steps: []string{"Setze im DNS-Bereich von Cloudflare den Eintrag von {host} auf „Nur DNS“ (graue Wolke).",
				"Prüfe, ob Port {port} am Router zum Knoten hin offen ist.",
				"Sobald der Eintrag direkt auf deine IP zeigt, ruft unser Knoten dich von selbst wieder an."}},
		diagRefused: {Subject: "DXRegia · {call}: Port {port} deines Knotens ist geschlossen", Title: "Der Port deines Knotens ist geschlossen",
			Intro: "Die Adresse {host} antwortet, aber Port {port} ist geschlossen: dein Knoten nimmt auf diesem Port keine Verbindungen an.",
			Steps: []string{"Prüfe, ob DXSpider läuft und auf Port {port} lauscht.",
				"Stelle sicher, dass die Firewall des Rechners Port {port} nicht blockiert.",
				"Ist der richtige Port ein anderer, schreib uns die richtige Nummer."}},
		diagTimeout: {Subject: "DXRegia · {call}: dein Knoten antwortet nicht auf {host}", Title: "Dein Knoten antwortet nicht",
			Intro: "Auf {host}, Port {port}, erhalten wir keine Antwort: meist ist es eine Firewall oder ein am Router nicht geöffneter Port.",
			Steps: []string{"Öffne am Router den Port {port} (TCP) und leite ihn an den Rechner des Knotens weiter.",
				"Prüfe, ob weder die Firewall des Rechners noch die deines Providers ihn blockiert.",
				"Stelle sicher, dass sich die öffentliche IP nicht geändert hat und der Knoten eingeschaltet ist."}},
		diagNoPrompt: {Subject: "DXRegia · {call}: auf Port {port} antwortet kein DX-Cluster-Knoten", Title: "Der Port antwortet nicht wie ein DX Cluster",
			Intro: "Port {port} von {host} öffnet sich, aber es antwortet kein DX-Cluster-Knoten mit Login-Abfrage: vielleicht ist es der falsche Port oder ein anderer Dienst antwortet.",
			Steps: []string{"Prüfe, welcher Telnet-Port bei deinem DXSpider eingestellt ist (meist 7300 oder 8000).",
				"Stelle sicher, dass auf Port {port} kein anderes Programm antwortet.",
				"Schreib uns den richtigen Port."}},
	},
	"fr": {
		diagNoHost: {Subject: "DXRegia · {call} : ton nœud ne s’est pas encore connecté à {node}", Title: "Ton nœud n’est pas encore connecté",
			Intro: "Nous n’avons pas d’adresse où appeler ton nœud : c’est donc à ton nœud de se connecter à {node}, et pour l’instant nous ne voyons aucune connexion.",
			Steps: []string{"Sur ton nœud, configure la liaison vers {ourhost}, port {ourport}, comme nœud DXSpider.",
				"Connecte-toi avec l’indicatif {call} (avec son SSID) et le mot de passe de l’e-mail d’instructions.",
				"Lance la liaison et vérifie que {node} apparaît parmi les connexions actives."}},
		diagDNS: {Subject: "DXRegia · {call} : nous ne trouvons pas l’adresse {host}", Title: "Le nom de ton nœud ne se résout pas",
			Intro: "Depuis notre nœud, le nom {host} ne se résout pas : nous ne savons pas quelle adresse appeler.",
			Steps: []string{"Vérifie que le nom {host} existe et pointe vers l’IP actuelle de ton nœud (avec un DNS dynamique, que la mise à jour fonctionne).",
				"Si le nom est faux, écris-nous le bon.",
				"Dès que le nom répond, notre nœud te rappelle tout seul."}},
		diagPrivate: {Subject: "DXRegia · {call} : l’adresse {host} n’est pas joignable depuis Internet", Title: "L’adresse de ton nœud est privée",
			Intro: "L’adresse de {host} appartient à un réseau local : elle n’est pas joignable depuis Internet, nous ne pouvons donc pas t’appeler.",
			Steps: []string{"Utilise ton adresse publique, ou un nom DNS qui pointe vers l’IP publique de ton routeur.",
				"Sur le routeur, ouvre le port {port} (TCP) et redirige-le vers l’ordinateur du nœud.",
				"Écris-nous la nouvelle adresse."}},
		diagCDN: {Subject: "DXRegia · {call} : {host} passe par un proxy qui bloque le telnet", Title: "Ton nom passe par un proxy Cloudflare",
			Intro: "Le nom {host} passe par un proxy Cloudflare, qui ne transmet que le trafic web et pas le telnet : pour nous le port {port} semble fermé.",
			Steps: []string{"Dans le panneau DNS de Cloudflare, mets l’enregistrement de {host} sur « DNS uniquement » (nuage gris).",
				"Vérifie que le port {port} est ouvert sur le routeur vers le nœud.",
				"Dès que l’enregistrement pointe directement vers ton IP, notre nœud te rappelle tout seul."}},
		diagRefused: {Subject: "DXRegia · {call} : le port {port} de ton nœud est fermé", Title: "Le port de ton nœud est fermé",
			Intro: "L’adresse {host} répond, mais le port {port} est fermé : ton nœud n’accepte pas de connexions sur ce port.",
			Steps: []string{"Vérifie que DXSpider tourne et écoute sur le port {port}.",
				"Assure-toi que le pare-feu de l’ordinateur ne bloque pas le port {port}.",
				"Si le bon port est un autre, écris-nous le bon numéro."}},
		diagTimeout: {Subject: "DXRegia · {call} : ton nœud ne répond pas sur {host}", Title: "Ton nœud ne répond pas",
			Intro: "Sur {host}, port {port}, nous ne recevons aucune réponse : c’est en général un pare-feu ou un port non ouvert sur le routeur.",
			Steps: []string{"Ouvre sur le routeur le port {port} (TCP) et redirige-le vers l’ordinateur du nœud.",
				"Vérifie que ni le pare-feu de l’ordinateur ni celui de ton fournisseur ne le bloquent.",
				"Assure-toi que l’IP publique n’a pas changé et que le nœud est allumé."}},
		diagNoPrompt: {Subject: "DXRegia · {call} : aucun nœud DX Cluster ne répond sur le port {port}", Title: "Le port ne répond pas comme un DX Cluster",
			Intro: "Le port {port} de {host} s’ouvre, mais aucun nœud DX Cluster demandant le login ne répond : c’est peut-être le mauvais port, ou un autre service répond.",
			Steps: []string{"Vérifie quel est le port telnet de ton DXSpider (en général 7300 ou 8000).",
				"Assure-toi qu’aucun autre programme ne répond sur le port {port}.",
				"Écris-nous le bon port."}},
	},
	"pt": {
		diagNoHost: {Subject: "DXRegia · {call}: o teu nó ainda não se ligou a {node}", Title: "O teu nó ainda não está ligado",
			Intro: "Não temos um endereço para chamar o teu nó, por isso é o teu nó que tem de se ligar a {node}, e até agora não vemos nenhuma ligação.",
			Steps: []string{"No teu nó configura a ligação a {ourhost}, porta {ourport}, como nó DXSpider.",
				"Entra com o indicativo {call} (com o respetivo SSID) e a palavra-passe do e-mail de instruções.",
				"Inicia a ligação e confirma que {node} aparece entre as ligações ativas."}},
		diagDNS: {Subject: "DXRegia · {call}: não encontramos o endereço {host}", Title: "O nome do teu nó não resolve",
			Intro: "A partir do nosso nó o nome {host} não resolve: não sabemos para que endereço chamar.",
			Steps: []string{"Verifica se o nome {host} existe e aponta para o IP atual do teu nó (com DNS dinâmico, que a atualização funcione).",
				"Se o nome estiver errado, escreve-nos o correto.",
				"Quando o nome responder, o nosso nó volta a chamar-te sozinho."}},
		diagPrivate: {Subject: "DXRegia · {call}: o endereço {host} não é acessível pela Internet", Title: "O endereço do teu nó é privado",
			Intro: "O endereço de {host} pertence a uma rede local: não se consegue alcançar pela Internet, por isso não conseguimos chamar-te.",
			Steps: []string{"Usa o teu endereço público, ou um nome DNS que aponte para o IP público do teu router.",
				"No router abre a porta {port} (TCP) e encaminha-a para o computador do nó.",
				"Escreve-nos o novo endereço."}},
		diagCDN: {Subject: "DXRegia · {call}: {host} passa por um proxy que bloqueia o telnet", Title: "O teu nome passa por um proxy Cloudflare",
			Intro: "O nome {host} passa por um proxy Cloudflare, que só reencaminha tráfego web e não telnet: para nós a porta {port} aparece fechada.",
			Steps: []string{"No painel DNS da Cloudflare põe o registo de {host} em «Só DNS» (nuvem cinzenta).",
				"Verifica se a porta {port} está aberta no router para o nó.",
				"Assim que o registo apontar diretamente para o teu IP, o nosso nó volta a chamar-te sozinho."}},
		diagRefused: {Subject: "DXRegia · {call}: a porta {port} do teu nó está fechada", Title: "A porta do teu nó está fechada",
			Intro: "O endereço {host} responde, mas a porta {port} está fechada: o teu nó não aceita ligações nessa porta.",
			Steps: []string{"Verifica se o DXSpider está em execução e a escutar na porta {port}.",
				"Confirma que a firewall do computador não bloqueia a porta {port}.",
				"Se a porta certa for outra, escreve-nos o número correto."}},
		diagTimeout: {Subject: "DXRegia · {call}: o teu nó não responde em {host}", Title: "O teu nó não responde",
			Intro: "Em {host}, porta {port}, não recebemos nenhuma resposta: costuma ser uma firewall ou uma porta não aberta no router.",
			Steps: []string{"Abre no router a porta {port} (TCP) e encaminha-a para o computador do nó.",
				"Verifica se nem a firewall do computador nem a do operador a bloqueiam.",
				"Confirma que o IP público não mudou e que o nó está ligado."}},
		diagNoPrompt: {Subject: "DXRegia · {call}: na porta {port} não responde um nó DX Cluster", Title: "A porta não responde como um DX Cluster",
			Intro: "A porta {port} de {host} abre, mas não responde um nó DX Cluster a pedir o login: talvez seja a porta errada ou responda outro serviço.",
			Steps: []string{"Verifica qual é a porta telnet do teu DXSpider (normalmente 7300 ou 8000).",
				"Confirma que na porta {port} não responde outro programa.",
				"Escreve-nos a porta certa."}},
	},
}

// supportContext sono i dati che riempiono i segnaposto: il partner, il suo indirizzo provato e il nostro per chi deve chiamarci.
type supportContext struct {
	Call, Node, Name, Host string
	Port                   int
	OurHost                string
	OurPort                int
	Again                  bool   // seconda segnalazione dello stesso problema: l'email dice che persiste
	Seen                   string // il nominativo con cui il partner si è presentato, se diverso da quello registrato
}

func (c supportContext) values() map[string]string {
	v := mailValues(c.Call, c.Node, c.Name, c.Host, c.Port)
	v["ourhost"], v["ourport"], v["seen"] = c.OurHost, fmt.Sprint(c.OurPort), c.Seen
	return v
}

// mailSupportProblem è l'email che dice al partner cosa non va. Restituisce false se per quel caso non c'è un messaggio.
func mailSupportProblem(lang, code string, c supportContext, checkedAt string) (mailContent, bool) {
	text, ok := supportTextFor(lang, code)
	if !ok {
		return mailContent{}, false
	}
	s, common, v := textsFor(lang), supportCommonFor(lang), c.values()
	steps := make([]string, 0, len(text.Steps))
	for _, step := range text.Steps {
		steps = append(steps, fill(step, v))
	}
	rows := []mailRow{{s.LCall, c.Call, false}}
	if callsUs(code) {
		rows = append(rows, mailRow{s.LNode, c.Node, false})
		if c.OurHost != "" {
			rows = append(rows, mailRow{s.LHost, c.OurHost, false}, mailRow{s.LPort, fmt.Sprint(c.OurPort), false})
		}
	} else {
		rows = append(rows, mailRow{s.LHost, c.Host, false}, mailRow{s.LPort, fmt.Sprint(c.Port), false})
	}
	rows = append(rows, mailRow{common.TestedAt, checkedAt, false})
	subject, intro := fill(text.Subject, v), fill(text.Intro, v)
	if c.Again {
		subject, intro = common.AgainSubject+subject, common.AgainText+intro
	}
	return renderMail(subject, mailBlocks{
		Preheader: fill(text.Title, v), Title: fill(text.Title, v), Hello: fill(s.Hello, v), Intro: intro,
		DataTitle: s.DataTitle, Rows: rows, Tone: "warn", Lang: lang,
		StepsTitle: common.StepsTitle, Steps: steps, Footer: s.Footer, Auto: fill(s.AutoNote, v),
	}), true
}

// mailSupportResolved è l'email che chiude il giro quando il partner, dopo il nostro messaggio, si è collegato.
func mailSupportResolved(lang string, c supportContext) mailContent {
	s, common, v := textsFor(lang), supportCommonFor(lang), c.values()
	return renderMail(fill(common.ResolvedSubject, v), mailBlocks{
		Preheader: fill(common.ResolvedTitle, v), Title: common.ResolvedTitle, Hello: fill(s.Hello, v), Intro: fill(common.ResolvedText, v),
		Tone: "ok", Lang: lang, Footer: s.Footer, Auto: fill(s.AutoNote, v),
	})
}

// mailSupportSysopNote avvisa il sysop (in italiano) che il robot ha finito i tentativi con un partner.
func mailSupportSysopNote(call, code string) mailContent {
	cause := code
	if text, ok := supportTextFor("it", code); ok {
		cause = fill(text.Title, map[string]string{"call": call})
	}
	return renderMail("Il robot ha smesso di scrivere a "+call, mailBlocks{
		Preheader: "Il problema di " + call + " c'è ancora", Title: "Il problema di " + call + " c'è ancora",
		Hello: "Ciao,", Intro: "Ho scritto a " + call + " due volte (l'email e un richiamo) e il problema c'è ancora: " + cause + ". Non gli scrivo più per questo problema. Decidi tu: contattalo in un altro modo oppure toglilo dai partner. Se si ricollega, lo vedrai da solo.",
		Tone: "warn", Badge: "ROBOT DI SUPPORTO", Lang: "it",
	})
}
