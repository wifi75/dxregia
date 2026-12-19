# Operazioni del sysop

## Nodi partner

Per ogni collegamento mostrare nominativo, host e porta, tipo di nodo, direzione, stato, durata della sessione, ultimo traffico, ultimo errore e prossimo tentativo. Distinguere connesso, in connessione, in attesa di riconnessione, disconnesso e disabilitato. Lo stato deve venire da DXSpider e indicare quando l'ultima osservazione non è più attuale.

Il dettaglio mostra la cronologia delle connessioni e riconduce ai relativi eventi. Quando il motore fornisce il dato, distinguere errori DNS, TCP, login, protocollo e timeout. Offrire test di connessione, connessione, disconnessione e gestione della riconnessione. Registrare le azioni con esito e operatore.

### Aggiunta di un nodo partner

Da **Rete → Aggiungi nodo partner**, chiedere nominativo remoto, host e porta. Preselezionare il profilo DXSpider. Lasciare vuoto il campo obbligatorio Porta remota e accettare qualsiasi numero intero da 1 a 65535. Il valore 7300 puo comparire come esempio. Usare la porta inserita per la verifica TCP e la connessione, indipendentemente dalla porta del listener locale. Mostrare tipo di cluster, credenziali del collegamento e riconnessione nelle opzioni avanzate.

**Verifica indirizzo** controlla DNS e raggiungibilità TCP senza inviare credenziali. **Salva e connetti** salva la configurazione, avvia il collegamento e mostra nella stessa schermata la fase osservata. Indicare come riuscito il collegamento solo quando il motore lo conferma. Se il tentativo fallisce, conservare la definizione per correggerla o riprovare. Se il nodo remoto richiede una configurazione da parte del suo sysop, spiegarlo nel dettaglio del tentativo.

Verifica di usabilità: un sysop deve poter aggiungere un partner DXSpider conoscendo nominativo, host e porta, completare il flusso senza console e correggere una porta errata dalla stessa schermata. Provare con un nodo di laboratorio in ascolto su una porta diversa da 7300.

## Registro eventi

Vista cronologica con ricerca, filtri per periodo UTC, gravità, categoria e nominativo, dettaglio evento ed esportazione. Categorie iniziali: collegamenti, protocollo, spot e filtri, utenti e accessi, modifiche amministrative, servizio, installazione e aggiornamenti, backup e ripristino.

Mostrare origine, ora UTC, gravità, categoria, esito e identificativo di correlazione quando disponibile. Rendere configurabili conservazione e rotazione in base allo spazio disponibile. Separare il debug dettagliato dal funzionamento ordinario, con attivazione temporanea. Oscurare password, token e altri segreti anche nelle esportazioni. Mostrare quali eventi il motore consente di osservare e indicare eventuali interruzioni della raccolta.

## Configurazioni, backup e ripristino

- Conservare revisioni delle configurazioni con data, autore e confronto, includendo le impostazioni di DXSpider e DXRegia. Offrire importazione, esportazione e ripristino di una revisione.
- Offrire backup manuali e pianificati, rotazione, download autorizzato e una destinazione esterna configurabile. Mostrare ultimo esito, prossimo backup e log dei tentativi.
- Distinguere esportazione della sola configurazione e backup completo. Il backup completo comprende configurazione, utenti, filtri, definizioni dei partner e dati persistenti del nodo. Identificare versione, contenuto e integrità con un manifest. Proteggere eventuali segreti inclusi nel backup ed escluderli dalle esportazioni ordinarie.
- Prima del ripristino, verificare integrità e compatibilità, mostrare cosa verrà ripristinato e creare un backup dello stato corrente. Applicare il ripristino in modo da poter recuperare lo stato precedente se il servizio non riparte.

## Verifiche di accettazione

Simulare la caduta di un collegamento e verificare che stato, cronologia, prossimo tentativo ed evento del log concordino. Verificare filtri, esportazione e oscuramento dei dati sensibili. Ripristinare su un'installazione di prova e controllare che utenti, filtri e partner siano recuperati. Provare un archivio corrotto e un ripristino interrotto.

### Anagrafica dei nodi

