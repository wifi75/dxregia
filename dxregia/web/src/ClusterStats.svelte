<script lang="ts">
  import { onMount } from 'svelte'
  import { dxccFlags } from './dxccFlags'
  import { lang, t } from './i18n.svelte'
  import BarList from './BarList.svelte'
  import ColumnChart from './ColumnChart.svelte'

  type Item = { Name: string; Count: number; DXCC?: number }
  type Report = { Date: string; Period: number; Compare?: { Today: number; Yesterday: number; Average: number; Days: number }; Spots: {
    SpotterEntities: Item[] | null; BandDays: Record<string, number[]> | null
    Days: { Date: string; Spots: number }[] | null; Hours: number[] | null
    Total: number; UniqueDX: number; UniqueSpotters: number; UniqueEntities: number; UniqueModes: number
    BandHours: Record<string, Record<string, number[]>>; Bands: Item[] | null; Entities: Item[] | null; TopDX: Item[] | null; TopSpotters: Item[] | null
  } }
  const continents = ['all', 'AF', 'AN', 'AS', 'EU', 'NA', 'OC', 'SA']
  const bands = ['160m', '80m', '60m', '40m', '30m', '20m', '17m', '15m', '12m', '10m', '6m', '4m', '2m', '70cm', 'SHF']
  const palette = ['#aa4933', '#ac631c', '#926d10', '#8c800b', '#39804c', '#177959', '#1d7783', '#2e6eb0', '#5360ab', '#7554a1', '#994698', '#a54473', '#9b4f61', '#47728d', '#197487']
  const hours = Array.from({ length: 24 }, (_, index) => String(index).padStart(2, '0'))
  const blankHours = Array<number>(24).fill(0)
  let report = $state<Report>()
  let failed = $state(false)
  let continent = $state('all')
  let loading = false
  let period = $state(0)
  let trendBand = $state('20m')

  const number = $derived(new Intl.NumberFormat(lang()))
  const rows = $derived.by(() => {
    const entries = report?.Spots.BandHours[continent] ?? {}
    return [...bands, ...Object.keys(entries).filter(band => !bands.includes(band))].map((band, i) => {
      const values = entries[band] ?? blankHours
      return { band, values, max: Math.max(1, ...values), color: palette[i % palette.length] }
    })
  })
  const trendBands = $derived(report?.Spots.BandDays ? bands.filter(band => report!.Spots.BandDays![band]) : [])
  // Oggi è incompleto: lo si confronta con quanto la media avrebbe già prodotto a quest'ora (UTC).
  const vsAverage = (compare: { Today: number; Average: number }) => {
    const now = new Date()
    const fraction = (now.getUTCHours() * 3600 + now.getUTCMinutes() * 60 + now.getUTCSeconds()) / 86400
    return fraction < 0.08 || compare.Average <= 0 ? undefined : Math.round((compare.Today / (compare.Average * fraction) - 1) * 100)
  }
  const bars = (items: Item[] | null) => (items ?? []).map(item => ({ name: item.Name, count: item.Count, flag: item.DXCC ? dxccFlags[item.DXCC] : undefined }))

  async function load() {
    if (loading) return
    loading = true
    try {
      const response = await fetch('/api/cluster-stats?days=' + period, { signal: AbortSignal.timeout(20000) })
      if (!response.ok) throw new Error()
      report = await response.json()
      failed = false
    } catch {
      failed = true
    } finally {
      loading = false
    }
  }

  function choose(next: number) {
    if (next === period) return
    period = next
    report = undefined
    void load()
  }

  onMount(() => {
    void load()
    const timer = setInterval(load, 30000)
    return () => clearInterval(timer)
  })
</script>

