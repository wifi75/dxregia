<script module lang="ts">
  declare const __DXREGIA_VERSION__: string
</script>
<script lang="ts">
  import { onMount } from 'svelte'
  import { t, locale, lang } from './i18n.svelte'
  let views = $state<number>()
  let botName = $state('')
  let visitsOpen = $state(false)
  let visitCountries = $state<{ Code: string; Count: number }[]>()
  async function toggleVisits() {
    if (visitCountries && visitCountries.length === 0) return
    visitsOpen = !visitsOpen
  }
  async function loadCountries() {
    try {
      const response = await fetch('/api/visits/countries', { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      const data = response.ok ? await response.json() : {}
      visitCountries = data.Countries ?? []
    } catch { visitCountries = [] }
  }
  const countryName = (code: string) => {
    try { return new Intl.DisplayNames([lang()], { type: 'region' }).of(code) ?? code } catch { return code }
  }
  let khz = $derived(new Intl.NumberFormat(locale(), { maximumFractionDigits: 0, useGrouping: false }))
  let engine = $state('')
  onMount(async () => {
    try {
      const response = await fetch('/api/engine')
      if (response.ok) {
        const info = await response.json()
        if (info.Version) engine = info.Version + (info.Build ? ' (build ' + info.Build + ')' : '')
      }
    } catch { /* il piè di pagina funziona anche senza */ }
  })
  onMount(() => {
    const closeVisits = (event: KeyboardEvent) => { if (event.key === 'Escape') visitsOpen = false }
    window.addEventListener('keydown', closeVisits)
    void fetch('/api/telegram/bot').then(async response => {
      if (response.ok) botName = (await response.json()).Name ?? ''
    }).catch(() => {})
    void loadCountries()
    void fetch('/api/visits').then(async response => {
      if (response.ok) views = (await response.json()).Views
    }).catch(() => {})
    return () => window.removeEventListener('keydown', closeVisits)
  })
</script>

<footer class="foot">
    <div class="foot-brand">
      <strong class="foot-name">DXRegia <span>v{__DXREGIA_VERSION__}</span></strong>
      <span class="foot-by">{t('developedBy')} <b>IU3WJQ</b> · Tiziano Cassone</span>
      {#if engine}<span class="foot-derived">{t('derivedFrom')} <a class="engine-link" href="https://github.com/EA3CV/dxspider/tree/mojo" target="_blank" rel="noopener noreferrer" title="DXSpider Mojo, Dirk Koopman G1TLH and contributors">DXSpider Mojo</a> <strong>{engine}</strong></span>{/if}
    </div>
    <div class="foot-side">
      {#if views !== undefined}
        <button type="button" class="project visits-link" class:plain={visitCountries?.length === 0} aria-expanded={visitsOpen} title={visitCountries?.length ? t('visitsCountries') : undefined} onclick={event => { event.stopPropagation(); void toggleVisits() }}>
          <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/></svg>
          <strong>{khz.format(views)}</strong> {t('visitsShort')}
        </button>
      {/if}
      {#if botName}
        <a class="project" href={'https://t.me/' + botName} target="_blank" rel="noopener noreferrer">
          <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 4L3 11l6 2 2 6 3-4 5 4z"/></svg>
          {t('telegramBot')}
        </a>
      {/if}
      <a class="project" href="https://github.com/wifi75/dxregia" target="_blank" rel="noopener noreferrer" title={t('projectNote')}>
        <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 7l-5 5 5 5M16 7l5 5-5 5M14 4l-4 16"/></svg>
        {t('projectLink')}
      </a>
    </div>
  </footer>
{#if visitsOpen}
  <div class="visits-backdrop" role="presentation" onclick={() => { visitsOpen = false }}>
      <div class="visits-pop" role="dialog" aria-modal="true" tabindex="-1" aria-label={t('visitsCountries')} onclick={event => event.stopPropagation()} onkeydown={event => { if (event.key === 'Escape') visitsOpen = false }}>
      <button type="button" class="visits-close secondary" aria-label="×" onclick={() => { visitsOpen = false }}>×</button>
      <h4>{t('visitsCountries')} <small>· {t('visitsPeriod')}</small></h4>
      {#if visitCountries === undefined}
        <p>{t('loading')}</p>
      {:else if visitCountries.length === 0}
        <p>{t('visitsCountriesEmpty')}</p>
      {:else}
        <ul>
          {#each visitCountries.slice(0, 40) as row (row.Code)}
            <li>
              <span class="vname">{countryName(row.Code)}</span>
              <span class="vbar"><i style:width={Math.max(3, Math.round(row.Count / visitCountries[0].Count * 100)) + '%'}></i></span>
              <b>{khz.format(row.Count)}</b>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </div>
{/if}

<style>
  .foot { position: relative; display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 6px 22px; margin: auto auto 0; flex: none; padding: 10px 22px; width: 100%; max-width: none; box-sizing: border-box; border: 1px solid #b9cbd9; border-radius: 14px; background: #ffffffc4; backdrop-filter: blur(10px); color: #274760; font-size: .88rem; }
  .foot-brand { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: center; gap: 6px 16px; white-space: nowrap; }
  .foot-name { font-size: 1.15rem; font-weight: 800; color: #143a60; letter-spacing: .01em; }
  .foot-name span { margin-left: 4px; padding: 1px 8px; border-radius: 999px; background: #dcecf8; color: #1d5d8c; font-size: .78rem; font-weight: 700; vertical-align: 2px; }
  .foot-by { color: #3a566c; }
  .foot-derived { flex-basis: auto; color: #3a566c; font-size: .8rem; }
  .foot-derived strong { color: #143a60; }
  .foot-by b { color: #143a60; font-weight: 800; }
  .foot-side { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 8px 18px; }
  .project { display: inline-flex; align-items: center; gap: 7px; white-space: nowrap; }
  .visits-link strong { font-variant-numeric: tabular-nums; color: #143a60; font-weight: 800; }
  .visits-link { background: none; border: 0; box-shadow: none; min-height: 0; margin: 0; padding: 0; font: inherit; cursor: pointer; }
  .visits-link strong { color: inherit; }
  .visits-link:hover:not(:disabled) { background: none; transform: none; filter: none; text-decoration: underline; }
  .engine-link { color: inherit; text-decoration: none; }
  .engine-link:hover, .engine-link:focus-visible { text-decoration: underline; }
  .project svg { color: #3a82c0; }
  .project { color: #175c82; font-weight: 650; text-decoration: none; }
  .project:hover { text-decoration: underline; }
  .visits-link.plain { cursor: default; text-decoration: none; pointer-events: none; }
  .visits-backdrop { position: fixed; inset: 0; z-index: 200; display: grid; place-items: center; padding: 16px; background: #0f283d73; }
  .visits-pop { position: relative; width: min(380px, 100%); max-height: 80vh; overflow: auto; padding: 16px 18px; border: 1px solid #9db8cc; border-radius: 14px; background: #fffffff7; box-shadow: 0 18px 44px #143a5966; color: #14293a; }
  .visits-close { position: absolute; top: 8px; right: 8px; width: 32px; min-height: 32px; padding: 0; border-radius: 50%; font-size: 1.2rem; line-height: 1; }
  .visits-pop h4 { margin: 0 0 8px; font-size: .95rem; }
  .visits-pop h4 small { font-weight: 500; color: #4a6174; }
  .visits-pop p { margin: 0; }
  .visits-pop ul { display: grid; gap: 5px; margin: 0; padding: 0; list-style: none; }
  .visits-pop li { display: grid; grid-template-columns: minmax(0, 8.5rem) minmax(0, 1fr) auto; align-items: center; gap: 8px; font-size: .84rem; }
  .vname { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .vbar { height: 8px; border-radius: 4px; background: #e1edf5; overflow: hidden; }
  .vbar i { display: block; height: 100%; border-radius: 4px; background: #2f7fb8; }
  .visits-pop b { font-variant-numeric: tabular-nums; color: #143a60; }
  @media (max-width: 900px) { .foot { flex-wrap: wrap; justify-content: center; text-align: center; } .foot-brand { flex-wrap: wrap; justify-content: center; white-space: normal; } }
</style>
