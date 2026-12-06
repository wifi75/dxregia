<script lang="ts">
  import { onMount } from 'svelte'
  import { dxccFlags, dxccFlagName } from './dxccFlags'
  import { lang } from './i18n.svelte'
  import Countries from './Countries.svelte'

  type Status = { address: string; state: 'ready' | 'unexpected' | 'unreachable'; checkedAt: string }
  type Channel = { Call: string; Kind: string; State: string; Since: number; Outbound?: boolean; DXCC?: number; SpotAt?: number }
  type LogEvent = { At: number; Kind: string; Message: string; Call?: string }
  type Snapshot = { At: number; Channels: Channel[] | null }
  type NodeHealth = {
    MemoryFreeBytes: number; MemoryTotalBytes: number; MemoryAvailable: boolean

    LogBytes: number; FreeBytes: number; TotalBytes: number; GrowthBytes: number
    GrowthIntervalSeconds: number; DiskAvailable: boolean; LogsAvailable: boolean
    DXRegiaPID: number; DXSpiderPID: number; LatestSpotAt: number; RetentionDays: number
    ServiceStartedAt: number; EngineStartedAt: number; EngineRestarts: number
  }
  type Tone = 'green' | 'amber' | 'red' | 'neutral'

  let { status, failed, refresh }: { status?: Status; failed: boolean; refresh: () => void } = $props()

  let snapshot = $state<Snapshot>()
  let directory = $state<Record<string, { Name: string; Locked?: boolean; DXCC?: number }>>({})
  let now = $state(Date.now())
  let loading = false
  let again = false
  let liveState = $state<'live' | 'reconnecting' | 'polling'>('polling')
  let updatedAt = $state<number>()
  let publicTelnet = $state('')
  let nodeHealth = $state<NodeHealth>()
  let presenceDelay = $state<number>()
  let events = $state<LogEvent[]>([])
  type RecordEntry = { Count: number; At: number }
  let records = $state<{ Telnet: RecordEntry; Web: RecordEntry }>()
  const recordDate = new Intl.DateTimeFormat('it-IT', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })
  async function loadRecords() {
    try {
      const response = await fetch('/api/records', { cache: 'no-store', signal: AbortSignal.timeout(5000) })
      if (response.ok) records = await response.json()
    } catch { /* la scheda resta com'è */ }
  }
  const number = new Intl.NumberFormat('it-IT', { maximumFractionDigits: 1 })
  function size(bytes: number) {
    const unit = Math.abs(bytes) >= 1024 ** 3 ? 3 : Math.abs(bytes) >= 1024 ** 2 ? 2 : Math.abs(bytes) >= 1024 ? 1 : 0
    return number.format(bytes / 1024 ** unit) + ' ' + ['B', 'KiB', 'MiB', 'GiB'][unit]
  }
  const uptime = (at: number, current: number) => {
    if (!(at > 0) || at > current / 1000) return ''
    const minutes = Math.floor((current / 1000 - at) / 60)
    const days = Math.floor(minutes / 1440), hours = Math.floor(minutes % 1440 / 60)
    return days ? days + ' g ' + hours + ' h' : hours ? hours + ' h ' + minutes % 60 + ' min' : minutes + ' min'
  }
  const since = (at: number, current: number) => at > 0 && at <= current / 1000
    ? Math.floor(current / 1000 - at) + ' s' : '—'
  async function loadHealth() {
    try {
      const response = await fetch('/api/node-health', { cache: 'no-store', signal: AbortSignal.timeout(5000) })
      nodeHealth = response.ok ? await response.json() : undefined
    } catch { nodeHealth = undefined }
  }

  const time = new Intl.DateTimeFormat('it-IT', { timeStyle: 'medium' })
  const shortTime = new Intl.DateTimeFormat('it-IT', { hour: '2-digit', minute: '2-digit' })
  async function loadEvents() {
    try {
      const response = await fetch('/api/mojo-log?anonymous=false', { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      events = response.ok ? (await response.json() as LogEvent[]).filter(event => event.At > 0 && (event.Kind === 'Avvio' || event.Kind === 'Collegamenti')).slice(0, 4) : []
    } catch { /* la scheda resta com'è */ }
  }

  let fresh = $derived(Boolean(snapshot?.At) && now / 1000 - (snapshot?.At ?? 0) < 20)
  let channels = $derived(fresh ? snapshot?.Channels ?? [] : [])
  let nodes = $derived(channels.filter(channel => channel.Kind === 'node'))
  let sessions = $derived(channels.filter(channel => channel.Kind === 'telnet' || channel.Kind === 'web')
    // I più recenti per primi: chi è collegato da più tempo scivola in coda.
    .sort((a, b) => (b.Since || 0) - (a.Since || 0) || a.Call.localeCompare(b.Call) || a.Kind.localeCompare(b.Kind)))
  // Un nominativo appena collegato lampeggia per qualche secondo.
  const freshSeconds = 12
  const isFresh = (session: Channel) => session.Since > 0 && now / 1000 - session.Since < freshSeconds
  let sessionsWidth = $state(0)
  let sessionPage = $state(1)
  const sessionColumns = $derived(Math.min(10, Math.max(1, Math.floor((sessionsWidth - 24 + 4) / (113 + 4)))))
  const pageSize = $derived(sessionColumns * 8)
  const pageCount = $derived(Math.max(1, Math.ceil(sessions.length / pageSize)))
  const currentPage = $derived(Math.min(sessionPage, pageCount))
  const visibleSessions = $derived(sessions.slice((currentPage - 1) * pageSize, currentPage * pageSize))
  const regionNames = $derived(new Intl.DisplayNames([lang()], { type: 'region' }))
  $effect(() => { if (fresh && sessionPage > pageCount) sessionPage = pageCount })
  let partnerCalls = $derived(Object.keys(directory).sort())
  const activeNodeCalls = $derived(new Set(nodes
    .filter(node => node.State === 'normal' && !directory[node.Call]?.Locked)
    .map(node => node.Call)))
  // Collegati in uscita, collegati in ingresso, non collegati: sempre in questo ordine, ciascun gruppo in ordine alfabetico.
  const partnerKind = (call: string) => {
    if (!activeNodeCalls.has(call)) return 2
    return nodes.find(item => item.Call === call)?.Outbound ? 0 : 1
  }
  const partnerRows = $derived([...new Set([...partnerCalls, ...nodes.map(node => node.Call)])]
    .sort((a, b) => partnerKind(a) - partnerKind(b) || a.localeCompare(b)))
  let partnerPage = $state(1)
  const partnersPerPage = 18
  const partnerPageCount = $derived(Math.max(1, Math.ceil(partnerRows.length / partnersPerPage)))
  const currentPartnerPage = $derived(Math.min(partnerPage, partnerPageCount))
  const visiblePartners = $derived(partnerRows.slice((currentPartnerPage - 1) * partnersPerPage, currentPartnerPage * partnersPerPage))
  $effect(() => { if (fresh && partnerPage > partnerPageCount) partnerPage = partnerPageCount })
  const partnerTitles = ['Collegati in uscita (OUT)', 'Collegati in ingresso (IN)', 'Non collegati']
  const partnerGroups = $derived([0, 1, 2].map(kind => {
    const calls = visiblePartners.filter(call => partnerKind(call) === kind)
    const size = Math.ceil(calls.length / 3)
    return { key: kind, title: partnerTitles[kind], calls, columns: [0, 1, 2].map(i => calls.slice(i * size, (i + 1) * size)).filter(column => column.length) }
  }).filter(group => group.calls.length))
  // Nodo collegato da oltre 30 minuti dal quale non arriva nessuno spot (la spia verde non lo segnala).
  const silentMinutes = 30
  const silentPartners = $derived(nodes
    .filter(node => node.State === 'normal' && !directory[node.Call]?.Locked && now / 1000 - Math.max(node.SpotAt ?? 0, node.Since) > silentMinutes * 60)
    .map(node => node.Call).sort())
  const silentTile = $derived<{ tone: Tone; title: string; detail: string }>(
    !fresh ? { tone: 'neutral', title: 'Non disponibile', detail: 'Stato delle sessioni non disponibile.' }
      : !activeNodeCalls.size ? { tone: 'neutral', title: 'Nessun nodo collegato', detail: 'Niente da controllare.' }
      : silentPartners.length ? { tone: 'amber', title: silentPartners.length + (silentPartners.length === 1 ? ' nodo senza spot' : ' nodi senza spot'),
          detail: silentPartners.slice(0, 4).join(', ') + (silentPartners.length > 4 ? '…' : '') + ' · da oltre ' + silentMinutes + ' min' }
      : { tone: 'green', title: 'Tutti i nodi inviano spot', detail: 'Ultimi ' + silentMinutes + ' minuti.' })
  let lockedCalls = $derived(partnerCalls.filter(call => directory[call].Locked))
  let connected = $derived(partnerCalls.filter(call => activeNodeCalls.has(call)))
  let listener = $derived<{ tone: Tone; title: string; detail: string }>(
    failed ? { tone: 'red', title: 'Non verificabile', detail: 'Il pannello non risponde.' }
      : !status ? { tone: 'neutral', title: 'Verifica…', detail: 'Interrogazione in corso.' }
      : status.state === 'ready' ? { tone: 'green', title: 'Pronto', detail: status.address }
      : status.state === 'unexpected' ? { tone: 'amber', title: 'Prompt assente', detail: status.address }
      : { tone: 'red', title: 'Irraggiungibile', detail: status.address })
  let cluster = $derived<{ tone: Tone; title: string; detail: string }>(
    fresh ? { tone: 'green', title: 'Attivo', detail: 'Dati aggiornati ' + time.format(new Date((snapshot?.At ?? 0) * 1000)) }
      : { tone: 'red', title: 'Nessun dato', detail: 'DXSpider non invia dati recenti.' })
  let partnerTile = $derived<{ tone: Tone; title: string; detail: string }>(
    !partnerCalls.length ? { tone: 'neutral', title: 'Nessun partner', detail: 'Aggiungi un nodo dalla pagina Nodi partner.' }
      : connected.length === partnerCalls.length ? { tone: 'green', title: `${connected.length} su ${partnerCalls.length} collegati`, detail: 'Tutti i nodi sono attivi.' }
      : connected.length ? { tone: 'amber', title: `${connected.length} su ${partnerCalls.length} collegati`, detail: 'Alcuni nodi sono disconnessi.' }
      : { tone: 'red', title: `0 su ${partnerCalls.length} collegati`, detail: 'Nessun nodo partner è attivo.' })
  async function load() {
    if (loading) { again = true; return }
    loading = true
    try {
      const [presence, partners] = await Promise.all([
        fetch('/api/presence', { cache: 'no-store' }), fetch('/api/partners', { cache: 'no-store' }),
      ])
      snapshot = presence.ok ? await presence.json() : undefined
      const age = Date.now() / 1000 - (snapshot?.At ?? 0)
      presenceDelay = snapshot?.At && age >= 0 ? Math.round(age) : undefined
      if (partners.ok) directory = await partners.json()
    } catch {
      snapshot = undefined
      presenceDelay = undefined
    } finally {
      now = Date.now()
      updatedAt = now
      loading = false
      if (again) { again = false; void load() }
    }
  }

  onMount(() => {
    void load()
    void loadHealth()
    void loadEvents()
    void loadRecords()
    const healthTimer = setInterval(loadHealth, 15000)
    const eventsTimer = setInterval(() => { void loadEvents(); void loadRecords() }, 15000)
    void fetch('/api/node-settings', { cache: 'no-store' }).then(async response => {
      if (response.status !== 200) return
      const { advertisedHost, port } = await response.json()
      if (advertisedHost && port) {
        publicTelnet = `${advertisedHost.includes(':') ? `[${advertisedHost}]` : advertisedHost}:${port}`
      }
    }).catch(() => {})
    // Flusso live: il server avvisa appena arriva uno spot o cambia la presenza. Senza flusso si interroga ogni 5 secondi.
    let source: EventSource | undefined
    if (typeof EventSource !== 'undefined') {
      source = new EventSource('/api/live')
      source.onopen = () => { liveState = 'live' }
      source.addEventListener('tick', () => { liveState = 'live'; void load() })
      source.onerror = () => { liveState = source?.readyState === EventSource.CLOSED ? 'polling' : 'reconnecting' }
    }
    const timer = setInterval(() => { if (liveState !== 'live') void load() }, 5000)
    const safety = setInterval(load, 20000)
    const probe = setInterval(refresh, 30000)
    const clock = setInterval(() => { now = Date.now() }, 1000)
    return () => { source?.close(); clearInterval(timer); clearInterval(safety); clearInterval(probe); clearInterval(clock); clearInterval(healthTimer); clearInterval(eventsTimer) }
  })
</script>

<div class="heading">
  <h1>Stato del nodo</h1>
  <p class="live" data-state={liveState} role="status">
    <span class="pulse" aria-hidden="true"></span>
    <strong>{liveState === 'live' ? 'LIVE' : liveState === 'reconnecting' ? 'Riconnessione…' : 'Aggiornamento ogni 5 s'}</strong>
    {#if updatedAt}<span class="muted">· aggiornato {time.format(new Date(updatedAt))}</span>{/if}
  </p>
</div>

<section class="health" aria-label="Salute del nodo">
  {#each [
    { label: 'Listener Telnet', ...listener },
    { label: 'Cluster DXSpider', ...cluster },
    { label: 'Nodi partner', ...partnerTile },
  ] as tile (tile.label)}
    <article class="tile glass-panel" data-tone={tile.tone}>
      <p class="label"><span class="led" data-tone={tile.tone} aria-hidden="true"></span>{tile.label}</p>
      <p class="value">{tile.title}</p>
      {#if tile.label === 'Listener Telnet'}
        <p class="detail"><span>Indirizzo pubblico</span> · {publicTelnet || 'Non configurato'}</p>
        <p class="detail"><span>Controllo locale</span> · {tile.detail}</p>
      {:else}
        <p class="detail">{tile.detail}</p>
      {/if}
    </article>
  {/each}
  <article class="tile glass-panel" data-tone={silentTile.tone}>
    <p class="label"><span class="led" data-tone={silentTile.tone} aria-hidden="true"></span>Partner silenziosi</p>
    <p class="value">{silentTile.title}</p>
    <p class="detail">{silentTile.detail}</p>
  </article>
  <article class="tile glass-panel" data-tone="neutral">
    <p class="label"><span class="led" data-tone="neutral" aria-hidden="true"></span>Ultimi eventi</p>
    {#if events.length}
      <ul class="events">
        {#each events as event (event.At + event.Message + (event.Call ?? ''))}
          {@const text = (event.Call ? event.Call + ' · ' : '') + event.Message}
          <li title={text}><time>{shortTime.format(new Date(event.At * 1000))}</time> {text}</li>
        {/each}
      </ul>
    {:else}
      <p class="value">Nessun evento</p>
      <p class="detail">Collegamenti e riavvii recenti compaiono qui.</p>
    {/if}
  </article>
  <article class="tile glass-panel" data-tone="neutral">
    <p class="label"><span class="led" data-tone="neutral" aria-hidden="true"></span>Record collegati insieme</p>
    {#if records}
      <ul class="records">
        {#each [['Telnet', records.Telnet], ['Web', records.Web]] as [name, entry] (name)}
          {@const record = entry as RecordEntry}
          <li>
            <span class="record-count">{record.Count}</span>
            <span class="record-text"><strong>{name}</strong>{#if record.At > 0}<small>{recordDate.format(new Date(record.At * 1000))}</small>{:else}<small>nessun dato ancora</small>{/if}</span>
          </li>
        {/each}
      </ul>
    {:else}
      <p class="value">Non disponibile</p>
    {/if}
  </article>
</section>

<div class="columns">
  <article class="glass-panel box partners">
    <header class="box-head"><h2>Nodi partner</h2><span class="count">{partnerRows.length}</span></header>
    {#if lockedCalls.length}
      <div class="blocked" role="status">
        <strong>Account locali bloccati</strong> · {lockedCalls.join(', ')}
        <p>DXSpider può bloccare gli account dei nodi appresi dalla rete. Per preparare un collegamento in uscita, apri la scheda del nodo e verifica il blocco.</p>
        <a href="#partner">Apri Nodi partner</a>
      </div>
    {/if}
    {#if partnerRows.length}
      {#each partnerGroups as group (group.key)}
      <h3 class="partner-group">{group.title} <span>{group.calls.length}</span></h3>
      <div class="partner-tables">
        {#each group.columns as calls}
          <div class="partner-table">
            <table>
              <thead><tr><th scope="col">Nodo</th><th scope="col">Stato</th><th scope="col">Direzione</th></tr></thead>
              <tbody>
                {#each calls as call (call)}
                  {@const node = nodes.find(item => item.Call === call)}
                  {@const locked = directory[call]?.Locked}
                  {@const dxcc = node?.DXCC || directory[call]?.DXCC}
                  {@const flag = dxccFlags[dxcc ?? 0]}
                  {@const country = flag ? dxccFlagName(flag, regionNames, dxcc) : ''}
                  {@const tone = locked || !node ? 'red' : node.State === 'normal' ? 'green' : 'amber'}
                  <tr>
                    <td><span class="partner-node">
                      {#if flag}<img src={'/flags/' + flag + '.svg'} alt="" width="22" height="16" loading="lazy" />{/if}
                      <span class="partner-name"><strong title={directory[call]?.Name || undefined}>{call}</strong>{#if country}<small>· {country}</small>{/if}</span>
                    </span></td>
                    <td><span class="partner-state"><span class="led" data-tone={tone} role="img" aria-label={locked || !node || node.State !== 'normal' ? undefined : 'Attivo'} aria-hidden={locked || !node || node.State !== 'normal' ? 'true' : undefined} title={node?.State === 'normal' && !locked ? 'Attivo' : undefined}></span>{locked ? 'Nodo bloccato in DXSpider' : !node ? 'Disconnesso' : node.State === 'normal' ? '' : 'Sessione aperta'}
                      {#if !locked && node?.State === 'normal'}<small>· dalle {time.format(new Date(node.Since * 1000))}</small>{/if}</span></td>
                    <td>{#if node}<span class="tag" title={node.Outbound ? 'Collegamento in uscita' : 'Collegamento in ingresso'}>{node.Outbound ? 'OUT' : 'IN'}</span>{:else}<span class="tag-gap">—</span>{/if}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/each}
      </div>
      {/each}
      {@render pagination('Pagine dei nodi partner', currentPartnerPage, partnerPageCount, page => partnerPage = page)}
    {:else}
      <p class="muted">Nessun nodo partner registrato.</p>
    {/if}
  </article>
</div>

<article class="glass-panel box users" aria-labelledby="active-users-title" bind:clientWidth={sessionsWidth}>
  <header class="box-head"><h2 id="active-users-title">Radioamatori online</h2><span class="count">{fresh ? sessions.length : '—'}</span></header>
  {#if !fresh}
    <p class="muted">Stato delle sessioni non disponibile.</p>
  {:else if visibleSessions.length}
    <p class="sub session-legend">T · Telnet <span aria-hidden="true">/</span> W · Web</p>
    <ul class="session-grid" style:--session-columns={sessionColumns}>
      {#each visibleSessions as session, index (session.Call + ':' + session.Kind)}
        {@const flag = dxccFlags[session.DXCC ?? 0]}
        {@const country = flag ? dxccFlagName(flag, regionNames, session.DXCC) : ''}
        <li class:at-edge={(index + 1) % sessionColumns === 0} class:fresh={isFresh(session)}>
          <div class="session-call">
            {#if flag}
              <span class="session-flag"><img src={'/flags/' + flag + '.svg'} alt="" width="17" height="12" loading="lazy" /></span>
            {/if}
            <span class="session-text" title={country ? session.Call + ' · ' + country : session.Call}>
              <strong>{session.Call}</strong>
              {#if country}<small>{country}</small>{/if}
            </span>
          </div>
          <abbr class="tag" title={session.Kind === 'telnet' ? 'Telnet' : 'Web DXSpider'}>{session.Kind === 'telnet' ? 'T' : 'W'}</abbr>
        </li>
      {/each}
    </ul>
    {@render pagination('Pagine delle sessioni', currentPage, pageCount, page => sessionPage = page)}
  {:else}
    <p class="muted">Nessuna sessione Telnet o Web DXSpider attiva.</p>
  {/if}
</article>

<Countries />

{#snippet pagination(label: string, current: number, total: number, go: (page: number) => void)}
  {#if total > 1}
    <nav class="pagination" aria-label={label}>
      <button type="button" onclick={() => go(current - 1)} disabled={current === 1}>Precedente</button>
      <span aria-live="polite">{'Pagina ' + current + ' di ' + total}</span>
      <button type="button" onclick={() => go(current + 1)} disabled={current === total}>Successiva</button>
    </nav>
  {/if}
{/snippet}

<section class="server-resources" aria-label="Risorse del server">
  {#snippet resource(title: string, free: number, total: number, kind: 'disk' | 'memory')}
    {@const used = Math.max(0, total - free)}
    {@const usage = total > 0 ? Math.min(100, used / total * 100) : 0}
    <article class="glass-panel resource" data-kind={kind}>
      {#if total > 0}
        <div class="resource-pie" role="meter" aria-label={title} aria-valuemin={0} aria-valuemax={100}
          aria-valuenow={usage} aria-valuetext={number.format(usage) + '%'} style:--usage={usage + '%'}></div>
      {/if}
      <div class="resource-details">
        <h2>{title}{#if total > 0}<span class="resource-percent">{number.format(usage)}%</span>{/if}</h2>
        {#if total > 0}
          <p><strong>{size(used)} / {size(total)}</strong><span class="resource-free">{size(free)} <span>disponibili</span></span></p>
        {:else}
          <p>Misura non disponibile.</p>
        {/if}
      </div>
    </article>
  {/snippet}
  {@render resource('Disco · volume dati', nodeHealth?.FreeBytes ?? 0, nodeHealth?.DiskAvailable ? nodeHealth.TotalBytes : 0, 'disk')}
  {@render resource('Memoria RAM', nodeHealth?.MemoryFreeBytes ?? 0, nodeHealth?.MemoryAvailable ? nodeHealth.MemoryTotalBytes : 0, 'memory')}

  <article class="glass-panel diagnostics">
    <h2>Diagnostica del nodo</h2>
    <dl>
      <div><dt title="Ritardo aggiornamento sessioni">Ritardo sessioni</dt><dd>{fresh && presenceDelay !== undefined ? presenceDelay + ' s' : '—'}</dd></div>
      <div><dt>Ultimo spot</dt><dd>{since(nodeHealth?.LatestSpotAt ?? 0, now)}</dd></div>
      <div><dt>Log e storico email</dt><dd>
        {nodeHealth?.LogsAvailable ? size(nodeHealth.LogBytes) : '—'}
        {#if nodeHealth?.GrowthIntervalSeconds}
          <small>{nodeHealth.GrowthBytes > 0 ? '+' : ''}{size(nodeHealth.GrowthBytes)} in {nodeHealth.GrowthIntervalSeconds} s</small>
        {/if}
        {#if nodeHealth?.RetentionDays}<small>Conservazione eventi: {nodeHealth.RetentionDays} giorni</small>{/if}
      </dd></div>
      <div><dt>Processo DXRegia</dt><dd>{nodeHealth?.DXRegiaPID ? 'PID ' + nodeHealth.DXRegiaPID : '—'}
        {#if uptime(nodeHealth?.ServiceStartedAt ?? 0, now)}<small>Attivo da {uptime(nodeHealth?.ServiceStartedAt ?? 0, now)}</small>{/if}</dd></div>
      <div><dt>Processo DXSpider</dt><dd>{nodeHealth?.DXSpiderPID ? 'PID ' + nodeHealth.DXSpiderPID : fresh ? 'Dati attivi · PID non rilevato' : 'Non rilevato'}
        {#if uptime(nodeHealth?.EngineStartedAt ?? 0, now)}<small>Attivo da {uptime(nodeHealth?.EngineStartedAt ?? 0, now)}</small>{/if}
        {#if nodeHealth?.EngineRestarts}<small>Riavvii automatici: {nodeHealth.EngineRestarts}</small>{/if}</dd></div>
    </dl>
  </article>
</section>

<style>
  .server-resources { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 2.25fr); gap: 8px; margin-top: 10px; }
  .resource, .diagnostics { min-width: 0; padding: 8px 10px; }
  .resource { display: flex; align-items: center; gap: 9px; --resource-accent: #176ba5; --resource-free: #93cbed; }
  .resource[data-kind=memory] { --resource-accent: #096b49; --resource-free: #93dfb9; }
  .resource-pie { flex: 0 0 44px; aspect-ratio: 1; border-radius: 50%; background: conic-gradient(var(--resource-accent) var(--usage), var(--resource-free) 0); }
  :global(html[data-theme=dark]) .resource-pie { filter: invert(1) hue-rotate(180deg); }
  .resource h2, .diagnostics h2 { margin: 0 0 3px; font-size: .92rem; }
  .resource h2 { display: flex; align-items: baseline; flex-wrap: wrap; gap: 2px 7px; }
  .resource-percent { font-size: .84rem; font-variant-numeric: tabular-nums; }
  .resource p { display: flex; align-items: baseline; flex-wrap: wrap; gap: 2px 9px; margin: 0; font-size: .81rem; }
  .resource-free { color: #485b6d; }
  .diagnostics dl { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 4px 8px; margin: 4px 0 0; }
  .diagnostics dt { color: #485b6d; font-size: .75rem; line-height: 1.2; }
  .diagnostics dd { margin: 1px 0 0; font-size: .82rem; font-weight: 700; }
  .diagnostics small { display: block; font-size: .69rem; font-weight: 400; }
  @media (max-width: 980px) {
    .server-resources { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .diagnostics { grid-column: 1 / -1; }
  }
  @media (max-width: 620px) {
    .server-resources { grid-template-columns: 1fr; }
    .diagnostics dl { grid-template-columns: repeat(auto-fit, minmax(min(100%, 110px), 1fr)); }
  }

  .blocked { margin: 7px 0 0; padding: 6px 8px; border-inline-start: 3px solid #9d2027; font-size: .85rem; }
  .blocked strong { color: #9d2027; }
  .blocked p { margin: 2px 0; }
  .heading { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 16px; }
  h1 { margin: 0; font-size: 1.65rem; line-height: 1.2; }
  .health { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; margin-top: 6px; }
  @media (max-width: 900px) { .health { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
  @media (max-width: 560px) { .health { grid-template-columns: minmax(0, 1fr); } }
  .tile { padding: 8px 12px; border-left: 4px solid #708391; }
  .tile[data-tone=green] { border-left-color: #167b50; }
  .tile[data-tone=amber] { border-left-color: #ad6a10; }
  .tile[data-tone=red] { border-left-color: #b32731; }
  .tile p { margin: 0; }
  .label { display: flex; align-items: center; gap: 9px; color: #485b6d; font-size: .88rem; font-weight: 650; text-transform: uppercase; letter-spacing: .03em; }
  .tile .led { width: 8px; height: 8px; flex-basis: 8px; }
  .value { margin-top: 3px !important; font-size: 1.08rem; font-weight: 750; color: #143a60; line-height: 1.2; }
  .events { margin: 3px 0 0; padding: 0; list-style: none; color: #485b6d; font-size: .8rem; }
  .events li { overflow-wrap: anywhere; line-height: 1.4; }
  .events time { color: #2c4a60; font-weight: 650; font-variant-numeric: tabular-nums; }
  .records { margin: 3px 0 0; padding: 0; list-style: none; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  .records li { display: flex; align-items: center; gap: 10px; min-width: 0; }
  .record-count { font-size: 1.9rem; font-weight: 750; line-height: 1; color: #12384f; font-variant-numeric: tabular-nums; }
  .record-text { display: grid; min-width: 0; font-size: .85rem; }
  .record-text small { color: #506678; font-size: .72rem; overflow-wrap: anywhere; }
  .detail { margin-top: 2px !important; color: #485b6d; font-size: .81rem; overflow-wrap: anywhere; }
  .led { width: 13px; height: 13px; flex: 0 0 13px; border-radius: 50%; background: #708391; box-shadow: 0 0 0 4px #70839126; }
  .led[data-tone=green] { background: #1fa86b; box-shadow: 0 0 0 4px #1fa86b33, 0 0 10px #1fa86b88; }
  .led[data-tone=red] { background: #d0343f; box-shadow: 0 0 0 4px #d0343f33, 0 0 10px #d0343f88; }
  .led[data-tone=amber] { background: #e08a1a; box-shadow: 0 0 0 4px #e08a1a33, 0 0 10px #e08a1a88; }
  .box-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
  .box-head h2 { margin: 0; }
  .count { min-width: 1.8em; padding: 2px 10px; border-radius: 999px; background: #e3eef6; color: #143a60; font-weight: 800; text-align: center; font-variant-numeric: tabular-nums; }
  .partners { border-top: 3px solid #3a82c0; }
  .partner-tables { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 330px), 1fr)); gap: 0 14px; align-items: start; }
  .partner-table { margin-top: 7px; overflow-x: auto; }
  .partner-table + .partner-table { padding-left: 14px; border-left: 1px solid #b4cbd9; }
  @media (max-width: 1100px) { .partner-table + .partner-table { padding-left: 0; border-left: 0; } }
  .partner-node { display: inline-flex; align-items: center; gap: 8px; }
  .partner-node img { flex: none; object-fit: cover; border: 1px solid #17384c26; border-radius: 2px; }
  .partner-name { display: inline-flex; align-items: baseline; gap: .35rem; line-height: 1.15; white-space: nowrap; }
  .partner-name small { color: #506678; font-size: .76rem; white-space: nowrap; }
  .partner-table table { width: 100%; border-collapse: collapse; text-align: left; }
  .partner-table th, .partner-table td { padding: .2rem .4rem; border-bottom: 1px solid #cfdee7; }
  .partner-table th { color: #3f5c71; background: #e8f1f7; font-size: .8rem; }
  .partner-state { display: inline-flex; align-items: center; flex-wrap: wrap; gap: .2rem .45rem; }
  .partner-state small { color: #506678; white-space: nowrap; }
  .partner-state .led { width: 8px; height: 8px; flex-basis: 8px; }
  .partner-table .tag { white-space: nowrap; }
  .partner-group { display: flex; align-items: center; gap: 8px; margin: 12px 0 4px; font-size: .9rem; color: #143a60; }
  .partner-group span { padding: 0 8px; border-radius: 10px; background: #e1edf5; font-size: .78rem; }
  @media (max-width: 760px) { .partner-table thead { display: none; } }
  .partner-table th:last-child { padding-left: calc(.5rem + 8px); }
  .tag-gap { padding-inline-start: 8px; }
  .users { margin-top: 14px; border-top: 4px solid #2fa36b; container-type: inline-size; }
  .session-grid { display: grid; grid-template-columns: repeat(var(--session-columns), minmax(0, 1fr)); gap: 3px 4px; padding: 0; margin: 0; list-style: none; }
  .session-grid li { display: flex; align-items: center; gap: 4px; min-width: 0; min-height: 40px; padding: 3px 4px; border: 1px solid #b9d0df; border-radius: 5px; background: #f6fbfe; white-space: nowrap; }
  /* Appena collegato: un LED verde gira lungo il bordo della casella e lo sfondo lampeggia. */
  @property --spin { syntax: '<angle>'; initial-value: 0deg; inherits: false; }
  .session-grid li.fresh { position: relative; border-color: #1fa86b; animation: arrival-flash .9s ease-in-out infinite alternate; }
  .session-grid li.fresh::before {
    content: ''; position: absolute; inset: -3px; padding: 3px; border-radius: 8px; pointer-events: none;
    background: conic-gradient(from var(--spin), transparent 0 35%, #1fa86b 65%, #eafff4 100%);
    -webkit-mask: linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0); -webkit-mask-composite: xor;
    mask: linear-gradient(#000 0 0) content-box exclude, linear-gradient(#000 0 0);
    animation: arrival-spin 1.1s linear infinite;
  }
  @keyframes arrival-spin { to { --spin: 360deg; } }
  @keyframes arrival-flash { from { background: #f6fbfe; box-shadow: none; } to { background: #d4f5e5; box-shadow: 0 0 9px #1fa86b99; } }
  @media (prefers-reduced-motion: reduce) {
    .session-grid li.fresh { animation: none; background: #d4f5e5; box-shadow: 0 0 0 2px #1fa86b; }
    .session-grid li.fresh::before { display: none; }
  }
  .session-call { display: flex; align-items: center; gap: 4px; flex: 1; min-width: 0; }
  .session-text { display: grid; min-width: 0; line-height: 1.2; }
  .session-text strong, .session-text small { overflow: hidden; text-overflow: ellipsis; }
  .session-call strong { font-size: .875rem; }
  .session-text small { color: #506678; font-size: .72rem; }
  .session-flag { position: relative; flex: none; }
  .session-flag img { display: block; object-fit: cover; border: 1px solid #15263826; border-radius: 2px; }
  .session-grid .tag { padding: 0 3px; font-size: .75rem; text-decoration: none; }
  .session-legend { font-size: .78rem; margin: 2px 0 6px; }
  /* The global dark theme inverts these colors after compositing. */
  :global(html[data-theme=dark]) .users { color: #000; }
  :global(html[data-theme=dark]) .session-grid li { background: #e1edf4; border-color: #98b3c7; }
  :global(html[data-theme=dark]) .session-grid .tag { color: #000; background: #c7dfef; }
  :global(html[data-theme=dark]) .session-legend { color: #000; }
  @container (min-width: 1320px) {
    .session-grid li { min-height: 42px; padding-inline: 6px; }
    .session-call strong { font-size: .9375rem; }
    .session-text small { font-size: .75rem; }
    .session-flag img { width: 19px; height: 14px; }
  }
  .pagination { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; justify-content: end; margin-top: 7px; font-size: .8rem; }
  .pagination button { min-height: 28px; padding: 2px 8px; }

  .sub { margin: 4px 0 10px; color: #5b6e80; font-size: .88rem; }
  .columns { display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; margin-top: 10px; align-items: start; }
  .box { padding: 16px; }
  .partners, .users { padding: 10px 12px; }
  h2 { margin: 0 0 8px; font-size: 1.05rem; }
  h2:not(:first-child) { margin-top: 20px; }
  .muted { color: #485b6d; margin: 6px 0; }
  .rows { margin: 7px 0 0; padding: 0; list-style: none; max-height: 14rem; overflow-y: auto; }
  .rows li { display: flex; align-items: center; flex-wrap: wrap; gap: 3px 8px; padding: 4px 3px; border-top: 1px solid #d7dfe7; }
  .tag { padding: 1px 8px; border-radius: 10px; background: #e7f1fa; color: #214e80; font-size: .82rem; font-weight: 650; }
  .rows .state { margin-left: auto; color: #485b6d; font-size: .9rem; }
  .live { display: flex; align-items: center; gap: 8px; margin: 0; padding: 5px 12px; border-radius: 16px; background: #ffffffa6; border: 1px solid #cdd9e4; font-size: .9rem; }
  .live strong { letter-spacing: .06em; color: #167b50; }
  .live[data-state=reconnecting] strong { color: #b8650d; }
  .live[data-state=polling] strong { color: #485b6d; letter-spacing: 0; }
  .pulse { width: 10px; height: 10px; border-radius: 50%; background: #1fa86b; animation: beat 1.6s ease-out infinite; }
  .live[data-state=reconnecting] .pulse { background: #e08a1a; }
  .live[data-state=polling] .pulse { background: #708391; animation: none; }
  @keyframes beat { 0% { box-shadow: 0 0 0 0 #1fa86b88; } 70%, 100% { box-shadow: 0 0 0 9px #1fa86b00; } }
  @media (prefers-reduced-motion: reduce) { .pulse { animation: none; } }
</style>
