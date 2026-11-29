<script lang="ts">
  import { onMount } from 'svelte'

  type Tone = 'green' | 'amber' | 'neutral'
  type Topic = { id: string; title: string; what: string; advice: string; tone: Tone; status: string }

  type Node = { node?: string; sysop?: string; locator?: string; advertisedHost?: string; email?: string; qth?: string; port?: number }
  let node = $state<Node>()
  let listener = $state<{ state?: string; address?: string }>()
  let security = $state<{ Https?: boolean; TwoFactor?: boolean; SessionHours?: number }>()
  let partners = $state<{ total: number; up: number }>()
  let smtp = $state<{ Address?: string; PasswordSet?: boolean }>()
  let backups = $state<{ count: number; scheduled: boolean }>()
  let update = $state<{ UpToDate?: boolean; Available?: string; Current?: string; CheckError?: string }>()
  let loaded = $state(false)

  async function get<T>(path: string): Promise<T | undefined> {
    try {
      const response = await fetch(path, { cache: 'no-store', signal: AbortSignal.timeout(6000) })
      if (!response.ok || response.status === 204) return undefined
      return await response.json() as T
    } catch { return undefined }
  }

  async function load() {
    const [n, l, s, p, m, b, u] = await Promise.all([
      get<Node>('/api/node-settings'), get<{ state?: string; address?: string }>('/api/listener'), get<typeof security>('/api/security'),
      get<Record<string, { Connection?: string }>>('/api/partners'), get<typeof smtp>('/api/smtp-settings'),
      get<{ Backups?: unknown[]; Schedule?: { Enabled?: boolean } }>('/api/backups'), get<typeof update>('/api/update'),
    ])
    node = n; listener = l; security = s; smtp = m; update = u
    partners = p ? { total: Object.keys(p).length, up: Object.values(p).filter(row => row.Connection === 'Attivo').length } : undefined
    backups = b ? { count: (b.Backups ?? []).length, scheduled: Boolean(b.Schedule?.Enabled) } : undefined
    loaded = true
  }
  onMount(() => {
    void load()
    const timer = setInterval(load, 15000)
    return () => clearInterval(timer)
  })

  const topics = $derived.by((): Topic[] => {
    const missing = node ? [
      !node.node && 'nominativo del nodo', !node.sysop && 'nominativo del sysop', !node.locator && 'locatore',
      !node.advertisedHost && 'indirizzo pubblico', !node.email && 'email', !node.qth && 'località',
    ].filter(Boolean) as string[] : []
    const none = 'Non riesco a leggere questo dato adesso.'
    return [
      { id: 'configurazione', title: 'I dati del tuo nodo',
        what: 'Nominativo del nodo e del sysop, locatore, località, email e indirizzo pubblico. Sono il «biglietto da visita» del tuo cluster: altri radioamatori e altri nodi lo vedono.',
        advice: 'Compila tutto. L’indirizzo pubblico è quello che gli altri scriveranno per collegarsi (per esempio cluster.tuosito.it).',
        tone: !node ? 'neutral' : missing.length ? 'amber' : 'green',
        status: !node ? none : missing.length ? 'Manca: ' + missing.join(', ') + '.' : 'Tutti i dati sono compilati.' },
      { id: 'opzioni-telnet', title: 'Collegamenti Telnet',
        what: 'Telnet è il modo classico con cui i radioamatori entrano nel cluster con un programma di log o da terminale.',
        advice: 'Controlla che il nodo sia «Pronto». Le impostazioni del benvenuto e della porta vanno bene anche così come sono.',
        tone: !listener ? 'neutral' : listener.state === 'ready' ? 'green' : 'amber',
        status: !listener ? none : listener.state === 'ready' ? 'Telnet è attivo' + (listener.address ? ' su ' + listener.address + '.' : '.') : 'Telnet non è pronto: controlla il Log DXSpider.' },
      { id: 'accesso-web', title: 'Accesso web',
        what: 'La porta con cui apri questo pannello e il sito pubblico del cluster (spot in diretta, contatti).',
        advice: 'Di solito non si cambia. Se vuoi usare un indirizzo con https, metti davanti un proxy con certificato (vedi la Guida rapida).',
        tone: 'neutral', status: 'Nessun controllo automatico.' },
      { id: 'messaggio', title: 'Messaggio del giorno e comandi pianificati',
        what: 'Il testo di benvenuto che vedono gli utenti quando entrano, e i comandi che il nodo esegue da solo a orari fissi.',
        advice: 'Scrivi un saluto breve con le regole del tuo cluster. I comandi pianificati servono solo se sai già cosa ti serve.',
        tone: 'neutral', status: 'Facoltativo.' },
      { id: 'partner', title: 'Nodi partner',
        what: 'I partner sono altri cluster collegati al tuo: gli spot passano da uno all’altro e così tutti vedono tutto.',
        advice: 'Più partner affidabili hai, più il tuo cluster è utile. Controlla che siano collegati; chi te lo chiede dal modulo Contatti viene configurato in automatico.',
        tone: !partners ? 'neutral' : !partners.total ? 'amber' : partners.up === partners.total ? 'green' : 'amber',
        status: !partners ? none : !partners.total ? 'Non hai ancora nessun partner.' : partners.up + ' su ' + partners.total + ' collegati.' },
      { id: 'posta', title: 'Server di posta (email)',
        what: 'Serve a mandare le email: la conferma a chi ti scrive dal modulo, le istruzioni ai nuovi partner e gli avvisi a te.',
        advice: 'Inserisci i dati del tuo provider (SMTP) e premi «prova». Senza posta la configurazione automatica dei partner non parte.',
        tone: !smtp ? 'neutral' : smtp.Address && smtp.PasswordSet ? 'green' : 'amber',
        status: !smtp ? none : smtp.Address && smtp.PasswordSet ? 'La posta è configurata.' : 'La posta non è configurata.' },
      { id: 'sicurezza', title: 'Sicurezza',
        what: 'Controlla se il sito usa https, se c’è la verifica in due passaggi (2FA) e quanto dura l’accesso al pannello.',
        advice: 'Attiva la verifica in due passaggi dalla pagina Password e metti il sito dietro https. Sono le due cose che proteggono di più.',
        tone: !security ? 'neutral' : security.Https && security.TwoFactor ? 'green' : 'amber',
        status: !security ? none : (security.Https ? 'https attivo' : 'https non attivo') + ' · ' + (security.TwoFactor ? '2FA attiva.' : '2FA non attiva.') },
      { id: 'password', title: 'Password del sysop',
        what: 'La password con cui entri qui e, se la attivi, il codice dell’app di autenticazione.',
        advice: 'Usa almeno 12 caratteri e non riusarla altrove. Attiva la verifica in due passaggi.',
        tone: 'neutral', status: 'Si cambia in questa pagina quando vuoi.' },
      { id: 'backup', title: 'Backup',
        what: 'Una copia di sicurezza del nodo: utenti, impostazioni e partner. Se qualcosa si rompe la ripristini.',
        advice: 'Attiva il backup automatico ogni notte e ogni tanto scarica una copia sul tuo computer.',
        tone: !backups ? 'neutral' : backups.scheduled && backups.count ? 'green' : 'amber',
        status: !backups ? none : (backups.scheduled ? 'Backup automatico attivo' : 'Backup automatico spento') + ' · ' + backups.count + (backups.count === 1 ? ' copia disponibile.' : ' copie disponibili.') },
      { id: 'aggiornamenti', title: 'Aggiornamenti',
        what: 'Qui installi le nuove versioni di DXRegia con un solo pulsante, prima vedendo cosa cambia.',
        advice: 'Controlla ogni tanto. Gli aggiornamenti tengono il cluster sicuro e aggiungono funzioni nuove.',
        tone: !update ? 'neutral' : update.CheckError ? 'neutral' : update.UpToDate ? 'green' : 'amber',
        status: !update ? none : update.CheckError ? 'Non riesco a controllare le novità adesso.' : update.UpToDate ? 'DXRegia è aggiornato.' : 'C’è una versione nuova da installare.' },
      { id: 'liste', title: 'Liste di blocco e filtri',
        what: 'Elenchi di nominativi e indirizzi da bloccare (spot falsi, abusi) e regole sugli spot che passano da un nodo all’altro.',
        advice: 'Se non sei sicuro lascia tutto com’è: le liste del motore sono già pronte. Cambiale solo con un motivo.',
        tone: 'neutral', status: 'Valori consigliati già attivi.' },
    ]
  })
  const okCount = $derived(topics.filter(topic => topic.tone === 'green').length)
  const todo = $derived(topics.filter(topic => topic.tone === 'amber').length)