La scheda sysop conserva indicativo, nome del nodo, referente, email, host e porta remota. La data di registrazione viene assegnata alla creazione. Le note vengono aggiunte allo storico con data e ora. La prima connessione verrà registrata dopo la conferma del link da Mojo.

## Dashboard sysop e traffico web

La dashboard legge da Mojo i nodi presenti e le relative sessioni. Mostra i partner registrati assenti come disconnessi soltanto se la fotografia di Mojo è recente. Le sessioni radioamatoriali riportano indicativo, canale Telnet o Web Mojo e orario di ingresso. Il registro amministrativo richiede password e codice TOTP. La prima volta si inserisce nell'app autenticatore la chiave mostrata dal pannello e si conferma un codice.

Il portale pubblico mostrerà soltanto il totale delle visite. Nella dashboard privata: visitatori attivi stimati, visite e pagine viste per intervallo, paese quando determinabile, dominio di provenienza, pagina d'ingresso e pagine consultate. I visitatori pubblici senza login sono anonimi. Un referrer assente o una localizzazione indisponibile devono apparire come dati mancanti. L'analytics deve tenere distinti visitatori web del portale e sessioni operatore aperte nel motore.

## Richieste dal portale

Il modulo pubblico /contatti permette di inviare un messaggio o chiedere un collegamento. La richiesta si conserva nella coda privata del sysop. Prepara scheda partner copia i campi e il messaggio nella scheda da verificare e salvare. Una richiesta ricevuta e una scheda salvata non equivalgono a un collegamento attivo.

Per la notifica al sysop, impostare DXREGIA_SMTP_ADDRESS (host:porta del provider SMTP), DXREGIA_SMTP_FROM, e se richiesti DXREGIA_SMTP_USER e DXREGIA_SMTP_PASSWORD nell'ambiente del backend. Per TLS implicito usa `DXREGIA_SMTP_TLS=implicit` (predefinito), normalmente sulla porta 465. Per i provider che richiedono STARTTLS usa `DXREGIA_SMTP_TLS=starttls`, normalmente sulla porta 587. DXRegia verifica il certificato prima di inviare credenziali o messaggi. Il destinatario è l'email sysop inserita nel wizard. Un worker invia le notifiche in coda e aggiorna l'esito. Impostare queste variabili anche nell'ambiente del container se si usa Docker. In assenza di SMTP le richieste restano consultabili dal pannello.

In alternativa alle variabili d'ambiente, il sysop può configurare il server di posta da Gestione → Server di posta: server e porta, cifratura, mittente, utente e password, con preset e invio di una email di prova. Le impostazioni sono in `local_data/dxregia-smtp.json` (file riservato, la password non viene mai restituita dall'API) e valgono subito senza riavvio. Se il file esiste ha priorità sulle variabili `DXREGIA_SMTP_*`; un file non valido disattiva l'invio invece di ripiegare in silenzio sull'ambiente.

In **Collegamenti → Richieste ricevute**, l’opzione **Configura da solo i nodi che chiedono il collegamento** elabora le richieste dal modulo pubblico per nuovi partner idonei. Servono SMTP e l’host e la porta Telnet pubblici. Dopo l’abilitazione in Mojo parte l’email con i dati e la password dedicata. Il limite predefinito è 10 configurazioni nelle ultime 24 ore. Se l’automazione è disattivata, puoi usare **Prepara scheda partner**. La verifica dell’indirizzo email del richiedente resta da implementare.

### Abilitazione in ingresso e conferme email

Nella scheda del partner scegli **Autenticazione in ingresso**. Con la password, l’email di istruzioni parte dopo la conferma locale di Mojo. Se un partner CC Cluster non può inviare la password all’apertura della sessione, puoi scegliere l’accesso senza password con un IP pubblico o nome host autorizzato. Il pannello propone l’host salvato nella scheda. Il DNS viene aggiornato circa ogni minuto e la risoluzione scade dopo cinque minuti senza aggiornamenti validi. Si confronta l’indirizzo effettivo del socket Telnet. Se il partner esce da un indirizzo diverso da quello a cui punta il suo host, usa il suo indirizzo di uscita effettivo.

