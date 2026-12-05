# Registro delle decisioni

## 2026-11-17 — Motore compatibile e interfaccia separata

Riutilizzare Mojo come baseline. Sviluppare Go e Svelte/TypeScript in dxregia/. Conservare la cronologia Git e la disposizione dei file upstream. Valutare sostituzioni del motore per componente, con prove di compatibilità prima di rimuovere i percorsi originali.

## 2026-11-17 — Identità e licenza

DXRegia è il nome di lavoro. Il clone contiene COPYING (Artistic License) e LICENSE (Artistic License 2.0). Conservare entrambi e verificare i termini applicabili prima di distribuire. MIT per il codice originale separato è una proposta da confermare prima di introdurre licenze nei componenti.

## 2026-11-18 — Numerazione delle release

La prima release completa e collaudata sarà 1.0.0, con tag Git v1.0.0. Aggiornare il changelog a ogni pubblicazione. Gli aggiornamenti ordinari successivi incrementano l'ultima cifra: 1.0.1, 1.0.2 e così via. Il tag 1.0.0 si crea quando sono soddisfatti i criteri di accettazione in TASK.md.

## 2026-11-18 — Registrazione degli utenti dal portale

Chi vuole inviare spot si registra dal portale con nominativo, email e password e conferma un link ricevuto via email; solo allora Mojo crea l'utente registrato, con la password salvata come hash bcrypt (`{DXREGIA-BCRYPT}`), e Telnet la chiede. Scelta tra modulo con email, approvazione del sysop e registrazione a mano: modulo con email, perché non richiede interventi e verifica almeno l'indirizzo. L'indirizzo pubblico del sito nei link lo imposta il sysop e non si ricava mai dalla richiesta (altrimenti un'intestazione Host falsa farebbe spedire link verso siti altrui). La funzione richiede l'opzione Mojo «solo utenti registrati dal sysop inviano spot» (reqreg=1); con reqreg=2 il flag registered significa il contrario. Limite noto: la conferma prova il possesso dell'email, non del nominativo. Dati conservati: nominativo, email e data in `.dxregia-registrations.json` (hash della password, mai la password; del link solo l'hash SHA-256), da dichiarare nell'informativa di chi pubblica il nodo.

## 2026-11-19 — Sessioni sysop e statistiche pubbliche

DXRegia conserva la sessione già verificata nel database di stato locale del nodo come file privato con hash del cookie, impronta delle credenziali e scadenza. Il file resta fuori dai backup. Le statistiche degli spot sono pubbliche da mezzanotte UTC. Analytics del portale resta riservato al sysop.

## 2026-11-19 — Conservazione degli eventi e stato pubblico facoltativi

La conservazione automatica è esplicita e disattivata alla prima installazione. Agisce sui soli archivi riconosciuti dei log, del debug e dello storico email. La pagina /stato è disattivata in partenza ed espone solo lo stato osservato del motore e il timestamp dell’ultimo spot. La diagnostica di processi e disco rimane riservata al sysop.


## 2026-11-19 — Allarmi radio locali al browser

Le regole e gli esiti radio vengono salvati nel browser. Il portale usa il feed degli spot già disponibile e il consenso esplicito per le notifiche di sistema. Il riepilogo e le ore di silenzio seguono l’ora locale del dispositivo. Il monitoraggio si svolge mentre il portale è aperto.

## 2026-11-20 — Feed RBN

DXRegia usa il collegamento RBN nativo di DXSpider e pubblica un’istantanea privata dei rapporti CW e RTTY già raggruppati. La pagina web legge quella istantanea e mette il feed in una vista dedicata. Il gestore riutilizza un collegamento RBN in uscita sulla porta 7000 quando è già presente. La gestione Telnet resta affidata alle preferenze di ogni utente DXSpider.

## 2026-11-21 — 2FA ricordata per 10 giorni

La sessione completa persisteva già al riavvio, ma il login con password la cancellava e il cookie di sessione moriva con il browser: il codice veniva richiesto a ogni accesso. Un cookie persistente «dispositivo fidato» (10 giorni, solo hash su disco in .dxregia-trusted.json, legato a password e chiave 2FA) salta il codice al login con password giusta. Scartato: allungare solo la sessione, perché non copre il login dopo la chiusura del browser. Il cambio password o 2FA invalida ogni dispositivo.

## 2026-11-21 — Aggiornamento dal pannello tramite unità systemd

Il servizio web gira senza privilegi e viene riavviato dall'aggiornamento, quindi non può eseguirlo. Il pannello scrive solo un file di richiesta vuoto; una unità `.path` avvia un servizio `oneshot` che esegue lo script ufficiale come root. Scartati: sudo o polkit per l'utente del servizio (superficie d'attacco più ampia) e un aggiornamento eseguito dentro il processo web (sarebbe interrotto dal riavvio). Nessun URL, versione o argomento arriva dal browser.

## 2026-11-22 — Allineamento del motore con differenza fra basi

Il motore in `engine/` segue il ramo mojo del fork EA3CV/dxspider. L'allineamento si fa applicando la differenza fra la base precedente e la nuova punta, escludendo `dxweb/` e `dxweb-admin/`, e unendo a mano i file che DXRegia modifica. Non si importa la cronologia upstream. I file predefiniti di `initial_data/` si copiano anche in `engine/data/`, perché upstream li copia da un percorso `/spider` che non esiste nelle nostre installazioni.

## 2026-11-22 — Backup a caldo con copia coerente della banca utenti

Il backup da terminale richiedeva il nodo fermo, quindi non si poteva pianificare. Il pannello usa `--online`: la banca utenti SQLite si copia con l'API di backup (consistente anche durante le scritture) e si controlla prima di entrare nell'archivio; gli altri file sono piccoli e, per quanto verificato, scritti con sostituzione completa (non provato su tutti). L'archivio contiene credenziali, quindi scaricarlo o cancellarlo richiede una sessione completa, e il ripristino resta da terminale perché sostituisce un nodo in funzione.

## 2026-11-23 — L'hook del motore si riconosce da un marcatore

L'elenco fisso di impronte SHA-256 per decidere se `Local.pm` si può sostituire richiedeva di aggiungere a mano l'impronta di ogni versione; dimenticarla lasciava i nodi con un hook vecchio senza alcun errore. Ora `presence.pm` ha un marcatore sulla seconda riga e un file che lo contiene è considerato gestito da DXRegia e si sostituisce a ogni aggiornamento. Un `Local.pm` scritto dal sysop (senza marcatore e con impronta sconosciuta) resta intatto. Le modifiche locali vanno in altri file, non in questo.

## 2026-11-22 — Il motore sopravvive al riavvio del servizio web

Per non interrompere Telnet e i collegamenti a ogni aggiornamento del solo pannello, il motore gira in un gruppo di processi proprio e il nuovo servizio lo adotta, invece di spostare il motore in una seconda unità systemd. Scartata la seconda unità: il pannello non gira come root e non potrebbe riavviarla, e avvio, sorveglianza e impostazioni vanno riscritti. Il motore si lascia attivo solo se l'aggiornamento non cambia il motore o il suo hook (`keep-engine`); in ogni altro caso tutto si riavvia come prima. Windows e Docker non cambiano.

## 2026-12-02 — Dati personali dei moduli e indirizzo del visitatore

Le richieste del modulo di contatto (email e messaggio di estranei) si cancellano dopo 180 giorni e le registrazioni mai completate dopo 30, all'avvio e poi ogni giorno, senza un'impostazione per spegnerle: sono dati di chi non è un utente del nodo e non servono oltre il tempo utile a rispondere. La conservazione facoltativa del 2026-11-19 resta, e riguarda solo log, debug e storico email. L'indirizzo del visitatore, per i limiti di richieste e per il registro Sicurezza, si legge solo da `X-Forwarded-For` (ultimo valore di tutte le righe) e da `CF-Connecting-IP` quando `DXREGIA_TRUST_CLOUDFLARE=on`; `X-Real-IP` non si legge più perché un proxy comune non lo toglie e chiunque potrebbe sceglierselo. Scartato: fidarsi di tutte le intestazioni, che permetteva di aggirare i limiti.

## 2026-12-05 — Visite per Stato e messaggi Telegram solo quando servono

Le visite si contano anche per Stato (`Countries` in `.dxregia-traffic.json`): il Paese si ricava dall'indirizzo del visitatore con `dbip-country.mmdb`, già sul nodo, e l'indirizzo non si salva; i bot non si contano. I messaggi automatici di Telegram (0.24.x) sono rapporti con ora e giorni scelti dal sysop, spenti di default; quelli di controllo (partner, novità EA3CV, propagazione, spedizioni, backup, risorse) partono solo se c'è qualcosa da segnalare, perché un messaggio «tutto bene» ogni giorno si smette di leggerlo. Scartato: un intervallo «ogni N ore», che moltiplicherebbe i messaggi inutili. La costante `upstreamBaseline` va aggiornata a ogni allineamento di `engine/`.

## 2026-12-05 — Telegram per gli utenti, collegato dall'email della registrazione

Gli utenti del portale non hanno un accesso web, quindi il collegamento a Telegram passa dal bot: `/collega CALL` spedisce un codice all'email registrata e `/codice` lo conferma, così si prova di possedere sia la chat sia l'indirizzo. Le chat degli utenti sono una lista diversa da `ChatIDs` (sysop): non ricevono gli avvisi del nodo e non eseguono i suoi comandi. La funzione è spenta di default e il sysop può scollegare chiunque. Si salvano solo nominativo, chat e allarmi. Scartato: chiedere il nominativo senza verifica (chiunque seguirebbe la posizione di spot altrui sotto falso nome) e un accesso web per gli utenti (troppo per questo scopo).
