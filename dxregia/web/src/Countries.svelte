<script lang="ts">
  import { onMount } from 'svelte'
  import { dxccFlags, dxccFlagName } from './dxccFlags'
  import { lang } from './i18n.svelte'

  type Report = { Years: number[]; Year: number; Operators: number; Countries: number; Items: { DXCC: number; Count: number }[] }
  let report = $state<Report>()
  let failed = $state(false)
  let year = $state(0)
  const regionNames = $derived(new Intl.DisplayNames([lang()], { type: 'region' }))
  const number = new Intl.NumberFormat('it-IT')

  async function load() {
    try {
      const response = await fetch('/api/countries' + (year ? '?year=' + year : ''), { cache: 'no-store', signal: AbortSignal.timeout(6000) })
      if (!response.ok) throw new Error()
      report = await response.json()
      failed = false
    } catch { failed = true }
  }
  onMount(() => {
    void load()
    const timer = setInterval(load, 10000)
    return () => clearInterval(timer)
  })
  function choose(value: number) {
    year = value
    void load()
  }

  // Più entità DXCC con la stessa bandiera (Italia e Sardegna, Stati Uniti e Hawaii, ...) sono un solo paese: si sommano.
  const rows = $derived.by(() => {
    const merged = new Map<string, { dxcc: number; count: number; flag?: string; name: string }>()
    for (const item of report?.Items ?? []) {
      const flag = dxccFlags[item.DXCC]
      const key = flag ?? 'dxcc-' + item.DXCC
      const known = merged.get(key)
      if (known) known.count += item.Count
      else merged.set(key, { dxcc: item.DXCC, count: item.Count, flag, name: flag ? dxccFlagName(flag, regionNames, item.DXCC) : 'DXCC ' + item.DXCC })
    }
    return [...merged.values()]
  })
  // prima i paesi con piu radioamatori diversi, a parita' in ordine alfabetico: vale per entrambi gli elenchi
  const byCount = $derived([...rows].sort((a, b) => b.count - a.count || a.name.localeCompare(b.name, lang())))
</script>

{#if report || failed}
  <section class="history" aria-label="Storico dei paesi">
    <div class="bar">
      <h2>Storico dei collegamenti</h2>
      {#if report && report.Years.length}
        <div class="years" role="group" aria-label="Anno">
          <button type="button" class:on={year === 0} aria-pressed={year === 0} onclick={() => choose(0)}>Da sempre</button>
          {#each report.Years as value (value)}
            <button type="button" class:on={year === value} aria-pressed={year === value} onclick={() => choose(value)}>{value}</button>
          {/each}
        </div>
      {/if}
    </div>

    {#if failed && !report}
      <p class="glass-panel box muted" role="alert">Storico non disponibile.</p>
    {:else if report}
      <article class="glass-panel box" aria-labelledby="countries-title">
        <header class="head"><h3 id="countries-title">Paesi che hanno usato il cluster</h3><span class="count">{number.format(rows.length)}</span></header>
        {#if byCount.length}
          <ul class="grid">
            {#each byCount as row (row.dxcc)}
              <li title={row.name}>
                {#if row.flag}<img src={'/flags/' + row.flag + '.svg'} alt="" width="20" height="14" loading="lazy" />{:else}<span class="noflag"></span>{/if}
                <span>{row.name}</span>
              </li>
            {/each}
          </ul>
        {:else}
          <p class="muted">Nessun collegamento registrato.</p>
        {/if}
      </article>

      <article class="glass-panel box ops" aria-labelledby="operators-title">
        <header class="head"><h3 id="operators-title">Radioamatori diversi per paese</h3><span class="count">{number.format(report.Operators)}</span></header>
        {#if rows.length}
          <ul class="grid wide">
            {#each byCount as row (row.dxcc)}
              <li title={row.name}>
                <b>{number.format(row.count)}</b>
                {#if row.flag}<img src={'/flags/' + row.flag + '.svg'} alt="" width="20" height="14" loading="lazy" />{:else}<span class="noflag"></span>{/if}
                <span>{row.name}</span>
              </li>
            {/each}
          </ul>
          <p class="muted note">Un radioamatore conta una volta sola, anche con SSID diversi. Lo storico parte da quando il nodo ha iniziato a registrarlo.</p>
        {:else}
          <p class="muted">Nessun radioamatore registrato.</p>
        {/if}
      </article>
    {/if}
  </section>
{/if}

<style>
  .history { display: grid; gap: 14px; margin-top: 14px; }
  .bar { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px 16px; }
  .bar h2 { margin: 0; font-size: 1.05rem; }
  .years { display: flex; flex-wrap: wrap; gap: 6px; }
  .years button { min-height: 32px; padding: 4px 12px; border-radius: 16px; font-size: .88rem; box-shadow: none; }
  .years button.on { background: #143a60; color: #fff; border-color: #143a60; }
  .box { padding: 0 0 12px; border-top: 0; overflow: hidden; border-left: 6px solid #e0a21a; }
  .box.ops { border-left-color: #2a6fdb; }
  .head { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin: 0 0 12px; padding: 10px 14px; background: linear-gradient(90deg, #143a60, #1f5a96); color: #fff; }
  .ops .head { background: linear-gradient(90deg, #1a4fa0, #2a6fdb); }
  h3 { margin: 0; font-size: 1.1rem; color: #fff; }
  .count { min-width: 3.2ch; padding: 2px 14px; border-radius: 999px; text-align: center; background: #ffd24a; color: #14263a; font-weight: 800; font-variant-numeric: tabular-nums; font-size: 1.35rem; line-height: 1.4; }
  .grid, .muted { margin-left: 14px; margin-right: 14px; }
  /* colonne affiancate: l'ordine scende lungo la colonna e poi passa alla successiva; quante ne stanno nella larghezza */
  .grid { margin: 0; padding: 0; list-style: none; columns: 150px; column-gap: 6px; }
  .grid.wide { columns: 190px; }
  .grid li { break-inside: avoid; margin-bottom: 3px; display: flex; align-items: center; gap: 6px; min-width: 0; padding: 2px 8px; border-radius: 6px; background: #fff; border: 1px solid #c9dcec; font-size: .86rem; line-height: 1.35; font-weight: 600; color: #14263a; }
  .grid li span:last-child { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .grid img { flex: none; border-radius: 2px; box-shadow: 0 0 0 1px #0002; }
  .noflag { flex: none; width: 20px; height: 14px; }
  .grid b { min-width: 2.6ch; padding: 0 6px; border-radius: 6px; text-align: right; font-variant-numeric: tabular-nums; background: #2a6fdb; color: #fff; }
  .muted { margin: 0 14px; color: #4d6578; }
  .note { margin-top: 10px; font-size: .82rem; }
  :global(html[data-theme=dark]) .box { color: #000; }
</style>