Dopo l’invio delle istruzioni, DXRegia attende per un massimo di sette giorni una sessione attiva avviata dal partner. La conferma viene inviata al primo ingresso rilevato. Per le istruzioni con password, dopo cinque minuti può partire anche un avviso se l’ingresso non è ancora attivo. Una sessione in uscita non attiva la conferma. **Storico email partner** mostra il contenuto con le credenziali oscurate e l’esito SMTP. L’accettazione SMTP attesta la presa in carico del messaggio.

### Chi chiama chi nel modulo dei nodi

Chi compila «Gestisco un nodo» sceglie in modo obbligatorio tra due casi, e appena scrive l'indicativo del suo nodo le spiegazioni lo mostrano (per esempio «N2WQ-1 si collega a IU3WJQ-7»):

- **Si collega lui al tuo nodo**: non indica host né porta. DXRegia prepara l'accesso in ingresso e gli manda i dati per collegarsi. Non devi fare niente.
- **Si collega il tuo nodo a lui**: indica host e porta (e, se serve, la password del suo nodo). Il tuo nodo lo chiama da solo per circa due giorni (13 tentativi: subito, dopo 2, 10 e 30 minuti, 1, 2, 3 e 4 ore, poi ogni 6 ore), perché il partner configura il suo nodo solo dopo aver letto l'email; poi si ferma e la scheda lo segnala. Puoi anche premere **Connetti ora** in qualsiasi momento. Le richieste e il messaggio Telegram riportano sempre «Chi si collega a chi».

Chi usa CC Cluster, AR-Cluster o un altro programma non riceve lo script DXSpider, né nella pagina di conferma né nell'email: gli si dice di usare host, porta, nominativo e password nella configurazione dei collegamenti del suo programma.

### Collegamento in uscita e prova in ingresso

Per collegarti al partner, usa **Connetti ora** con la password remota se richiesta. Con **Riprova da solo se il collegamento cade**, il backend conserva le impostazioni e distanzia i tentativi di almeno due minuti. Se host o porta cambiano, la riconnessione resta sospesa finché non salvi le nuove impostazioni.

Se il partner si collega lui a te e non serve più l’accesso in ingresso, **Disattiva ingresso** (in «Strumenti avanzati», visibile solo con ingresso abilitato con password) lo chiude senza eliminare il nodo: la password del partner smette di funzionare e il collegamento in uscita resta. Per riaprirlo basta abilitare di nuovo l’accesso.

DXSpider usa una sola sessione per lo stesso indicativo. **Prova ingresso ora** sospende l’uscita per cinque minuti per permettere al partner di aprire la sessione. La modalità automatica ripete la finestra ogni 30 minuti finché l’ingresso è disconnesso, anche a portale chiuso o dopo un riavvio. In **Stato del nodo** e **Nodi partner**, l’elenco in ingresso mostra soltanto le sessioni attive avviate dai partner.

## Password o utente del pannello dimenticati

Non esiste un «recupera password» pubblico, di proposito: chi lo trovasse nel portale potrebbe usarlo contro di te. Il recupero si fa dal server, con l'accesso SSH.

- **Utente.** È l'indicativo del sysop scelto nella configurazione guidata (maiuscole e minuscole non contano); prima della configurazione è `sysop`. Per leggerlo: `sudo grep -i sysop /var/lib/dxregia/mojo/local/dxregia-node.json`.
- **Password nuova.** Ferma il servizio, sposta da parte il file della password e riavvia: DXRegia genera una password temporanea e al primo accesso ti chiede di scegliere quella definitiva.

```sh
sudo systemctl stop dxregia
sudo mv /var/lib/dxregia/mojo/.dxregia-sysop /var/lib/dxregia/mojo/.dxregia-sysop.vecchia
sudo systemctl start dxregia
sudo cat /var/lib/dxregia/sysop-initial
```

- **Codice a due fattori perso** (e codici di recupero finiti): sposta da parte anche `/var/lib/dxregia/mojo/.dxregia-totp` nello stesso modo, prima di riavviare. Il due fattori si riattiva poi da Gestione → Password.

Il file vecchio resta disponibile per qualche giorno: se ti torna in mente la password, basta rimetterlo a posto con il servizio fermo.

## Menu di amministrazione

