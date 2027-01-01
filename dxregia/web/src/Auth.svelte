<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { version as dxregiaVersion } from '../package.json'
  import { t } from './i18n.svelte'
  import type { Snippet } from 'svelte'
  import { toDataURL } from 'qrcode'
  import WebSettings from './WebSettings.svelte'
  import TelnetOptions from './TelnetOptions.svelte'
  import MojoLog from './MojoLog.svelte'
  import TelnetConsole from './TelnetConsole.svelte'
  import PasswordSettings from './PasswordSettings.svelte'
  import Security from './Security.svelte'
  import Guide from './Guide.svelte'
  import Setup from './Setup.svelte'
  import Partners from './Partners.svelte'
  import NetworkMap from './NetworkMap.svelte'
  import BackupNode from './BackupNode.svelte'
  import BackupVerify from './BackupVerify.svelte'
  import Updates from './Updates.svelte'
  import EmailSettings from './EmailSettings.svelte'
  import LocatorLookup from './LocatorLookup.svelte'
  import Telegram from './Telegram.svelte'
  import Effects from './Effects.svelte'
  import PartnerMailHistory from './PartnerMailHistory.svelte'
  import SupportRobot from './SupportRobot.svelte'
  import Invite from './Invite.svelte'
  import PartnerHealth from './PartnerHealth.svelte'
  import NodeMessage from './NodeMessage.svelte'
  import NodeStartup from './NodeStartup.svelte'
  import NodeAccesses from './NodeAccesses.svelte'
  import NodeRegistrations from './NodeRegistrations.svelte'
  import NodeLists from './NodeLists.svelte'
  import NodeHops from './NodeHops.svelte'
  import Logo from './Logo.svelte'
  import Analytics from './Analytics.svelte'
  import SiteFooter from './SiteFooter.svelte'
  import ContactRequests from './ContactRequests.svelte'
  import type { ContactRequest } from './ContactRequests.svelte'
  let draft = $state<ContactRequest>()
  let focusPartner = $state<string>()
  function goPage(next: Page) {
    if (location.hash !== '#' + next) location.hash = next
    page = next
  }

  type Session = { signedIn: boolean; mustChange: boolean; mustVerify?: boolean; enrollmentKey?: string; recoveryCodes?: string[] }
  let session = $state<Session>()
  let { onSaved, nodeStatus, phone }: { onSaved: () => void; nodeStatus: Snippet; phone?: Snippet } = $props()
  // Famiglie del menu. Una riga ['-', 'Titolo'] apre una sotto-famiglia dentro la famiglia.
  const groups = [
    { label: 'Panoramica', items: [['stato', 'Stato e sessioni'], ['log-dxspider', 'Log DXSpider'], ['guida', 'Guida alla configurazione']] },
    { label: 'Cluster', items: [['-', 'Nodo'], ['configurazione', 'Configurazione'], ['accesso-web', 'Accesso web'], ['console', 'Console Telnet'], ['opzioni-telnet', 'Opzioni Telnet'], ['-', 'Automazione'], ['messaggio', 'Messaggio e pianificazione'], ['avvio', 'Script di avvio'], ['-', 'Filtri e blocchi'], ['hop', 'Hop e filtri'], ['liste', 'Liste di blocco']] },
    { label: 'Utenti', items: [['-', 'Sul nodo'], ['accessi', 'Accessi al nodo'], ['-', 'Dal portale'], ['utenti', 'Utenti registrati'], ['-', 'Telegram degli utenti'], ['telegram-utenti', 'Collegamento e utenti'], ['telegram-ucomandi', 'Comandi degli utenti']] },
    { label: 'Rete', items: [['-', 'Partner'], ['partner', 'Nodi partner'], ['nuovo-partner', 'Aggiungi nodo partner'], ['-', 'Comunicazioni'], ['richieste', 'Richieste ricevute'], ['email-partner', 'Storico email partner'], ['invita', 'Invita altri nodi'], ['-', 'Assistenza'], ['assistenza', 'Assistenza automatica']] },
    { label: 'Statistiche', items: [['-', 'Traffico'], ['analytics', 'Analytics'], ['-', 'Partner'], ['salute-partner', 'Salute dei partner'], ['-', 'Rete'], ['mappa', 'Mappa della rete'], ['rbn', 'Reverse Beacon Network']] },
    { label: 'Sistema', items: [['-', 'Manutenzione'], ['backup', 'Backup'], ['aggiornamenti', 'Aggiornamenti'], ['-', 'Notifiche'], ['posta', 'Server di posta'], ['telegram-config', 'Telegram: configurazione'], ['telegram-comandi', 'Telegram: gestione comandi'], ['-', 'Sicurezza e aspetto'], ['sicurezza', 'Sicurezza'], ['password', 'Password'], ['effetti', 'Effetti grafici'], ['locator', 'Posizione radioamatori']] },
  ] as const
  type Page = typeof groups[number]['items'][number][0]
  let page = $state<Page>('stato')

  const groupColor: Record<string, string> = { Panoramica: '#8aa4ff', Cluster: '#4a9be0', Utenti: '#2fc58a', Rete: '#35c4c4', Statistiche: '#b48cf2', Sistema: '#f0a23a' }
  const icons: Record<string, string> = {
    Panoramica: '<path d="M4 4h6v7H4zM14 4h6v4h-6zM14 12h6v8h-6zM4 15h6v5H4z"/>',
    Cluster: '<rect x="3" y="4" width="18" height="6" rx="1.5"/><rect x="3" y="14" width="18" height="6" rx="1.5"/><path d="M7 7h.01M7 17h.01"/>',
    Utenti: '<circle cx="9" cy="8" r="3.2"/><path d="M3.5 19c.6-3.2 2.9-5 5.5-5s4.9 1.8 5.5 5"/><circle cx="17" cy="9" r="2.4"/><path d="M16.5 14.2c2.2.1 3.7 1.6 4.1 4.3"/>',
    Rete: '<circle cx="6" cy="12" r="2.4"/><circle cx="18" cy="6" r="2.4"/><circle cx="18" cy="18" r="2.4"/><path d="M8.2 11l7.6-4M8.2 13l7.6 4"/>',
    Statistiche: '<path d="M5 20V11M12 20V4M19 20v-6"/>',
    Sistema: '<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/>',
  }
  const familyOf = (id: string) => groups.find(group => group.items.some(([item]) => item === id))?.label
  const flatItems: [string, string][] = groups.flatMap(group => group.items.map(([id, label]) => [id as string, label as string] as [string, string]))
  const labelOf = (id: string) => flatItems.find(([item]) => item === id)?.[1] ?? id
  // Famiglia mostrata nel pannello: segue la pagina aperta, ma si può sfogliare senza cambiare pagina.
  let railGroup = $state<string>()
  $effect(() => {
    const family = familyOf(page)
    if (family) railGroup = family
  })
  const panelGroup = $derived(groups.find(group => group.label === railGroup) ?? groups[0])
  const readStored = <T,>(key: string, fallback: T): T => {
    try { return JSON.parse(localStorage.getItem(key) ?? '') as T } catch { return fallback }
  }
  const store = (key: string, value: unknown) => {
    try { localStorage.setItem(key, JSON.stringify(value)) } catch { /* solo una comodità */ }
  }
  // «Più usati»: le tre pagine aperte più spesso; all'inizio, finché non ci sono dati, le più comuni.
  let usage = $state<Record<string, number>>(readStored('dxregia-menu-usage', {}))
  $effect(() => {
    const id = page
    untrack(() => {
      usage[id] = (usage[id] ?? 0) + 1
      store('dxregia-menu-usage', usage)
    })
  })
  const quick = $derived.by(() => {
    const known = new Set(groups.flatMap(group => group.items.map(([id]) => id as string)).filter(id => id !== '-'))
    const out: string[] = []
    const byUse = Object.keys(usage).filter(id => known.has(id)).sort((a, b) => usage[b] - usage[a])
    for (const id of [...byUse, 'stato', 'partner', 'salute-partner']) {
      if (out.length >= 3) break
      if (known.has(id) && !out.includes(id)) out.push(id)
    }
    return out
  })

  // Segnali del menu: partner collegati, richieste non lette, stato del nodo.
  let partnersUp = $state(0)
  let partnersTotal = $state(0)
  let requestsTotal = $state(0)
  type RequestItem = { Kind: string; Call: string; Name?: string; Auto?: boolean; Handled?: boolean }
  let requestList = $state<RequestItem[]>([])
  let seen = $state(Number((() => { try { return localStorage.getItem('dxregia-requests-seen') } catch { return '0' } })() ?? 0) || 0)
  let nodeCall = $state('')
  let listenerOk = $state<boolean>()
  // Le richieste nuove sono le ultime non ancora viste in questo browser, ma una richiesta già gestita non è mai «nuova»: in un
  // browser mai usato il contatore delle viste parte da zero e altrimenti tutto lo storico sembrerebbe nuovo.
  // L'elenco del servizio cresce in coda.
  let notSeen = $derived(Math.max(0, requestsTotal - seen))
  let fresh = $derived((notSeen ? requestList.slice(-notSeen) : []).filter(item => !item.Handled))
  let unread = $derived(fresh.length)
  let freshPartners = $derived(fresh.filter(item => item.Kind === 'partner'))
  let freshText = $derived.by(() => {
    const calls = (list: RequestItem[]) => list.slice(0, 4).map(item => item.Call).join(', ') + (list.length > 4 ? '…' : '')
    if (freshPartners.length === 1 && fresh.length === 1) return 'Nuova richiesta di collegamento dal nodo ' + (fresh[0].Name || fresh[0].Call) + ' (' + fresh[0].Call + ')' + (fresh[0].Auto ? ': configurazione automatica avviata' : ': da approvare')
    if (freshPartners.length) return freshPartners.length + (freshPartners.length === 1 ? ' nuova richiesta di collegamento' : ' nuove richieste di collegamento') + ' (' + calls(freshPartners) + ')' + (fresh.length > freshPartners.length ? ' · ' + (fresh.length - freshPartners.length) + (fresh.length - freshPartners.length === 1 ? ' messaggio' : ' messaggi') : '')
    return fresh.length === 1 ? 'Nuovo messaggio da ' + fresh[0].Call : fresh.length + ' nuovi messaggi (' + calls(fresh) + ')'
  })
  // Il numero tra parentesi nel titolo della scheda si vede anche con la finestra in secondo piano.
  $effect(() => {
    if (!inPanel) return
    const plain = document.title.replace(/^\(\d+\) /, '')
    document.title = unread ? '(' + unread + ') ' + plain : plain
  })
  let inPanel = $derived(Boolean(session?.signedIn && !session.mustChange && !session.mustVerify))

  // Nella scheda di accesso il logo grande è già al centro: il logo piccolo nell'intestazione si nasconde.
  $effect(() => {
    document.documentElement.classList.toggle('auth-card-view', Boolean(session) && !inPanel)
    return () => document.documentElement.classList.remove('auth-card-view')
  })

  $effect(() => {
    if (page === 'richieste' && seen !== requestsTotal) {
      seen = requestsTotal
      try { localStorage.setItem('dxregia-requests-seen', String(seen)) } catch { /* solo una comodità */ }
    }
  })

  async function loadSide() {
    try {
      const [partners, requests, node, listener] = await Promise.all([
        fetch('/api/partners', { cache: 'no-store' }), fetch('/api/contact-requests', { cache: 'no-store' }),
        fetch('/api/node-settings', { cache: 'no-store' }), fetch('/api/listener', { cache: 'no-store' }),
      ])
      if (partners.ok) {
        const rows: { Connection?: string }[] = Object.values(await partners.json())
        partnersTotal = rows.length
        partnersUp = rows.filter(row => row.Connection === 'Attivo').length
      }
      if (requests.ok) {
        requestList = (await requests.json()) ?? []
        requestsTotal = requestList.length
        // La pulizia automatica toglie le richieste vecchie: le lette non possono superare il totale, altrimenti le prossime
        // richieste nuove non risulterebbero non lette.
        if (seen > requestsTotal) {
          seen = requestsTotal
          try { localStorage.setItem('dxregia-requests-seen', String(seen)) } catch { /* solo una comodità */ }
        }
      }
      if (node.ok) nodeCall = (await node.json()).node || ''
      if (listener.ok) listenerOk = (await listener.json()).state === 'ready'
    } catch { /* il menu resta com'è */ }
  }

  $effect(() => {
    if (!inPanel) return
    void loadSide()
    const timer = setInterval(loadSide, 10000)
    return () => clearInterval(timer)
  })

  function selectPage(event: MouseEvent, next: Page) {
    if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    event.preventDefault()
    if (location.hash !== '#' + next) location.hash = next
    page = next
    menuOpen = false
    // Da telefono, scelta la voce si vede subito il contenuto: la pagina sale fino alla barra del menu.
    if (window.matchMedia('(max-width: 800px)').matches) {
      requestAnimationFrame(() => {
        const top = document.querySelector('.workspace')?.getBoundingClientRect().top
        if (top !== undefined) window.scrollTo({ top: window.scrollY + top, behavior: 'auto' })
      })
    }
  }
  let menuOpen = $state(false)
  // Su telefono il cassetto va portato nel body: il tema scuro mette un filtro su #app e sulla barra,
  // e dentro un elemento filtrato "position: fixed" si riferisce a quell'elemento invece che allo schermo.
  function toBody(node: HTMLElement) {
    const mq = window.matchMedia('(max-width: 800px)')
    const home = document.createComment('drawer')
    node.before(home)
    const place = () => { if (mq.matches) document.body.append(node); else home.after(node) }
    place()
    mq.addEventListener('change', place)
    return { destroy() { mq.removeEventListener('change', place); node.remove(); home.remove() } }
  }
  $effect(() => {
    if (!menuOpen) return
    const close = (event: KeyboardEvent) => { if (event.key === 'Escape') menuOpen = false }
    window.addEventListener('keydown', close)
    return () => window.removeEventListener('keydown', close)
  })
  const current = $derived.by(() => {
    for (const group of groups) {
      const hit = group.items.find(([id]) => id !== '-' && id === page)
      if (hit) return { group: group.label, label: hit[1], color: groupColor[group.label] }
    }
    return undefined
  })

  // A ogni cambio di pagina si riparte dall'alto, così si vedono subito i pulsanti della pagina scelta.
  $effect(() => {
    void page
    window.scrollTo({ top: 0, left: 0, behavior: 'instant' })
  })

  function readPage() {
    const target = location.hash.slice(1)
    for (const group of groups) {
      for (const [id] of group.items) {
        if (id !== '-' && id === target) {
          page = id
          return
        }
      }
    }
    page = 'stato'
  }
  let password = $state('')
  let revealPassword = $state(false)
  let capsLock = $state(false)
  declare const __DXREGIA_REVISION__: string
  let engineVersion = $state('')
  let user = $state('')
  let error = $state('')
  let busy = $state(false)
  let recovery = $state(false)
  let codes = $state<string[]>([])
  let qr = $state('')
  let challenge = $derived(session?.mustVerify && !session.mustChange)

  function updateCapsLock(event: KeyboardEvent) {
    capsLock = !challenge && event.getModifierState('CapsLock')
  }

  $effect(() => {
    const secret = session?.enrollmentKey
    qr = ''
    if (!secret) return
    let current = true
    const uri = 'otpauth://totp/DXRegia:sysop?secret=' + encodeURIComponent(secret) + '&issuer=DXRegia'
    void toDataURL(uri, { width: 180, margin: 3 }).then(value => {
      if (current) qr = value
    }).catch(() => {})
    return () => { current = false }
  })

  function toggleRecovery() {
    recovery = !recovery
    password = ''
    error = ''
  }

  onMount(async () => {
    readPage()
    void fetch('/api/engine').then(async response => {
      if (!response.ok) return
      const info = await response.json()
      if (info.Version) engineVersion = info.Version + (info.Build ? ` (build ${info.Build})` : '')
    }).catch(() => {})
    try {
      const response = await fetch('/api/auth')
      if (response.ok && response.headers.get('content-type')?.includes('application/json')) {
        session = await response.json()
      }
    } catch {
      // The listener diagnostic is also available without setup mode.
    }
  })

  // Sessione scaduta: si torna alla pagina di accesso, restando sulla stessa voce del menu.
  function expire() {
    if (!session?.signedIn || session.mustChange || session.mustVerify) return
    session = { signedIn: false, mustChange: false }
    password = ''
    codes = []
    error = 'Sessione scaduta. Accedi di nuovo.'
  }
  async function checkSession() {
    if (!session?.signedIn || session.mustChange || session.mustVerify) return
    try {
      const response = await fetch('/api/auth', { cache: 'no-store' })
      if (!response.ok || !response.headers.get('content-type')?.includes('application/json')) return
      const next: Session = await response.json()
      if (!next.signedIn) expire()
    } catch {
      // Server non raggiungibile: la sessione non è detto sia scaduta.
    }
  }
  onMount(() => {
    const timer = setInterval(checkSession, 30000)
    const onVisible = () => { if (document.visibilityState === 'visible') checkSession() }
    window.addEventListener('focus', checkSession)
    document.addEventListener('visibilitychange', onVisible)
    window.addEventListener('dxregia-unauthorized', expire)
    return () => {
      clearInterval(timer)
      window.removeEventListener('focus', checkSession)
      document.removeEventListener('visibilitychange', onVisible)
      window.removeEventListener('dxregia-unauthorized', expire)
    }
  })

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    if (!session || busy) return
    busy = true
    error = ''
    revealPassword = false
    capsLock = false
    try {
      const endpoint = session.mustChange ? 'password' : session.mustVerify ? (recovery ? 'recovery' : 'totp') : 'login'
      const response = await fetch('/api/auth/' + endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(endpoint === 'login' ? { User: user, Password: password } : password),
      })
      if (!response.ok) {
        error = (await response.text()).trim()
        return
      }
      const next: Session = await response.json()
      codes = next.recoveryCodes ?? []
      session = next
      recovery = false
      password = ''
    } catch {
      error = 'Il servizio di accesso non risponde.'
    } finally {
      busy = false
    }
  }

  async function logout() {
    error = ''
    try {
      const response = await fetch('/api/auth/logout', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
      })
      if (!response.ok) throw new Error('Logout failed')
      session = await response.json()
    } catch {
      error = 'Impossibile terminare la sessione.'
    }
  }
