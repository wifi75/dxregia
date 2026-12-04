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
  const items = $derived([
    ...(expeditions ?? own).slice(0, 20).map(entry => entry.Call + ' · ' + entry.Entity + ' · ' + entry.Dates),
    ...(wwv ? [wwv] : []),
  ])
  const seconds = $derived(Math.max(30, items.join('').length * 0.22))
</script>

{#if items.length}
  <div class="ticker glass-panel" class:inline role="region" aria-label={t('newsLabel')}>
    <strong>{t('newsLabel')}</strong>
    <div class="track">
      <ul style:animation-duration={seconds + 's'}>
        {#each items as item}<li>{item}</li>{/each}
        {#each items as item}<li aria-hidden="true">{item}</li>{/each}
      </ul>
    </div>
  </div>
{/if}

<style>
  .ticker.inline { margin: 0; padding: 4px 12px; }
  .ticker { display: flex; align-items: center; gap: 12px; padding: 5px 12px; margin-bottom: 8px; min-width: 0; font-size: .85rem; color: #1f3a4e; }
  strong { flex: none; font-size: .72rem; letter-spacing: .08em; text-transform: uppercase; color: #1d5d8c; }
  .track { flex: 1; min-width: 0; overflow: hidden; }
  ul { display: flex; width: max-content; margin: 0; padding: 0; list-style: none; animation: scroll linear infinite; }
  .ticker:hover ul, .ticker:focus-within ul { animation-play-state: paused; }
  li { white-space: nowrap; margin-right: 36px; }
  @keyframes scroll { from { transform: translateX(0); } to { transform: translateX(-50%); } }
  @media (prefers-reduced-motion: reduce) {
    .track { overflow-x: auto; }
    ul { animation: none; }
    li[aria-hidden=true] { display: none; }
  }
</style>