A sinistra la barra delle icone sceglie la famiglia (Panoramica, Cluster, Utenti, Rete, Statistiche, Sistema) e il pannello accanto ne elenca le voci per sottofamiglia. Scegliere un'icona mostra il pannello senza cambiare pagina; il puntino sull'icona indica dove sei. In alto «Più usati» ripropone le tre pagine che apri più spesso, calcolate nel browser (`dxregia-menu-usage`): non sono condivise tra browser e si azzerano cancellando i dati del sito.

## Blocco di emergenza di un nodo

Nella lista **Rete → Nodi partner**, la colonna **Blocco** ha un interruttore per ogni nodo. Verde: il nodo è attivo. Premendolo (e confermando) diventa rosso, la riga diventa grigia e lo stato è «Bloccato dal sysop»: la sessione del nodo si chiude subito e non può più collegarsi, né in ingresso né in uscita. Il tuo nodo smette anche di chiamarlo e non ti arrivano avvisi di caduta. La scheda e la password restano: premendo di nuovo l'interruttore il nodo torna come prima. Su Telegram `/partners` lo mostra con ⛔.

## Salute dei partner

**Rete → Salute dei partner** elenca i nodi registrati dal meno al più affidabile: stato attuale, percentuale di tempo collegato negli ultimi 7 e 30 giorni, cadute, interruzione più lunga e ultima caduta. DXRegia scrive ogni cambio di stato in `local_data/dxregia-partner-health.jsonl` e tiene 90 giorni. Il tempo con DXRegia spento non si conta; i dati partono dall'aggiornamento alla 0.37.52, quindi le percentuali sono affidabili solo dopo qualche giorno. Il file fa parte dei dati locali: non va nel repository.

## Aggiornamenti: cosa mostra «Disponibile»

La pagina **Aggiornamenti** confronta il codice installato con l'ultimo commit del ramo principale su GitHub. «Disponibile» riporta il nome della versione se il commit ha un tag (`v0.37.51`). Se il tag non c'è ancora, perché il test di installazione Linux è in corso, riporta il numero scritto nel commit seguito da «in collaudo: non ancora pubblicata». Conviene premere «Aggiorna ora» quando il nome è quello di una release. I commit di sola documentazione senza tag non vengono proposti come aggiornamento.

## Aggiornamenti: versioni precedenti

`update-native.sh` conserva le ultime tre versioni precedenti (runtime in `/opt/.dxregia-update-*` e parti del motore in `.dxregia-engine-previous-*` nella directory di stato) e cancella le più vecchie dopo un aggiornamento riuscito. Una copia dello script rimasta da prima dello spostamento del motore in `engine/` non funziona più: va riscaricata da `main`.


## Diagnostica, spazio e conservazione

In **Stato e sessioni → Diagnostica del nodo** trovi il ritardo di aggiornamento delle sessioni all’ultima lettura, l’età del più recente spot nel feed, lo spazio libero sul volume dati e i PID dei processi gestiti. L’assenza del PID di DXSpider può indicare un motore esterno al servizio. La presenza recente indica che il motore pubblica dati. Il riquadro del listener mostra a parte l’esito del controllo Telnet.

Il riquadro misura le dimensioni di log DXSpider, debug, log di avvio e storico email partner ogni 30 secondi. La differenza riporta la variazione rispetto al campione precedente, che può essere negativa dopo una rotazione. Un dato mancante è indicato con un trattino. Lo spazio disco è disponibile su Linux e Windows.

Il portale degli spot misura il tempo tra l’ultima scrittura dell’archivio aggiornato da DXSpider e la visualizzazione dei nuovi spot nel browser. La stima include il polling web e dipende dagli orologi del browser e del server. L’età dell’ultimo spot usa invece l’ora registrata nello spot. I dati coprono il feed, limitato a 100 spot da oggi e ieri in UTC.

Per impostare la conservazione sulla versione nativa, aggiungi le variabili desiderate a /etc/dxregia.env e riavvia con sudo systemctl restart dxregia. Su Docker passale nell’ambiente del container mantenendo il volume dati. Le impostazioni sono facoltative.

