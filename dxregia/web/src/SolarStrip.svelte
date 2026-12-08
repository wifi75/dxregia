<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from './i18n.svelte'

  // Indici solari in una riga sopra gli spot: i dati sono quelli già scaricati dal nodo (HamQSL), nessuna richiesta esterna dal browser.
  type Solar = { SFI: string; A: string; K: string; Sunspots: string; UpdatedAt: string }
  let { onOpen, compact = false }: { onOpen?: (event: MouseEvent) => void; compact?: boolean } = $props()
  let solar = $state<Solar>()
  async function load() {
    try {
      const response = await fetch('/api/solar-conditions', { signal: AbortSignal.timeout(6000) })
      if (response.ok) solar = await response.json()
    } catch { /* senza i dati la striscia resta nascosta */ }
  }
  onMount(() => {
    void load()
    const timer = setInterval(load, 30 * 60 * 1000)
    return () => clearInterval(timer)
  })
  const items = $derived(solar ? ([['SFI', solar.SFI], ['A', solar.A], ['K', solar.K], ['SSN', solar.Sunspots]] as const).filter(([, value]) => value) : [])
</script>

{#if items.length}
  <a class={compact ? 'solar-strip compact' : 'solar-strip glass-panel'} href="/spots?view=propagation" title={t('solarStripTitle')} onclick={event => onOpen?.(event)}>
    {#each items as [name, value] (name)}<span><small>{name}</small> <b>{value}</b></span>{/each}
  </a>
{/if}

<style>
  .solar-strip { display: flex; flex-wrap: nowrap; align-items: center; justify-content: center; white-space: nowrap; gap: 4px clamp(8px, 3vw, 18px); padding: 6px 12px; margin-bottom: 8px; color: #1f3a4e; text-decoration: none; font-variant-numeric: tabular-nums; }
  .solar-strip.compact { padding: 0; margin: 0; gap: 0 clamp(6px, 2vw, 12px); font-size: .8rem; }
  .solar-strip.compact b { font-size: .85rem; }
  .solar-strip:hover, .solar-strip:focus-visible { text-decoration: underline; }
  small { font-size: .7rem; font-weight: 800; letter-spacing: .08em; color: #1d5d8c; }
  b { font-size: .95rem; }
</style>
