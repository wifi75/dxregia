<script lang="ts">
  import { onMount } from 'svelte'
  import { locale } from './i18n.svelte'

  // Orario UTC e orario locale del visitatore: chi lavora in DX ragiona in UTC ma legge l'ora di casa.
  let now = $state(Date.now())
  const clock = (zone?: string) => new Intl.DateTimeFormat(locale(), { hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23', timeZone: zone })
  const utc = $derived(clock('UTC').format(now))
  const local = $derived(clock().format(now))
  onMount(() => {
    const timer = setInterval(() => { now = Date.now() }, 1000)
    return () => clearInterval(timer)
  })
</script>

<div class="clocks" role="timer" aria-label="UTC / local">
  <span><b>{utc}</b><small>UTC</small></span>
  <span><b>{local}</b><small>LOC</small></span>
</div>

<style>
  .clocks { display: flex; gap: 12px; font-variant-numeric: tabular-nums; }
  span { display: grid; justify-items: center; line-height: 1.1; }
  b { font-family: ui-monospace, Consolas, monospace; font-size: .95rem; }
  small { font-size: .62rem; letter-spacing: .08em; opacity: .7; }
  @media (max-width: 700px) { .clocks span:last-child { display: none; } }
</style>