| Variabile | Valore | Effetto |
| --- | --- | --- |
| DXREGIA_EVENT_RETENTION_DAYS | 1–3650, vuota per impostazione iniziale | All’avvio e circa una volta all’ora elimina gli archivi DXSpider giornalieri di debug, i log mensili di periodi interamente scaduti e i messaggi archiviati nello storico email più vecchi della soglia. L’età viene controllata anche sulla data di ultima modifica del file. |
| DXREGIA_PUBLIC_STATUS | on, vuota per impostazione iniziale | Pubblica /stato con disponibilità dei dati del motore e ora UTC dell’ultimo spot. Risponde 503 quando non arriva una fotografia recente. |

La conservazione lascia fuori l’archivio spot, il database utenti, le configurazioni, le email ancora in coda e il file di avvio attivo. Prima di abilitare la cancellazione, salva le copie dei periodi che vuoi conservare.

Due cancellazioni non si possono spegnere, perché riguardano dati di chi non è utente del nodo: le richieste del modulo di contatto (email e messaggio) si eliminano dopo 180 giorni, anche se ancora «In coda», e le registrazioni mai completate dopo 30 giorni, all’avvio e poi ogni giorno. Le registrazioni completate e quelle in attesa di Mojo restano.

Dietro un proxy locale (HAProxy, nginx) l’indirizzo del visitatore, usato per i limiti di richieste e per il registro Sicurezza, si legge da `X-Forwarded-For` (vale l’ultimo valore di tutte le righe). `X-Real-IP` non si legge. Dietro Cloudflare imposta `DXREGIA_TRUST_CLOUDFLARE=on` per usare `CF-Connecting-IP`. Se il proxy non dichiara l’indirizzo, i limiti per indirizzo non si applicano.

Il flusso live amministrativo usa ID con epoca e sequenza. Alla riconnessione con Last-Event-ID, invia subito un aggiornamento se il client è indietro e la dashboard rilegge la fotografia corrente. Il feed pubblico usa un ETag e risponde 304 quando la fotografia è identica. Le sequenze ripartono a ogni processo e la ripresa restituisce lo stato disponibile al momento della richiesta.


**Grafici del server.** La dashboard mostra occupazione e spazio disponibile del volume dati, memoria RAM disponibile e utilizzo nel tempo. Su Linux la RAM si legge dalle metriche visibili al servizio. Il grafico conserva fino a un’ora e riparte al riavvio.

**Lingue del banner Telnet.** Salva le traduzioni in **Messaggio e pianificazione**. Per un IP pubblico, il nodo usa il Paese rilevato da DB-IP quando il database è disponibile. Per un IP locale, usa la lingua associata all’indicativo del nodo. Se manca la traduzione disponibile, usa il testo inglese.

## Pagina pubblica letta senza JavaScript

Elenchi come dxcluster.info aprono l'indirizzo web del nodo con un robot che non esegue JavaScript e cercano la prova che sia un DX Cluster. Per questo l'HTML di `/spots` contiene, già nel file servito, il titolo «DX Cluster <nominativo>», una descrizione, l'indirizzo Telnet e una tabella con gli ultimi 15 spot, in un blocco nascosto (`#cluster-info`, `publicIndex` in `public_index.go`) che chi usa il portale non vede. Il testo è solo in inglese di proposito. Un test Go fallisce se il contenuto sparisce. Dopo un aggiornamento si controlla con `curl -sL https://<tuo-dominio>/spots | grep -i "DX Cluster"`. Se il robot risponde ancora `NOT_DX_CLUSTER`, il messaggio del sito indica cosa cerca.

## Mappa della rete

Nel portale pubblico (voce «Mappa», `/spots?view=map`) e nel pannello sysop (Rete › Mappa della rete) due planisferi animati: nodi partner collegati e radioamatori in telnet, con bandiera. Con la ricerca locator attiva i nodi partner stanno nel quadrato registrato per il loro indicativo (che può non coincidere con il posto dove gira il nodo); senza locator noto restano al centro del paese. Lo stile dei fili lo sceglie il sysop in Impostazioni › Effetti grafici › Mappa della rete e vale per tutti. Si aggiornano ogni 3 secondi da `/api/network-map` (risposta `304 Not Modified` con ETag se nulla è cambiato; il ritardo residuo, circa 5 secondi, è quello con cui l’hook Perl scrive la fotografia della rete), che è pubblico e dà nominativo, paese, stato e, se la ricerca dei locator è attiva, il centro del quadrato di 4 caratteri (circa 100 km, mai la posizione esatta); niente IP, niente utenti web. Il nodo è disegnato dove dice Configurazione › Profilo del nodo (locator o coordinate). Il contorno delle terre è Natural Earth (pubblico dominio), incluso in `web/src/worldMap.ts`.