<main class="cluster-stats">
  <header class="stats-heading">
    <h1>{t('navStats')}</h1>
    <p>{t('statsDay')}{#if report} · <time datetime={report.Date}>{report.Date}</time>{/if}</p>
  </header>
  {#if failed}<p class="glass-panel" role="alert">{t('statsUnavailable')}</p>{/if}
  {#if report}
    {@const spots = report.Spots}
    <div class="periods" role="group" aria-label={t('navStats')}>
      {#each [[0, t('statsToday')], [7, t('stats7')], [30, t('stats30')]] as [value, label] (value)}
        <button type="button" aria-pressed={period === value} onclick={() => choose(Number(value))}>{label}</button>
      {/each}
    </div>
    {#if report.Compare && report.Compare.Days > 0}
      {@const compare = report.Compare}
      {@const change = vsAverage(compare)}
      <section class="glass-panel card compare" aria-label={t('statsCompare')}>
        <h2>{t('statsCompare')}</h2>
        <div class="compare-row">
          <div><strong>{number.format(compare.Today)}</strong><span>{t('statsTodaySoFar')}</span></div>
          <div><strong>{number.format(compare.Yesterday)}</strong><span>{t('statsYesterday')}</span></div>
          <div><strong>{number.format(Math.round(compare.Average))}</strong><span>{t('statsAvgPrev')} ({compare.Days})</span></div>
          <div><strong class:up={(change ?? 0) >= 0}>{change === undefined ? '–' : (change > 0 ? '+' : '') + change + '%'}</strong><span>{t('statsVsAvg')}</span></div>
        </div>
      </section>
    {/if}
    <div class="totals">
      {#each [['Spot', spots.Total], [t('statsUniqueDx'), spots.UniqueDX], [t('statsUniqueSpotters'), spots.UniqueSpotters], [t('statsEntities'), spots.UniqueEntities], [t('bands'), spots.Bands?.length ?? 0], [t('statsModes'), spots.UniqueModes]] as [label, value]}
        <div class="glass-panel metric"><strong>{number.format(Number(value))}</strong><span>{label}</span></div>
      {/each}
    </div>

    <section class="glass-panel activity" aria-labelledby="band-hour-title">
      <div class="activity-head">
        <h2 id="band-hour-title">{t('statsBandHour')} · UTC</h2>
        <div class="continents" role="group" aria-label={t('statsContinent')}>
          <span>{t('statsContinent')}</span>
          {#each continents as code}
            <button type="button" aria-pressed={continent === code} onclick={() => { continent = code }}>{code === 'all' ? t('allShort') : code}</button>
          {/each}
        </div>
      </div>
      <div class="heat-scroll">
        <table>
          <thead><tr><th scope="col">{t('bands')}</th>{#each hours as hour}<th scope="col">{hour}</th>{/each}</tr></thead>
          <tbody>
            {#each rows as row (row.band)}
              <tr><th scope="row">{row.band}</th>
                {#each row.values as value, hour}
                  <td title={`${row.band} · ${hours[hour]}:00 UTC · ${number.format(value)} spot`}>
                    <span class="cell" style:--heat={value ? row.color : 'transparent'} style:opacity={value ? .25 + .75 * value / row.max : 1}></span>
                    <span class="sr-only">{number.format(value)} spot</span>
                  </td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </section>

    {#if period > 0 && spots.Days?.length}
      <section class="glass-panel card"><h2>{t('statsPerDay')}</h2>
        <ColumnChart items={spots.Days.map(day => ({ label: day.Date.slice(8), value: day.Spots, hint: day.Date + ': ' + number.format(day.Spots) }))} every={period > 7 ? 3 : 1} />
      </section>
    {/if}
    {#if period > 0 && trendBands.length}
      <section class="glass-panel card"><h2>{t('statsBandTrend')}</h2>
        <div class="continents" role="group" aria-label={t('statsBandTrend')}>
          {#each trendBands as band (band)}
            <button type="button" aria-pressed={trendBand === band} onclick={() => { trendBand = band }}>{band}</button>
          {/each}
        </div>
        <ColumnChart items={(spots.BandDays?.[trendBand] ?? []).map((count, i) => ({ label: (spots.Days?.[i]?.Date ?? '').slice(8), value: count, hint: (spots.Days?.[i]?.Date ?? '') + ' · ' + trendBand + ': ' + number.format(count) }))} every={period > 7 ? 3 : 1} color="#9bc2a4" />
      </section>
    {/if}
    {#if spots.Hours}
      <section class="glass-panel card"><h2>{t('statsPerHour')}</h2>
        <ColumnChart items={spots.Hours.map((count, hour) => ({ label: String(hour).padStart(2, '0'), value: count, hint: String(hour).padStart(2, '0') + ':00 UTC: ' + number.format(count) }))} every={2} />
      </section>
    {/if}
    <section class="glass-panel card"><h2>{t('statsBands')}</h2><BarList items={bars(spots.Bands)} empty={t('noRecent')} /></section>
    <div class="rankings">
      <section class="glass-panel card"><h2>{t('statsTopDx')}</h2><BarList items={bars(spots.TopDX)} total={spots.Total} empty={t('noRecent')} /></section>
      <section class="glass-panel card"><h2>{t('statsTopSpotters')}</h2><BarList items={bars(spots.TopSpotters)} total={spots.Total} empty={t('noRecent')} /></section>
    </div>
    <div class="rankings">
      <section class="glass-panel card entities"><h2>{t('statsEntities')}</h2><BarList items={bars(spots.Entities)} total={spots.Total} empty={t('noRecent')} /></section>
      <section class="glass-panel card entities"><h2>{t('statsSpotterEntities')}</h2><BarList items={bars(spots.SpotterEntities)} total={spots.Total} empty={t('noRecent')} /></section>
    </div>
  {:else if !failed}
    <p role="status">{t('loading')}</p>
  {/if}
</main>

<style>
  .cluster-stats { width: min(100% - 28px, 1176px); margin: 20px auto 32px; display: grid; gap: 14px; }
  .stats-heading h1 { margin: 0; font-size: clamp(1.5rem, 4vw, 2rem); }
  .stats-heading p { margin: 4px 0 0; }
  .compare-row { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; text-align: center; }
  .compare-row strong { display: block; font-size: clamp(1.2rem, 3vw, 1.7rem); font-variant-numeric: tabular-nums; color: #a02527; }
  .compare-row strong.up { color: #1c6b3f; }
  .compare-row span { font-size: .82rem; }
  .periods { display: flex; flex-wrap: wrap; gap: 6px; }
  .periods button { min-height: 34px; padding: 0 14px; border: 1px solid #aac0d0; border-radius: 8px; background: #f8fcff; color: #143a60; box-shadow: none; }
  .periods button[aria-pressed='true'] { background: #1c5276; color: #fff; border-color: #1c5276; }
  .totals, .rankings { display: grid; gap: 12px; }
  .totals { grid-template-columns: repeat(6, minmax(0, 1fr)); }
  .rankings { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .metric { display: grid; gap: 3px; padding: 12px; text-align: center; }
  .metric strong { font-size: clamp(1.35rem, 3vw, 2rem); font-variant-numeric: tabular-nums; }
  .metric span { font-size: .82rem; }
  .activity, .card { min-width: 0; padding: 14px 18px; }
  h2 { margin: 0 0 12px; font-size: 1.08rem; }
  .activity-head { display: grid; gap: .25rem; }
  .continents { display: flex; flex-wrap: wrap; align-items: center; gap: 5px; margin-bottom: 10px; }
  .continents span { font-size: .82rem; font-weight: 600; margin-right: 4px; }
  .continents button { min-height: 30px; padding: 0 8px; border: 1px solid #aac0d0; border-radius: 6px; background: #f8fcff; color: #143a60; box-shadow: none; }
  .continents button[aria-pressed='true'] { background: #1c5276; color: #fff; border-color: #1c5276; }
  .heat-scroll { overflow-x: auto; }
  table { width: 100%; min-width: 660px; border-collapse: collapse; table-layout: fixed; font-variant-numeric: tabular-nums; }
  th, td { padding: 3px; text-align: center; }
  thead th { background: #dbe9f4; color: #21475f; font-size: .72rem; }
  th:first-child { width: 58px; text-align: left; padding-left: 6px; }
  tbody th { font-size: .78rem; }
  .cell { display: block; height: 13px; border-radius: 3px; border: 1px solid #52718824; background: var(--heat); }
  .sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; clip-path: inset(50%); overflow: hidden; white-space: nowrap; }
  .entities { max-height: 590px; overflow-y: auto; }
  @media (max-width: 760px) { .compare-row { grid-template-columns: repeat(2, minmax(0, 1fr)); } .totals { grid-template-columns: repeat(3, minmax(0, 1fr)); } .rankings { grid-template-columns: minmax(0, 1fr); } }
</style>
