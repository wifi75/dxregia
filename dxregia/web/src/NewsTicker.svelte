<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from './i18n.svelte'

  // Barra di notizie: spedizioni DX annunciate (già caricate dalla pagina) e ultimo bollettino WWV dell'archivio del nodo.
  type Expedition = { Call: string; Entity: string; Dates: string }
  let { expeditions, inline = false }: { expeditions?: Expedition[]; inline?: boolean } = $props()
  let own = $state<Expedition[]>([])
  let wwv = $state('')
  async function loadOwn() {
    try {
      const response = await fetch('/api/adxo', { signal: AbortSignal.timeout(6000) })
      if (response.ok) own = (await response.json()).Entries ?? []
    } catch { /* resta solo il bollettino */ }
  }
  async function load() {
    try {
      const response = await fetch('/api/cluster-bulletins/wwv', { signal: AbortSignal.timeout(6000) })
      if (!response.ok) return
      const rows: { Call: string; Text: string }[] = await response.json()
      const row = rows.find(item => item.Text)
      wwv = row ? 'WWV ' + row.Call + ': ' + row.Text : ''
    } catch { /* la barra mostra solo le spedizioni */ }
  }
  onMount(() => {
    void load()
    if (!expeditions) void loadOwn()
    const timer = setInterval(load, 15 * 60 * 1000)
    return () => clearInterval(timer)
  })
  // Ogni notizia ha un titolo in evidenza (il nominativo o WWV) e il resto del testo.
  const items = $derived<{ head: string; text: string }[]>([
    ...(expeditions ?? own).slice(0, 20).map(entry => ({ head: entry.Call, text: entry.Entity + ' · ' + entry.Dates })),
    ...(wwv ? [{ head: 'WWV', text: wwv.replace(/^WWV\s*/, '') }] : []),
  ])
  const seconds = $derived(Math.max(40, items.map(item => item.head + item.text).join('').length * 0.26))
</script>

{#if items.length}
  <div class="ticker glass-panel" class:inline role="region" aria-label={t('newsLabel')}>
    <strong>{t('newsLabel')}</strong>
    <div class="track">
      <ul style:animation-duration={seconds + 's'}>
        {#each items as item}<li><b>{item.head}</b> {item.text}</li>{/each}
        {#each items as item}<li aria-hidden="true"><b>{item.head}</b> {item.text}</li>{/each}
      </ul>
    </div>
  </div>
{/if}

<style>
  .ticker.inline { margin: 0; padding: 5px 16px 5px 6px; }
  .ticker { display: flex; align-items: center; gap: 14px; padding: 7px 16px 7px 6px; margin-bottom: 8px; min-width: 0; border: 0; border-radius: 999px; background: linear-gradient(100deg, #0f2f4d, #14507a 55%, #0f2f4d); box-shadow: 0 6px 18px #0f2f4d44, inset 0 1px #ffffff22; font-size: 1.02rem; color: #f2f8fd; }
  strong { flex: none; padding: 5px 14px; border-radius: 999px; background: linear-gradient(135deg, #ffb12e, #ff8a1f); box-shadow: 0 2px 8px #ff8a1f66; font-size: .78rem; font-weight: 900; letter-spacing: .1em; text-transform: uppercase; color: #3a1d00; }
  b { margin-right: 4px; color: #ffcf6e; font-weight: 800; letter-spacing: .02em; }
  .track { flex: 1; min-width: 0; overflow: hidden; }
  ul { display: flex; width: max-content; margin: 0; padding: 0; list-style: none; animation: scroll linear infinite; }
  .ticker:hover ul, .ticker:focus-within ul { animation-play-state: paused; }
  li { display: flex; align-items: baseline; white-space: nowrap; margin-right: 44px; }
  li::before { content: '◆'; margin-right: 12px; color: #4fd1c5; font-size: .6rem; }
  @keyframes scroll { from { transform: translateX(0); } to { transform: translateX(-50%); } }
  @media (prefers-reduced-motion: reduce) {
    .track { overflow-x: auto; }
    ul { animation: none; }
    li[aria-hidden=true] { display: none; }
  }
</style>