</script>

<div class="head">
  <h1>Guida alla configurazione</h1>
  <p class="intro">Qui trovi, in parole semplici, tutto quello che conviene impostare nel tuo cluster. Ogni scheda spiega a cosa serve, cosa ti consigliamo e se è già a posto. Premi <b>Apri</b> per andare alla pagina giusta.</p>
</div>

<section class="summary" aria-live="polite">
  {#if loaded}
    <div class="sum ok"><strong>{okCount}</strong><span>a posto</span></div>
    <div class="sum todo"><strong>{todo}</strong><span>da sistemare</span></div>
    <div class="sum"><strong>{topics.length - okCount - todo}</strong><span>facoltative</span></div>
  {:else}
    <p class="muted">Controllo lo stato del nodo…</p>
  {/if}
</section>

<section class="cards">
  {#each topics as topic (topic.id)}
    <article class="card glass-panel" data-tone={topic.tone}>
      <header>
        <span class="led" data-tone={topic.tone} aria-hidden="true"></span>
        <h2>{topic.title}</h2>
      </header>
      <p class="what">{topic.what}</p>
      <p class="advice"><b>Consiglio:</b> {topic.advice}</p>
      <footer>
        <span class="status" data-tone={topic.tone}>{loaded ? topic.status : '…'}</span>
        <a class="open" href={'#' + topic.id}>Apri</a>
      </footer>
    </article>
  {/each}
</section>

<style>
  .head { margin-bottom: 12px; }
  h1 { margin: 0 0 6px; font-size: 1.65rem; }
  .intro { margin: 0; max-width: 70ch; color: #2f4b5f; font-size: 1.02rem; line-height: 1.5; }
  .summary { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 14px; }
  .sum { display: flex; align-items: baseline; gap: 8px; padding: 8px 16px; border-radius: 999px; background: #e7eef5; color: #14263a; }
  .sum strong { font-size: 1.5rem; font-variant-numeric: tabular-nums; }
  .sum.ok { background: #d8f3e5; }
  .sum.todo { background: #fff0c9; }
  .muted { margin: 0; color: #4d6578; }
  .cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr)); gap: 14px; }
  .card { display: flex; flex-direction: column; gap: 8px; padding: 14px 16px; border-left: 6px solid #94a8b8; }
  .card[data-tone=green] { border-left-color: #1fa86b; }
  .card[data-tone=amber] { border-left-color: #e0a21a; }
  .card header { display: flex; align-items: center; gap: 10px; }
  h2 { margin: 0; font-size: 1.1rem; color: #143a60; }
  .led { width: 12px; height: 12px; flex: none; border-radius: 50%; background: #94a8b8; }
  .led[data-tone=green] { background: #1fa86b; box-shadow: 0 0 0 3px #1fa86b33; }
  .led[data-tone=amber] { background: #e0a21a; box-shadow: 0 0 0 3px #e0a21a44; }
  .what, .advice { margin: 0; line-height: 1.45; color: #14263a; }
  .advice { color: #2f4b5f; }
  footer { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-top: auto; padding-top: 6px; }
  .status { font-size: .9rem; font-weight: 700; color: #4d6578; }
  .status[data-tone=green] { color: #11724a; }
  .status[data-tone=amber] { color: #8a5a00; }
  .open { flex: none; padding: 6px 18px; border-radius: 999px; background: #143a60; color: #fff; font-weight: 700; text-decoration: none; }
  .open:hover { background: #1f5a96; }
  :global(html[data-theme=dark]) .card { color: #000; }
</style>
