<script lang="ts">
  import ConfirmDialog from './ConfirmDialog.svelte'
  let confirmer: ConfirmDialog
  import { tr } from './adminI18n'
  import { onMount } from 'svelte'
  export type ContactRequest = {
    ID: string; Kind: string; Call: string; Name: string; Contact: string; Email: string;
    Host: string; Port: number; Message: string; MailStatus: string; ReceivedAt: string; Country?: string; Lang?: string; Auto?: boolean; Handled?: boolean; Software?: string; Direction?: string
  }
  type Partner = { Call: string; Connection?: string }

  let { onDraft }: { onDraft: (request: ContactRequest) => void } = $props()
  let requests = $state<ContactRequest[]>()
  let failed = $state(false)
  let partners = $state<Partner[]>([])
  let filter = $state<'all' | 'open' | 'done'>('all')
  // Evasa = segnata dal sysop, oppure c'è già la scheda del partner con lo stesso nominativo.
  function statusOf(request: ContactRequest): { done: boolean; text: string } {
    if (request.Handled) return { done: true, text: 'Evasa' }
    if (request.Kind === 'partner') {
      const found = partners.find(item => item.Call.toUpperCase() === request.Call.toUpperCase())
      if (found) return { done: true, text: found.Connection === 'Collegato' ? 'Evasa · partner collegato' : 'Evasa · partner configurato' }
      if (request.Auto) return { done: false, text: 'In configurazione automatica' }
    }
    return { done: false, text: 'Da evadere' }
  }
  const counts = $derived({ open: (requests ?? []).filter(item => !statusOf(item).done).length, done: (requests ?? []).filter(item => statusOf(item).done).length })
  const shown = $derived((requests ?? []).filter(item => filter === 'all' || (filter === 'done') === statusOf(item).done))
  async function mark(request: ContactRequest, handled: boolean) {
    try {
      const response = await fetch('/api/contact-requests/' + encodeURIComponent(request.ID) + '/handled', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ Handled: handled }),
      })
      if (!response.ok) { autoError = (await response.text()).trim(); return }
      requests = (requests ?? []).map(item => item.ID === request.ID ? { ...item, Handled: handled } : item)
    } catch { autoError = 'Impossibile salvare lo stato.' }
  }
  let markingAll = $state(false)
  // Le richieste arrivate prima dello stato «evasa» risultano tutte da evadere: un tocco le chiude.
  async function markAll() {
    if (markingAll) return
    markingAll = true
    try {
      for (const request of (requests ?? []).filter(item => !statusOf(item).done)) await mark(request, true)
    } finally { markingAll = false }
  }
  async function loadPartners() {
    try {
      const response = await fetch('/api/partners', { cache: 'no-store' })
      if (response.ok) { const rows = await response.json(); if (Array.isArray(rows)) partners = rows }
    } catch { /* senza elenco partner resta lo stato segnato a mano */ }
  }
  const date = new Intl.DateTimeFormat('it-IT', { dateStyle: 'short', timeStyle: 'short' })
  const languageNames: Record<string, string> = { it: 'Italiano', en: 'English', es: 'Español', de: 'Deutsch', fr: 'Français', pt: 'Português' }
  function country(code?: string) {
    if (!code) return 'non indicato'
    try { return new Intl.DisplayNames(['it'], { type: 'region' }).of(code) ?? code } catch { return code }
  }

  let auto = $state<{ Enabled: boolean; DailyLimit: number }>()
  let autoError = $state('')

  async function loadAuto() {
    try {
      const response = await fetch('/api/auto-partner', { cache: 'no-store' })
      if (response.ok) auto = await response.json()
    } catch { /* l'interruttore resta nascosto */ }
  }

  async function saveAuto(enabled: boolean) {
    if (!auto) return
    autoError = ''
    try {
      const response = await fetch('/api/auto-partner', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Enabled: enabled, DailyLimit: auto.DailyLimit }),
      })
      if (!response.ok) { autoError = (await response.text()).trim(); return }
      auto = await response.json()
    } catch { autoError = 'Impossibile salvare l’impostazione.' }
  }

  async function remove(request: ContactRequest) {
    if (!await confirmer.ask(tr('Elimina richiesta'), tr('Eliminare la richiesta di {}? Non si può annullare. Un partner già configurato resta in Nodi partner.', request.Call), tr('Elimina richiesta'), true)) return
    try {
      const response = await fetch('/api/contact-requests/' + encodeURIComponent(request.ID), { method: 'DELETE' })
      if (!response.ok) { autoError = (await response.text()).trim(); return }
      requests = (requests ?? []).filter(item => item.ID !== request.ID)
    } catch { autoError = 'Impossibile eliminare la richiesta.' }
  }

  async function refresh() {
    try {
      const response = await fetch('/api/contact-requests', { cache: 'no-store' })
      if (!response.ok) throw new Error()
      const rows: ContactRequest[] | null = await response.json()
      requests = (rows ?? []).reverse()
      failed = false
    } catch {
      failed = true
    }
  }
  onMount(() => {
    void refresh(); void loadAuto(); void loadPartners()
    // Le richieste nuove compaiono da sole, senza premere «Aggiorna» né ricaricare la pagina.
    const timer = setInterval(() => { if (!document.hidden && !markingAll) { void refresh(); void loadPartners() } }, 15000)
    const visible = () => { if (!document.hidden) void refresh() }
    document.addEventListener('visibilitychange', visible)
    return () => { clearInterval(timer); document.removeEventListener('visibilitychange', visible) }
  })
</script>

