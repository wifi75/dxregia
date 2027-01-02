# Piano di lavoro DXRegia

[Proposte numerate per le prossime versioni](docs/PROPOSTE.md)

## Prossimo passo
- 0.38.10: richiesta `set-inbound:` nel motore (password in ingresso scelta dal sysop per nodi DXSpider normali). Nessun pulsante «Imposta password» nel pannello.
- 0.41.1: nodi partner della panoramica a blocchi uniformi (`.partner-grid` in `Dashboard.svelte`). Non controllato a occhio in un browser; restano da rivedere gli altri riquadri della panoramica a risoluzioni basse.
- 0.41.0: banner SuperLoTW (app Android) in `Sponsor.svelte`, testi in `translations.ts` (chiavi `sponsorLo*`), immagini in `public/brand/`. Non controllato a occhio in un browser.
- 0.40.0: invio automatico degli inviti con giorno scelto (settimana: 0-6, mese: 1-28), campo `Day` in `dxregia-invite.json`.
- 0.39.4: la pagina Invita altri nodi non si apriva senza invii nel log (`Log: null`); corretto server e pagina.
- 0.39.3: menu laterale con scorrimento su schermi bassi e voci di menu tradotte (`adminTranslations.ts`). Le pagine nuove come «Invita altri nodi» hanno ancora i testi interni solo in italiano.
- 0.39.2: le email inoltrate dal motore passano dallo stesso SMTP del pannello (`mail_relay.go`, `-mail-relay`, script `local_data/dxregia-mail-relay`, `DXMsg::relay_prog`). Da provare con un messaggio vero a un utente con inoltro email attivo.
- 0.39.1: l'invio email del motore (`DXMsg::notify`) non blocca più il nodo. Le email inoltrate dal motore non arrivano comunque finché il servizio ha `NoNewPrivileges` (postdrop non scrive in `maildrop`): decidere se usare un SMTP interno o togliere l'inoltro per email dall'utente. Provato a mano in isolamento (risposta immediata, invio, blocco terminato dopo il limite), non su un motore completo.
- 0.39.0: pagina «Invita altri nodi» (Rete › Comunicazioni): email di invito in 6 lingue, invio a mano o automatico con frequenza e ora scelte. Non vista in un browser: controllare impaginazione, anteprima e un invio di prova a un proprio indirizzo prima di mettere l'elenco. Testi del pannello solo in italiano (niente righe in `adminTranslations.ts`). Nessun link di disiscrizione automatico: si risponde all'email e si toglie a mano.
- 0.38.12: avvisi sui partner nuovi anche su Telegram (interruttore richieste).
- 0.38.11: la password salvata (`.inbound`) viene cancellata se il motore rifiuta la richiesta.
- 0.38.9: banner «nuove richieste» corretto (non conta le già gestite in un browser nuovo). Non visto a schermo. VE9SC (29/11) risulta ancora da gestire.
- 0.38.8: massimo un richiamo (`supportMaxReminders`), poi nota al sysop e nessun altro invio per quel problema.
- 0.38.7: modulo di registrazione con controllo del dominio email; lingua del robot dal prefisso se la scheda è vuota (HB sempre inglese). Non c'è ancora la conferma che la casella esista davvero (servirebbe un'email di verifica).
- 0.38.6: prima email subito, riscrive se la causa cambia, richiamo «Promemoria» dopo 2 giorni se persiste. Da verificare le email reali ai partner con problemi (IZ0AWG-6 it, R1BLH-2 en). Aperto: lingua inglese per la Svizzera (chiesta dal sysop, non fatta: oggi vale la lingua della scheda).
- 0.38.5: il giro di 0.38.4 partì ma non scrisse a nessuno perché «giù da» ripartiva a ogni riavvio del servizio; ora conta dall'ultimo collegamento (`supportHealth`). Da verificare le email reali a IZ0AWG-6 (it) e R1BLH-2 (en).
- 0.38.4: il primo giro reale (11:00 UTC) NON è partito: il controllo «abbiamo internet?» usava solo la 443 verso 1.1.1.1/9.9.9.9/8.8.8.8, bloccata dal firewall del server; ora prova anche 53 e 80. Dopo l'aggiornamento verificare che il giro parta (file dxregia-support-robot-state.json) e quali email manda.
- 0.38.3: controlli multipli del robot di supporto (`supportRobotSettings.Hours`, `supportRobotState.Done`). Test Go ok, build ok; pagina non vista a schermo. Primo giro reale impostato dal sysop alle 11:00 UTC del 2026-12-19: da verificare cosa ha controllato e a chi ha scritto. Idea concordata: ogni tanto analizzare i log insieme per scoprire nuovi problemi da aggiungere al catalogo (e relative email).
- 0.38.2: pagina del robot di supporto separata (Rete › Assistenza automatica, `SupportRobot.svelte`), tolta dalla pagina Server di posta. go test e build ok; **mai vista a schermo**: controllare dove compare la voce nel menu Rete e che le traduzioni delle voci «Assistenza» e «Assistenza automatica» si vedano.
- 0.38.1: il robot di supporto è acceso di base (si spegne dal pannello); tolta la pagina pubblica `/supporto`; dopo l'aggiornamento dal pannello la pagina si ricarica da sola (`Updates.svelte`, non provato su un aggiornamento vero). Il primo giro del robot scrive ai partner veri: controllare nello storico email chi ha ricevuto cosa.
- 0.38.0: assistenza automatica ai partner (`support_robot.go`, `support_catalog*.go`, `support_logs.go`, `partner_diagnosis.go`), pagina `/supporto`, richiamo automatico dopo «Connetti ora» riuscito. go vet e go test ok, build web ok; **mai vista in un browser** e nessuna email vera inviata. Da fare dopo l'aggiornamento: accendere il robot da Impostazioni › Email e controllare nel «Registro» la prima esecuzione (attesi IZ0AWG-6 «proxy Cloudflare», R1BLH-2 «password rifiutata»). Il link a `/supporto` non è nelle email (l'indirizzo del portale non è noto al robot).
- 0.37.73: mappa pubblica senza riletture del file dei locator a ogni nodo, nodi partner in testa alla coda di ricerca, testo del pannello corretto, due test Go nuovi. go vet e go test ok, build web ok; non visto dal vivo con HamQTH/QRZ veri.
- 0.37.72: mappa della rete, nodi partner al loro locator tramite la ricerca QRZ/HamQTH. Test Go ok, svelte-check 12/19; non visto sulla mappa reale.
- 0.37.71: «Cosa fare ora» mostra i tentativi automatici; riprendono i Probe esauriti a 4. Test Go ok, svelte-check 12/19.
- 0.37.70: Probe esteso a ~2 giorni (13 tentativi). Causa individuata dal codice, non dai registri del server: verificare con il prossimo partner senza password.
- 0.37.69: interruttore Blocco più piccolo.
- 0.37.68: Panoramica, riquadro Nodi partner senza paginazione (`Dashboard.svelte`). svelte-check invariato 12/19.
- 0.37.67: blocco di emergenza dei nodi partner (`partner_block.go`, `block_partners` in `presence.pm`, interruttore in `Partners.svelte`). Test Go ok e aspetto verificato nel banco di prova; **non provato sul motore reale**: da verificare che un nodo collegato venga scollegato e non rientri.
- 0.37.66: `/partners` in ingresso/in uscita (`partnerRow.Outgoing`), bandiere dai prefissi completi (`callsign_dxcc.go`). Test Go ok; non provato sul bot reale.
- 0.37.65: versione leggibile al posto del codice commit in Aggiornamenti e nel menu.
- 0.37.64: titoli delle scelte del modulo con gli indicativi di chi compila e del nodo.
- 0.37.63: testi delle due scelte del modulo resi inequivocabili (CHIAMO IO / CHIAMATE VOI).
- 0.37.62 (aggiunte): modulo con scelta esplicita in/out, script nascosto per software non DXSpider, tentativi 0/2/10/30 min. Email di conferma senza script DXSpider per CC/AR/altro (fatto). **Aperto**: N2WQ-1/-2 non si collegano né in uscita né in ingresso.
- 0.37.62: lingua delle notifiche per il sysop (`sysop_i18n.go`, `Lang` nelle preferenze email, selettore in EmailSettings); testo «Cosa fare ora» legato a host/porta. **Da indagare**: W1WRA-2 (host indicato, senza password) non si è collegato finché non è stato premuto «Connetti ora»: il tentativo automatico (Probe) non risulta partito; servono i log del server.
- 0.37.61: `Node` in `/api/register/status` → `Join`/`Contact` (`fHostHelp {node}`); `notifyTelegramRequest` riscritto e `cleanMailBody` per i messaggi Telegram derivati dalle email. Test Go ok; non provati su Telegram reale. Le email al sysop restano solo in italiano (`sysopMail` usa `textsFor("it")`): da fare, vedi sotto.
- 0.37.60: `.fields.one-row` in `Partners.svelte`; `fHost/fPort/fHostHelp` in `translations.ts`. Provato nel browser con dati finti a 1600 px; non sul server reale.
- 0.37.59: `settleRegisteredRequests` usa `nodeCallFromName` (richieste vecchie senza SSID). Test Go ok; non provato sul server reale.
- 0.37.58: rail del menu con etichette testuali (`.rail-label` in `Auth.svelte`); `contactRequest.Direction` scritto alla ricezione (`partnerDirection`), mostrato in `ContactRequests.svelte` e nell'email al sysop. Provato nel browser con dati finti e con test Go; non sul server reale.
- 0.37.57: `settleRegisteredRequests` (`contacts.go`): ogni 5 min le richieste partner aperte di nodi già registrati diventano evase. Test Go ok; non provato sul server reale.
- 0.37.56: controllo «già registrato» nel modulo (`registeredPartner`, `/api/partner-check`, `Contact.svelte` `checkNode`), richieste doppie in coda ignorate, email al sysop con `partnerDirection` e `AutoSkip`. Test Go e svelte-check ok; non provato sul server reale.
- 0.37.55: `reconnectPlan.Probe/Attempts` (`partner_reconnect.go`, `partner_auto.go`): senza password del partner, 4 tentativi ogni 30 min, poi `Disabled`. Provato con test Go; non su un partner reale.
- 0.37.54: `/contatti` «Gestisco un nodo» con host/porta facoltativi (`contacts.go` `noPartnerHost`, `Contact.svelte`, stringhe `fHost/fPort/errHostPort` in 6 lingue). Provato con test Go; non provato l'invio reale del modulo.
- 0.37.53: menu A (rail a icone + pannello con sottofamiglie) in `Auth.svelte`: `groups` con righe `-` come sottofamiglie, `railGroup`/`panelGroup`, «Più usati» da `usage` in localStorage (`dxregia-menu-usage`, 3 voci). Famiglie: Panoramica, Cluster, Utenti, Rete, Statistiche, Sistema. Provato nel browser con dati finti (desktop e telefono); non col nodo vero.
- 0.37.52: salute dei partner. `partner_health.go` registra le transizioni (ogni 5 s, dal ciclo di `registerPartners`) in `dxregia-partner-health.jsonl`; `GET /api/partner-health` (sysop) calcola uptime 7/30 giorni, cadute, interruzione più lunga; pagina `PartnerHealth.svelte` (menu Rete). Test in `partner_health_test.go`. Non provata sul server: i dati si accumulano da ora.
- 0.37.51: `Partners.svelte` scorre alla scheda del nodo scelto (`showDetail`) e torna all'elenco alla chiusura (`closeDetail`); svelte-check 12/19, vite build ok, non provato nel browser con login.
- 0.37.50: pagina Aggiornamenti con la versione reale del commit disponibile (`AvailableVersion`, letta da `dxregia/web/package.json` su GitHub se manca il tag); test `TestUntaggedHeadShowsItsRealVersion`; non provata sul server prima della release.
- 0.37.49: titoli dei riquadri della scheda partner con i nominativi (`localNode` + `selected.Call`); svelte-check 12/19 invariato, vite build ok; non provato nel browser con login.
- 0.37.48: «Aggiungi nodo partner» è una voce di menu separata (Rete); `Partners.svelte` ha `mode` list/new, `Auth.svelte` pagina `nuovo-partner`. Verifica: svelte-check 12/19 invariato, vite build, nessuna stringa nuova senza traduzione; non provato nel browser con il pannello.
- 0.37.47: `publicIndex` (public_index.go) arricchisce l'HTML di `/spots` per chi non esegue JavaScript (titolo, description, blocco nascosto con Telnet e ultimi spot); test Go. Da verificare dopo l'aggiornamento: rispondere a Jim AD1C con «Fixed!» o rieseguire il test su dxcluster.info.
- 0.37.46: password in ingresso cancellata da `readProvisioningResults` solo a conferma di DXSpider (revisione `/code-review`, un rilievo minore).
- 0.37.45: stile dei fili della mappa scelto dal sysop in Effetti grafici (`WireStyle` in `dxregia-effects.json`), tolto il selettore dalla mappa pubblica; la mappa rilegge gli effetti ogni minuto. Provato che la mappa pubblica non mostra più il selettore; la pagina Effetti non provata a vista (richiede accesso sysop).
- 0.37.44: mappa pubblica con polling a 3 s e ETag/304 su `/api/network-map` (la latenza resta anche i circa 5 s con cui l'hook Perl scrive la fotografia); piè di pagina in fondo alla finestra (flex su `#app`/`main`/`.tool-foot`); verificato in un browser di prova su accesso e Collegati, non sulla mappa con dati reali.
- 0.37.43: corretti i caratteri accentati del messaggio «Disattiva ingresso» (codifica del file Partners.svelte).
- 0.37.42: pulsante «Disattiva ingresso» nella scheda partner (azione `DisableInbound` su `/api/partners/{call}/enable`, richiesta `disable-inbound:` in `presence.pm`); test Go sulla coda, `go test` e svelte-check 12/19 ok; non provato su un nodo DXSpider reale.
- 0.37.41: bandierine della mappa con `transform=scale` invece di width/height minuscoli (Chrome non le disegnava con lo zoom); verificato in un browser di prova con una pagina SVG a parte.
- 0.37.40: `user-select: none` sulla mappa (il doppio clic selezionava il testo e l'estensione Google Traduttore mostrava la sua icona). Da verificare a vista in Chrome.
- 0.37.39: correzioni dalla revisione (Join /registrazione, coda locator, prova per servizio, mappa pubblica, tema Admin). Verifiche: `go vet`, `go test`, svelte-check 12/19, build. Aperti: cambio scheda in Collegati perde i dati, larghezze tabella spot, colonna risultati del locator a larghezze medie, neve/luci nel tema scuro.
- 0.37.38: etichette dei partner senza sovrapposizioni (NetworkMap.svelte, `labelDy`). Da guardare a vista con molti nodi vicini.
- 0.37.37: menu unico «Collegati» con tre scelte (Join.svelte). Da guardare a vista, anche in tutte le lingue.
- 0.37.36: spot nuovi fluo, neve fuori dall'inversione del tema scuro, iPhone: header opaco + theme-color dinamico. Da provare su iPhone reale.
- 0.37.35: zoom mappe: reset garantito a z=1, doppio clic, rotellina libera a vista normale; `translate="no"` sulle mappe. Il Traduttore va riguardato in Chrome.
- 0.37.34: spilla del nodo ~metà, partner -13% (NetworkMap.svelte). Da guardare a vista.
- 0.37.33: suono degli spot solo su Spot in diretta (`activePage === 'feed'` in Spots.svelte).
- 0.37.32: nodo sulla mappa = spilla arancio minimale (NetworkMap.svelte, snippet homeMark). Da guardare a vista.
- 0.37.31: colonne della tabella spot spostate (Spots.svelte, regole `th:nth-child`), intestazioni DE/DX allineate alla lente. Non verificato a vista.
- 0.37.30: salvataggio e verifica separati per HamQTH e QRZ.
- 0.37.29: Babbo Natale cammina (niente scivolamento, tratto più lungo).
- 0.37.28: pagina Posizione radioamatori con LED per servizio e un solo Salva e verifica; slitta sui banner; Babbo Natale ridisegnato (da guardare dal vivo).
- 0.37.27: HamQTH via API XML v1 con sessione (come Aurora).
- 0.37.26: posizione dei radioamatori da HamQTH/QRZ (account gratuiti, Configurazione › Posizione radioamatori), un quadrato per ciascuno sulla mappa.
- 0.37.25: mappa col nodo alla posizione del locator; un filo per ogni radioamatore.
- 0.37.24: mappa radioamatori con un solo filo per paese.
- 0.37.23: centro Spagna corretto, tre fasci per i radioamatori, partner ordinati OUT/IN.
- 0.37.22: zoom sulle mappe e sei stili dei fili selezionabili.
- 0.37.21: mappa con sfondo NASA, un simbolo per ogni radioamatore, filo dei partner sottile.
- 0.37.20: mappa della rete divisa in partner e radioamatori, con zoom automatico e bandiere piccole.
- 0.37.19: mappa nel portale pubblico (/api/network-map) e barra notizie più leggibile.
- 0.37.18: pagina «Mappa della rete» e indici solari su una riga.
- 0.37.17: piè di pagina fuori dalla scheda di login.
- 0.37.16: Telegram senza blocchi di codice, bandiera nei partner, /new con versione e build.
- 0.37.15: correzione cassetto da telefono con tema scuro (non provato su telefono vero).
- 0.37.14: menu del pannello da telefono come cassetto laterale a scomparsa.
- 0.37.13: nodi partner della panoramica divisi in uscita, ingresso, non collegati.
- 0.37.12: annuncio del sysop a tutti gli utenti Telegram collegati (Utenti → Collegamento e utenti).
- 0.37.11: comando bot /suggest (suggerimenti degli utenti al sysop).
- 0.37.10: da telefono, dopo la scelta nel menu del pannello la pagina sale al contenuto.
- 0.37.9: avviso (Telegram + email) di nuovo utente registrato dal web più chiaro; lista richieste con aggiornamento automatico e «Segna tutte come evase».
- 0.37.8: numero delle richieste non lette sul menu del pannello (telefono) e sul gruppo Rete.
- 0.37.7: diagnosi sysop `/api/visits/diagnosis` per capire perché mancano i Paesi delle visite.
- 0.37.6: contatore visite senza popup quando mancano i dati per Stato.
- 0.37.5: avviso Telegram per nuova registrazione (acceso di fabbrica, interruttore nel menu Telegram); popup visite senza testo tecnico.
- 0.37.4: recupero dati con solo il nominativo, scelta del sistema in evidenza, richieste con stato, visite per Stato diagnosticabili; vedi docs/HANDOFF.md. Da provare dal vivo.

Provare dal vivo 0.33.0/0.34.0: registrazione di prova (email con password e file, scadenza dopo i giorni impostati), banner, nuovo menu del pannello.

Provare dal vivo 0.30.3 (iPhone: righe nuove visibili) e 0.31.0 (`/online`, verificare il conteggio «Utenti web» di `/status`).

Verificare sul server di produzione la 0.15.x: `SpotAt` in `/api/presence` e scheda «Partner silenziosi», conversione di `badnode.local` e `badspotter.local` in testo con copia in `badlist-backups/`, backup pianificato del giorno dopo, rinomina di un partner, aggiornamento che non tocca `engine/` (il motore deve restare in piedi). Poi scegliere dalle proposte in docs/PROPOSTE.md.

## Piano miglioramenti del pannello (2026-11-22)

Regola: nessuna voce di menu nuova se la funzione sta bene dentro una pagina esistente (schede nella pagina). Unica novità di menu: il gruppo **Diagnostica** (Salute del nodo, Log DXSpider), che toglie il log dal gruppo Nodo. Un lavoro per volta, ciascuno verificato e rilasciato.

| # | Lavoro | Dove nel menu |
|---|--------|---------------|
| 1 | Registro connessioni e PC92 (rotte scartate, rollback, accessi respinti, troppe connessioni), filtro per partner | Diagnostica > Log DXSpider, con schede |
| 2 | Salute del nodo: attivo da, memoria, disco, riavvii di Mojo, DNS | Diagnostica > Salute del nodo (nuova) |
| 3 | Riavvio automatico di Mojo se si ferma, con avviso e voce nel registro | Impostazione dentro Salute del nodo |
| 4 | Avvisi sui partner spenti oltre una soglia e riepilogo giornaliero | Collegamenti > Storico email partner (rinominata Avvisi ed email partner) |
| 5 | Liste di blocco modificabili con ricarica (`load/badnode`, `load/badspotter`) | Nodo > Liste di blocco (esistente) |
| 6 | Backup pianificato e ripristino dal pannello | Gestione > Backup (esistente) |
| 7 | Rinomina di un nodo partner | Scheda del partner, nessuna voce |
| 8 | Anteprima delle novità prima di aggiornare | Gestione > Aggiornamenti (esistente) |
| 9 | Sostituire gli ultimi avvisi nativi del browser; versione del motore nel saluto Telnet | Nessuna voce |
| 10 | Mojo separato dal servizio web (aggiornamenti senza riavvio del motore) | Nessuna voce, lavoro delicato, per ultimo |

## Stato

- [x] Verifica di sicurezza (2026-12-02), collaudo Linux verde (amd64 e arm64): indirizzo del visitatore non falsificabile (`CF-Connecting-IP` e `X-Real-IP` ignorati, ultimo `X-Forwarded-For`; Cloudflare con `DXREGIA_TRUST_CLOUDFLARE=on`), elenco delle cartelle non più visibile (`/assets/`), a capo tolti dalle intestazioni delle email, indirizzi riservati esclusi dai collegamenti automatici, cookie `Secure` anche nel cambio password web; servizio systemd NON rafforzato (provato e ritirato: con le opzioni di protezione il motore non tornava su Telnet dopo il riavvio; da ritentare una opzione alla volta); dati: cancellazione automatica di richieste del modulo (180 giorni) e registrazioni non completate (30), niente cache per l'API, indirizzo interno del motore nascosto ai visitatori. Sul server di produzione controllare Gestione > Sicurezza 7/7 dopo l'aggiornamento.
- [x] DXRegia 0.19.6: pagine nuove del pannello tradotte nelle sei lingue (92 righe in adminTranslations.ts), con traduzione a pezzi per gli elenchi composti dal codice. Provata la Guida e la banda in tedesco senza testi italiani rimasti; la scheda del partner non è stata vista in lingua straniera.
- [x] DXRegia 0.19.5: motore più elastico con i nodi partner registrati (protezione contro i login ravvicinati ridotta a 3 secondi solo per loro). Da verificare sul server: un partner che riprova di fretta non riceve più il ritardo di 31 secondi.
- [x] DXRegia 0.19.4: richiesta doppia per un nodo già registrato gestita in sicurezza (nessuna modifica, nessuna password mostrata, email con le istruzioni solo all'indirizzo registrato, una volta al giorno); niente più avviso «scollegato» per un partner del modulo che non si è mai collegato. Da fare: traduzione delle pagine nuove del pannello.
- [x] DXRegia 0.19.3: giro del modulo senza passaggi manuali anche per un nodo già bloccato (sblocco automatico se non è in una lista di blocco); scheda partner ordinata con «Cosa fare ora»; stati «In attesa che si colleghi». Da verificare con una richiesta vera. Da fare: traduzione delle pagine nuove del pannello nelle sei lingue.
- [x] DXRegia 0.19.2: un solo campo «Nome del referente» nelle schede dei partner (prima c'erano referente e persona); il nome del modulo pubblico arriva in quel campo.
- [x] DXRegia 0.19.1: configurazione automatica dei partner completa (collegamento in uscita con riprova, solo verso indirizzi pubblici), email al sysop quando un nuovo partner entra, avviso al richiedente e al sysop se la preparazione automatica fallisce. Da verificare con una richiesta vera (nodo con SSID, con e senza password) e con l'ingresso reale di PA4JJ-3.
- [x] DXRegia 0.19.0: menu Impostazioni con Guida alla configurazione; modulo Collega il mio nodo con indicativo chiaro e password facoltativa (configurazione automatica anche in uscita); indicativo del partner correggibile nel campo; conferma ben visibile dopo il salvataggio. Da verificare con una richiesta vera: il giro completo in automatico (nodo con SSID, con e senza password). Il Worker di Aurora non fa parte di DXRegia (deciso dal proprietario).
- [x] DXRegia 0.18.5: avviso molto evidente nel pannello per le richieste ricevute dal modulo (banda rossa/ambra in cima a ogni pagina e numero nel titolo della scheda). Verificato in produzione: email del nodo impostata, notifiche per richieste di collegamento attive, nessuna richiesta ancora ricevuta.
- [x] DXRegia 0.18.4: il modulo Contatti dice chiaramente, in sei lingue, che «Collega il mio nodo» configura tutto in automatico. Da fare: scrivere alla mailing list dxspider-support dopo che la versione è pubblicata e aggiornata sul server; non provato un invio vero del modulo.
- [x] DXRegia 0.18.3: nelle schede dello storico l'ordine scende per colonna, non per riga. Resta aperta la domanda sui nomi ripetuti (entità DXCC diverse con la stessa bandiera).
- [x] DXRegia 0.18.2: schede dello storico più compatte (più colonne, righe vicine) e ordinate per numero di radioamatori per paese. Aperto, da chiedere al proprietario: nel primo elenco alcuni nomi si ripetono (Grecia, Italia, Russia, Spagna, Stati Uniti) perché sono entità DXCC diverse con la stessa bandiera; non unirle senza conferma.
- [x] DXRegia 0.18.1: corretto lo storico dei paesi (mostrava 0), ora in tempo reale e più evidente; titolo «Radioamatori online»; frequenze degli spot senza decimali sul web cluster. Da verificare sul server: numeri reali nelle schede.
- [x] DXRegia 0.18.0: storico dei paesi e dei radioamatori diversi per paese in Stato del nodo, con filtro per anno. Da verificare sul server dopo l'aggiornamento: numeri reali (circa 999 radioamatori da novembre 2026) e anni offerti dal filtro.
- [x] Rilasciare DXRegia 0.17.1: motore aggiornato con i 9 commit upstream EA3CV mojo del 23-27 novembre (senza DXWeb). Da verificare sul server dopo l'aggiornamento: liste `badnode`/`badspotter`, nodi partner, presa di sessione duplicata.
- [x] Rilasciare DXRegia 0.17.0: protezione del sito (intestazioni di sicurezza, limiti di richieste, richieste da altri siti, attese dopo errori) e pagina Gestione > Sicurezza. Solo pannello e servizio web. Da fare sul proxy: `option forwardfor` e `X-Forwarded-Proto https`.
- [x] Rilasciare DXRegia 0.16.0: pagina `/mobile` per smartphone con menu in basso (Stato, Statistiche, Altro). Solo pannello e servizio web, nessun riavvio del motore.
- [x] Rilasciare DXRegia 0.15.8: l'elenco dei radioamatori collegati mostra otto righe per pagina invece di quattro (80 con dieci colonne). Solo pannello e servizio web, nessun riavvio del motore.
- [x] Rilasciare DXRegia 0.15.7: le sei schede della dashboard su due righe da tre, con i testi che vanno a capo invece di essere tagliati. Solo pannello e servizio web, nessun riavvio del motore.
- [x] Rilasciare DXRegia 0.15.6: scheda «Record collegati insieme» in dashboard con il massimo storico di utenti contemporanei via Telnet e via web DXSpider, con data, salvato in `local_data/dxregia-records.json`. Solo pannello e servizio web, nessun riavvio del motore.
- [x] Rilasciare DXRegia 0.15.5: la pagina Aggiornamenti non propone più come aggiornamento un commit senza versione che cambia solo la documentazione, e mostra «Disponibile» solo quando c'è qualcosa da installare, con il nome della versione. Solo pannello e servizio web, nessun riavvio del motore.
- [x] Rilasciare DXRegia 0.15.4: nella scheda dei radioamatori collegati il paese sta sotto il nominativo, nella stessa casella. Solo pannello.
- [x] Rilasciare DXRegia 0.15.3: corretto l'aggiornamento dell'hook `Local.pm` sui nodi già installati (restava quello del 20/11 perché la sua impronta non era nell'elenco); ora ha un marcatore e si sostituisce a ogni aggiornamento. Da verificare sul server dopo l'aggiornamento: `Local.pm` contiene `node_spot_at`, `SpotAt` compare in `/api/presence`, le liste bloccate si ricaricano senza riavvio.
- [x] Rilasciare DXRegia 0.15.2: motore allineato alla build 931 (due commit upstream applicati su `engine/`), pannello adattato al nuovo formato testo di `badnode.local` e `badspotter.local` (il motore converte le liste vecchie al primo avvio), piè di pagina con «DXSpider Mojo» e link. Da verificare sul server dopo l'aggiornamento: conversione delle liste con copia in `badlist-backups/`, aggiunta e rimozione di un nodo e di un utente dal pannello, riavvio del motore senza errori.
- [x] Rilasciare DXRegia 0.15.1: a ogni cambio di pagina il pannello torna in cima (`$effect` su `page` in `Auth.svelte`). Solo pannello, nessun riavvio del motore.
- [x] Rilasciare DXRegia 0.15.0: dashboard con le schede «Partner silenziosi» e «Ultimi eventi» nella prima riga e «Nodi partner» compatta su tre colonne. L'hook `presence.pm` registra l'ultimo spot ricevuto da ogni nodo (`SpotAt`). Da verificare sul server dopo l'aggiornamento: che `SpotAt` compaia in `/api/presence` e che la scheda indichi i nodi realmente silenziosi.
- [x] Rilasciare DXRegia 0.14.2: la dashboard mostra solo la scheda «Nodi partner»; la scheda «Nodi collegati in ingresso» ripeteva gli stessi nodi (la tabella dei partner include già gli ingressi non registrati, con il tag IN).
- [x] Rilasciare DXRegia 0.14.1: avvio del motore senza le righe inutili nel registro (modifica datata in `engine/perl/cluster.pl`) e rete di sicurezza `ExecStopPost` nell'unità. Dopo un crash il servizio riparte da solo e riprende il motore, quindi il motore acceso a servizio fermo riguarda solo il caso rarissimo del servizio che non riparte. Rami di lavoro già uniti cancellati.
- [x] Rilasciare DXRegia 0.14.0 (voce 10, motore separato dal servizio web). Il motore resta attivo quando un aggiornamento non lo tocca. Verificato dal collaudo Linux su GitHub (amd64 e arm64): riavvio del solo servizio web con `keep-engine` mantiene lo stesso processo del motore e una sessione Telnet aperta; senza il file il motore si riavvia come prima. Da provare sul server di prova: il primo aggiornamento a 0.14.0 riavvia ancora il motore (l'unità vecchia lo ferma), quindi la prova vera è un secondo riavvio con `touch /var/lib/dxregia/keep-engine` e `systemctl restart dxregia`, poi il primo aggiornamento solo-Go. Il piano del pannello (voci 1-10) è completo.
- [x] Rilasciare DXRegia 0.13.1: correzione del pannello vuoto dopo l'accesso (import mancante di `BackupNode` in `Auth.svelte`, presente da 0.12.0). Trovato dal sysop aggiornando il server di prova da 0.10.0 a 0.13.0; la console del browser dava «BackupNode is not defined». Lezione: la build di Vite non segnala un componente usato e non importato, e il collaudo Linux non apre il pannello dopo il login; prima di rilasciare una pagina nuova va aperta in un browser con accesso.
- [x] Rilasciare DXRegia 0.13.0 (voci 7, 8 e 9 del piano). Voce 7: cambio indicativo dalla scheda partner, solo se il nodo non è mai stato abilitato in Mojo e non è collegato. Voce 8: anteprima delle modifiche e del riavvio in Gestione > Aggiornamenti. Voce 9: finestre di conferma del pannello al posto di quelle del browser; il saluto Telnet mostrava già versione e build del motore (Messages, `l2`), quindi nessuna modifica. Resta la voce 10 (Mojo separato dal servizio web), da decidere con il sysop prima di toccare le unità systemd.
- [x] Rilasciare DXRegia 0.12.0 (voci 4, 5 e 6 del piano). Voce 4: gli avvisi sui partner spenti con soglia e ripristino esistevano già nelle preferenze email; si è aggiunto il riepilogo giornaliero. Voce 5: elenchi nodi e utenti bloccati al login. Voce 6: backup a caldo, pianificato, con scarico e conservazione. Restano le voci 7-10 del piano.
- [x] Rilasciare DXRegia 0.11.0: log Routing e Accessi, riavvio automatico del motore, durata di servizio e motore nella diagnostica. Cambio di piano: la «Salute del nodo» non è una pagina nuova, perché disco, memoria, processi e ultimo spot erano già nella scheda Diagnostica del nodo; ora vi si aggiungono durata e riavvii.
- [x] Rilasciare DXRegia 0.10.0 (motore allineato a DXSpider 1.57 build 929, risposta alla conferma di sostituzione della sessione nella console del pannello). Installata sul server di prova dal pannello il 2026-11-22, motore avviato e Telnet pronto.
- [x] Rilasciare DXRegia 0.9.0 (aggiornamento senza riavvio per le sole modifiche alla grafica, piè di pagina del pannello, nomi delle versioni nella pagina Aggiornamenti).
- [x] Rilasciare DXRegia 0.8.0 (aggiornamento dal pannello, scheda nodi partner con paese e bandiera).
- [x] Aggiornamento dal pannello (Gestione > Aggiornamenti): `update.go`, unità `dxregia-update.service` e `dxregia-update.path`, pagina `Updates.svelte`. Verificato: test Go, catena path unit → servizio → registro sul server di prova (risultato "già aggiornato"). Da provare a mano: pulsante "Aggiorna ora" con una versione realmente più nuova.
- [x] Rilasciare DXRegia 0.7.4 (riavvio del motore dopo un boot con DNS non pronto e scheda nodi partner su due colonne).
- [x] Riavvio del server: dopo un boot con DNS non pronto Mojo non partiva e restava spento. Ora l'unità systemd attende la rete e DXRegia riprova l'avvio con attese crescenti (10 s, 20 s, 40 s... fino a 2 min). Solo avvio: un arresto successivo di Mojo non viene ancora riavviato. Da provare con un vero riavvio del container.
- [x] Scheda Nodi partner dello stato del nodo su due colonne compatte, 16 nodi per pagina.
- [x] Preparare DXRegia 0.7.3: conferma di sblocco ed eliminazione dei nodi partner in una finestra dell'applicazione invece dell'avviso del browser. L'indicativo di un nodo salvato resta non modificabile (per correggerlo: elimina e ricrea).
- [x] Preparare DXRegia 0.7.2: pagine pubbliche sempre ricontrollate dal browser dopo un aggiornamento, ricarica automatica una volta se manca un file, footer del portale sempre in fondo alla pagina.

- [x] Ricordare la verifica in due passaggi per 10 giorni su ogni browser con un cookie di dispositivo fidato, anche dopo riavvio del browser e del servizio. Aggiungere 10 giorni alle durate di sessione.

- [x] Mostrare bandiera e nome nella colonna Paese dei nodi partner e nella colonna DXCC degli spot RBN, inclusa la sede ITU. Spiegare il ruolo dello skimmer nella pagina RBN.

- [x] Ordinare automaticamente la tabella Nodi partner e il riquadro della dashboard con i nodi attivi in cima e ordine alfabetico per indicativo dentro ciascun gruppo.

- [x] Offrire ai partner DXSpider già preparati e sbloccati la scelta di accesso in ingresso senza password tramite IP o DNS autorizzato e l’invio delle relative istruzioni.

- [x] Chiarire nella dashboard che gli account locali dei partner possono essere già bloccati da DXSpider quando il nodo viene appreso dalla rete.

- [x] Integrare Reverse Beacon Network per CW e RTTY. Il sysop può attivare il collegamento in uscita dal pannello e il portale mostra gli spot RBN in una scheda dedicata.

- [x] Preparare DXRegia 0.6.4 con Disco, RAM e Diagnostica sulla stessa riga su desktop, torte colorate e nome del Paese al passaggio del mouse sulle bandiere DXCC.

- [x] Preparare DXRegia 0.6.3 con i grafici ad anello di disco e memoria su una riga e la diagnostica del nodo più compatta.

- [x] Preparare DXRegia 0.6.2 con nominativi più grandi, testo bianco nel tema scuro e griglia dei radioamatori senza orari. Rendere quadrate e colorate le schede delle condizioni solari e rimuovere i riquadri Bollettini e Propagazione osservata dalla vista pubblica.

- [x] Preparare DXRegia 0.6.1 con dieci colonne e quattro righe per i radioamatori collegati su desktop.

- [x] Preparare DXRegia 0.6.0 con il changelog e l’installazione aggiornata nelle sei lingue. Compattare la dashboard, mostrare fino a 30 sessioni per pagina su desktop, paginare i nodi partner e ripristinare le bandiere DXCC dopo l’aggiornamento dalla 0.5.0.

- [x] Organizzare Propagazione con indici solari, condizioni HF giorno/notte e VHF di HamQSL e mappa MUF di KC2G a tutta larghezza.

- [x] Disporre le sessioni dei radioamatori in una griglia a tutta larghezza, con paginazione e bandiera DXCC del nominativo.

- [x] Mostrare la propagazione osservata per area e banda. Aggiungere alla registrazione le istruzioni Telnet per sette logger in sei lingue. Rendere più compatta la tabella con colonna QSL e rimuovere Annunci, il filtro QSL e l’evidenziazione delle nuove entità.

- [x] Integrare le quattro proposte dal confronto con CC User. Editor regole spot DXSpider, recupero automatico su riconnessione, annunci e propagazione WWV/WCY, indicatori e filtro LoTW/eQSL AG.

- [x] Mostrare il portale pubblico e la dashboard sysop nei README in sei lingue con schermate dimostrative della build web.

- [x] Riutilizzare il JSON del feed spot per ogni versione dell’archivio. Il benchmark locale da 100 righe misura circa 137 → 59 µs per risposta completa e 34 → 9 allocazioni per richiesta.

- [x] Riunire i comandi avanzati degli spot e le opzioni di conferma e DXCC in un’unica barra, con i menu a tendina nello stile dei pulsanti. Verificato su Edge a larghezza desktop e ridotta.

- [x] Preparare DXRegia 0.5.0 con guide in sei lingue, pacchetti nativi, grafici disco/RAM, ricerca unica, navigazione stabile e localizzazione del banner Telnet.

- [x] Integrare le proposte 21–30. Regole per gli spot e registro locale, riepilogo, ore di silenzio, scadenze e consenso per le notifiche. Flussi verificati su Edge con feed e consegna di sistema simulati.

- [x] Integrare nel portale le proposte 1–20 dopo le anteprime. Verificati catalogo e metadati DXCC, storico, recupero da archivio, CSV e interazioni del portale su Edge con dati simulati.

- [x] Completare le proposte 171–190 con misure sul feed, diagnostica del nodo, conservazione opzionale, guida rapida e modelli per le issue. Le prove HTTP usano 32 lettori del feed e una rubrica con 250 partner sintetici. Il collaudo Raspberry Pi fisico resta al punto 131.
- [x] Correggere lo smoke test Linux per il 2FA facoltativo e per le sessioni persistenti. La matrice nativa e Docker è passata sul ramo di verifica, su amd64 e arm64.

- [x] Analizzare le [lacune operative di Mojo](docs/PRODUCT-ANALYSIS.md) e confrontarle con progetti esistenti.
- [x] Aggiungere un controllo del prompt Telnet per il banco di prova.

- [x] Clonare il ramo mojo e aprire il branch locale dxregia/main.
- [x] Impostare struttura, architettura e passaggio di consegne.
- [x] Definire [pagina pubblica degli spot e area sysop](docs/INTERFACES.md).
- [x] Autenticazione sysop con cambio obbligatorio della password temporanea e protezione del wizard lato API.
- [x] Implementare la prima pagina spot pubblica con dati Mojo, filtri e layout mobile.
- [x] Usare il catalogo completo delle entità DXCC presente nei dati distribuiti con DXSpider.
- [x] Verificare lo stesso spot al client Telnet e ai feed dei due nodi Linux, su amd64 e arm64. Evidenza nei job Docker del run 44277402955, che si fermano dopo, alla riconnessione.
- [x] Riprodurre l'avvio di Mojo su Linux e registrare dipendenze, configurazione minima e accesso locale alla console.
- [ ] Verificare la baseline con due nodi locali e una sessione Telnet. Annotare gli scambi attesi e i criteri per spot, riconnessione e persistenza.
- [x] Implementare la diagnostica locale Go/Svelte sul listener Telnet.
- [x] Verificare la diagnostica web contro Mojo reale su Linux.
- [x] Collegare il modulo web di prima configurazione alla generazione dei file Mojo in una copia nuova.
- [x] Provare avvio gestito di Mojo dopo il salvataggio e verificare la porta Telnet scelta su Windows.
- [x] Verificare il riavvio gestito con la porta Telnet e la banca utenti persistenti su Windows.
- [x] Proporre la porta Telnet configurata e rifiutare una porta occupata prima di salvare.
- [ ] Realizzare il wizard di primo avvio e la gestione di un nodo partner interamente dal browser, dalla macchina appena installata al listener Telnet operativo, senza modifica manuale di file.
- [ ] Collaudare il terminale Telnet classico da un client esterno e da un logger. Sul nodo installato, verificare anche la console sysop web con una sessione DXSpider reale.
- [x] Proposta 31 — Console Telnet web con sessione persistente, cronologia e scorrimento.
- [x] Proposta 32 — Riquadri separati per risposte ai comandi e spot in diretta.
- [x] Proposta 33 — Completamento dei comandi supportati con Tab, spiegazione degli argomenti ed esempi.
- [x] Collaudare installazione da sorgente su Linux, backup offline, login Telnet e riavvio con volume persistente.
- [ ] Distribuire OCI amd64/arm64 e realizzare lo [script di installazione Linux](dxregia/deploy/README.md) con URL del pannello, password temporanea e cambio obbligatorio al primo accesso. Verificare avvio, riavvio e riesecuzione su Linux.
- [x] Verificare la provenienza di COPYING e LICENSE, censire le dipendenze Go e web distribuite e includere gli avvisi nel pacchetto. Vedi [Licenze](docs/LICENSING.md).
- [ ] Formalizzare la licenza del codice DXRegia originale, verificare i termini dei dati AD1C e ADXO e controllare i pacchetti Debian e gli avvisi dell’immagine OCI finale.

- [ ] Implementare monitoraggio dei nodi partner, registro eventi per categoria, revisioni della configurazione e backup con ripristino verificato. Vedi [Operazioni del sysop](docs/OPERATIONS.md).

## Criterio per la prima versione operativa

Da Linux, il sysop configura il nodo via browser, collega un partner Mojo, riceve uno spot sul logger via Telnet e ritrova configurazione e collegamento dopo il riavvio.

- [x] Anagrafica nodi partner con referente, email e storico note datate.
- [x] Registrare automaticamente la prima connessione confermata per i partner presenti nell'anagrafica.

- [x] Proteggere configurazione, anagrafica e presenza con TOTP e blocco del riutilizzo.
- [x] Mostrare sulla dashboard sysop nodi e sessioni da una fotografia recente di Mojo. Test reale Telnet su Windows.
- [x] Collaudare nella dashboard i collegamenti tra due nodi su Linux, inclusa la riconnessione automatica.
- [ ] Collaudare nella dashboard le sessioni Web Mojo.
- [x] Contatore pubblico e storico privato delle visualizzazioni giornaliere e dei domini di provenienza.
- [x] Mostrare nell'analytics sysop una stima delle schede pubbliche attive e le visualizzazioni per pagina.
- [x] Centro di analytics del sysop: pubblico del portale (visitatori unici, lingue, dispositivi, orari) e attività del cluster (bande, modi, entità, nominativi). Resta da integrare il paese di provenienza dei visitatori.
- [x] Integrare recupero accesso sysop e QR per l'iscrizione TOTP.

## Prima release

- [ ] Dopo il completamento e il collaudo del pacchetto, aggiornare il changelog e pubblicare la release 1.0.0 con tag v1.0.0. Gli aggiornamenti ordinari proseguono con 1.0.1, 1.0.2 e così via.

- [x] Ampliare il wizard con dati sysop, rinvio e importazione iniziale dei campi supportati Mojo.
- [ ] Consentire modifica dei dati sysop dopo l'avvio, cambio porta HTTP dal pannello e migrazione completa dei dati Mojo.

- [x] Modulo pubblico contatto e peering, coda privata e scheda partner precompilata.
- [x] Pannello Server di posta con prova di invio (verificato solo il backend con test; consegna reale da provare).
- [x] Dashboard con LED, Nodi partner in due schede con reinvio email e bandiere DXCC complete (compilate, da verificare nel browser).
- [x] Form Contatti con configurazione automatica del partner (interruttore, limite di 10 al giorno), email HTML in sei lingue e conferma alla prima connessione. Provata a mano la notifica al sysop; la configurazione automatica completa con un nodo reale è da collaudare.
- [ ] Verificare l'indirizzo email del richiedente prima di creare l'accesso automatico (oggi chi invia il form può indicare un indicativo non suo).
- [x] Pagina spot pubblica rifatta (filtri multi-selezione, lente, modo dedotto, suono e giallo sui nuovi spot, tema scuro, layout telefono e tablet), spedizioni DX annunciate (NG3K ADXO), logo «DXREGIA a blocchi pesanti», favicon e documentazione in sei lingue. Verificati nel browser: layout, filtri, popup; non verificati dal vivo: suono, giallo sui nuovi spot e le pagine nelle lingue diverse da italiano.
- [x] Pannello su `/admin`, accesso con utente e password, dashboard live (SSE), eliminazione di richieste e nodi partner.
- [ ] Decidere se il modo dedotto dalla frequenza resta con il bordo tratteggiato, diventa continuo o si nasconde.
- [ ] Completare le voci mancanti del pannello admin nelle sei lingue e tradurre i documenti tecnici oltre README e guida di installazione.
- [x] Configurare automaticamente i partner idonei dal modulo pubblico e inviare le istruzioni dopo l’abilitazione locale.
- [x] Configurare l’accesso CC Cluster per IP o nome DNS e confermare via email la prima sessione in ingresso rilevata.
- [x] Verificare un collegamento in ingresso senza password da un CC Cluster remoto (N4ZKF-1 attivo in ingresso).
- [ ] Collaudare sul server l’intero flusso dal modulo pubblico alle due email, incluso l’esito SMTP della conferma per N4ZKF-1.

- [x] Abilitare dal pannello un partner in ingresso con password e conferma di Mojo.
- [x] Accodare su scelta sysop istruzioni dopo la conferma dell'account e un esito dopo cinque minuti.
- [ ] Collaudare le due notifiche con SMTP reale.
- [x] Aggiungere riconnessione automatica per partner con limite di frequenza e vincolo a host e porta.
- [x] Collaudare la riconnessione automatica dopo disconnessione fra due nodi Mojo reali su Windows.

- [x] Collegare un partner in uscita dal pannello. Verifica Windows fra due istanze Mojo con password e porta remota dedicata.

- [x] Backup offline verificabile e ripristino in nuova directory. Test con avvio Mojo e login Telnet.
- [x] Download dal pannello delle impostazioni sysop e del nodo come JSON reimportabile.
- [x] Integrare la verifica di un archivio di backup dall'area sysop protetta da TOTP. Collaudo completato su Linux nativo amd64 e arm64 (run 44279401543).
- [ ] Integrare backup completo e pianificazione dal pannello con arresto e ripresa coordinati.
- [x] Migrazione offline di Mojo SQLite in una nuova directory gestita e login Telnet su copia.

- [x] Modificare i dati del profilo sysop a nodo avviato con applicazione nell'hook Mojo gestito.
- [ ] Completare la modifica di porte e indicativi con migrazione e verifica dell'endpoint.
- [x] Installazione nativa da sorgente con systemd, verificata su Ubuntu 24.04. Prova LXC Proxmox ancora aperta.

- [ ] Portare nel pannello le opzioni Mojo con inventario di variabili e comandi, includendo filtri, protocolli e funzioni a configurazione avanzata. Il primo menu Opzioni Telnet gestisce accesso, registrazione, sessioni e riconnessioni. Messaggio e pianificazione gestisce motd e local_cmd/crontab (solo run_cmd validato). Pagine Script di avvio, Liste di blocco e Hop e filtri (hop predefiniti e per PC, elenco e rimozione dei filtri; la creazione resta ai comandi accept/reject). Restano la creazione guidata dei filtri e la localizzazione di date e numeri del pannello (oggi sempre it-IT).
- [x] Pannello admin tradotto in sei lingue con selettore nell’intestazione; dizionario in dxregia/web/src/adminTranslations.ts.
- [x] Sessione sysop: ritorno alla pagina di accesso alla scadenza e durata configurabile (Password).

- [x] Salvare il banner Telnet in `local_data/issue` per mostrarlo prima di `login:`. Il pannello recupera il vecchio testo, che va risalvato una volta.
- [x] Registrazione utenti dal portale con conferma via email (modulo, link, hook Mojo, pagina sysop Utenti registrati). Verificato: test automatico dell’intero percorso con email e Mojo simulati; hook Mojo su nodo reale (creazione, login con password, rifiuto della password errata, revoca); NON ancora provato l'invio dell'email e il clic sul link.
- [x] Mostrare il pulsante di invio delle istruzioni ai partner anche quando lo stato Mojo lo disabilita.
- [x] Dare riscontro visibile al controllo manuale dello stato del nodo partner.
- [x] Mostrare il log della build web su errore o in modalita dettagliata.
- [x] Distinguere nel log DXSpider i timeout Telnet in ingresso dai timeout dei partner in uscita.
- [x] Indicare nel modulo partner che il nominativo remoto include il suffisso SSID se presente.
- [x] Salvare la riconnessione dei partner al cambio della spunta, anche con il collegamento gia attivo.
- [x] Sbloccare dal pannello un singolo nodo partner confermato come bloccato da Mojo.
- [x] Mostrare il paese degli IP pubblici negli accessi e distinguere il controllo Telnet locale dal recapito pubblico.
- [x] Mostrare fasi, direzione, sessione e IP quando deducibili nel log DXSpider, con ricerca e filtro degli accessi anonimi.
- [x] Avvisare in dashboard se un partner e bloccato in Mojo e offrire lo sblocco con un pulsante rosso.
- [x] Aggiungere lo storico sysop delle email dei nodi partner, con contenuto oscurato e stato di invio.
- [x] Firmare le email del portale con icona DXRegia incorporata, link al repository, link al cluster pubblico e credito autore.

- [x] Aggiungere la visibilità della password e l’indicatore Bloc Maiusc nella schermata sysop.
- [x] Riprendere la sessione sysop già verificata dopo il riavvio del servizio.
- [x] Separare Email e SMTP e notificare disconnessione e ripristino dei nodi partner.
- [x] Aggiungere le bandiere al log DXSpider e riallineare DXCC e Commento nella tabella desktop.
- [x] Pubblicare le statistiche radio nella home del cluster e semplificare Stato del nodo.
- [x] Rifinire su desktop la posizione di DXCC e la dimensione del testo di paesi e commenti.
- [x] Allineare i campi di accesso e aggiungere i riferimenti nel footer del login.
- [x] Rendere cliccabile tutto il banner Aurora su smartphone.
- [x] Applicare Sala operativa, mostrare gli esiti email preesistenti e spiegare Hop e filtri nel pannello.
- [x] Installazione nativa nuova accessibile dalla LAN, con URL e credenziali iniziali documentati.
- [x] Rendere il 2FA facoltativo e disattivato per nuove installazioni; spostare Commento di altri 10 px su desktop.
- [x] Affiancare orario e stato dei partner nella dashboard.
- [x] Modificare e salvare i banner Telnet per lingua in una sola pagina.
- [x] Animare il bollino Aurora con supporto a movimento ridotto.

- [x] Semplificare la registrazione pubblica e impostare automaticamente il nodo di riferimento per il primo accesso Telnet.

- [x] Mantenere aperta la Console Telnet web passando da una pagina di amministrazione all’altra.
- [ ] Verificare sul server che la sessione web compaia in Stato e sessioni mentre la console è aperta.

- [x] Uniformare le diciture visibili del pannello a DXSpider e semplificare i messaggi delle Opzioni Telnet.

- 0.19.7: email al sysop con colori e simboli diversi per tipo (fatto, da vedere nella posta).

- 0.19.8: blocco «Collegati tu» sempre aperto. Aperto: pulsante per togliere un nodo dal badnode di base.

- 0.19.9: app installabile separata per /admin (da provare sul telefono).

- 0.19.10: correzione app Admin (manifest scelto dal server). Da confermare sul telefono.

- 0.19.11: «Accetta questo nodo» per i nodi in lista di blocco; copie `.bak-*` ignorate dal motore (serve riavvio motore).
- 0.19.12–0.19.13: un nodo nuovo non si crea senza suffisso (VE9SC-1): modulo pubblico, coda automatica e pannello lo rifiutano; nodi già registrati invariati. Da verificare con una richiesta reale sul server aggiornato.
- 0.19.14: doppio orologio UTC e locale nell'intestazione pubblica (Clocks.svelte). Compilato, non visto nel browser. Idee dal cluster 9M2PJU-2 ancora da fare: barra notizie, indici solari in cima, filtri rapidi, Watch con avvisi, filtro per continenti, selettore tema.
- 0.21.0: pagina spot compatta su smartphone (barra in basso, filtri a scomparsa, L ed E per LoTW ed eQSL). Visto nel browser a 375 px con spot reali; da provare col tema scuro e sulle altre pagine con la barra in basso.
- 0.20.1: corretto l'errore CSP in console (script inline del manifest admin spostato in `admin-manifest.js`). Verificato in produzione online.
- 0.20.0: filtro continenti, filtri rapidi, striscia solare, barra notizie, stella per creare un allarme, selettore del tema (Automatico/Chiaro/Scuro) e tabella Nodi partner divisa in uscite e ingressi. Verificato in produzione con dati reali; resta da provare da telefono e col tema scuro (stella, filtri, barra notizie).
- Revisione del codice del 2026-12-02 (rilasciate nella 0.19.15): X-Forwarded-For letto su tutte le righe, rinomina che non aggira il suffisso, avviso «richieste nuove» dopo la pulizia, pulizia delle registrazioni ogni giorno, richieste «In coda» purgate, pattern HTML di `locator` e password del nodo, 404 di `/assets/` senza cache lunga, `dxregia.exe` tolto da Git. Dettagli e limiti in docs/HANDOFF.md. Prossimo passo: aggiornare il server dal pannello e provare nel browser del modulo con uno spazio dopo il suffisso e della registrazione con il locator.
- 0.36.0: pagina sysop riscritta e piè di pagina unico; vedi docs/HANDOFF.md.

- Aperto: ED1ZAJ-5 non risponde sulla porta 8000 (lato suo); controllare se torna.
- Aperto: Stephen (VE9SC) deve collegarsi lui; verificare l'ingresso.
- 0.22.0 Telegram (rilasciato, non provato con un bot vero): fatti menu Telegram con Configurazione e Gestione comandi, bot con /aiuto /stato /partner e comandi propri a testo fisso. Fatti anche gli avvisi (partner spenti/tornati, nuove richieste, riepilogo giornaliero). Da fare: comandi con dati (ultimi spot di un nominativo), allarmi radio (oggi solo nel browser). Non provato con un bot vero: servono token e chat del sysop.
- 0.29.1: menu pannello separato «Utenti Telegram» (due voci) e pagina portale /telegram sempre visibile. Da provare dal vivo; da chiarire con l'utente il problema del clic sulle visite nel piè di pagina (non riprodotto in locale).
- 0.28.0: preferenze personali degli utenti Telegram (telegram_users_prefs.go), comandi utente attivabili dal sysop, menu «/» separati, menu laterale uniforme e pagina di registrazione riallineata, riquadro Telegram nel portale. Da provare dal vivo. Seguito dalla 0.29.0. messaggi del bot in più lingue (it, en, fr, de, es, pt, ru, zh, ja, nl).
- 0.29.0: messaggi del bot per gli utenti in 10 lingue (telegram_users_i18n.go, catalogo a chiavi `utr`), `Lang` in `telegramUser`, comando `/lingua`, menu «/» per lingua. Verificato con go vet, go test (catalogo completo, segnaposto e tag coerenti, flusso di collegamento e cambio lingua). Da provare dal vivo con un telefono in lingua diversa. Prossimo: verificare le traduzioni con madrelingua.
- 0.27.1: collegamento «Bot Telegram» nel piè di pagina del portale (campo BotName, endpoint pubblico /api/telegram/bot). Da provare dal vivo.
- 0.27.0: Telegram per gli utenti registrati (telegram_users.go, interruttore UsersEnabled spento di default): collegamento con codice per email, allarmi personali, comandi limitati. Da provare dal vivo con un utente registrato e il server di posta.
- 0.26.0: statistiche con confronto oggi/media, andamento per banda (BandDays) e Stati degli spotter (SpotterEntities). Non provate dal vivo.
- 0.25.0: avviso immediato EA3CV (NotifyUpstream), allarmi spot su Telegram (Watches, /allarme /allarmi /rimuovi, telegram_watch.go), statistiche con periodo 0/7/30 giorni e grafici, ricerca spot con link condivisibile ed esportazione CSV/ADIF. Non provati dal vivo.
- 0.24.2: messaggi Telegram in HTML (grassetto, emoji, elenchi) per comandi, messaggi automatici e avvisi; 0.24.1: i messaggi di controllo partono solo quando serve. Da vedere sul bot reale.
- 0.24.0: Telegram con comandi dati (/spot, /novita, /statistiche, /visite, /propagazione, /spedizioni, /backup, /risorse) e messaggi automatici programmabili (telegram_reports.go; campo Reports in dxregia-telegram.json). Il controllo EA3CV confronta con la costante upstreamBaseline: aggiornarla a ogni allineamento di engine/. Da provare dal vivo con il bot.
- 0.23.0: piè di pagina con versione DXRegia e autore, visite cliccabili per Stato (nuovo campo Countries in .dxregia-traffic.json, parte dalle visite dopo l'aggiornamento), effetti di Natale con interruttori nel pannello (Gestione > Effetti grafici). Non visti nel browser: da guardare dal vivo, in particolare Babbo Natale sul bordo della tabella.
- 0.22.4: colonna di sinistra su PC (navigazione e filtri). Visto nel browser a 1440 px con spot reali; da provare a larghezze intermedie (901-1100 px) e dal vivo sul sito.
- 0.30.0: nomi inglesi per i comandi degli utenti Telegram con alias italiani (`userCmdEnglish`, `userCmdInternal`), argomenti bilingui, menu e guida del portale aggiornati. Verificato con go vet, go test, build web. Da provare dal vivo.
- 0.30.1: anche i comandi del sysop hanno nomi inglesi (`telegramBuiltinAlias`), con alias italiani. Verificato con go vet e go test. Da provare dal vivo.