### Posizione dei radioamatori (HamQTH e QRZ)

Configurazione › Sistema › Posizione radioamatori: nominativo e password HamQTH, utente e password QRZ.com (account gratuiti), poi «Salva e verifica» sulla riga del servizio (ognuno si salva e si verifica da solo). Un LED per servizio: verde (accettato e locator trovato), arancio (accettato ma senza locator), rosso (rifiutato o non raggiungibile). Il nodo cerca, una volta ogni 30 giorni per nominativo (3 se non trovato), il locator di chi è in telnet e dei nodi partner collegati (per tutti si cerca l'indicativo di base, senza SSID né prefissi o suffissi: IU3ABC-2 e IU3ABC/P diventano IU3ABC), prima su HamQTH poi su QRZ; la mappa pubblica mostra solo il quadrato di 4 caratteri (circa 100 km). Con l'account gratuito QRZ.com di norma non dà il locator: HamQTH sì. Privacy: verso i due servizi escono solo i nominativi cercati; le password stanno in `local_data/dxregia-locator-lookup.json` (0600), la cache in `local_data/dxregia-locators.json`, e nessuno dei due file va in Git.

## Assistenza automatica ai partner

**Rete › Assistenza › Assistenza automatica** (nel pannello sysop). Accesa di base (si spegne dallo stesso punto). Ogni giorno agli orari scelti, da 1 a 8 (UTC) controlla i partner che il nostro nodo deve chiamare e che sono giù da almeno 6 ore, trova la causa e scrive al partner la soluzione nella sua lingua (campo lingua dell'anagrafica; l'email del partner è obbligatoria). Ogni invio finisce nello storico e una copia arriva al sysop. Quando il partner si ricollega parte l'email «risolto».

- **Quando tace:** partner senza email, bloccato dal sysop, di nuovo collegato, già avvisato per lo stesso problema da meno di 2 giorni (se persiste dopo 2 giorni parte un solo richiamo «Promemoria», poi il robot smette e avvisa il sysop con una nota; una causa diversa si dice dopo 1 ora), o la nostra rete non risponde (prova su più indirizzi e porte: 443, 53, 80). Errori di password, nominativo o configurazione si segnalano al primo controllo; i blocchi di rete di chi funzionava prima aspettano 6 ore.
- **Come decide:** prima una prova attiva (nome, indirizzo, porta, prompt di login); se i log del motore mostrano che il partner arriva fino a noi e sbaglia password o nominativo, vale il log (solo errori successivi all'ultimo collegamento, ultime 72 ore).
- **Se un partner non riceve nulla:** guarda l'elenco nel pannello (ultimo controllo e causa per partner): «Il nodo risponde» senza altro vuol dire che la rete va bene e i log non mostrano errori di accesso.

## Lingua delle notifiche per il sysop

Le email e i messaggi Telegram che ricevi tu (nuova richiesta, partner collegato, scollegato o ripristinato, riepilogo giornaliero, nuovo utente, prova della posta) escono nella lingua scelta in **Impostazioni email → Lingua delle notifiche**: italiano (predefinito), inglese, spagnolo, tedesco, francese o portoghese. Le email ai radioamatori e ai partner che scrivono restano nella loro lingua. Un testo non ancora tradotto esce in italiano.

## Bot Telegram

**Attivazione.** Su Telegram apri @BotFather, scrivi `/newbot` e copia il token. Nel pannello, in **Telegram › Configurazione**, incolla il token, scrivi un messaggio al bot, premi «Cerca le mie chat», autorizza la tua chat e attiva il bot. Un token può essere letto da un solo programma alla volta: se lo usa già un altro bot, i comandi non rispondono (errore 409) e serve un bot dedicato.

**Comandi.** `/help` elenca tutto: `/status`, `/partners`, `/online` (chi è collegato in telnet e web, con bandiera e nominativo), `/spot NOMINATIVO`, `/stats`, `/visits`, `/propagation`, `/expeditions`, `/news`, `/backup`, `/resources`, `/alert`, `/alerts`, `/remove`. I vecchi nomi italiani (`/aiuto`, `/stato`, `/partner`, `/novita`, `/statistiche`, `/visite`, `/propagazione`, `/spedizioni`, `/risorse`, `/allarme`, `/allarmi`, `/rimuovi`) funzionano ancora come alias; il menu «/» mostra solo i nomi inglesi. Il bot non esegue mai comandi della console DXSpider. `/news` mostra la versione e la build di DXSpider in uso, l'ultima uscita di EA3CV con data e le novità; `/partners` mette la bandiera del paese. I messaggi sono testo normale, senza blocchi di codice.

**Messaggi automatici.** In Configurazione scegli quali rapporti ricevere da soli, a che ora (ora del server) e in quali giorni. I rapporti di controllo (partner, novità EA3CV, propagazione, spedizioni, backup, risorse) partono solo quando serve. «Invia ora» manda sempre il messaggio. La spunta «Novità di EA3CV» controlla il ramo mojo ogni 20 minuti. Gli **allarmi spot** avvisano appena un nominativo o un prefisso (`K1*`) viene spottato.

**Immagini e testi per BotFather.** Le immagini sono in `dxregia/web/public/brand/`: `dxregia-botpic.png` (640×640, `/setuserpic`) e `dxregia-botdesc.png` (640×360, `/setdescriptionpic`); i file `.svg` sono i sorgenti. Per `/setabout`, `/setdescription` e `/setcommands` usa i testi del pannello e dell'elenco `/aiuto`.

**Utenti del portale.** In **Telegram › Configurazione › Utenti del portale** puoi lasciare che chi è registrato sul nodo colleghi la propria chat al bot. L'utente scrive `/link NOMINATIVO`, riceve un codice per email e lo conferma con `/code 123456`; poi segue i propri nominativi con `/alert`, cerca spot con `/spot` e vede statistiche, propagazione e spedizioni. Non vede i tuoi comandi né i tuoi avvisi. Serve il server di posta; la funzione è spenta di default e da lì puoi scollegare chiunque. Con `/suggest il tuo testo` l'utente ti scrive un suggerimento (arriva a te su Telegram, 3 all'ora). In **Utenti › Collegamento e utenti** il riquadro «Annuncio agli utenti» manda un testo a tutti gli utenti collegati, con conferma e un annuncio al minuto.

**Comandi per gli utenti.** In **Telegram › Configurazione › Comandi per gli utenti** vedi l'elenco di ciò che possono fare gli utenti collegati, separato dai tuoi comandi. Tutti i comandi sono attivi di fabbrica: togli la spunta per spegnerne uno o scrivi una descrizione tua, che compare nel menu «/» del bot. Gli utenti si personalizzano da soli con `/bands`, `/notify` (`now` o raggruppati ogni 1, 3, 6 o 12 ore), `/quiet`, `/report` (un messaggio al giorno all'ora scelta) e `/settings`; `/today` e `/latest` danno un riepilogo a richiesta. L'ora è quella del nodo. Il menu «/» di Telegram è doppio: ridotto per tutti, completo per le tue chat.

**Nomi dei comandi.** Per gli utenti i comandi hanno nomi inglesi (`/link`, `/code`, `/alert`, `/alerts`, `/remove`, `/bands`, `/notify`, `/quiet`, `/report`, `/today`, `/latest`, `/settings`, `/unlink`, `/stats`, `/propagation`, `/expeditions`, `/help`, `/lang`, `/spot`, `/suggest`); i vecchi nomi italiani funzionano ancora come alias, anche negli argomenti. Il menu «/» mostra solo quelli inglesi. I tuoi comandi non cambiano.

**Lingue degli utenti.** Il bot parla agli utenti in italiano, inglese, francese, tedesco, spagnolo, portoghese, russo, cinese, giapponese e olandese. Prima del collegamento usa la lingua di Telegram dell'utente (italiano se non è tra queste), poi quella salvata; l'utente la cambia con `/lang` (senza argomento mostra l'elenco). Anche allarmi, rapporti e l'email del codice seguono la sua lingua. Il menu «/» ha una versione per lingua; la descrizione che scrivi tu vale per tutte. I tuoi comandi e messaggi restano in italiano.