<section class="glass-panel" aria-labelledby="requests-title">
  <div class="heading"><h2 id="requests-title">Richieste dal portale</h2><button type="button" onclick={refresh}>Aggiorna</button></div>
  {#if auto}
    <div class="auto">
      <label class="switch"><input type="checkbox" checked={auto.Enabled} onchange={event => saveAuto(event.currentTarget.checked)} />
        <span>Configura da solo i nodi che chiedono il collegamento</span></label>
      <p class="hint">{auto.Enabled
        ? 'La richiesta crea la scheda del partner, abilita l’accesso in ingresso e gli manda le istruzioni via email, nella sua lingua. Non tocca mai un nodo già registrato né un account già presente, e si ferma a ' + auto.DailyLimit + ' nodi al giorno: le altre richieste restano da approvare qui.'
        : 'Le richieste restano da approvare: usa «Prepara scheda partner» e poi abilita l’accesso dalla scheda.'}</p>
      {#if autoError}<p role="alert">{autoError}</p>{/if}
    </div>
  {/if}
  {#if failed}<p role="status">Richieste non disponibili.</p>
  {:else if requests?.length}
    <div class="tabs" role="group" aria-label="Filtro richieste">
      <button type="button" class:on={filter === 'all'} onclick={() => filter = 'all'}>Tutte ({requests.length})</button>
      <button type="button" class:on={filter === 'open'} onclick={() => filter = 'open'}>Da evadere ({counts.open})</button>
      <button type="button" class:on={filter === 'done'} onclick={() => filter = 'done'}>Evase ({counts.done})</button>
      {#if counts.open > 0}<button type="button" class="secondary" disabled={markingAll} onclick={markAll}>Segna tutte come evase</button>{/if}
    </div>
    {#each shown as request (request.ID)}
      {@const st = statusOf(request)}
      <details class:done={st.done}>
        <summary><span class="badge" class:ok={st.done}>{st.text}</span> {request.Call} · {request.Kind === 'partner' ? 'Peering' : 'Messaggio'} · {date.format(new Date(request.ReceivedAt))}</summary>
        <p>{request.Contact || 'Referente non indicato'} · <a href={'mailto:' + request.Email}>{request.Email}</a></p>
        {#if request.Auto}<p class="auto-tag">Richiesta accodata per la configurazione automatica. Controlla l’esito in Nodi partner e nello Storico email partner.</p>{/if}
        <p>Paese: {country(request.Country)} · Rispondi in: <strong>{languageNames[request.Lang ?? ''] ?? 'English'}</strong></p>
        {#if request.Kind === 'partner'}<p>{request.Name} · host {request.Host} · porta {request.Port}{#if request.Software} · programma <strong>{({ dxspider: 'DXSpider', cc: 'CC Cluster', ar: 'AR-Cluster', other: 'altro' } as Record<string, string>)[request.Software] ?? request.Software}</strong>{/if}</p>{#if request.Direction}<p><strong>Chi si collega a chi:</strong> {request.Direction}</p>{/if}{/if}
        {#if request.Message}<p class="message">{request.Message}</p>{/if}
        <p>Notifica email: {request.MailStatus}</p>
        <div class="row-actions">
          {#if request.Kind === 'partner'}
            <button type="button" onclick={() => onDraft(request)}>Prepara scheda partner</button>
          {/if}
          {#if request.Handled}
            <button class="secondary" type="button" onclick={() => mark(request, false)}>Segna da evadere</button>
          {:else if !st.done}
            <button type="button" onclick={() => mark(request, true)}>Segna come evasa</button>
          {/if}
          <button class="secondary" type="button" onclick={() => remove(request)}>Elimina richiesta</button>
        </div>
      </details>
    {/each}
  {:else if requests}<p>Nessuna richiesta ricevuta.</p>
  {:else}<p>Caricamento delle richieste…</p>{/if}
</section>

<ConfirmDialog bind:this={confirmer} />

<style>
  .auto { margin: 10px 0 14px; padding: 10px 14px; border: 1px solid #cdd9e4; border-radius: 8px; background: #ffffffb8; }
  .switch { display: flex; align-items: center; gap: 10px; font-weight: 650; }
  .switch input { width: 18px; height: 18px; min-height: auto; accent-color: #167b50; }
  .hint { margin: 6px 0 0; color: #485b6d; font-size: .9rem; }
  .row-actions { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 8px; }
  .auto-tag { color: #167b50; font-weight: 650; }
  section { margin-top: 20px; padding: 16px; }
  .heading { display: flex; justify-content: space-between; align-items: center; gap: 8px; flex-wrap: wrap; }
  h2 { margin: 0; font-size: 1.15rem; }
  details { border-top: 1px solid #d7dfe7; padding: 8px 0; }
  summary { cursor: pointer; font-weight: 650; }
  .tabs { display: flex; flex-wrap: wrap; gap: 6px; margin: 10px 0 6px; }
  .tabs button { min-height: 34px; margin: 0; padding: 0 12px; font-size: .88rem; background: #e3ecf4; color: #143a60; border: 1px solid #b9ccdb; box-shadow: none; }
  .tabs button.on { background: #143a60; color: #fff; }
  .badge { display: inline-block; margin-right: 6px; padding: 1px 9px; border-radius: 999px; background: #fdf0e0; color: #8a4b00; font-size: .75rem; font-weight: 800; }
  .badge.ok { background: #e1f4ea; color: #167b50; }
  details.done > summary { color: #5b6e80; font-weight: 600; }
  .message { white-space: pre-wrap; overflow-wrap: anywhere; }

  :focus-visible { outline: 2px solid #214e80; outline-offset: 2px; }
</style>
