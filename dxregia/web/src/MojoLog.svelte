<script lang="ts">
  import { onMount } from 'svelte'
  import { lang } from './i18n.svelte'

  type Event = { At: number; Kind: string; Message: string; Call?: string; Host?: string; Session?: string; Direction?: string; Country?: string }
  let events = $state<Event[]>([])
  let category = $state('')
  let busy = $state(false)
  let error = $state('')
  let query = $state('')
  let anonymous = $state(false)
  let visible = $derived(category ? events.filter(event => event.Kind === category) : events)
  const date = new Intl.DateTimeFormat('it-IT', { dateStyle: 'short', timeStyle: 'medium', timeZone: 'UTC' })
  const countryNames = $derived(new Intl.DisplayNames([lang()], { type: 'region' }))

  async function refresh() {
    if (busy) return
    busy = true
    error = ''
    try {
      const params = new URLSearchParams({ q: query, anonymous: String(anonymous) })
      const response = await fetch('/api/mojo-log?' + params, { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error()
      events = await response.json()
    } catch {
      error = 'Impossibile leggere il log DXSpider.'
    } finally {
      busy = false
    }
  }

  onMount(() => {
    void refresh()
    const timer = setInterval(refresh, 5000)
    return () => clearInterval(timer)
  })
</script>

<section class="glass-panel" aria-labelledby="mojo-log-heading">
  <div class="heading">
    <h1 id="mojo-log-heading">Log DXSpider</h1>
    <label>Categoria
      <select bind:value={category}><option value="">Tutte</option><option>Collegamenti</option><option>Routing</option><option>Accessi</option><option>Avvio</option></select>
    </label>
    <button class="secondary" onclick={refresh} disabled={busy}>{busy ? 'Aggiornamento…' : 'Aggiorna'}</button>
  </div>
  <form class="heading" onsubmit={event => { event.preventDefault(); void refresh() }}>
    <label>Nominativo, IP o sessione <input type="search" bind:value={query} placeholder="DA0BCC-7" /></label>
    <button class="secondary" disabled={busy}>Cerca</button>
    <label><input type="checkbox" bind:checked={anonymous} onchange={() => queueMicrotask(refresh)} /> Mostra accessi in ingresso senza nominativo</label>
  </form>
  {#if error}
    <p role="alert">{error}</p>
  {:else if visible.length}
    <ul class="cards" aria-label="Eventi">
      {#each visible as event}
        <li class="ev" data-kind={event.Kind}>
          <div class="top">
            <time>{event.At ? date.format(new Date(event.At * 1000)) : '—'}</time>
            <span class="kind">{event.Kind}</span>
            {#if event.Direction}<span class="dir">{event.Direction}</span>{/if}
          </div>
          <p class="msg">
            {#if event.Call}<b class="callsign">{event.Call}{#if event.Country && /^[A-Z]{2}$/.test(event.Country)}<img src={'/flags/' + event.Country.toLowerCase() + '.svg'} width="18" height="13" alt={countryNames.of(event.Country) || event.Country} />{/if}</b> {/if}{event.Message}
          </p>
          {#if event.Host || event.Session}<p class="meta">{[event.Host, event.Session].filter(Boolean).join(' · ')}</p>{/if}
        </li>
      {/each}
    </ul>
    <div class="table-wrap">
      <table>
        <thead><tr><th scope="col">Data e ora UTC</th><th scope="col">Categoria</th><th scope="col">Nominativo</th><th scope="col">IP o host</th><th scope="col">Direzione</th><th scope="col">Sessione</th><th scope="col">Evento</th></tr></thead>
        <tbody>{#each visible as event}<tr><td>{event.At ? date.format(new Date(event.At * 1000)) : '—'}</td><td>{event.Kind}</td><td><span class="callsign">{event.Call || '—'}{#if event.Call && event.Country && /^[A-Z]{2}$/.test(event.Country)}<img src={'/flags/' + event.Country.toLowerCase() + '.svg'} width="22" height="16" alt={countryNames.of(event.Country) || event.Country} title={countryNames.of(event.Country)} />{/if}</span></td><td>{event.Host || '—'}</td><td>{event.Direction || '—'}</td><td>{event.Session || '—'}</td><td>{event.Message}</td></tr>{/each}</tbody>
      </table>
    </div>
    {#if visible.some(event => event.Call && event.Country)}<p class="geo-credit"><a href="https://db-ip.com/" target="_blank" rel="noreferrer">IP Geolocation by DB-IP</a></p>{/if}
  {:else if !busy}
    <p>Nessun evento corrisponde ai filtri.</p>
  {/if}
</section>

<style>
  .heading { display: flex; align-items: center; flex-wrap: wrap; gap: .8rem; margin-bottom: 14px; }
  h1 { margin: 0 auto 0 0; font-size: 1.6rem; }
  label { display: flex; align-items: center; gap: .5rem; }
  select, input[type="search"] { min-height: 40px; border: 1px solid #a3bccc; border-radius: 7px; background: #fff; font: inherit; padding: .3rem .5rem; }
  .table-wrap { overflow: auto; }
  table { width: 100%; border-collapse: collapse; text-align: left; }
  th, td { padding: .5rem .6rem; border-bottom: 1px solid #c5d7e2; }
  th { background: #edf6fa; }
  td:first-child { white-space: nowrap; }
  .callsign { display: inline-flex; align-items: center; gap: .45rem; white-space: nowrap; }
  .cards { display: none; margin: 0; padding: 0; list-style: none; }
  .ev { padding: 6px 4px; border-bottom: 1px solid #c5d7e2; border-left: 3px solid #9db8cc; padding-left: 8px; }
  .ev[data-kind=Collegamenti] { border-left-color: #2f7fb8; } .ev[data-kind=Routing] { border-left-color: #35a8a8; } .ev[data-kind=Accessi] { border-left-color: #2fa36b; } .ev[data-kind=Avvio] { border-left-color: #c28a1d; }
  .top { display: flex; align-items: baseline; gap: 8px; font-size: .74rem; color: #456074; }
  .top time { font-variant-numeric: tabular-nums; }
  .kind { padding: 0 7px; border-radius: 999px; background: #e1edf5; color: #143a60; font-weight: 700; }
  .dir { margin-left: auto; font-weight: 600; }
  .msg { margin: 2px 0 0; font-size: .88rem; line-height: 1.3; overflow-wrap: anywhere; display: -webkit-box; -webkit-line-clamp: 3; line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }
  .msg .callsign { display: inline-flex; vertical-align: middle; }
  .meta { margin: 1px 0 0; font-size: .72rem; color: #5b6e80; overflow-wrap: anywhere; }
  @media (max-width: 760px) {
    h1 { font-size: 1.25rem; }
    .heading { gap: .5rem; }
    .heading label { flex: 1 1 100%; flex-wrap: wrap; }
    .heading input[type=search], .heading select { flex: 1; min-width: 0; }
    .table-wrap { display: none; }
    .cards { display: block; }
  }
  .geo-credit { margin-bottom: 0; font-size: .82rem; }
</style>
