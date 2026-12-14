<script lang="ts">
  import { onMount } from 'svelte'
  import { dxccFlags, dxccFlagName } from './dxccFlags'
  import { lang } from './i18n.svelte'

  type Row = {
    Call: string; Name: string; DXCC?: number; Direction: string; Up: boolean; Known: boolean; Since: number
    Uptime7: number; Uptime30: number; Drops7: number; Drops30: number; Longest30: number; LastDrop: number; Observed30: number
  }
  let rows = $state<Row[]>([])
  let now = $state(0)
  let error = $state('')
  let loaded = $state(false)

  const regionNames = $derived(new Intl.DisplayNames([lang()], { type: 'region' }))
  const date = new Intl.DateTimeFormat('it-IT', { dateStyle: 'short', timeStyle: 'short' })

  async function load() {
    try {
      const response = await fetch('/api/partner-health', { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error()
      const data: { Now: number; Partners: Row[] } = await response.json()
      rows = data.Partners
      now = data.Now
      error = ''
    } catch {
      error = 'Impossibile leggere la salute dei partner.'
    } finally {
      loaded = true
    }
  }

  onMount(() => {
    void load()
    const timer = setInterval(load, 30000)
    return () => clearInterval(timer)
  })

  const percent = (value: number) => value < 0 ? '—' : (value >= 99.95 ? '100' : value.toFixed(1)) + '%'
  const tone = (value: number) => value < 0 ? 'neutral' : value >= 99 ? 'green' : value >= 95 ? 'amber' : 'red'
  function duration(seconds: number) {
    if (seconds <= 0) return '—'
    const days = Math.floor(seconds / 86400), hours = Math.floor(seconds % 86400 / 3600), minutes = Math.floor(seconds % 3600 / 60)
    if (days) return days + ' d ' + hours + ' h'
    if (hours) return hours + ' h ' + minutes + ' min'
    return Math.max(1, minutes) + ' min'
  }
  const observedDays = $derived(rows.reduce((most, row) => Math.max(most, row.Observed30), 0) / 86400)
</script>

<section class="glass-panel" aria-labelledby="health-title">
  <h2 id="health-title">Salute dei partner</h2>
  <p class="hint">Per ogni nodo partner: quanto tempo è stato collegato, quante volte è caduto e qual è stata l’interruzione più lunga. Si conta solo il tempo in cui DXRegia era acceso e controllava.</p>
  {#if error}<p class="feedback bad" role="alert">{error}</p>{/if}
  {#if loaded && !rows.length && !error}
    <p>Nessun nodo partner registrato.</p>
  {:else if rows.length}
    {#if observedDays < 30}
      <p class="muted">Dati raccolti da {observedDays < 1 ? 'meno di un giorno' : Math.floor(observedDays) + (Math.floor(observedDays) === 1 ? ' giorno' : ' giorni')}: le percentuali diventano affidabili col passare del tempo.</p>
    {/if}
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th scope="col">Indicativo</th><th scope="col">Paese</th><th scope="col">Stato</th>
            <th scope="col">Collegato 7 giorni</th><th scope="col">Collegato 30 giorni</th>
            <th scope="col">Cadute 7 giorni</th><th scope="col">Cadute 30 giorni</th>
            <th scope="col">Interruzione più lunga (30 giorni)</th><th scope="col">Ultima caduta</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as row (row.Call)}
            {@const flag = dxccFlags[row.DXCC ?? 0]}
            <tr>
              <th scope="row">{row.Call}{#if row.Name && row.Name !== row.Call} <span class="muted">{row.Name}</span>{/if}</th>
              <td><span class="country">
                {#if flag}<img src={'/flags/' + flag + '.svg'} alt="" width="22" height="16" loading="lazy" />{/if}
                <span>{flag ? dxccFlagName(flag, regionNames, row.DXCC) : '—'}</span>
              </span></td>
              <td>
                <span class="state">
                  <span class="led" data-tone={!row.Known ? 'neutral' : row.Up ? 'green' : 'red'} aria-hidden="true"></span>
                  {#if !row.Known}Sconosciuto{:else if row.Up}Collegato da {duration(now - row.Since)}{:else}Scollegato da {duration(now - row.Since)}{/if}
                </span>
              </td>
              <td><span class="pct" data-tone={tone(row.Uptime7)}>{percent(row.Uptime7)}</span></td>
              <td><span class="pct" data-tone={tone(row.Uptime30)}>{percent(row.Uptime30)}</span></td>
              <td>{row.Drops7}</td>
              <td>{row.Drops30}</td>
              <td>{duration(row.Longest30)}</td>
              <td>{row.LastDrop ? date.format(new Date(row.LastDrop * 1000)) : '—'}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="muted">Ordinati dal meno affidabile: in cima i nodi con meno tempo collegato negli ultimi 30 giorni.</p>
  {/if}
</section>

<style>
  .table-wrap { overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; text-align: left; }
  th, td { padding: .55rem .7rem; border-bottom: 1px solid #c5d7e2; }
  thead th { background: #edf6fa; }
  tbody th { white-space: nowrap; }
  .muted { color: #566b7c; font-weight: 400; }
  .country, .state { display: inline-flex; align-items: center; gap: .45rem; white-space: nowrap; }
  .led { width: 11px; height: 11px; border-radius: 50%; background: #8a98a6; flex: none; }
  .led[data-tone='green'] { background: #1f8a4c; }
  .led[data-tone='red'] { background: #b3261e; }
  .pct { font-weight: 700; }
  .pct[data-tone='green'] { color: #17703c; }
  .pct[data-tone='amber'] { color: #9a5b00; }
  .pct[data-tone='red'] { color: #a3231b; }
  .feedback { margin: 10px 0; padding: 12px 16px; border-radius: 10px; font-weight: 700; }
  .feedback.bad { background: #fde3e1; color: #7f1d1a; }
</style>