</script>

<svelte:window onhashchange={readPage} />

{#if session}
  {#if codes.length}
    <section class="auth-card glass-panel glass-enter">
      <h2>Salva i codici di recupero</h2>
      <p>Conserva questi codici in un posto sicuro. Un codice e la password permettono di configurare una nuova app di autenticazione.</p>
      <ul class="recovery-codes">
        {#each codes as code}<li><code>{code}</code></li>{/each}
      </ul>
      <button type="button" onclick={() => { codes = []; if (session) session.recoveryCodes = undefined }}>Ho salvato i codici</button>
    </section>
  {:else if session.signedIn && !session.mustChange && !session.mustVerify && phone}
    {@render phone()}
  {:else if session.signedIn && !session.mustChange && !session.mustVerify}
    <div class="workspace">
      <aside class="sidebar" class:menu-open={menuOpen}>
        <button type="button" class="menu-bar" aria-expanded={menuOpen} aria-controls="admin-drawer" onclick={() => { menuOpen = !menuOpen }} style:--c={current?.color}>
          <span class="burger" aria-hidden="true"><i></i><i></i><i></i></span>
          <span class="menu-now"><small>{current?.group ?? 'Amministrazione'}</small><strong>{current?.label ?? 'Menu'}</strong></span>
          {#if unread}<span class="count bar-count" title="Richieste non lette: Rete → Richieste ricevute">{unread}</span>{/if}
          <span class="led" data-tone={listenerOk === undefined ? 'neutral' : listenerOk ? 'green' : 'red'} title={nodeCall}></span>
        </button>
        <div class="drawer-host" use:toBody>
        <button type="button" class="drawer-backdrop" class:open={menuOpen} aria-label="Chiudi il menu" tabindex="-1" onclick={() => { menuOpen = false }}></button>
        <div class="drawer" class:open={menuOpen} id="admin-drawer">
        <div class="sidebar-heading">
          <p class="sidebar-title">Amministrazione</p>
          <p class="sidebar-version">DXRegia v{dxregiaVersion}</p>
        </div>
        <div class="side-nav">
          <div class="rail" role="group" aria-label="Famiglie del menu">
            {#each groups as group (group.label)}
              <button type="button" class="rail-btn" class:on={panelGroup.label === group.label} class:here={familyOf(page) === group.label}
                aria-label={group.label} aria-pressed={panelGroup.label === group.label} title={group.label}
                style:--c={groupColor[group.label]} onclick={() => { railGroup = group.label }}>
                <svg viewBox="0 0 24 24" aria-hidden="true">{@html icons[group.label]}</svg>
                <span class="rail-label">{group.label}</span>
                {#if group.label === 'Rete' && unread}<span class="rail-count">{unread}</span>{/if}
              </button>
            {/each}
          </div>
          <nav id="admin-nav" aria-label="Amministrazione DXRegia">
            <div class="quick-box">
              <p class="panel-title">Più usati</p>
              <ul>
                {#each quick as id (id)}
                  <li class="row" style:--c={groupColor[familyOf(id) ?? '']}>
                    <a href={'#' + id} aria-current={page === id ? 'page' : undefined} onclick={(event) => selectPage(event, id as Page)}>{labelOf(id)}</a>
                  </li>
                {/each}
              </ul>
            </div>
            <p class="panel-title" style:--c={groupColor[panelGroup.label]}>{panelGroup.label}</p>
            <ul style:--c={groupColor[panelGroup.label]}>
              {#each panelGroup.items as [id, label]}
                {#if id === '-'}
                  <li class="sub" role="presentation">{label}</li>
                {:else}
                  <li class="row">
                    <a href={'#' + id} aria-current={page === id ? 'page' : undefined} onclick={(event) => selectPage(event, id)}>
                      {label}
                      {#if id === 'partner' && partnersTotal}
                        <span class="led" data-tone={partnersUp === partnersTotal ? 'green' : partnersUp ? 'amber' : 'red'}
                          title={partnersUp + ' su ' + partnersTotal + ' collegati'}></span>
                      {:else if id === 'richieste' && unread}
                        <span class="count" title="Richieste non lette">{unread}</span>
                      {/if}
                    </a>
                  </li>
                {/if}
              {/each}
            </ul>
          </nav>
        </div>
        <div class="side-foot">
          <p class="node"><span class="led" data-tone={listenerOk === undefined ? 'neutral' : listenerOk ? 'green' : 'red'}></span>{nodeCall || 'Nodo'} · {listenerOk === undefined ? '…' : listenerOk ? 'online' : 'offline'}</p>
          <button class="secondary" type="button" onclick={logout}>Esci</button>
        </div>
        </div>
        </div>
        {#if error}<p role="alert">{error}</p>{/if}
      </aside>
      <div class="workspace-content" hidden={page !== 'console'}>
        <TelnetConsole />
      </div>
      {#if page !== 'console'}
      {#key page}
      <div class="workspace-content glass-enter">
        {#if unread && page !== 'richieste'}
          <a class="request-alert" class:partner={freshPartners.length > 0} href="#richieste" role="alert" onclick={(event) => selectPage(event, 'richieste')}>
            <span class="request-bell" aria-hidden="true">🔔</span>
            <span class="request-text"><strong>{freshText}</strong><small>Clicca per controllarle</small></span>
            <span class="request-open">Apri richieste</span>
          </a>
        {/if}
        {#if page === 'stato'}
          {@render nodeStatus()}
        {:else if page === 'configurazione'}
          <Setup {onSaved} />
        {:else if page === 'accesso-web'}
          <WebSettings />
        {:else if page === 'opzioni-telnet'}
          <TelnetOptions />
        {:else if page === 'log-dxspider'}
          <MojoLog />
        {:else if page === 'partner'}
          <Partners mode="list" focusCall={focusPartner} onNew={() => goPage('nuovo-partner')} />
        {:else if page === 'nuovo-partner'}
          <Partners mode="new" {draft} onCancel={() => goPage('partner')} onCreated={call => { focusPartner = call; draft = undefined; goPage('partner') }} />
        {:else if page === 'rbn'}
          {#await import('./ReverseBeacon.svelte')}
            <p role="status">{t('loading')}</p>
          {:then section}
            <section.default admin />
          {:catch}
            <p role="alert">{t('rbnUnavailable')}</p>
          {/await}
        {:else if page === 'salute-partner'}
          <PartnerHealth />
        {:else if page === 'email-partner'}
          <PartnerMailHistory />
        {:else if page === 'assistenza'}
          <SupportRobot />
        {:else if page === 'invita'}
          <Invite />
        {:else if page === 'mappa'}
          <NetworkMap {nodeCall} />
        {:else if page === 'richieste'}
          <ContactRequests onDraft={request => {
            draft = { ...request }
            goPage('nuovo-partner')
          }} />
        {:else if page === 'analytics'}
          <Analytics />
        {:else if page === 'messaggio'}
          <NodeMessage />
        {:else if page === 'utenti'}
          <NodeRegistrations />
        {:else if page === 'accessi'}
          <NodeAccesses />
        {:else if page === 'avvio'}
          <NodeStartup />
        {:else if page === 'liste'}
          <NodeLists />
        {:else if page === 'hop'}
          <NodeHops />
        {:else if page === 'effetti'}
          <Effects />
        {:else if page === 'telegram-config'}
          <Telegram section="config" />
        {:else if page === 'telegram-comandi'}
          <Telegram section="comandi" />
        {:else if page === 'telegram-utenti'}
          <Telegram section="utenti" />
        {:else if page === 'telegram-ucomandi'}
          <Telegram section="ucomandi" />
        {:else if page === 'posta'}
          <EmailSettings />
        {:else if page === 'locator'}
          <LocatorLookup />
        {:else if page === 'backup'}
          <BackupNode />
          <BackupVerify />
        {:else if page === 'aggiornamenti'}
          <Updates version={dxregiaVersion} />
        {:else if page === 'guida'}
          <Guide />
        {:else if page === 'sicurezza'}
          <Security />
        {:else if page === 'password'}
          <PasswordSettings />
        {/if}
      </div>
      {/key}
      {/if}
    </div>
    <SiteFooter />
  {:else}
    <section class="auth-card glass-panel glass-enter">
      <Logo />
      {#if session.mustChange || session.mustVerify}
        <h2>{session.mustChange ? 'Cambia la password temporanea' : 'Verifica in due passaggi'}</h2>
      {/if}
      {#if session.enrollmentKey}
        <p>Aggiungi DXRegia alla tua app di autenticazione.</p>
        {#if qr}<img src={qr} alt="Codice QR per configurare DXRegia nell’app di autenticazione" width="180" height="180" />{/if}
        <details><summary>Inserisci la chiave a mano</summary><p><code>{session.enrollmentKey}</code></p></details>
      {/if}
      <form onsubmit={submit}>
        {#if !session.mustChange && !challenge}
          <label>
            Utente
            <input type="text" required bind:value={user} autocomplete="username" autocapitalize="off" spellcheck="false" maxlength="64" />
          </label>
        {/if}
        <div class="password-field">
          <label for="sysop-password">
            {session.mustChange ? 'Nuova password' : challenge ? (recovery ? 'Codice di recupero' : 'Codice a sei cifre') : 'Password'}
          </label>
          <div class="password-input" class:with-toggle={!challenge}>
            <input id="sysop-password" type={(challenge ? !recovery : revealPassword) ? 'text' : 'password'} required bind:value={password}
              inputmode={challenge && !recovery ? 'numeric' : undefined}
              pattern={challenge ? (recovery ? '[0-9a-f]{48}' : '[0-9]{6}') : undefined}
              autocomplete={session.mustChange ? 'new-password' : session.mustVerify ? 'one-time-code' : 'current-password'}
              autocapitalize="off" spellcheck="false" onkeydown={updateCapsLock} onkeyup={updateCapsLock} onblur={() => { capsLock = false }}
              minlength={session.mustChange ? 12 : undefined} />
            {#if !challenge}
              <button class="password-toggle" type="button" aria-controls="sysop-password"
                aria-label={revealPassword ? 'Nascondi password' : 'Mostra password'}
                title={revealPassword ? 'Nascondi password' : 'Mostra password'}
                onclick={() => { revealPassword = !revealPassword }}>
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" aria-hidden="true">
                  <path d="M2 12s3.6-6 10-6 10 6 10 6-3.6 6-10 6-10-6-10-6Z" /><circle cx="12" cy="12" r="2.5" />
                  {#if revealPassword}<path d="m3 3 18 18" />{/if}
                </svg>
              </button>
            {/if}
          </div>
          <div role="status">
            {#if capsLock}
              <span class="caps-lock"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true"><path d="m12 3 8 8h-4v6H8v-6H4l8-8Z M8 21h8" /></svg>Bloc Maiusc attivo</span>
            {/if}
          </div>
        </div>
        {#if session.mustChange}<p>Usa almeno 12 caratteri.</p>{/if}
        {#if error}<p role="alert">{error}</p>{/if}
        <button disabled={busy}>{session.mustChange ? 'Salva password' : session.mustVerify ? 'Verifica codice' : 'Accedi'}</button>
      </form>
      {#if challenge && !session.enrollmentKey}
        <button type="button" class="secondary" onclick={toggleRecovery} disabled={busy}>
          {recovery ? 'Usa l’app autenticatore' : 'Usa un codice di recupero'}
        </button>
      {/if}
    </section>
    <SiteFooter />
  {/if}
{/if}

<style>
  .auth-card { max-width: 440px; margin: 40px auto; padding: clamp(22px, 5vw, 36px); text-align: center; }
  .auth-card h2 { margin: 6px 0 22px; font-size: 1.25rem; text-align: center; }
  .auth-card form { display: grid; gap: 18px; text-align: left; max-width: 340px; margin: 0 auto; }
  .auth-card label { display: grid; max-width: none; gap: 8px; font-weight: 650; }
  .auth-card input { width: 100%; min-height: 46px; padding: 10px 12px; font: inherit; }
  .auth-card form button { justify-self: center; width: auto; min-width: 120px; min-height: 40px; padding: 0 28px; margin-top: 4px; }
  .password-field { display: grid; }
  .password-field label { margin-bottom: 8px; }
  .password-input { position: relative; }
  .password-input.with-toggle input { padding-inline-end: 50px; }
  .password-input input::-ms-reveal { display: none; }
  .auth-card form .password-toggle { position: absolute; inset-inline-end: 3px; top: 3px; bottom: 3px; display: grid; place-items: center; width: 40px; min-width: 0; min-height: 0; margin: 0; padding: 0; border: 0; border-radius: 5px; background: transparent; color: #214e80; box-shadow: none; }
  .auth-card form .password-toggle:hover { background: #dfedf7; }
  .caps-lock { display: inline-flex; gap: 6px; align-items: center; margin-top: 8px; color: #79470c; font-size: .85rem; font-weight: 650; }
  .auth-card > button { margin-top: 14px; }
  .auth-card img { display: block; margin: 10px auto; }
  .auth-card details, .auth-card > p { text-align: left; }
  .workspace { display: grid; grid-template-columns: clamp(275px, 24vw, 335px) minmax(0, 1fr); align-items: start; gap: clamp(14px, 2vw, 28px); }
  .workspace-content { min-width: 0; }
  .request-alert { display: flex; align-items: center; gap: 14px; margin: 0 0 14px; padding: 14px 18px; border-radius: 14px; background: linear-gradient(90deg, #b45309, #e0a21a); color: #fff; text-decoration: none; border: 2px solid #ffd24a; box-shadow: 0 6px 20px #e0a21a66; animation: request-pulse 1.6s ease-in-out infinite; }
  .request-alert.partner { background: linear-gradient(90deg, #b91c1c, #e5484d); border-color: #ffb4b8; box-shadow: 0 6px 20px #e5484d66; }
  .workspace-content a.request-alert, .workspace-content a.request-alert:hover { color: #fff; }
  .request-alert:hover { filter: brightness(1.08); }
  .request-bell { font-size: 1.8rem; line-height: 1; animation: request-ring 1.6s ease-in-out infinite; transform-origin: 50% 0; }
  .request-text { display: grid; gap: 2px; flex: 1; min-width: 0; }
  .request-text strong { font-size: 1.08rem; overflow-wrap: anywhere; }
  .request-text small { opacity: .92; font-size: .85rem; }
  .workspace-content a.request-alert .request-open { color: #7a1d1d; }
  .request-open { flex: none; padding: 8px 16px; border-radius: 999px; background: #fff; color: #7a1d1d; font-weight: 800; white-space: nowrap; }
  @keyframes request-pulse { 50% { box-shadow: 0 0 0 6px #ffd24a55; } }
  @keyframes request-ring { 0%, 60%, 100% { transform: rotate(0); } 10%, 30% { transform: rotate(14deg); } 20%, 40% { transform: rotate(-14deg); } }
  @media (prefers-reduced-motion: reduce) { .request-alert, .request-bell { animation: none; } }
  @media (max-width: 650px) { .request-alert { flex-wrap: wrap; } .request-open { width: 100%; text-align: center; } }
  .sidebar { position: sticky; top: 18px; display: flex; flex-direction: column; padding: 16px 12px; min-height: calc(100vh - 112px); max-height: calc(100vh - 36px); overflow-y: auto; overscroll-behavior: contain; scrollbar-width: thin; scrollbar-color: #ffffff40 transparent; border-radius: 14px; background: #0f2438; color: #c9d9e8; box-shadow: 0 8px 24px #0f243833; }
  .sidebar-heading { margin: 0 0 14px; padding-inline: .7rem; }
  .sidebar-version { margin: .2rem 0 0; color: #b9cde0; font-size: .75rem; overflow-wrap: anywhere; }
  .sidebar-title { margin: 0; font-size: 1.02rem; color: #ffffff; font-weight: 750; letter-spacing: .02em; }
  .drawer nav { flex: 1; }
  .drawer ul { margin: 0; padding: 0; list-style: none; }
  .side-nav { display: flex; gap: 8px; flex: 1; min-height: 0; }
  .rail { display: flex; flex-direction: column; gap: 4px; flex: 0 0 76px; padding-right: 6px; border-right: 1px solid #ffffff1f; }
  .rail-btn { position: relative; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 3px; width: 100%; height: auto; min-height: 56px; padding: 7px 2px; border: 0; border-radius: 10px; background: none; box-shadow: none; color: #9fb6cb; cursor: pointer; }
  .rail-btn svg { width: 22px; height: 22px; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }
  .rail-label { max-width: 100%; font-size: .68rem; font-weight: 700; line-height: 1.1; text-align: center; white-space: nowrap; }
  .rail-btn:hover { background: #ffffff14; color: #fff; }
  .rail-btn.on { background: color-mix(in srgb, var(--c) 28%, transparent); color: #fff; box-shadow: inset 3px 0 0 var(--c); }
  .rail-btn.here:not(.on)::after { content: ''; position: absolute; right: 6px; bottom: 6px; width: 6px; height: 6px; border-radius: 50%; background: var(--c); }
  .rail-count { position: absolute; top: 1px; right: 1px; min-width: 16px; padding: 0 4px; border-radius: 8px; background: #f0a23a; color: #412402; font-size: .68rem; font-weight: 700; line-height: 16px; text-align: center; }
  #admin-nav { flex: 1; min-width: 0; }
  .panel-title { margin: 2px 8px 6px; color: var(--c, #9fc2e0); font-size: .72rem; font-weight: 800; letter-spacing: .08em; text-transform: uppercase; }
  .quick-box { margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid #ffffff1f; }
  .sub { margin: 10px 8px 2px; color: #8fa8bf; font-size: .66rem; font-weight: 700; letter-spacing: .09em; text-transform: uppercase; }
  .row { display: flex; align-items: center; }
  .row a { display: flex; flex: 1; align-items: center; gap: 8px; min-width: 0; min-height: 36px; padding: .35rem .6rem; border-radius: 8px; color: #c9d9e8; text-decoration: none; }
  .row a:hover { background: #ffffff12; color: #fff; }
  .row a[aria-current=page] { background: color-mix(in srgb, var(--c) 26%, transparent); color: #fff; font-weight: 700; }
  .led { display: inline-block; width: 9px; height: 9px; margin-left: auto; border-radius: 50%; background: #708391; flex: 0 0 9px; }
  .led[data-tone=green] { background: #4be0a0; box-shadow: 0 0 8px #4be0a099; }
  .led[data-tone=amber] { background: #f0a23a; box-shadow: 0 0 8px #f0a23a99; }
  .led[data-tone=red] { background: #f0646d; box-shadow: 0 0 8px #f0646d99; }
  .bar-count { margin-left: auto; margin-right: 4px; }
  .count { margin-left: auto; min-width: 20px; padding: 0 6px; border-radius: 10px; background: #f0a23a; color: #412402; font-size: .78rem; font-weight: 700; text-align: center; }
  .side-foot { display: grid; gap: 10px; padding-top: 12px; border-top: 1px solid #ffffff1f; }
  .node { display: flex; align-items: center; gap: 8px; margin: 0; padding-inline: .5rem; font-size: .88rem; color: #9fc2e0; }
  .node .led { margin-left: 0; }
  .drawer .secondary { background: #ffffff14; color: #ffffff; border: 1px solid #ffffff2e; box-shadow: none; }
  .drawer .secondary:hover { background: #ffffff24; }
  .sidebar [role=alert] { color: #ffb4b8; }
  .menu-bar, .drawer-backdrop { display: none; }
  .drawer-host, .drawer { display: contents; }
  @media (max-width: 800px) {
    .workspace { grid-template-columns: minmax(0, 1fr); gap: 10px; }
    .sidebar { position: sticky; top: 0; z-index: 30; min-height: 0; max-height: none; overflow: visible; padding: 6px; }
    .menu-bar { display: flex; align-items: center; gap: 12px; width: 100%; min-height: 52px; margin: 0; padding: 6px 10px; border: 0; border-radius: 10px; background: #ffffff12; box-shadow: none; color: #fff; font: inherit; text-align: left; cursor: pointer; }
    .menu-bar:hover:not(:disabled) { background: #ffffff1e; transform: none; filter: none; }
    .burger { display: grid; gap: 4px; width: 22px; }
    .burger i { display: block; height: 2px; border-radius: 2px; background: #fff; transition: transform .15s, opacity .15s; }
    .menu-open .burger i:nth-child(1) { transform: translateY(6px) rotate(45deg); }
    .menu-open .burger i:nth-child(2) { opacity: 0; }
    .menu-open .burger i:nth-child(3) { transform: translateY(-6px) rotate(-45deg); }
    .menu-now { display: grid; flex: 1; min-width: 0; line-height: 1.2; }
    .menu-now small { color: var(--c, #9fc2e0); font-size: .68rem; font-weight: 800; letter-spacing: .08em; text-transform: uppercase; }
    .menu-now strong { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 1rem; }
    /* Menu laterale a scomparsa: la barra resta sottile e il contenuto (la panoramica) si vede subito. */
    .drawer { position: fixed; top: 0; bottom: 0; left: 0; z-index: 201; display: flex; flex-direction: column; width: min(86vw, 340px); padding: 16px 12px; overflow-y: auto; overscroll-behavior: contain; background: #0f2438; box-shadow: 8px 0 28px #0b1a2a80; transform: translateX(-105%); visibility: hidden; transition: transform .2s ease, visibility 0s linear .2s; }
    .drawer.open { transform: none; visibility: visible; transition: transform .2s ease; }
    .drawer-backdrop.open { display: block; position: fixed; inset: 0; z-index: 200; width: 100%; min-height: 0; margin: 0; padding: 0; border: 0; border-radius: 0; background: #0b1a2a99; box-shadow: none; }
  }
  h2 { margin: 0 0 12px; font-size: 1.15rem; }
  label { display: grid; max-width: 330px; gap: 5px; font-weight: 600; }
  input { border: 1px solid #aab8c5; border-radius: 4px; min-height: 44px; padding: 8px; font: inherit; }
  button { margin-top: 14px; }
  :is(button, input):focus-visible { outline: 2px solid #214e80; outline-offset: 3px; }
  .recovery-codes { padding-left: 20px; }
  code { overflow-wrap: anywhere; }
  summary { cursor: pointer; color: #214e80; }
  [role=alert] { color: #9b2424; }
</style>
