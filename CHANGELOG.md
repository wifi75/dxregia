# Changelog

All notable changes to DXRegia (the `dxregia/` folder) are recorded here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow [Semantic Versioning](https://semver.org/). The upstream engine keeps its own history in `Changes`.

## 0.41.1 - 2027-01-02

- **Nodi partner della panoramica ordinati a ogni larghezza.** Le tre tabelle affiancate restavano strette, con barre di scorrimento orizzontali e la colonna «Direzione» tagliata. Ora ogni nodo è un blocco della stessa misura (bandiera, nominativo, paese, IN/OUT, stato e ora di collegamento) e i blocchi si dispongono in tante colonne quante ne stanno, da una sola sul telefono a quattro o cinque su schermo largo, senza scorrimento.

## 0.41.0 - 2027-01-01

- **Banner dell'app Android SuperLoTW nel portale.** Nella striscia dei banner della pagina principale, accanto ad Aurora e Telegram, compare SuperLoTW: l'app gratuita e senza pubblicità per vedere le proprie conferme QSL di LoTW con statistiche, diplomi e mappa del mondo, con il pulsante per Google Play. Testi in sei lingue (italiano, inglese, spagnolo, tedesco, francese, portoghese); si può chiudere per 7 giorni, come gli altri banner. Con tre banner visibili il terzo occupa tutta la riga.

## 0.40.0 - 2027-01-01

- **Negli inviti automatici scegli anche il giorno.** Oltre alla frequenza e all'ora (UTC), ora scegli il giorno della settimana (con «ogni settimana» e «ogni due settimane») oppure il giorno del mese (con «ogni mese», da 1 a 28 così esiste in ogni mese). Il primo invito a un indirizzo appena aggiunto parte alla prossima volta che capita quel giorno e quell'ora; i successivi seguono lo stesso calendario.

## 0.39.4 - 2027-01-01

- **La pagina «Invita altri nodi» si apre anche prima del primo invio.** Se non era ancora stato mandato nessun invito, l'elenco degli ultimi invii arrivava come «nulla» e la pagina restava ferma su «Caricamento…». Ora l'elenco è vuoto e la pagina lo gestisce comunque.

## 0.39.3 - 2027-01-01

- **Menu laterale del pannello ordinato anche su schermi bassi.** Sui portatili con poca altezza le ultime voci del menu finivano sopra il nome del nodo: ora il menu scorre.
- **Voci del menu tradotte.** Panoramica, Utenti, Sistema, Aggiornamenti, Sicurezza, Effetti grafici, Invita altri nodi e altre restavano in italiano quando il pannello era in un'altra lingua. Ora hanno le traduzioni nelle cinque lingue.

## 0.39.2 - 2027-01-01

- **Le email inoltrate dal motore usano lo stesso server SMTP del pannello.** Prima passavano da `sendmail`, che con il servizio protetto non riesce a scrivere nella coda di posta, quindi non arrivavano. All'avvio il pannello prepara un piccolo programma (`local_data/dxregia-mail-relay`) che il motore usa al posto di `sendmail` e che spedisce con l'indirizzo, l'utente e la password impostati in Sistema › Server di posta. Se il server di posta non è configurato, l'invio fallisce senza bloccare il nodo.

## 0.39.1 - 2027-01-01

- **Un'email che non parte non può più bloccare il nodo.** Quando arriva un messaggio DXSpider per un utente con l'inoltro per email attivo, il motore passava il testo a `sendmail` e restava ad aspettare. Il servizio gira con `NoNewPrivileges` e `postdrop` non poteva scrivere nella coda di posta: il motore è rimasto fermo 28 ore (31/12 11:23 – 1/1 15:56) con la porta Telnet che non accettava più connessioni. Ora l'invio parte in un processo separato, senza i collegamenti aperti del nodo e con un limite di 60 secondi, e il motore non lo aspetta. Gli indirizzi non passano più dalla shell.
- **Da sapere:** con questo permesso mancante l'email inoltrata dal motore non viene comunque consegnata. Il nodo resta in piedi.

## 0.39.0 - 2027-01-01

- **Nuova pagina «Invita altri nodi»** (Rete › Comunicazioni). Un'email di invito già pronta, graficamente curata, nelle sei lingue del pannello: presenta in breve DXRegia, spiega che ci si collega in ingresso o in uscita e che il sistema manda da solo la configurazione adatta al programma del partner (script pronto per DXSpider, dati da inserire per CC Cluster, AR-Cluster e altri), con il pulsante per la registrazione, i dati del nostro nodo, la conferma di collegamento e l'assistenza automatica.
- **Invio a mano o programmato.** Scrivi l'indirizzo, scegli la lingua e invii con un clic, con anteprima dell'email. In alternativa un elenco di indirizzi con invio automatico: scegli tu la frequenza (ogni settimana, due settimane o mese) e l'ora (UTC). Ogni indirizzo riceve l'email una volta per periodo; un indirizzo nuovo riceve il primo invito alla prima ora scelta.
- **Limiti di sicurezza.** Al massimo 20 inviti in 24 ore (a mano e automatici insieme), un solo invito a mano per indirizzo nelle 24 ore, controllo che il dominio dell'indirizzo esista, al massimo 200 indirizzi. Nell'email c'è la frase che chiede di rispondere per essere tolti dall'elenco. Gli invii restano nello storico della pagina.

## 0.38.12 - 2026-12-22

- **L'avviso «nuovo partner collegato» arriva anche su Telegram.** Prima partiva solo per email: un partner che si registra e si aggancia da solo non faceva suonare Telegram. Ora, con l'interruttore delle richieste acceso, arrivano su Telegram anche gli avvisi «nuovo partner collegato», «non si è ancora collegato dopo due giorni» e «preparazione automatica non riuscita». Funzionano anche con le email spente.

## 0.38.11 - 2026-12-22

- **La password rifiutata dal motore non resta salvata.** Quando il motore risponde «Account Mojo esistente da verificare», «Nodo bloccato» o simili, la password che DXRegia aveva preparato non è quella del nodo: ora viene cancellata, così non può essere reinviata né riusata per errore. (Le email di istruzioni già aspettavano la conferma del motore; il difetto riguardava la copia salvata.)

## 0.38.10 - 2026-12-22

- **Il motore sa impostare la password in ingresso di un nodo DXSpider normale.** Prima poteva cambiarla solo per i nodi CC Cluster o con regola IP, e per tutti gli altri rispondeva «Account Mojo esistente da verificare» lasciando la vecchia. Nuova richiesta `set-inbound:` (solo hash bcrypt, solo nodi non bloccati): serve a mettere sul nostro nodo la password che il partner usa già, invece di chiedergli di cambiarla.

## 0.38.9 - 2026-12-20

- **Il banner «nuove richieste» non conta più lo storico come nuovo.** Il pannello confrontava il totale delle richieste con un contatore «già viste» salvato nel browser: su un computer mai usato (o con i dati del browser cancellati) tutte le richieste, anche quelle già gestite, sembravano nuove («15 nuove richieste»). Ora una richiesta già gestita non è mai segnalata come nuova.

## 0.38.8 - 2026-12-19

- **Un solo richiamo, poi il robot smette.** Per lo stesso problema il robot manda l'email e, dopo 2 giorni se persiste, un solo richiamo. Poi non scrive più a quel partner per quel problema, nemmeno dopo settimane, e manda **una nota al sysop** («ho scritto due volte, decidi tu: contattalo o toglilo dai partner»). Se la causa cambia, il conteggio riparte. Prima i richiami continuavano ogni 2 giorni senza limite.

## 0.38.7 - 2026-12-19

- **Il modulo di registrazione controlla che l'email esista.** Oltre alla forma, il server verifica che il dominio abbia dei server di posta: un indirizzo scritto male (per esempio `gmial.com`) si ferma con un messaggio chiaro nelle sei lingue. Se il controllo non può rispondere per un guasto del DNS, la richiesta passa.
- **Il robot di supporto sceglie la lingua anche quando sulla scheda è vuota:** dal prefisso del nominativo (I → italiano, EA/LU… → spagnolo, DL/OE → tedesco, F → francese, CT/PY → portoghese), altrimenti inglese. Per la Svizzera (HB) scrive sempre in inglese.

## 0.38.6 - 2026-12-19

- **La prima email parte subito.** Un errore di password, di nominativo o di configurazione si segnala al primo controllo, anche a chi si è appena registrato (prima si aspettavano 24 ore). Solo i blocchi di rete di chi funzionava prima aspettano 6 ore, perché possono essere guasti passeggeri.
- **Se la causa cambia, il robot riscrive** al controllo successivo (almeno 1 ora dopo l'email precedente).
- **Se lo stesso problema persiste, dopo 2 giorni parte un richiamo** («Promemoria»: ti avevamo già scritto e il problema c'è ancora), nelle sei lingue. Prima la stessa email si ripeteva dopo 7 giorni.

## 0.38.5 - 2026-12-19

- **Il robot di supporto scrive anche dopo un riavvio.** Per decidere se un partner è giù da almeno 6 ore contava dall'ultimo riavvio del servizio, che azzera il contatore: dopo ogni aggiornamento nessun partner risultava giù da abbastanza e il robot non mandava email. Ora conta dall'ultima volta che il partner era collegato (o dalla registrazione, se non si è mai collegato).

## 0.38.4 - 2026-12-19

- **Il robot di supporto non si ferma più quando il firewall blocca i controlli di rete.** Prima di scrivere ai partner il robot verifica che il nostro server abbia internet; lo faceva solo con la porta 443 verso tre DNS pubblici, che alcuni server (il nostro compreso) bloccano. Il robot si credeva senza rete, non faceva il giro e non mandava email. Ora basta una prova riuscita tra più porte (443, 53, 80).

## 0.38.3 - 2026-12-19

- **Più controlli al giorno per il robot di supporto.** In Rete › Assistenza automatica si possono aggiungere («Aggiungi un controllo») e togliere («Togli») orari: da 1 a 8 al giorno, ognuno con la sua ora UTC. Più controlli scoprono prima i problemi, non mandano più email: valgono sempre le regole (lo stesso problema una volta in 7 giorni, uno diverso dopo 1 giorno). Se il nodo era spento a più orari, al riavvio fa un giro solo. Il vecchio file con un solo orario si legge e si converte da solo. «Ultimo controllo» mostra anche l'ora.

## 0.38.2 - 2026-12-20

- **La gestione del robot di supporto ha una pagina tutta sua:** pannello sysop › **Rete › Assistenza › Assistenza automatica**. Lì ci sono l'interruttore, l'ora del controllo, l'ultimo giro e la causa trovata per ogni partner; non è più in fondo alla pagina Server di posta. Corretta la frase «è spenta finché non la attivi»: è attiva di base. La pagina mostra anche **l'elenco dei problemi che il robot riconosce con il testo vero dell'email**, nelle sei lingue (scelta della lingua in alto), e quello dell'email «risolto».

## 0.38.1 - 2026-12-19

- **L'assistenza automatica ai partner è un robot: parte da sola.** Dopo l'aggiornamento è già attiva (controllo ogni giorno alle 9:00 UTC) e non serve accenderla; chi non la vuole la spegne da Rete › Assistenza automatica, dove sceglie anche l'ora. Il primo giro scrive ai partner scollegati per colpa della loro configurazione (password, nominativo, porta, DNS, proxy Cloudflare), leggendo i log e con prove dal nostro nodo; non scrive se il problema non è loro.
- **Tolta la pagina pubblica `/supporto`** (e la voce di menu) introdotta nella 0.38.0: la funzione resta solo nel pannello. Le email restano.
- **Dopo un aggiornamento dal pannello la pagina si ricarica da sola** quando l'aggiornamento è finito, senza Ctrl+F5.

## 0.38.0 - 2026-12-19

- **Assistenza automatica ai partner (facoltativa).** In **Rete › Assistenza automatica (dalla 0.38.2; prima era nella pagina Server di posta)** si accende un controllo giornaliero a un'ora scelta (UTC; spento di base). Per ogni partner che il nostro nodo deve chiamare e che è giù da almeno 6 ore, il robot cerca la causa e gli scrive la soluzione nella sua lingua (italiano, inglese, spagnolo, tedesco, francese, portoghese). Una copia dell'email arriva a te e finisce nello storico.
- **Cause riconosciute (10).** Con prove attive dal nostro nodo: nessun host indicato, nome che non si risolve, indirizzo privato, proxy Cloudflare che non inoltra il telnet, porta chiusa, nessuna risposta, porta che non risponde come un DX Cluster. Dai log del motore (ultime 72 ore, solo se il partner non si è più collegato dopo l'errore): password rifiutata, password non inviata, nominativo diverso da quello registrato (almeno 3 tentativi). Le righe «Connected» del motore non contano: non provano un collegamento vero.
- **Non insiste.** Lo stesso problema una volta ogni 7 giorni, uno diverso dopo 1 giorno; niente ai partner appena registrati (24 ore), senza email, o se la nostra rete non risponde. Quando il partner torna collegato parte l'email «risolto».
- **Pagina pubblica `/supporto`** nelle sei lingue, dallo stesso catalogo delle email (`GET /api/support-guide?lang=xx`): nessun dato dei partner, solo segnaposto.
- **«Connetti ora» e richiamo automatico.** Se il collegamento a mano riesce davvero, si attiva da solo «Riprova da solo se il collegamento cade» (finestra di 30 minuti; se non riesce resta com'è). Per un partner senza host il pulsante non c'è più e il server lo rifiuta (deve chiamarci lui).
- Il pannello mostra la causa trovata per ogni partner e «Ultimo controllo» è tradotto.

## 0.37.73 - 2026-12-18

- **Mappa pubblica più leggera.** Per ogni nodo sulla mappa il server rileggeva dal disco il file con le impostazioni della ricerca dei locator (quello con le password HamQTH e QRZ), mentre un visitatore interroga la mappa ogni 3 secondi. Ora il file si legge una volta per richiesta.
- **I nodi partner non aspettano più in fondo alla coda.** La ricerca dei locator fa 4 ricerche ogni 20 secondi: dopo una cache svuotata i nodi potevano aspettare circa 5 minuti dietro a decine di utenti telnet e restavano al centro del paese. Ora si cercano per primi.
- Il pannello (Configurazione › Sistema › Posizione radioamatori) dice che si cercano anche i nodi partner collegati, i cui indicativi vanno a HamQTH e QRZ, e che il locator si ricorda 30 giorni (3 se non trovato). Corretto nel 0.37.72 il percorso del menu: non è in «Impostazioni».
- Documentazione: la mappa mette il nodo nel quadrato registrato per il suo indicativo, che può non essere dove gira il nodo; la ricerca usa l'indicativo di base per tutti (senza SSID, prefissi e suffissi).

## 0.37.72 - 2026-12-16

- **Mappa della rete: i nodi partner stanno al loro locator.** Prima erano disposti in cerchio attorno al centro del paese (i nodi italiani finivano anche in mare). Ora la ricerca del locator (QRZ.com / HamQTH, se attiva in Configurazione › Sistema › Posizione radioamatori) cerca anche l'indicativo di base dei nodi partner e la mappa li disegna nel loro quadrato di 4 caratteri. Senza locator noto restano al centro del paese come prima.

## 0.37.71 - 2026-12-16

- La scheda del partner che aspetta la tua chiamata ora lo dice chiaramente: «il tuo nodo la fa da solo: tentativo N di 13, il prossimo alle HH:MM. Non devi fare niente», invece di invitarti a premere «Connetti ora» (resta possibile). A tentativi finiti dice di premere il tasto quando il partner è pronto.
- I partner la cui chiamata automatica si era fermata col vecchio limite (4 tentativi in 42 minuti) e che non si sono mai collegati riprendono da soli col nuovo calendario di circa due giorni.

## 0.37.70 - 2026-12-16

- **Chiamata automatica ai partner senza password: ora dura circa due giorni.** Prima il tuo nodo provava a chiamare solo per ~40 minuti dopo la richiesta, ma il partner configura il suo nodo dopo aver letto l'email, anche ore dopo: trovava la porta chiusa e poi nessuno lo richiamava più, finché non premevi «Connetti ora». Ora i tentativi sono 13 (subito, 2, 10, 30 minuti, 1, 2, 3, 4 ore, poi ogni 6 ore) e il partner si collega da solo appena è pronto.

## 0.37.69 - 2026-12-16

- Interruttore «Blocco» più piccolo e discreto (28×16 px, colori più tenui).

## 0.37.68 - 2026-12-16

- Panoramica: il riquadro «Nodi partner» mostra tutti i nodi in una sola vista, senza seconda pagina (prima ne mostrava 18 per pagina).

## 0.37.67 - 2026-12-16

- **Interruttore «Blocco» nella lista dei nodi partner** (blocco di emergenza). Verde = nodo attivo; premendolo (con conferma) diventa rosso, la riga diventa grigia e il nodo risulta «Bloccato dal sysop». Il blocco chiude subito la sessione attiva e impedisce ogni nuovo collegamento, in ingresso e in uscita (account in lockout di DXSpider). La scheda e la password restano: premendo di nuovo l'interruttore il nodo torna come prima. Un nodo bloccato non viene richiamato, sbloccato o segnalato come «caduto» dagli automatismi, e in Telegram `/partners` appare con ⛔.
- API `POST /api/partners/{nodo}/block` con `{"Blocked": true|false}` (solo sysop autenticato); il motore legge `<NODO>.block` (`block_partners` in `presence.pm`).

## 0.37.66 - 2026-12-16

- **Telegram `/partners`**: i nodi sono ora in due blocchi con titolo proprio, «⬇️ IN INGRESSO» (si collegano loro al tuo nodo) e «⬆️ IN USCITA» (il tuo nodo si collega a loro), ognuno con il conteggio dei collegati. Con la sessione attiva decide la direzione reale; senza sessione decide la configurazione (host indicato e piano di chiamata attivo = in uscita).
- **Bandiere mancanti in `/partners`**: per i nodi non collegati il paese si ricavava solo dal prefisso principale, che non basta per Stati Uniti (N, W, K…), Regno Unito (M, G, 2E…) e altri. Ora si usa la tabella completa dei prefissi di DXSpider (`prefix_data.pl`), con corrispondenza più lunga e nominativi speciali; aggiunte le bandiere di Inghilterra, Irlanda del Nord, Scozia e Galles (🇬🇧) che mancavano.

## 0.37.65 - 2026-12-15

- Aggiornamenti: «Installata» mostra il nome della versione (per esempio v0.37.64) invece del codice del commit, anche quando GitHub non è raggiungibile; sparisce il codice anche dal menu laterale e da «Disponibile».

## 0.37.64 - 2026-12-15

- Modulo «Gestisco un nodo»: anche i titoli delle due scelte mostrano gli indicativi appena chi compila scrive il suo nodo («N2WQ-1 si collega a IU3WJQ-7» / «IU3WJQ-7 si collega a N2WQ-1»).

## 0.37.63 - 2026-12-15

- Modulo «Gestisco un nodo»: le due scelte hanno ora un titolo corto («Mi collego io» / «Mi collegate voi») e sotto una riga che spiega cosa succede con il nome del nodo, in sei lingue. Appena chi compila scrive l'indicativo del suo nodo, le spiegazioni lo mostrano (per esempio «N2WQ-1 chiama IU3WJQ-7»).

## 0.37.62 - 2026-12-15

- **Lingua delle notifiche per il sysop**: email e messaggi Telegram destinati al sysop (nuova richiesta, partner collegato/scollegato/ripristinato, riepilogo, nuovo utente, prova della posta) escono ora nella lingua scelta in Impostazioni email → «Lingua delle notifiche» (italiano, inglese, spagnolo, tedesco, francese, portoghese; predefinito italiano). Traduzione al momento dell'invio da un dizionario con test di completezza.
- **Modulo «Gestisco un nodo»: scelta esplicita e obbligatoria di chi chiama chi** («Mi collego io al vostro nodo» oppure «Voglio che il nodo si colleghi al mio»). Host, porta e password compaiono, obbligatori, solo nel secondo caso: il sistema non deve più indovinare dalla presenza dell'host.
- Tentativi automatici di chiamata (partner con host e senza password): ora subito, poi dopo 2, 10 e 30 minuti (prima solo ogni 30 minuti). La lista partner espone `ProbeAttempts/ProbeNext/ProbeOver`.
- Chi non usa DXSpider (CC Cluster, AR-Cluster, altro) non vede più lo script `connect telnet…` nella conferma del modulo, che non vale per il suo programma (segnalato da N2WQ). Anche le email ai partner con CC Cluster, AR-Cluster o altro programma non contengono più lo script DXSpider e dicono di usare host, porta, nominativo e password nella configurazione del loro programma (il programma si salva ora nella scheda del partner: `Software`).
- Scheda del partner: se ha indicato host e porta, «Cosa fare ora» lo dice («forse si aspetta che sia tu a chiamarlo: premi Connetti ora»), invece di «aspetta che si colleghi lui».

## 0.37.61 - 2026-12-15

- Modulo «Gestisco un nodo»: la frase sotto host e porta usa il **nome del tuo nodo** letto in automatico (per esempio «solo se vuoi che IU3WJQ-7 si colleghi a te»), così chi installa DXRegia vede il proprio indicativo. `GET /api/register/status` espone ora anche `Node`.
- Telegram, nuova richiesta di collegamento: messaggio riscritto. Dice chi è, il nodo con programma e indirizzo (senza il segnaposto), **chi si collega a chi**, e se la configurazione è partita da sola («non devi fare niente») oppure no, con il motivo.
- Telegram, avvisi ricavati dalle email (nuovo partner collegato, scollegato, ripristinato, riepilogo): tolte le righe decorative `=====` e la riga «Notifica automatica», che erano rumore.

## 0.37.60 - 2026-12-15

- Scheda «Dati del nodo» (Nodi partner): i sette campi stanno su un solo rigo, con nomi più corti (Indicativo, Referente, Email, Lingua email, Host, Porta) e celle più piccole dove basta poco; sotto i 1100 px tornano a capo.
- Modulo «Gestisco un nodo»: etichette corte «Host o indirizzo IP (facoltativo)» e «Porta Telnet (facoltativa)», con una riga che spiega che servono solo se vuoi che sia il nostro nodo a collegarsi al tuo. In sei lingue.

## 0.37.59 - 2026-12-15

- Richieste ricevute: la pulizia automatica riconosce anche le richieste vecchie con l'indicativo senza SSID (`PA4JJ`) quando il «Nome del nodo» è il nodo con SSID (`PA4JJ-3`), come fa già il modulo. Prima restavano «Da evadere» pur essendo il nodo registrato e collegato.

## 0.37.58 - 2026-12-15

- Menu di amministrazione: sotto ogni icona della barra ora c'è il **nome scritto** (Panoramica, Cluster, Utenti, Rete, Statistiche, Sistema); la barra è un po' più larga.
- Richieste ricevute: ogni nuova richiesta di collegamento riporta a parole **chi si collega a chi** (si collega lui a noi / ci colleghiamo noi a lui con la password del suo nodo / tentativi in uscita senza password). Il testo si conserva con la richiesta, perché la password del nodo remoto non si conserva; la stessa riga compare nell'email al sysop. Le richieste precedenti non ce l'hanno.

## 0.37.57 - 2026-12-15

- Richieste ricevute: ogni 5 minuti le richieste di collegamento ancora «Da evadere» il cui nodo è già tra i partner (configurato in automatico, collegato a mano o doppione di un nodo già presente) passano da sole in «Evase». Restano da evadere solo quelle su cui devi davvero decidere.

## 0.37.56 - 2026-12-15

- Modulo «Gestisco un nodo»: appena si esce dal campo dell'indicativo il sito controlla se il nodo è già registrato (`GET /api/partner-check`, con limite di 60 controlli al minuto). Se lo è, mostra «già registrato» (e «già collegato» se è così) e disattiva «Invia». Anche all'invio un nodo già registrato non crea nessuna richiesta, non scrive al sysop e non cambia nulla; la stessa cosa vale per una richiesta doppia mentre la prima è ancora in coda, che prima poteva sovrascriverla e rendere sbagliata la password già mostrata. Messaggi in sei lingue.
- Email al sysop per una richiesta di collegamento: nuova riga «Chi si collega a chi» (si collega lui a te / ti colleghi tu a lui / tentativi in uscita senza password) e, quando la configurazione non è partita da sola, la riga «Non automatica: …» con il motivo. La password non compare mai.

## 0.37.55 - 2026-12-15

- Partner dal modulo con host pubblico ma **senza la password del loro nodo**: il nodo prova a collegarsi in uscita con al massimo 4 tentativi spaziati di 30 minuti, poi sospende da solo il collegamento in uscita e resta quello in ingresso. Prima non provava mai. Mai verso indirizzi non pubblici né senza host.

## 0.37.54 - 2026-12-15

- Modulo «Gestisco un nodo»: host e porta ora sono **facoltativi**. Chi li lascia vuoti si collega lui al nostro nodo (scheda con dati e script subito, come prima); chi li indica ci permette di collegarci noi a lui. Se si indica l'host serve anche la porta. Senza host il sistema usa l'indirizzo segnaposto `non-indicato.invalid`, che non viene mai chiamato. Etichette tradotte in tutte le lingue.

## 0.37.53 - 2026-12-14

- Menu di amministrazione rifatto: una barra a icone con le sei famiglie (Panoramica, Cluster, Utenti, Rete, Statistiche, Sistema) e accanto il pannello della famiglia scelta, divisa in sottofamiglie. Le famiglie non si chiudono più da sole e scegliere un'icona non cambia pagina. In alto ci sono le tre pagine più usate, calcolate dall'uso (all'inizio Stato, Nodi partner, Salute dei partner). Nuova famiglia **Statistiche** con Analytics, Salute dei partner, Mappa della rete e Reverse Beacon Network; «Telegram sysop» entra in Sistema → Notifiche. Funziona anche nel cassetto da telefono.

## 0.37.52 - 2026-12-14

- Nuova pagina **Rete → Salute dei partner**: per ogni nodo partner registrato mostra se è collegato adesso e da quanto, la percentuale di tempo collegato negli ultimi 7 e 30 giorni, le cadute, l'interruzione più lunga e l'ultima caduta, in ordine dal meno affidabile. DXRegia registra ogni cambio di stato in `local_data/dxregia-partner-health.jsonl` (90 giorni di storico). Il tempo in cui DXRegia era spento non conta. I dati partono da questo aggiornamento: le percentuali diventano affidabili col passare dei giorni.

## 0.37.51 - 2026-12-14

- Nodi partner: cliccando su un nominativo la pagina scorre da sola fino ai dati del nodo, che si aprono sotto l'elenco e prima restavano fuori dallo schermo (sembrava che non si potesse modificare). «Chiudi» riporta in cima all'elenco.

## 0.37.50 - 2026-12-14

- Aggiornamenti: alla voce «Disponibile» compare il numero di versione vero di ciò che si installerebbe, per esempio «v0.37.49 (a4b362e9, in collaudo: non ancora pubblicata)», letto dal commit su GitHub quando non ha ancora un tag. Prima c'era scritto solo «Versione non ancora rilasciata» e non si capiva cosa sarebbe stato installato.

## 0.37.49 - 2026-12-14

- Scheda partner: i titoli dei due riquadri riportano i nominativi veri, presi dal nodo registrato: «IU3WJQ-7 si collega a M0KGX-3» (sei tu a chiamare) e «M0KGX-3 si collega a IU3WJQ-7» (chiama lui). Prima c'era scritto «Collegati tu a» e «Lui si collega a te», poco chiaro per chi installa DXRegia. Tradotti in tutte le lingue.

## 0.37.48 - 2026-12-14

- Pannello: «Aggiungi nodo partner» è ora una voce di menu a sé, nella famiglia Rete, accanto a «Nodi partner». Prima il modulo si apriva in fondo all'elenco e premendo «Aggiungi nodo» non ci si accorgeva che era comparso. «Nodi partner» mostra solo l'elenco e la scheda del nodo scelto; il pulsante «Aggiungi nodo» porta alla nuova pagina. Dopo il salvataggio si torna all'elenco con il nuovo nodo già aperto. «Crea scheda» da una richiesta ricevuta apre la nuova pagina già compilata.

## 0.37.47 - 2026-12-13

- Portale pubblico: la pagina `/spots` ora contiene, già nell'HTML e senza bisogno di JavaScript, il titolo «DX Cluster <nominativo>», una descrizione, l'indirizzo Telnet e una tabella con gli ultimi 15 spot (in un blocco nascosto che chi usa il portale non vede). Prima la pagina era un guscio vuoto che solo JavaScript riempiva, e il controllo automatico di dxcluster.info rispondeva NOT_DX_CLUSTER. Serve anche ai motori di ricerca.

## 0.37.46 - 2026-12-10

- Partner: «Disattiva ingresso» cancella la password salvata solo quando DXSpider conferma («Pronto in uscita»), non subito. Se la richiesta viene rifiutata, la password resta visibile e reinviabile.

## 0.37.45 - 2026-12-10

- Mappa della rete: lo stile dei fili non si sceglie più sulla pagina pubblica. Lo imposta il sysop in Impostazioni › Effetti grafici › Mappa della rete (campo `WireStyle` di `/api/effects`, valori validati) e vale per tutti i visitatori e per la mappa del pannello. Resta «Cometa» finché non lo cambia.

## 0.37.44 - 2026-12-10

- Mappa pubblica quasi in tempo reale: si aggiorna ogni 3 secondi (prima 10) e il server risponde «non modificato» quando non è cambiato nulla, senza cache a tempo di 8 secondi. Un nodo o un radioamatore appena collegato compare in pochi secondi, come nell'elenco degli spot.
- Il piè di pagina con versione e autore resta in fondo alla finestra anche nelle pagine corte (accesso sysop, Collegati, Statistiche), non più subito sotto il contenuto.

## 0.37.43 - 2026-12-09

- Partner: nel messaggio di conferma di «Disattiva ingresso» le lettere accentate e l'apostrofo comparivano come caratteri strani (errore di codifica nella 0.37.42). Corretto.

## 0.37.42 - 2026-12-09

- Partner: nella scheda del nodo, in «Strumenti avanzati», il nuovo pulsante «Disattiva ingresso» chiude solo l'accesso in ingresso del partner (la sua password smette di funzionare) e lascia il collegamento in uscita. Prima per toglierlo bisognava eliminare il nodo.

## 0.37.41 - 2026-12-08

- Mappe: le bandierine dei nodi e dei radioamatori non spariscono più quando si ingrandisce. Chrome non disegna le immagini quando la loro misura nello spazio della mappa è molto piccola (accade con lo zoom); ora hanno misura fissa e vengono scalate con una trasformazione.

## 0.37.40 - 2026-12-08

- Mappe: il doppio clic che riporta lo zoom a 1 non seleziona più il testo della mappa, quindi non compare più l'icona del traduttore di Chrome sopra la cartina.

## 0.37.39 - 2026-12-08

Correzioni dalla revisione del codice.

- `/registrazione` apre di nuovo il modulo di registrazione (la scheda radioamatore si seleziona appena arriva lo stato) e viene contata nelle statistiche.
- Ricerca dei locator: l'errore di un servizio non blocca più la coda se l'altro ha risposto «non trovato»; coordinate NaN/infinite scartate; password vuota ereditata solo se l'utente non cambia.
- Prova per servizio: HamQTH e QRZ non si toccano più a vicenda; `Provider` e `Only` fuori elenco danno errore 400; limite di 20 secondi (sotto il timeout di scrittura del server).
- La mappa pubblica non mostra posizioni a funzione spenta o scadute (30 giorni).
- App Admin: torna il colore arancione della barra del telefono.
- Pagina «Posizione radioamatori»: salvando un servizio non si perde ciò che è scritto per l'altro.
- Tema scuro: Babbo Natale e slitta con i colori giusti; credito della mappa neutro (©); etichette dei partner non staccate quando tutte collidono.

## 0.37.38 - 2026-12-08

- Mappa dei partner: i nominativi dei nodi vicini non si sovrappongono più; si dispongono sopra e sotto il cerchio, e si ricalcolano a ogni zoom.

## 0.37.37 - 2026-12-08

- Portale pubblico: «Contatti» e «Registrati» diventano un'unica voce, «Collegati» (`/collegati`), con tre scelte chiare: sono un radioamatore (registrazione per inviare spot), gestisco un nodo (richiesta di collegamento come partner), altro (messaggio al sysop). Gli indirizzi `/contatti` e `/registrazione` restano validi e aprono già la scelta giusta. Testi nelle sei lingue.

## 0.37.36 - 2026-12-08

- Spot nuovi in giallo fluo (verde fluo sul bordo), anche con tema scuro e su smartphone.
- Neve e lucine di Natale non diventano più scure con il tema scuro; i fiocchi hanno un bordo più marcato anche sul chiaro.
- iPhone: intestazione opaca e colore della barra di stato uguale all'intestazione (bianco di giorno, scuro di notte), per togliere la «nuvola» sfocata sopra il titolo.

## 0.37.35 - 2026-12-08

- Mappe: dopo lo zoom si torna sempre alla vista normale (con «Vista iniziale», con doppio clic o rimpicciolendo fino in fondo, senza spostamenti residui); la rotellina scorre la pagina quando la mappa non è ingrandita.
- Le mappe sono marcate `translate="no"`: nominativi e nomi di paese non fanno più comparire l'invito di Google Traduttore.

## 0.37.34 - 2026-12-08

- Mappa dei partner: la spilla del nodo è molto più piccola (circa metà) e i simboli dei partner, con nominativo, bandiera e cerchio, sono leggermente più piccoli (13%).

## 0.37.33 - 2026-12-08

- Il suono all'arrivo degli spot si sente solo nella pagina «Spot in diretta», non più nelle altre pagine del portale.

## 0.37.32 - 2026-12-08

- Mappe della rete: il nodo non è più un grosso cerchio arancio ma una piccola spilla arancio, con la punta sul punto esatto e un'ombra pulsante a terra. Il nominativo resta sopra.

## 0.37.31 - 2026-12-08

- Tabella degli spot: Modo, DX, DXCC e QSL 10 px più a sinistra, Commento 30 px più a sinistra, UTC 10 px più a destra, così il commento si legge per esteso. Le intestazioni DE e DX partono ora dall'icona della lente.

## 0.37.30 - 2026-12-08

- Posizione radioamatori: HamQTH e QRZ si salvano e si verificano ciascuno col suo pulsante, senza toccare l'altro. Un errore su un servizio non blocca né modifica l'altro.

## 0.37.29 - 2026-12-08

- Babbo Natale cammina davvero: si posiziona senza scivolare dal punto precedente, compare e percorre un buon tratto di bordo con passi più lenti, invece di apparire fermo o «volare».

## 0.37.28 - 2026-12-08

- Posizione radioamatori: pagina riordinata, una riga per servizio con campi della stessa misura, un solo pulsante «Salva e verifica» per HamQTH e QRZ e un LED per ciascuno (verde: accettato e locator trovato; arancio: accettato ma senza locator; rosso: rifiutato o non raggiungibile).
- La slitta passa sulla striscia dei banner Aurora e Telegram, con due renne, e non più in cima alla pagina. Babbo Natale ridisegnato con ombreggiature, barba, cappello e braccio che oscilla.

## 0.37.27 - 2026-12-08

- Posizione radioamatori: HamQTH si interroga con la sua API XML con sessione (utente e password), la stessa già usata e collaudata in Aurora; la 0.37.26 usava un'API che non risulta.

## 0.37.26 - 2026-12-08

- Posizione dei radioamatori: in Configurazione › Posizione radioamatori si inseriscono gli account gratuiti HamQTH e/o QRZ.com; il nodo cerca una volta il locator di chi si collega (ricordato 30 giorni, 3 se non trovato) e il pulsante «Prova» mostra cosa risponde ogni servizio. Le password restano in `local_data` (0600) e non tornano mai al browser.
- Mappa dei radioamatori: chi ha un locator noto sta nel suo quadrato di 4 caratteri (circa 100 km, mai l'indirizzo), con il suo filo; gli altri restano al centro del paese. Riga «Dati: HamQTH.com / QRZ.com».

## 0.37.25 - 2026-12-08

- Mappa della rete: il nodo si disegna dove dice la configurazione (locator o coordinate di Configurazione › Profilo del nodo), non più in Italia centrale. `/api/network-map` aggiunge la posizione del nodo, arrotondata a due decimali.
- Mappa dei radioamatori: un filo per ogni radioamatore, verso il suo simbolo, invece di uno per paese.

## 0.37.24 - 2026-12-08

- Mappa dei radioamatori: un solo filo sfumato per paese. I tre archi della 0.37.23 facevano sembrare tre collegamenti per un solo radioamatore.

## 0.37.23 - 2026-12-08

- Mappa della rete: i nodi spagnoli finivano nell'Atlantico, davanti all'Africa, perché il centro della Spagna era quello delle Canarie. Ora stanno in Spagna.
- Mappa dei radioamatori: ogni paese è collegato al nodo con tre fasci sfumati, dal nodo al paese.
- Elenco dei nodi partner ordinato per tipo di collegamento: prima OUT, poi IN, infine i non collegati, con un titolo per ogni gruppo.

## 0.37.22 - 2026-12-08

- Mappa della rete: zoom su entrambe le mappe con la rotella, il pizzico a due dita o i pulsanti + − ⟲; trascinando si sposta la vista. Con la mappa ingrandita bandiere e fili restano della stessa dimensione.
- Sei stili per i fili animati, da scegliere sopra le mappe (la scelta resta nel browser): Flusso, Cometa (predefinito), Fascio, Onde, Particelle, Neon.

## 0.37.21 - 2026-12-08

- Mappa della rete: sfondo con la Blue Marble della NASA (immagine di pubblico dominio, ~260 KB, inclusa nel pacchetto).
- Radioamatori: ogni collegato ha il suo simbolo con bandiera, disposti attorno al paese, invece di un solo simbolo con un numero per paese (con 33 collegati in 13 paesi se ne vedevano 13). Passando sopra un simbolo compare il nominativo.
- Il filo dei partner è molto più sottile.

## 0.37.20 - 2026-12-08

- Mappa della rete: ora sono due mappe separate, una per i nodi partner e una per i radioamatori collegati. Ognuna si ingrandisce sulla zona dei suoi collegamenti. Bandiere ed etichette più piccole, così non si sovrappongono.

## 0.37.19 - 2026-12-08

- La mappa della rete è anche nel portale pubblico, voce «Mappa» del menu (`/spots?view=map`), tradotta nelle sei lingue. Usa la nuova interfaccia pubblica `/api/network-map`, che dà solo nominativo, paese e stato dei nodi partner e dei radioamatori in telnet: niente indirizzi IP e niente utenti web.
- Barra delle notizie DX più larga, più grande e leggibile: capsula blu scura con etichetta arancione, nominativi in evidenza, separatori e scorrimento più lento.

## 0.37.18 - 2026-12-08

- Nuova voce «Mappa della rete» nel menu Rete: planisfero con il nodo al centro, raggi animati verso i nodi partner collegati (verdi se attivi, arancioni se no), un impulso che corre lungo il collegamento, e i radioamatori collegati in telnet raggruppati per paese, tutti con la bandiera. Sotto, gli elenchi con IN/OUT e da quanto è collegato ciascuno. Si aggiorna ogni 10 secondi.
- Home: gli indici solari (SFI, A, K, SSN) stanno su una sola riga.

## 0.37.17 - 2026-12-07

- Pagina di accesso: il piè di pagina (versione, visite, Telegram, GitHub) tornava dentro la scheda del login; ora sta in fondo alla pagina come nel resto del portale.

## 0.37.16 - 2026-12-06

- Messaggi Telegram: tolto il blocco di codice, con quel simbolo «</>» a destra che serviva solo a copiare il testo. Le righe sono ora testo normale. Nell'elenco dei nodi partner compare la bandiera del paese.
- Comando `/new`: al posto dei codici dei commit mostra la versione e la build di DXSpider in uso e l'ultima uscita di EA3CV con versione, build e data completa (giorno/mese/anno).

## 0.37.15 - 2026-12-06

- Correzione del menu a cassetto da telefono: con il tema scuro si apriva minuscolo, schiacciato nella barra in alto, perché il filtro che inverte i colori fa da riferimento alle parti fisse. Ora il cassetto viene portato fuori dalla pagina filtrata e occupa tutta l'altezza dello schermo.

## 0.37.14 - 2026-12-06

- Pannello sysop da telefono: il menu è un cassetto laterale a scomparsa. In alto resta solo una barra sottile con il pulsante delle tre linee; si apre dal lato sinistro sopra la pagina, si chiude con la scelta di una voce, toccando fuori o con Esc. La pagina sotto (a cominciare dalla panoramica) si vede subito. Sul computer non cambia niente.

## 0.37.13 - 2026-12-06

- Stato e sessioni: i nodi partner sono divisi in «Collegati in uscita (OUT)», «Collegati in ingresso (IN)» e «Non collegati», ciascuno con il suo titolo e il numero. Da telefono non si ripetono più le intestazioni delle colonne.

## 0.37.12 - 2026-12-06

- Telegram degli utenti: nuovo riquadro «Annuncio agli utenti». Il sysop scrive un testo (massimo 1000 caratteri), vede a quanti utenti collegati arriva e conferma; il bot lo invia con un solo annuncio al minuto. Non raggiunge chi non ha collegato Telegram.

## 0.37.11 - 2026-12-06

- Bot Telegram: nuovo comando per gli utenti collegati `/suggest il tuo testo` (alias `/suggerimento`). Il suggerimento arriva al sysop su Telegram con il nominativo; senza testo il bot spiega a cosa serve. Al massimo 3 all'ora per chat, 500 caratteri, nelle 10 lingue del bot. Si può spegnere dal pannello come gli altri comandi.

## 0.37.10 - 2026-12-06

- Pannello sysop da telefono: scelta una voce del menu, la pagina sale alla barra del menu e il contenuto si vede subito, senza dover scorrere.

## 0.37.9 - 2026-12-06

- Nuovo utente registrato dal web: l'avviso Telegram spiega cosa è (una persona, non un partner), cosa fare (niente) e dove trovarlo (Utenti → Utenti registrati). Arriva anche una email al sysop, con interruttore nelle preferenze email («Utenti registrati dal web», acceso di fabbrica).
- Richieste ricevute: la lista si aggiorna da sola ogni 15 secondi e al ritorno sulla scheda; nuovo pulsante «Segna tutte come evase» per le richieste arrivate prima dello stato.

## 0.37.8 - 2026-12-06

- Pannello sysop da telefono: il numero delle richieste non lette compare sul pulsante del menu e sul gruppo «Rete», anche a menu chiuso.

## 0.37.7 - 2026-12-06

- Visite per Stato: pagina di diagnosi per il sysop `/api/visits/diagnosis` (da aperta con il login sysop): dice se il database dei Paesi c'è, quale indirizzo vede il portale per te e le ultime 5 visite senza Paese con le intestazioni del proxy.

## 0.37.6 - 2026-12-06

- Visite: se non ci sono dati per Stato il contatore resta un semplice numero e non apre più nessun popup; i dati si caricano in anticipo.

## 0.37.5 - 2026-12-06

- Telegram: avviso «nuova registrazione» (nominativo, sistema, lingua; mai email o password), acceso di fabbrica e disattivabile dal menu Telegram del sysop. La richiesta di collegamento nodo indica anche il programma scelto.
- Visite per Stato: tolto il messaggio tecnico sul proxy mostrato ai visitatori; resta una nota neutra.

## 0.37.4 - 2026-12-06

- Contatti: il menu «Che programma usa il tuo nodo?» è stretto e sta sulla stessa riga dell’etichetta, invece di occupare un rigo intero.

## 0.37.3 - 2026-12-06

- Contatti, «Collega il tuo nodo a questo cluster» (la frase era sbagliata, parlava in prima persona): ora il modulo chiede in evidenza che programma usa il nodo (DXSpider, CC Cluster, AR-Cluster, altro) e la scelta compare nella richiesta ricevuta dal sysop. L’email al partner non cambia ancora in base al programma.

## 0.37.2 - 2026-12-06

- Registrazione: la scelta del sistema (logger/Telnet, DXSpider, CC Cluster, AR-Cluster) è ora in evidenza, in cima al modulo, con quattro riquadri e una spiegazione ciascuno al posto del piccolo menu sotto l’email.
- Contatti: «Collega il mio nodo a questo cluster», per chiarire che è il nodo di chi scrive a collegarsi al tuo (in 6 lingue).

## 0.37.1 - 2026-12-06

- Pannello, Registrazioni dal portale: nuova colonna «Sistema» con il tipo di cluster scelto da ciascuno (Logger/Telnet, DXSpider, CC Cluster, AR-Cluster).

## 0.37.0 - 2026-12-06

- Recupero dei dati di collegamento: nella pagina di registrazione basta scrivere il nominativo. La risposta è sempre la stessa, esista o no; se è registrato, il link va solo all’email già registrata (1 ora, una volta sola, al massimo una richiesta ogni 30 minuti per nominativo e 60 al giorno in tutto). Cliccandolo il sistema genera una nuova password, sostituisce la vecchia in DXSpider (nuova coda `.reset` in `presence.pm`, solo per account registrati dal portale), la mostra una volta e la manda per email con i dati. Email del link in 6 lingue.
- Visite per Stato: l’indirizzo del visitatore dietro un proxy locale (OPNsense/HAProxy, Cloudflare Tunnel) si legge dalle intestazioni del proxy anche senza DXREGIA_TRUST_CLOUDFLARE; le visite già contate senza Paese restano senza. Letti anche gli indirizzi scritti con la porta (`1.2.3.4:5678`, `[::1]:443`) e i proxy con indirizzo 100.64.0.0/10.

## 0.36.2 - 2026-12-06

- Piè di pagina su una sola riga, centrato, uguale in tutte le pagine (portale e pannello); il contatore visite è un link come gli altri, non un pulsante.
- Visite per Stato: se il conteggio è vuoto la finestra dice il motivo (database dei Paesi mancante, oppure indirizzo dei visitatori non riconoscibile dietro un proxy), e il database si cerca di nuovo ogni minuto invece che solo all’avvio.
- Accessi al nodo: la pagina non resta più bloccata su «Caricamento…». Il log del mese si legge senza creare una stringa per ogni riga, il risultato vale 20 secondi e dopo 25 secondi senza risposta compare un messaggio.
- Richieste dal portale: ogni richiesta ha uno stato chiaro (Da evadere, In configurazione automatica, Evasa, Evasa · partner collegato), filtri Tutte/Da evadere/Evase e il tasto «Segna come evasa».
- Prestazioni: gli aggiornamenti periodici da 5 secondi in su si fermano quando la scheda è in secondo piano o il telefono è bloccato.

## 0.36.1 - 2026-12-06

- Email di conferma in tutte le 6 lingue: dice chiaramente che è una conferma di registrazione, che senza il clic non si registra nulla e che subito dopo arriva la seconda email con i dati e la password scelta dal sistema (il testo vecchio parlava ancora di password scelta da chi si registra).
- Email meno sospette per i filtri antispam: ogni messaggio ha ora Date, Message-ID con il dominio del mittente e le intestazioni di messaggio automatico (Auto-Submitted, X-Auto-Response-Suppress); il link punta al portale e il testo mostra anche l’indirizzo per intero.
- Log DXSpider su smartphone: al posto della tabella larga e altissima ogni evento è una scheda compatta di 2-3 righe (ora, categoria, direzione, nominativo con bandiera e messaggio, poi IP e sessione in piccolo), con una barra colorata per categoria.

## 0.36.0 - 2026-12-06

- Pagina del sysop riscritta: la prima configurazione ha spiegazioni, passi numerati e importazione chiara; dopo il salvataggio la pagina diventa la scheda "Il mio nodo e il mio sysop" con due schede (nodo, sysop), lucchetto sui dati fissi, anteprima di come sono scritti nel nodo (DXVars.pm) e modifica dei dati modificabili.
- Pannello di amministrazione su smartphone: il menu lungo diventa una barra in alto con la sezione corrente (famiglia e pagina) e un menu a tendina con le stesse famiglie e sotto-famiglie; si chiude da solo quando scegli una pagina.
- Piè di pagina unico per tutto il portale, anche nel pannello di amministrazione: DXRegia con versione, autore, e sotto "Derivato da DXSpider Mojo" con versione e build.

## 0.35.0 - 2026-12-06

- Registrazione: chi si registra sceglie che sistema usa (programma di log o Telnet, DXSpider, CC Cluster, AR-Cluster) e riceve solo la configurazione adatta. La pagina mostra prima i dati generali e sotto la configurazione del tipo scelto, con il tasto di download; l'email porta gli stessi dati nel testo, senza allegati, perché gli antivirus non blocchino il messaggio.
- File connect per DXSpider corretto secondo la documentazione ufficiale (wiki.dxcluster.org): nome in minuscolo come il nodo che accoglie, prompt `'ogin: '` e `'assword:'`, riga `client` con il nodo remoto. Per CC Cluster e AR-Cluster non ho trovato un formato di configurazione documentato pubblicamente: ricevono i dati e il passaggio da fare, senza un file inventato.

## 0.34.0 - 2026-12-06

- Pannello di amministrazione: menu riordinato in famiglie e sotto-famiglie. Panoramica (stato, guida, log, analytics); Cluster (Nodo: configurazione, accesso web, console, opzioni Telnet, messaggio, script di avvio; Filtri e blocchi: hop e liste di blocco); Utenti (accessi al nodo, registrazione dal portale, Telegram degli utenti); Rete (partner, richieste, email, RBN); Telegram sysop; Sistema (backup, aggiornamenti, posta, sicurezza, password, effetti). Le pagine sono le stesse di prima.

## 0.33.0 - 2026-12-06

- Registrazione dal portale: la password non la sceglie più la persona. Alla conferma dell'email il sistema abilita il nominativo in automatico (senza attendere il sysop), genera la password, la mostra una sola volta nella pagina e la spedisce per email insieme ai dati di collegamento (server, porta, nominativo) e a un file connect per DXSpider; per CC Cluster, AR-Cluster e logger valgono gli stessi dati. La pagina offre anche il download dei file di configurazione.
- Portale: banner più compatti e affiancati. Aurora ora mostra modi, funzioni principali (cascata, scheda DXCC, Fox e UltraFOX, contest e satelliti) e la dicitura «nuova app» in una riga sola; accanto c'è il nuovo banner di Telegram (avvisi dei nominativi seguiti, bande e ore di silenzio, rapporto giornaliero, propagazione e DXpedition, 10 lingue) con il tasto che porta alla guida. Ognuno si chiude per 7 giorni.
- Chi non si collega entro 2 giorni dalla registrazione viene eliminato in automatico (e il nodo ne revoca l'accesso); chi si è collegato almeno una volta non viene mai tolto da questa regola. I giorni si cambiano in Utenti registrati; l'elenco mostra chi è collegato e la scadenza di chi non lo è ancora. Vale per le nuove registrazioni, non per quelle già presenti.

## 0.32.1 - 2026-12-05

- Portale su smartphone con tema scuro: le righe nuove del cluster si evidenziano ora in ambra pieno, ben visibile (prima, con il tema invertito, il giallo diventava un marrone quasi invisibile). Intestazione: margine superiore che rispetta sempre l'area sicura dell'iPhone (notch e barra di stato) a ogni larghezza, e barra della vista mobile senza sfocatura.

## 0.32.0 - 2026-12-05

- Telegram, benvenuto per i nuovi utenti: appena un utente conferma il codice di collegamento riceve, nella sua lingua (10), la conferma, una breve spiegazione di cosa può fare (bande, silenzio, avvisi subito o raggruppati, rapporto giornaliero) e l'elenco dei suoi comandi attivi.

## 0.31.0 - 2026-12-05

- Telegram, comando del sysop `/online` (alias `/collegati`): elenco di chi è collegato in telnet e sul web, con bandiera e nominativo su 3 colonne e il numero esatto per ciascun gruppo.
- Telegram, `/status` più dettagliato: nodi partner, utenti telnet, utenti web e totale.
- Telegram, messaggi a colonne fisse: stato, nodi partner, statistiche, visite, propagazione, spedizioni, backup e risorse usano un blocco a spaziatura fissa con campi di larghezza costante (come il grafico per banda).

## 0.30.3 - 2026-12-05

- Portale su smartphone (iPhone): le righe nuove del cluster mostrano il testo subito, con evidenziazione gialla fissa invece dell'animazione che su iOS lasciava solo il bagliore; intestazione nitida (tolto lo sfocato dietro la barra).

## 0.30.2 - 2026-12-05

- Portale: «Visite per Stato» si apre ora come finestra al centro dello schermo, con sfondo che si chiude al clic, tasto × ed Esc; prima era un riquadro sopra il piè di pagina che su alcuni schermi non compariva. Il piè di pagina è un componente unico (`SiteFooter.svelte`) presente su tutte le pagine.

## 0.30.1 - 2026-12-05

- Telegram, comandi del sysop con nomi inglesi: `/help`, `/status`, `/partners`, `/spot`, `/news`, `/stats`, `/visits`, `/propagation`, `/expeditions`, `/backup`, `/resources`, `/alert`, `/alerts`, `/remove`. I nomi italiani funzionano ancora come alias; il menu «/» delle chat del sysop mostra solo quelli inglesi, le descrizioni restano in italiano. I comandi personalizzati non cambiano (e non possono usare né i nomi inglesi né quelli italiani riservati).

## 0.30.0 - 2026-12-05

- Telegram, utenti del portale: i comandi hanno nomi inglesi: `/link`, `/code`, `/alert`, `/alerts`, `/remove`, `/bands`, `/notify`, `/quiet`, `/report`, `/today`, `/latest`, `/settings`, `/unlink`, `/stats`, `/propagation`, `/expeditions`, `/help`, `/lang` (`/spot` e `/start` restano). I vecchi nomi italiani continuano a funzionare come alias. Anche gli argomenti sono bilingui: `/notify now`, `/bands all`, `/report 08:00 alerts propagation expeditions stats` (subito, tutte, allarmi, propagazione, spedizioni, statistiche restano validi).
- Aiuto, menu «/» di Telegram (in ogni lingua), messaggi del bot e guida del portale (6 lingue) citano solo i nomi inglesi. Pannello: «Comandi per gli utenti» mostra il nome inglese. I comandi del sysop non cambiano.

## 0.29.2 - 2026-12-05

- Portale: la pagina `/telegram` ora spiega tutto in 6 lingue: cosa si può fare, cosa serve (registrazione confermata, con il collegamento a Registrati), i quattro passi per collegarsi con il pulsante che apre il bot, e i primi comandi. Nelle pagine di registrazione resta un riquadro breve che rimanda alla guida.

## 0.29.1 - 2026-12-05

- Pannello sysop: gruppo di menu «Utenti Telegram» separato da «Telegram». Telegram (sysop) resta con Configurazione e Gestione comandi; Utenti Telegram ha «Collegamento e utenti» (abilitazione, nome del bot, utenti collegati) e «Comandi degli utenti» (attivare, spegnere o rinominare ogni comando).
- Portale: voce «Telegram» sempre presente nel menu a sinistra, con la pagina `/telegram` che spiega come collegarsi in 6 lingue; se il bot non è ancora attivo lo dice invece di sparire.

## 0.29.0 - 2026-12-05

- Telegram, utenti del portale: il bot risponde in 10 lingue (italiano, inglese, francese, tedesco, spagnolo, portoghese, russo, cinese, giapponese, olandese). Prima del collegamento la lingua è quella di Telegram dell'utente (`language_code`, italiano se non è tra le dieci); al collegamento si fissa nell'utente, anche per gli allarmi, i rapporti e l'email del codice. Chi era già collegato prende la lingua di Telegram al primo messaggio.
- Nuovo comando `/lingua`: senza argomento mostra l'elenco e la lingua attuale, con un codice (`it en fr de es pt ru zh ja nl`) la cambia. `/bande` e `/avvisi` accettano anche le parole nella lingua dell'utente (`all`, `now`, ...). I nomi dei comandi restano quelli italiani.
- Il menu «/» di Telegram ha una versione per ogni lingua (l'italiano è quella predefinita); la descrizione scritta dal sysop vale per tutte. I messaggi del sysop restano in italiano.

## 0.28.0 - 2026-12-05

- Telegram, utenti del portale: comandi per personalizzare il servizio. `/bande` (solo le bande che interessano), `/avvisi` (subito o raggruppati ogni 1/3/6/12 ore), `/silenzio` (ore senza avvisi), `/rapporto` (un messaggio al giorno all'ora scelta, con allarmi, propagazione, spedizioni, statistiche), `/oggi`, `/ultimi`, `/impostazioni`. Menu «/» di Telegram separato: ridotto per gli utenti, completo per le chat del sysop.
- Pannello: sezione «Comandi per gli utenti», separata dai comandi del sysop. Tutti attivi di fabbrica; il sysop può spegnerne uno o cambiarne la descrizione.
- Portale: le pagine Contatti, Registrazione e Statistiche usano lo stesso menu a sinistra delle altre. Registrazione: titolo centrato sopra due schede affiancate e uguali; riquadro «Avvisi su Telegram» con i passi per collegarsi, in 6 lingue, visibile solo se il bot è attivo e il nome del bot è scritto.

## 0.27.1 - 2026-12-05

- Portale: il piè di pagina mostra «Bot Telegram» con il collegamento al bot, se il sysop ha scritto il nome del bot in Telegram › Configurazione › Utenti del portale (con bot attivo e utenti abilitati). Il portale chiede solo il nome pubblico del bot, mai il token.

## 0.27.0 - 2026-12-05

- Telegram per gli utenti del portale (spento di default, si accende in Telegram › Configurazione › Utenti del portale). Chi è registrato sul nodo scrive al bot `/collega NOMINATIVO`: il nodo spedisce un codice all'email della registrazione e la chat si collega solo se il codice torna indietro con `/codice`. Il collegamento decade se la registrazione viene revocata.
- Gli utenti collegati possono seguire fino a 10 nominativi o prefissi (`/allarme`, `/allarmi`, `/rimuovi`), cercare spot, vedere statistiche, propagazione e spedizioni, e scollegarsi (`/scollega`). Non vedono i comandi né gli avvisi del sysop. Il sysop vede chi è collegato e può scollegarlo.
- Limiti: 3 richieste di codice per chat e 30 in totale all'ora, 5 tentativi per codice, 40 avvisi all'ora per chat. Di ogni utente si salvano solo nominativo, identificativo della chat e allarmi (`local_data/dxregia-telegram-users.json`).

## 0.26.0 - 2026-12-05

- Statistiche: confronto di oggi con ieri e con la media dei giorni precedenti (oggi è confrontato con quanto la media avrebbe prodotto a quest'ora, in UTC).
- Statistiche: andamento giorno per giorno di una banda a scelta (7 e 30 giorni), per vedere quando si apre e quando si chiude.
- Statistiche: classifica degli Stati degli spotter, accanto a quella degli Stati dei DX.

## 0.25.0 - 2026-12-05

- Telegram: avviso immediato sulle novità di EA3CV (opzione in Telegram › Configurazione, controllo ogni 20 minuti).
- Telegram: allarmi spot. Scegli nominativi (o prefissi con asterisco, per esempio K1*) e ricevi un messaggio appena vengono spottati, anche a portale chiuso. Si gestiscono dal pannello o con `/allarme`, `/allarmi`, `/rimuovi`.
- Statistiche del portale: periodo a scelta (oggi, 7 o 30 giorni), con grafico degli spot per giorno e per ora UTC.
- Ricerca spot: il nominativo cercato compare nell'indirizzo della pagina (`?view=research&call=IU3WJQ`), quindi il risultato si copia e si condivide con «Copia il link».
- Ricerca spot: esportazione dello storico in CSV o ADIF, creata nel browser (gli spot non sono QSO: l'ADIF serve per importarli in un elenco, con l'autore dello spot nel commento).

## 0.24.2 - 2026-12-05

- Telegram: messaggi più curati. Titoli in grassetto con emoji, elenchi ordinati, semafori per i nodi partner (verde collegato, rosso no), barre per le bande, bandiere per gli Stati delle visite, condizioni HF a colori. Valgono per comandi, messaggi automatici e avvisi (nodo scollegato o tornato, richieste, riepilogo). I comandi creati dal sysop restano testo semplice.

## 0.24.1 - 2026-12-05

- Telegram, messaggi automatici: i rapporti di controllo partono solo quando serve (opzione «Invia solo se c'è qualcosa da segnalare», accesa di norma). Partner: solo se un nodo non è collegato. Novità EA3CV: solo se ce ne sono. Propagazione: solo con tempesta geomagnetica (K 5 o più, A 30 o più). Spedizioni: solo se ce ne sono di nuove. Backup: solo se manca, ha più di 36 ore o è fallito. Risorse: solo con disco sotto il 15% libero o memoria sotto il 10%. Stato, statistiche e visite restano rapporti periodici. «Invia ora» e i comandi rispondono sempre.

## 0.24.0 - 2026-12-05

- Telegram: nuovi comandi `/spot NOMINATIVO` (ultimi spot nelle 48 ore), `/novita` (novità del ramo mojo di EA3CV rispetto al commit usato da DXRegia), `/statistiche` (spot delle 24 ore per banda e nominativi più spottati), `/visite`, `/propagazione`, `/spedizioni`, `/backup`, `/risorse`.
- Messaggi automatici: ogni rapporto (tranne `/spot`) si può far arrivare da solo a un'ora scelta e in giorni scelti, da Telegram › Configurazione, con «Invia ora» per provarlo. «Novità» arriva solo quando EA3CV ha pubblicato qualcosa di nuovo. Tutto spento di default.

## 0.23.3 - 2026-12-05

- Smartphone: il giallo dei nuovi spot ora è applicato alle celle della riga, perché alcuni browser per telefono non mostravano lo sfondo animato sulla riga.

## 0.23.2 - 2026-12-04

- Smartphone: tolta la striscia degli indici solari (SFI, K, SSN) sotto l'intestazione; le notizie scorrevoli non compaiono su telefono.

## 0.23.1 - 2026-12-04

- Pagina spot su PC: ancora più stretta di 200 px (150 px di margine per lato).
- Piè di pagina su una riga sola, largo quanto la pagina: a sinistra DXRegia con versione e autore, a destra DXSpider, visite e GitHub. Sotto i 900 px torna su più righe.

## 0.23.0 - 2026-12-04

- Piè di pagina del portale rifatto: in evidenza DXRegia con la versione e «Sviluppato da IU3WJQ · Tiziano Cassone», poi la versione di DXSpider Mojo, il conteggio visite e il collegamento a GitHub.
- Il conteggio visite è cliccabile: mostra le visite per Stato degli ultimi 90 giorni. Il Paese si ricava dall'indirizzo del visitatore con il database già presente sul nodo (dbip-country.mmdb); l'indirizzo non si salva. Il conteggio parte dalle prime visite dopo l'aggiornamento.
- Nuova pagina del pannello «Effetti grafici» (Gestione): neve, luci di Natale, Babbo Natale che cammina sul bordo alto della tabella e slitta con la renna, ognuno attivabile a parte. Sono spenti finché non si accendono e si fermano con «riduci animazioni».

## 0.22.9 - 2026-12-04

- Pagina spot su PC: larghezza ridotta di 100 px rispetto a tutto lo schermo (50 px di margine per lato).

## 0.22.8 - 2026-12-04

- Pagina spot su PC: tolto davvero il limite di larghezza (1240 px) che teneva stretta la tabella; ora usa tutto lo schermo e le colonne non sono più tagliate.

## 0.22.7 - 2026-12-04

- Pagina spot su PC: il banner è largo quanto menu e tabella insieme e sta sopra a entrambi; il menu parte all'altezza della tabella.
- Bot Telegram, comando /stato: ora conta gli utenti collegati (prima mostrava sempre 0).

## 0.22.6 - 2026-12-04

- Pagina spot su PC: colonna di sinistra più larga (224 px); la colonna LoTW/eQSL non va più a capo; il banner pubblicitario è più piccolo e centrato.
- Le notizie (spedizioni e bollettino WWV) passano al centro dell'intestazione; gli indici solari passano nella colonna di sinistra.
- Pulsanti ridisegnati: piatti, senza ombra e senza sollevamento al passaggio del mouse.
- Pagina Telegram › Configurazione: campo token e chat autorizzate a tutta larghezza, chat mostrate come riquadri con una piccola × senza cornice.

## 0.22.5 - 2026-12-04

- Pagina spot su PC: la colonna di sinistra è più stretta (188 px) e compatta (pulsanti e filtri più piccoli) e la pagina non ha più il limite di larghezza, così la tabella degli spot usa tutto lo spazio rimasto.

## 0.22.4 - 2026-12-04

- Pagina spot su PC (schermi da 901 px): i pulsanti Spot in diretta, Ricerca, Allarmi, Propagazione, RBN, Statistiche, Contatti e Registrati e tutti i filtri stanno nella colonna di sinistra; la tabella degli spot usa tutta la larghezza a destra. Sulle altre pagine (Contatti, Registrati, Statistiche) la navigazione resta in alto.

## 0.22.3 - 2026-12-04

- Smartphone, solo spot: tolta la barra di navigazione in basso (finiva sotto l'angolo arrotondato dell'iPhone). Accanto al logo c'è un menu con Spot, Contatti e Registrati; Ricerca, Allarmi, Propagazione, RBN e Statistiche restano sul PC. Banner solare e notizie DX tolti: gli indici SFI, A, K e SSN stanno in una riga sotto il logo.
- Smartphone: la pagina Registrati non mostra più i dati per il logger. Aggiunti i bordi sicuri dell'iPhone e il gesto «tira verso il basso per aggiornare» (anche nell'app installata).

## 0.22.2 - 2026-12-04

- Bot Telegram: scrive nel registro quando inizia ad ascoltare, quando si ferma, quando non riesce a leggere i messaggi e quando ne riceve da una chat non autorizzata.

## 0.22.1 - 2026-12-04

- Pagina Telegram: campi di testo, elenchi e caselle con lo stesso stile degli altri moduli del pannello (prima comparivano piccoli e senza bordo).

## 0.22.0 - 2026-12-04

- Menu Telegram nel pannello admin, con Configurazione (token del bot, chat autorizzate, messaggio di prova) e Gestione comandi. Il bot risponde solo alle chat autorizzate: comandi `/aiuto`, `/stato`, `/partner` e comandi propri con azioni a elenco chiuso (testo fisso, stato, partner), mai comandi di shell.
- Avvisi su Telegram, ciascuno col suo interruttore e in aggiunta alle email: nodo partner scollegato o tornato collegato, nuova richiesta dal portale, riepilogo giornaliero.

## 0.21.0 - 2026-12-04

- Pagina spot compatta su smartphone (fino a 700 px): barra in alto di una riga, barra di navigazione in basso (Spot, Ricerca, Allarmi, Propagazione, Altro), striscia solare e notizie DX sulla stessa riga, banner Aurora nascosto, filtri a scomparsa dietro il pulsante azzurro. LoTW ed eQSL diventano le lettere L ed E sulla stessa riga dello spot.

## 0.20.1 - 2026-12-04

- Lo script che assegna manifest e icona al pannello `/admin` passa in un file esterno (`admin-manifest.js`): era inline e la politica CSP `script-src 'self'` lo bloccava, con un errore in console e l'app installabile admin senza la sua icona.

## 0.20.0 - 2026-12-04

- Pagina pubblica degli spot, idee dal cluster 9M2PJU-2: filtro per continente del DX (EU, NA, SA, AS, AF, OC, AN), filtri rapidi «Solo DX» (altro continente rispetto a chi lo segnala), «Ultimi 15 min», «LoTW» e «Spedizioni» (stazioni annunciate su NG3K), striscia degli indici solari (SFI, A, K, SSN, dati HamQSL già scaricati dal nodo) che apre la propagazione, barra di notizie con le spedizioni DX e l'ultimo bollettino WWV (si ferma al passaggio del mouse; con «riduci movimento» resta ferma).
- Stella accanto al nominativo del DX: crea un allarme radio per quella stazione, nello stesso archivio della pagina Allarmi radio (massimo 20 allarmi).
- Selettore del tema: Automatico (segue il sistema), Chiaro o Scuro. Le lingue sono sei.
- Il filtro salvato ricorda anche i continenti scelti.
- Pannello sysop, Nodi partner: la tabella separa le uscite dagli ingressi, con intestazione e conteggio per gruppo; la colonna «Direzione» non serve più.

## 0.19.15 - 2026-12-02

- Sicurezza (verifica del 2 dicembre): l'indirizzo del visitatore si legge solo da `X-Forwarded-For` (tutte le righe, vale l'ultimo valore, quello del proxy) e, dietro Cloudflare, da `CF-Connecting-IP` con `DXREGIA_TRUST_CLOUDFLARE=on`. `X-Real-IP` non si legge più: un proxy che manda l'indirizzo solo lì (ad esempio nginx) deve scriverlo in `X-Forwarded-For`, altrimenti i limiti per indirizzo non si applicano.
- Sicurezza: niente elenco delle cartelle, intestazioni email senza a capo, indirizzi riservati esclusi dai nodi con collegamento automatico (ora anche `::/96`, SIIT e `fec0::/10`), `Cache-Control: no-store` su `/api/`, indirizzo interno del motore nascosto ai visitatori. Un 404 su `/assets/` non resta più in cache per un anno.
- Dati personali: le richieste del modulo di contatto si cancellano dopo 180 giorni (anche se ancora «In coda») e le registrazioni mai completate dopo 30 giorni, all'avvio e poi ogni giorno.
- Il pannello non perde più l'avviso «richieste nuove» dopo la pulizia automatica delle richieste vecchie.
- Rinominare un nodo non aggira più la regola del suffisso.
- Modulo pubblico: il suffisso del nodo può essere seguito da uno spazio (tastiere del telefono). I campi «password che chiede il mio nodo» e «locator» della registrazione non bloccano più l'invio: il controllo HTML era scritto in un modo che Svelte alterava.
- Tolto dal repository `dxregia/backend/dxregia.exe` (17 MB, finito per errore nel commit della 0.19.13); un `go build` nella cartella backend non lo rimette in Git.

## 0.19.14 - 2026-12-01

- Intestazione pubblica: orologio UTC e orologio locale del visitatore.

## 0.19.13 - 2026-11-30

- Un nodo nuovo non si crea più senza suffisso (VE9SC-1): il modulo pubblico, la coda automatica e il pulsante «Aggiungi» del pannello lo rifiutano. I nodi già registrati non cambiano.

## 0.19.12 - 2026-11-30

- Modulo «Collegati a DXRegia»: l'indicativo del nodo va scritto completo, con il suffisso (ad esempio VE9SC-1). Il modulo lo controlla prima dell'invio e il server rifiuta quello senza suffisso, che è l'indicativo dell'utente e non del nodo.

## 0.19.11 - 2026-11-29

- Nodo in una lista di blocco: nella scheda del partner compare «Accetta questo nodo». Lo toglie dagli elenchi (con copia di sicurezza in una cartella che il motore non legge), fa rileggere gli elenchi senza riavvio e la preparazione automatica riparte da sola.
- Motore: una copia come `badnode.bak-qualcosa` non viene più letta come elenco attivo (teneva bloccato un nodo già sbloccato). Modifica registrata in `engine/perl/DXHash.pm`.

## 0.19.10 - 2026-11-29

- Correzione: l'app Admin da smartphone ora si installa davvero con il suo indirizzo (/admin) e la sua icona. Prima il browser leggeva ancora il manifest del cluster, perché veniva cambiato da uno script dopo.

## 0.19.9 - 2026-11-29

- Sullo smartphone si può installare anche il pannello di amministrazione come app a sé, con la sua icona (fascia «ADMIN») e aperta direttamente in /admin. L'app del cluster resta separata.

## 0.19.8 - 2026-11-29

- Nella scheda del partner il blocco «Collegati tu» resta sempre aperto.

## 0.19.7 - 2026-11-29

- Le email al sysop ora si riconoscono a colpo d'occhio: ogni tipo ha il suo colore, un simbolo nell'oggetto e un'etichetta in alto (nuovo partner verde, scollegato rosso, in attesa arancio, nuova richiesta viola, riepilogo e prova grigi).

## [Unreleased]

## [0.19.6] - 2026-11-29

### Changed

- The new admin pages are translated into the six languages: the configuration guide, the country history, the unread requests banner, the "Impostazioni" menu and the new partner card ("Cosa fare ora", "Lui si collega a te", "Strumenti avanzati", "In attesa che si colleghi"). Texts built by the code (lists such as "a, b" or "x · y", and the banner with callers) are translated piece by piece. The banner now writes "· 2 messaggi" instead of "e 2 messaggi" and says "configurazione automatica avviata".

## [0.19.5] - 2026-11-29

### Changed

- The engine is more tolerant with partner nodes: a registered node with a password is no longer stopped for over half a minute when it reconnects in a hurry while its owner is still configuring it. Partner nodes now get a 3 second guard instead of 30; human users keep the 30 second protection. The engine restarts once on update.

## [0.19.4] - 2026-11-29

### Added

- Second request for a node that is already registered (forgotten password, double request, or someone trying to abuse the form): nothing is changed and nothing is shown on the page. The existing instructions are emailed again only to the address already on the partner card, at most once a day per node. The person always sees the same message, so the form does not reveal whether a node exists.

### Fixed

- The "Nodo partner scollegato" alert no longer fires for a partner created from the form that has never connected: it still has to configure its node. The sysop gets the two-day notice instead.

## [0.19.3] - 2026-11-29

### Added

- A partner created from the form whose node already exists in DXSpider and is **locked** no longer stops half way: if the node is not in a block list (badnode, badspotter, base or local), the automatic setup unlocks it, enables the inbound access with the password already shown and sends the instructions email again, with no click from the sysop. A node that is in a block list is never unlocked automatically; the card gets a note.
- Partner card: a coloured "Cosa fare ora" line at the top says in one sentence what to do (usually nothing).

### Changed

- Partner card: "Lui si collega a te" comes first; "Collegati tu a lui" is optional and collapsed for partners that came from the form; "Prova ingresso ora", "Attiva prova automatica", "Invia dati pubblici" and "Aggiorna stato" are folded under "Strumenti avanzati" and are never needed.
- Partner list: a partner that is enabled and has never connected shows "In attesa che si colleghi" (amber) instead of a red "Collegamento non confermato" or "Prova in ingresso".
- Contact form: the password field of the person's own node appears only after ticking "Il mio nodo richiede una password" (in the six languages), with a clearer explanation of the two different passwords.
- Sysop notification email: no internal jargon ("Mojo"), and it says nothing is needed from the sysop.

## [0.19.2] - 2026-11-29

### Added

- Contact form, "Link my node": after sending, the person sees a configuration card with our node, address, port, their login and the **password in clear** (to copy or download), plus an example DXSpider connection script. The password is created by the server, used for the inbound access and also emailed. It is shown only when the automatic setup will really run (feature on, node not registered yet, daily limit not reached).
- Email to the sysop when an automatic partner has not connected two days after the form ("nessun collegamento dopo due giorni").

### Changed

- Automatic setup is inbound first: the node is ready to accept the partner at once. DXRegia no longer dials out every two minutes by default; it connects out (and retries) only when the person gave the password of their own node. Outgoing connections only go to public addresses.
- Contact page: "Collega il mio nodo" is now the first card and selected by default; "Scrivi al sysop" is the second. The two cards have different colours (green and amber). All new texts exist in the six languages.
- Contact form layout: the node callsign moved into the "Il tuo nodo" section with a short label (so fields line up), clearer wording for the optional node password, and the browser no longer auto-fills it.

- Partner cards: "Nome del referente" and "Nome della persona" were the same person, so there is now a single field, "Nome del referente". Cards that only had the old "persona" name show it in the new field. The name typed in the public form ("Nome") lands in that field, also when the card is prepared from a request.

## [0.19.1] - 2026-11-29

### Changed

- Automatic partner setup is now complete: besides the inbound access, DXRegia connects out to the new node by itself and keeps retrying if the link drops (with the node's password if the form gave one). It only connects to public addresses, never to private, loopback or link-local ones.

### Added

- You get an email when a new partner really connects ("nuovo partner collegato"), with how it connected (inbound or outbound). Partners already connected before this version are not announced.
- If the automatic setup stops (typically the callsign already exists as a user), the person who filled the form gets an email in their language explaining what to send again, and you get a warning email. Previously it failed silently.

## [0.19.0] - 2026-11-29

### Added

- New "Impostazioni" menu with a "Guida alla configurazione" page: for every topic (node data, Telnet, web access, message of the day, partners, mail, security, password, backup, updates, block lists) it explains in plain words what it is for and what we recommend, shows a green or yellow dot for the real state, and a button to open the right page.
- Contact form, "Link my node": optional password field for nodes that require one. When filled, the automatic setup also saves the credentials and DXRegia connects out to the node by itself, in addition to the inbound access. The password is never stored in the list of requests.
- Partner cards: the node callsign can be corrected directly in the "Indicativo" field and saved with "Salva dati", while the node has not been enabled or its preparation failed; the files of the failed attempt are discarded. Enabled nodes stay locked.

### Changed

- Contact form: the callsign field is now labelled "Node callsign (with SSID, for example PA4JJ-3)". If the node name is the same callsign with an SSID, the automatic setup uses it, so a person who writes their own callsign no longer clashes with their Mojo user account.
- Partner cards: the confirmation or error after saving now scrolls into view and is highlighted.
- The sysop notification email says the automatic setup was started, and where to check the outcome.

## [0.18.5] - 2026-11-29

### Added

- Admin panel: a large red (node link requests) or amber (messages) banner with a pulsing bell now sits at the top of every page while there are unread requests, with the caller and whether the node was set up automatically, and a button to open "Richieste ricevute". The browser tab title also shows the number, for example "(2) DXRegia".

## [0.18.4] - 2026-11-29

### Fixed

- History cards: DXCC entities that share a flag are now one country (Italy and Sardinia, United States and Hawaii, Spain and its islands, Russia, Greece...), so the same country no longer appears several times with split counts, and the number of countries is correct.

### Changed

- Contact form, "Link my node": a clear note, in all six languages, says that sending the form sets everything up automatically (node entry, inbound access, and an email with address, port, callsign and password). After sending, the confirmation says the same and explains when the sysop replies instead (node already registered or daily limit reached).

## [0.18.3] - 2026-11-29

### Changed

- History cards: the order now runs down each column and then continues in the next one (most amateurs first at the top-left), instead of left to right row by row. Same for both lists.

## [0.18.2] - 2026-11-29

### Fixed

- Admin side menu: the mouse wheel over the menu scrolled the whole page; now the menu scrolls by itself when it is taller than the window, and the page stays still.

### Changed

- History cards in Stato del nodo are more compact: as many columns as fit the width, tighter rows, and both lists sorted by the number of different amateurs per country (most first, then by name).

## [0.18.1] - 2026-11-29

### Fixed

- The history cards showed 0: the engine wrote years and dates as text and the service discarded them. The service now reads both forms and the engine writes numbers.

### Changed

- The history cards are live: people connected now count at once, the page refreshes every 10 seconds and the engine re-reads its user archive every minute. Stronger colours: coloured header bars, bright count badges and white country tiles.
- Stato del nodo: "Radioamatori collegati al tuo nodo" is now "Radioamatori online".
- Public web cluster: spot frequencies are shown without decimals.

## [0.18.0] - 2026-11-29

### Added

- Stato del nodo: two history cards under the connected amateurs, with a year filter. One lists every country that has ever used the node (with the number of countries), the other counts the different amateurs per country (for example 150 for Italy). An amateur counts once even with different SSIDs.
- The engine hook now keeps `dxregia-countries.json`: every 10 minutes it adds to it the users who logged in to this node, so the history survives if the engine drops old users. New `GET /api/countries?year=` (sysop only).

## [0.17.1] - 2026-11-27

### Changed

- DXSpider engine updated with the 9 upstream EA3CV `mojo` commits from 23 to 27 November (bad-list recovery and loading, VPN rejection, `copyhash` and `load/baddx` commands, `download` with wildcards, PC92 transit fix, private IP normalisation, session takeover limited to the local console). DXWeb and DXWeb Admin changes are not included. Restarts the engine once on update.

## [0.17.0] - 2026-11-27

### Added

- Site protection: security headers (content policy, no framing, nosniff, HSTS behind an HTTPS proxy), per-address rate limits (logins 10/min, public forms 5/min), refusal of data-changing requests from other sites, growing delay after wrong passwords and 2FA codes (1 to 30 s), tighter server timeouts.
- Gestione > Sicurezza page (also in the `/mobile` menu): checklist, counters and the latest refused events, kept in memory only.

### Changed

- Sysop cookies are marked Secure behind a trusted proxy that sends `X-Forwarded-Proto: https`. Visitor addresses are read from `CF-Connecting-IP`, `X-Real-IP` or `X-Forwarded-For` only when the request comes from a loopback or private address; without them the per-address limit is not applied.

## [0.16.0] - 2026-11-24

### Added

- Smartphone page at `/mobile` (sysop login): bottom menu with Stato, Statistiche and Altro. Stato shows node status (Telnet listener, DXSpider cluster, silent partners), partner nodes, connected amateurs and server status (memory, disk, uptimes). Statistiche shows today's spots and portal visits. Altro links to the full admin panel. New sections only need a new entry in the menu.

## [0.15.8] - 2026-11-23

### Changed

- Dashboard: the list of connected amateurs shows eight rows per page instead of four, so a busy day fits on one page.

## [0.15.7] - 2026-11-23

### Changed

- Dashboard: the six status cards sit on two rows of three (two per row below 900 px, one on a phone) instead of one row, and their text wraps instead of being cut off with an ellipsis, so the latest events and the connection records can be read in full.

## [0.15.6] - 2026-11-23

### Added

- Dashboard card "Record collegati insieme": the highest number of users connected at the same time over Telnet and over the DXSpider web client, with the date it was reached. The records never reset (no daily or monthly window) and are stored in `local_data/dxregia-records.json`, so they survive restarts and are included in backups. The count comes from the presence snapshot every 5 seconds, with the same rule as the list of connected amateurs. New sysop-only endpoint `GET /api/records`.

## [0.15.5] - 2026-11-23

### Changed

- Updates page: a commit without a version name that changes only documentation (`docs/`, `*.md`) is no longer offered as an update, so the page no longer says "Aggiornamento disponibile" with a bare commit id after a docs-only push to `main`; those changes arrive with the next released version. A released version, or any change to the panel or the service, is offered as before.
- The "Disponibile" line is shown only when there is something to install. It shows the version name (for example `v0.15.5`) with the commit id in brackets; a commit with code that is not yet released reads "Versione non ancora rilasciata".

## [0.15.4] - 2026-11-23

### Changed

- Dashboard, "Radioamatori collegati al tuo nodo": the country name now sits under the callsign inside the same box (long names are shortened with an ellipsis, the full name is in the tooltip). The country used to appear only when hovering the flag.

## [0.15.3] - 2026-11-23

### Fixed

### Changed

- Dashboard, "Radioamatori collegati al tuo nodo": the newest connections come first, so whoever has been connected longest moves to the end. A callsign that has just connected (last 12 seconds) flashes, with a green LED running around the border of its box; with reduced motion enabled it shows a still green outline instead.

- The engine hook (`local/Local.pm`) was not upgraded on nodes that were already installed: the update only replaced it when its SHA-256 was in a fixed list, and the list had not been extended since 2026-11-20. Nodes kept an old hook, so the live reload of the "nodes and users blocked at login" lists (0.12.0) and the "Partner silenziosi" card (0.15.0) did not work, with no error shown. The hook now carries a `DXREGIA-MANAGED-HOOK` marker on its second line and any file with it is replaced on update; the missing versions were added to the list too. A file the sysop wrote (no marker, unknown digest) is still left alone. Tests cover fresh install, upgrade and custom file.

## [0.15.2] - 2026-11-23

### Changed

- Engine aligned to DXSpider Mojo build 931 (upstream commit `30e57466`): two upstream changes are applied on top of build 929. DXUser can rebuild a missing `dxusers.db` from the weekly `user_json` export; the bad* lists are validated and repaired at startup, with backups in `local_data/badlist-backups/`, and IPv6 CIDR handling no longer prints spurious warnings.
- The engine now converts `badnode.local` and `badspotter.local` from the old Perl hash format to plain text (one callsign per line) the first time it starts. The panel reads both formats and saves plain text, so the lists stay visible and are not overwritten after the update. Comments (`#`) at the top of a list are kept; the insertion date of an entry is no longer stored.
- Public page footer: "DXSpider Mojo" links to the upstream branch, and shows the engine build.
- The first update to this version restarts the engine, because `engine/` changes.

## [0.15.1] - 2026-11-23

### Fixed

- Admin panel: choosing a page from the menu (or using the browser's back button) now scrolls the window to the top, so the page's buttons are visible at once. Before, the page stayed at the scroll position of the menu entry that was clicked.

## [0.15.0] - 2026-11-23

### Added

- Dashboard, first row: a "Partner silenziosi" card lists connected partner nodes from which no DX spot has arrived for more than 30 minutes (the green LED does not show this). A "Ultimi eventi" card shows the latest link and start events of the engine (connections, restarts, take-overs).
- The engine hook (`presence.pm`) now records when each neighbouring node last sent a spot; the presence snapshot carries it as `SpotAt` on node channels. Because the hook is embedded in the binary, the first update to this version restarts the engine.

### Changed

- Dashboard, "Nodi partner" card: the country sits on the same line as the callsign, separated by a dot, and the nodes are laid out on three columns (18 per page), so the card is much lower.

## [0.14.2] - 2026-11-22

### Changed

- Dashboard: the "Nodi collegati in ingresso" card is gone. The "Nodi partner" card already lists every connected node, including inbound ones that are not registered as partners, with the IN tag, so the second card repeated the same information.

## [0.14.1] - 2026-11-22

### Changed

- The engine's startup log no longer shows the harmless `cannot stat '/spider/initial_data/*'` and `not a git repository` lines: `engine/perl/cluster.pl` skips the copy when the folder does not exist and asks git only when a repository exists (change dated in the file).
- Safety net in the service unit: after a clean stop, without a recent `keep-engine` file, a leftover engine process is stopped.

## [0.14.0] - 2026-11-22

### Changed

- Updates that do not touch the engine (DXSpider files, `COPYING`, `LICENSE`, `presence.pm`) no longer interrupt Telnet and the partner links: the web service restarts and the running engine stays up; the new service finds it and takes it over. When the engine changes, the update restarts everything as before. The first update that installs this version still restarts the engine, because the old service unit stops it; the following ones keep it.
- On Linux the engine now runs in its own process group, started by a small shell that records its process number and exit code. The web service stops it when the service stops, unless the update script left a recent `keep-engine` file. A crash of an engine taken over by a new service is still detected (automatic restart).
- The panel's diagnostic log shows when the new service took over the running engine and when a stopping service left it running.


### Fixed

- The admin panel stayed blank after sign-in since 0.12.0: the Backup page component was used but not imported (`BackupNode is not defined`). The build does not report a missing component, so it went unnoticed. Anyone who updated to 0.12.0 or 0.13.0 should update to 0.13.1.

## [0.13.0] - 2026-11-22

### Added

- Change the callsign of a partner node from its card, to fix a wrong callsign. It is possible only while the node has not been enabled in DXSpider and is not connected; after that the callsign also lives in the engine, so the node is deleted and registered again. Saved credentials move with the node and a note records the change.
- Preview before updating (Gestione > Aggiornamenti): the changes between the installed and the available version, taken from GitHub, and whether the update restarts the service or only replaces the panel files.

### Changed

- The last four browser confirmation windows (delete a contact request, delete a filter, revoke a registration, Telnet password required) now use the panel's own dialog, shared in `ConfirmDialog.svelte`.

## [0.12.0] - 2026-11-22

### Added

- Backup of the running node from the panel (Gestione > Backup): create one now or every day at a chosen UTC hour, keep the last 1-30 copies, download or delete them. The copy does not interrupt Telnet or the links; the user database is copied with SQLite's online backup and checked. Downloading and deleting need a full session (password and second factor). Restoring from a backup is still done from the terminal.
- Optional daily summary email (after 06:00 UTC) with the partners' status and the routing events, refused logins and automatic restarts of the last 24 hours. It is switched on in the email settings.
- The block lists page also edits the nodes and users blocked at login (`badnode` and `badspotter`). The entries are saved in the same `.local` files that `set/badnode` and `set/badspotter` write, and the node reloads them within seconds without a restart.

### Changed

- `backup_node.py backup` accepts `--online` for a running node. Without it the tool still requires a stopped node.

## [0.11.0] - 2026-11-22

### Added

- The DXSpider log shows two new categories: **Routing** (spots and PC92 packets the engine discarded, route changes rolled back) and **Accessi** (logins refused by `badip`, `badnode` or `badspotter`, too many connections, logins too close together, a second login refused). The existing search finds a partner by callsign. Private details (user IPs, packet contents) are not shown.
- The engine restarts by itself after an abnormal exit, up to five times in ten minutes; a clean exit (for example the sysop `shutdown` command) does not restart it. Each automatic restart is recorded in the DXSpider log.
- The node diagnostics show how long the service and the engine have been running and how many automatic restarts happened.

### Changed

- The DXSpider log moves to a new **Diagnostica** menu group, which leaves the Nodo group shorter.

## [0.10.0] - 2026-11-22

### Changed

- The DXSpider engine is aligned with upstream 1.57 build 929 (it was build 688): PC92 routing fixes with rollback, limits and bad-node/bad-spotter checks at login, new `load/badnode` and `load/badspotter` commands, automatic compression of old logs, many warnings and loops fixed. DXWeb and DXWeb Admin are not included.
- The panel console answers the new DXSpider question before replacing an older session of the same callsign.
- The laboratory callsigns of the Linux tests no longer start with Q, which upstream now rejects, and the test spot travels over a public-looking internal subnet because upstream drops PC61 from non-public addresses.

## [0.9.0] - 2026-11-22

### Changed

- Updates that change only the panel's pages and the documentation no longer restart the service: the files are replaced in place, so Telnet and the partner links stay connected. If the check on the new files fails, the previous pages are restored. Any change to the program, the engine or the system files still does the full update with a restart. `DXREGIA_FULL=1` forces the full update.

### Fixed

- The admin panel now shows the DXSpider version, the project link and the author in its footer.
- The Updates page names the versions (for example v0.8.0) next to the commits, instead of a possibly outdated "latest release". The admin sidebar showed a fixed v0.7.0: it now follows the real version.

## [0.8.0] - 2026-11-22

### Added

- Update DXRegia from the admin panel (Management > Updates). The page shows the installed and the available version, checks GitHub on demand and starts the official update after the sysop confirms in a dialog. No password is asked again: the sign-in with the two-step check is enough. Progress and the result are shown live, and the page reconnects by itself after the restart. Native Linux installs only. Installations made before this change need one last update from the terminal (`dxregia-update`) to install the two systemd units.

### Changed

- The partner nodes card on the admin status page shows the country flag and name of each node, a divider between the two columns, only the LED for active nodes and `IN` or `OUT` in the Direction column.

## [0.7.4] - 2026-11-21

### Fixed

- After a reboot, if the network or DNS is not ready yet, DXSpider Mojo no longer stays off: the service waits for the network (`network-online.target`, `nss-lookup.target`) and DXRegia retries the engine start every 10 seconds, up to every 2 minutes, until it answers.

### Changed

- The partner nodes card on the admin status page shows the nodes in two compact columns, 16 per page.

## [0.7.3] - 2026-11-21

### Changed

- In the partner list, "Unlock this node" and "Delete node" now ask for confirmation in a DXRegia dialog instead of the browser's own alert.

## [0.7.2] - 2026-11-21

### Fixed

- Public portal pages are now revalidated on every visit, so a browser never keeps showing an older version after an update. Hashed files in `/assets` stay cached. A page that still cannot find a file after an update reloads itself once.
- The portal footer (visits, DXSpider version, project link, author) stays at the bottom of the page when the content is short.

## [0.7.1] - 2026-11-21

### Changed

- The sysop two-step check is now remembered for 10 days on each browser. After the six-digit code, a persistent trusted-browser cookie lets the next password sign-in skip the code, even after closing the browser or restarting the service. Trust ends when the password or the second factor changes. Session length can now be set to 10 days.

## [0.7.0] - 2026-11-20

### Added

- Optional Reverse Beacon Network integration for CW and RTTY. Sysops can connect to the official feed from the admin panel. The public RBN tab shows the most recent reports, with DX or skimmer search, mode filters, SNR and quality. Telnet users can subscribe to the modes they want.

## [0.6.4] - 2026-11-20

### Changed

- Place the disk, RAM and node diagnostics cards on the same row on desktop. Disk and RAM show current usage as colored pie charts.
- Show the localized country or territory name when hovering over a connected station’s DXCC flag.

## [0.6.3] - 2026-11-20

### Changed

- Combine disk and RAM usage into one compact row on the node dashboard. Each resource has a ring chart for current usage and shows used, total and available space. Reduce the height of the diagnostics panel.

## [0.6.2] - 2026-11-20

### Changed

- Make the connected radio amateurs grid easier to read with larger callsigns and DXCC flags, white text in dark mode and no per-station clock. The desktop grid retains ten columns and four rows per page.
- Show the solar and radio indices on square, color-coded cards. The public Propagation page focuses on solar conditions, HF forecasts, VHF and the real-time MUF map.

## [0.6.1] - 2026-11-20

### Changed

- Show up to 40 connected radio amateurs in a ten-column, four-row grid on wide screens. Each station retains its DXCC flag, callsign, connection type and start time.

## [0.6.0] - 2026-11-20

### Added

- Propagation overview with HamQSL solar indices, HF conditions by day and night, VHF phenomena, the KC2G MUF map and observed activity by band and region.
- Graphical editor for DXSpider spot filters in the sysop panel.
- Telnet setup guide for seven loggers on the public registration page, in all six portal languages.
- Public portal and sysop dashboard screenshots in all six README translations.

### Changed

- The node dashboard has compact status cards, paginated partner nodes and a full-width grid with up to 30 connected radio amateurs per page on desktop. Callsign, DXCC flag, connection type and time share one line.
- Live spots use a compact table with a dedicated LoTW and eQSL AG column and a consolidated toolbar. Removed the Announcements page, the QSL service selector and new-entity highlighting.
- Reuse encoded JSON spot snapshots across requests until the archive changes.

### Fixed

- Recover missed spots from the archive after the live feed reconnects.
- Refresh the DXRegia-managed presence hook when upgrading from 0.5.0 so existing nodes report DXCC values for Telnet sessions.

## [0.5.0] - 2026-11-19

### Added

- Browser-local radio alert rules, opted-in system notifications, quiet hours, grouped reports, daily summaries and saved filter expiry.
- Saved web spot filters, compact and band views, a side-by-side band comparison, pause with archive recovery, corroboration, comment operators and filtered CSV export.
- DXCC directory, callsign suggestions and history, prefix exceptions, and geographic filters from DXSpider spot records.
- Node diagnostics for session refresh delay, disk space, log growth and managed process IDs.
- Latest spot age, web arrival timing and conditional spot snapshots, plus resumable live dashboard updates.
- Opt-in public status at /stato and configurable retention for event archives.
- Operator and ham quick-start guides, multilingual peering examples, migration and Raspberry Pi notes, and issue templates.
- Passwordless inbound access for CC Cluster peers by public IP or DNS hostname.
- Partner onboarding emails after local setup and a separate confirmation when an inbound session becomes active.
- Inbound session overview in the dashboard and a dedicated filter in the partner list.

- Public DX Cluster statistics, partner email history with redacted credentials, SMTP preferences and partner alerts.
- Persistent Telnet web console with command history, separate spot output and command suggestions.
- Prebuilt Linux installation packages and SHA-256 checksums for amd64 and arm64.
- Admin disk and RAM graphs with up to one hour of in-memory samples.

### Changed

- Consolidated the public navigation and spot search into the main header and the existing search field.
- Two-factor authentication is optional and verified web sessions persist across service restarts.
- Native first setup has LAN access, and radio registration sets the local cluster as Home Node.

### Fixed

- Saved Telnet banner translations are selected before login. Public IPs use the country database, local access uses the node’s callsign, and English is the fallback.
- The portal header stays in place when switching between spots, DXCC search and radio alerts.
- Updated the Linux checks for optional 2FA and persistent web sessions. Documentation-only changes skip those jobs.

## [0.4.0] - 2026-11-18

### Added
- Admin panel, Node menu: tooltips on the Telnet options, and a plain explanation that registration decides who can send spots.
- The portal can be installed as an app on a phone (manifest, service worker, install button; an instruction for Safari on iPhone).
- Telnet banner: the message of the day is shown before the login prompt, and its box grows to fit the text.
- User registration from the portal: a web form (callsign, email, password) with an email confirmation link; confirmed users are created in DXSpider with a bcrypt password and can send spots, and Telnet then asks for that password. Sysop page "Registered users" to enable it, set the public site address and revoke users.
- Access history page and a dashboard that separates partner nodes from the users connected to the node.
- Portal: dismissible Aurora sponsor banner on the spots page (six languages; closing it hides it for 7 days) and the author credit in the footer.
- Admin panel translated into the six portal languages (the language button is now in the admin header too). Texts live in `dxregia/web/src/adminTranslations.ts`; `scripts/missing_admin_strings.py` lists texts without a translation.
- Partner card: shows whether the partner is connected to this node (incoming) and when it first did.
- Portal footer: DXSpider version in use.
- Admin panel: the sysop session ends with a return to the login page, and its length can be chosen (Password page).
- Admin panel, Node menu: message of the day, crontab, startup script, block lists (words, DX callsigns, IP addresses), hop counts and filter inventory, each with tooltips. See `docs/NODE-SETTINGS.md`.

### Changed
- Spots page on a phone: a compact table with the flags always in view, multi-select drop-down filters (bands, modes), a slim sponsor bar and a header on one row.
- `update-native.sh` keeps only the last three previous versions after a successful update.
- The DXSpider Mojo engine now lives in `engine/` (original structure kept); `COPYING` and `LICENSE` stay at the root. Installers, the Docker image, the bundle builder and the CI were updated.
- `update-native.sh` accepts `DXREGIA_BRANCH` to update from a branch other than `main`.

### Fixed
- The node now reports the real DXSpider build (1.57, build 688 of upstream commit 9b55f03f) instead of a stale one.
- Portuguese texts for the spot filters and the sound button sat in the Spanish catalogue; the Portuguese portal showed them in English.
- A flat close button on the sponsor banner (it inherited the 3-D button style).

## [0.3.0] - 2026-11-18

### Added
- New logo: the word DXREGIA drawn by hand in very heavy blocks with an amber X and a pointed A, plus the DX icon for the favicon, phone and installable-site icons, in high definition (SVG and PNG, light and dark).
- Analytics center in the admin panel: portal audience (visits, unique visitors without cookies, language, devices, hours) and cluster activity (spots per day and hour, bands, modes, entities, callsigns).
- Rebuilt public spots page: multi-select filters on one row, search, a lens on callsigns, new spots highlighted with an optional sound, mode inferred from the frequency, light and dark theme, phone and tablet layout, a slim footer with the visit count and a project link.
- Announced DX operations (public NG3K ADXO feed) with a popup next to the callsign.
- Portal and emails in six languages (Italian, English, Spanish, German, French, Portuguese; English for any other language); HTML emails to partners with a confirmation at the first connection.
- Automatic partner setup from the Contact form, with a switch and a daily limit.
- Deletion of contact requests and partner nodes (a deleted node is disconnected and its access revoked); live dashboard with status LEDs; sign-in with user and password; admin panel moved to `/admin`.
- Documentation in six languages: README and installation and configuration guide (English first).

### Changed
- The sign-in step before the two-factor code now lasts 20 minutes.

## [0.2.0] - 2026-11-18

### Added
- Status dashboard with LEDs, counters, spots per band and latest spots.
- Partner nodes page in two cards (outgoing and incoming links), with "Enable and email" and a resend of the instructions.
- Management → Mail server panel with a test message.
- Flags for every DXCC entity on the web cluster.

### Fixed
- Saving a partner's record no longer erases its remote password.
- A Mojo account without a password no longer blocks the outgoing link.

## [0.1.0] - 2026-11-18

First published version, still in testing.

### Added
- Public spots page with filters, DXCC names and a mobile layout.
- Sysop area with protected sign-in, a mandatory change of the temporary password and TOTP confirmation.
- First-run wizard: configures, initialises and starts Mojo from the browser.
- Partner node management: live status, remote password, a preview of the peering script, Mojo account provisioning and automatic reconnection.
- Authenticated local Telnet console and Telnet options managed from the panel.
- Native Linux install and Docker, with updates through `dxregia-update`.

### Changed
- A partner's remote password is optional when saving; turning off reconnection keeps the password.
