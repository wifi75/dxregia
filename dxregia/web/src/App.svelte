<script lang="ts">
  import TelegramPage from './TelegramPage.svelte'
  import SiteFooter from './SiteFooter.svelte'
  import { onMount } from 'svelte'
  import Auth from './Auth.svelte'
  import Dashboard from './Dashboard.svelte'
  import { languages, lang, setLang, t } from './i18n.svelte'
  import RegisterConfirm from './RegisterConfirm.svelte'
  import { startAdminTranslation, translate } from './adminI18n'
  import { canInstall, needsManualInstall, installApp } from './install.svelte'
  import { soundOn, toggleSound } from './sound.svelte'
  import { currentTheme, themePreference, setThemePreference, type ThemePreference } from './theme.svelte'
  let langOpen = $state(false)
  let themeOpen = $state(false)
  let moreOpen = $state(false)
  const phone = window.matchMedia('(max-width: 640px)').matches
  // Su schermi larghi i pulsanti di navigazione stanno nella colonna di sinistra della pagina spot.
  const wideQuery = window.matchMedia('(min-width: 901px)')
  let wide = $state(wideQuery.matches)
  wideQuery.addEventListener('change', event => { wide = event.matches })
  // Tira verso il basso dall'inizio della pagina per aggiornarla: nell'app installata (iPhone) il gesto di sistema non c'è.
  let pull = $state(0)
  let pullFrom = 0
  const pullLimit = 90
  function pullStart(event: TouchEvent) {
    pullFrom = window.scrollY <= 0 && event.touches.length === 1 ? event.touches[0].clientY : 0
  }
  function pullMove(event: TouchEvent) {
    if (!pullFrom) return
    const distance = event.touches[0].clientY - pullFrom
    if (distance <= 0 || window.scrollY > 0) { pull = 0; return }
    pull = Math.min(distance, pullLimit * 1.5)
  }
  function pullEnd() {
    const done = pull >= pullLimit
    pullFrom = 0
    pull = 0
    if (done) location.reload()
  }
  const themeChoices: [ThemePreference, 'themeAuto' | 'themeLightName' | 'themeDarkName'][] = [['auto', 'themeAuto'], ['light', 'themeLightName'], ['dark', 'themeDarkName']]
  import Spots from './Spots.svelte'
  import ClusterStats from './ClusterStats.svelte'
  import Join from './Join.svelte'
  import Clocks from './Clocks.svelte'
  import NewsTicker from './NewsTicker.svelte'
  import EffectsLayer from './EffectsLayer.svelte'
  import { loadEffects } from './fx.svelte'
  import Mobile from './Mobile.svelte'
  import SupportPage from './SupportPage.svelte'
  import { trackPortalPresence } from './portalPresence'
  import type { SpotView } from './spotTools'
  const joinPage = ['/collegati', '/contatti', '/registrazione'].includes(window.location.pathname)
  const joinStart = window.location.pathname === '/registrazione' ? 'ham' : window.location.pathname === '/contatti' ? 'node' : null
  const confirmPage = window.location.pathname === '/registrazione/conferma'
  const statsPage = window.location.pathname === '/statistiche'
  const telegramPage = window.location.pathname === '/telegram'
  const supportPage = window.location.pathname === '/supporto'
  const mobilePage = window.location.pathname === '/mobile'
  function viewFromURL(): SpotView {
    const view = new URLSearchParams(location.search).get('view')
    return view === 'research' || view === 'alerts' || view === 'propagation' || view === 'rbn' || view === 'map' ? view : 'feed'
  }
  let spotView = $state(viewFromURL())
  function openSpotView(event: MouseEvent, next: SpotView) {
    if (!publicPortal || toolPage || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    event.preventDefault()
    if (spotView === next) return
    history.pushState(null, '', next === 'feed' ? '/spots' : '/spots?view=' + next)
    spotView = next
  }
  const toolPage = joinPage || confirmPage || statsPage || telegramPage || supportPage
  let registrationOpen = $state(false)
  let registrationConnection = $state<{ Host: string; Port: number }>()
  let nodeName = $state('')
  if (typeof window !== 'undefined' && !window.location.pathname.startsWith('/admin') && !mobilePage) {
    fetch('/api/register/status').then(async response => {
      if (!response.ok) return
      const status = await response.json()
      registrationOpen = status.Enabled === true
      if (typeof status.Node === 'string') nodeName = status.Node
      if (status.Host && status.Port) registrationConnection = { Host: status.Host, Port: status.Port }
    }).catch(() => {})
  }
  // Il pannello sysop è solo su /admin; ogni altra pagina è il portale pubblico.
  const publicPortal = !(window.location.pathname === '/admin' || window.location.pathname.startsWith('/admin/') || mobilePage)
  if (publicPortal) trackPortalPresence()
  const sideNav = $derived(wide && publicPortal)
  const titles = { feed: 'spotsTitle', research: 'spotResearch', alerts: 'radioAlerts', propagation: 'navPropagation', rbn: 'rbnTitle', map: 'navMap' } as const
  const portalTitle = $derived(t(titles[spotView]))

  type Status = { address: string; state: 'ready' | 'unexpected' | 'unreachable'; checkedAt: string }
  let status = $state<Status>()
  let busy = $state(false)
  let failed = $state(false)
  async function refresh() {
    if (busy) return
    busy = true
    try {
      const response = await fetch('/api/listener', { signal: AbortSignal.timeout(6000) })
      if (!response.ok) throw new Error('API unavailable')
      status = await response.json() as Status
      failed = false
    } catch {
      failed = true
    } finally {
      busy = false
    }
  }

  let iosHint = $state(false)
  const onInstall = () => { if (needsManualInstall()) iosHint = !iosHint; else void installApp() }
  let adminTranslator: ReturnType<typeof startAdminTranslation> | undefined
  onMount(() => {
    if (publicPortal) { void loadEffects(); return }
    void refresh()
    adminTranslator = startAdminTranslation(document.getElementById('app')!)
    adminTranslator.setLanguage(lang())
    return () => adminTranslator?.stop()
  })
  $effect(() => { adminTranslator?.setLanguage(lang()) })

  $effect(() => {
    document.title = 'DXRegia – ' + (!publicPortal ? translate('Amministrazione', lang() as never) : joinPage ? t('joinTitle') : confirmPage ? t('confTitle') : statsPage ? t('navStats') : telegramPage ? t('tgTitle') : supportPage ? t('supportTitle') : portalTitle)
  })
</script>

<svelte:window ontouchstart={pullStart} ontouchmove={pullMove} ontouchend={pullEnd} ontouchcancel={() => { pullFrom = 0; pull = 0 }} onclick={() => { langOpen = false; themeOpen = false; moreOpen = false }} onpopstate={() => { spotView = viewFromURL(); moreOpen = false }} onkeydown={event => { if (event.key === 'Escape') { langOpen = false; themeOpen = false } }} />

{#if pull > 0 && publicPortal}
  <div class="pull" aria-hidden="true" style:transform={'translateY(' + Math.min(pull, 70) / 2 + 'px)'}>{pull >= pullLimit ? 'Rilascia per aggiornare' : 'Tira per aggiornare'}</div>
{/if}
{#snippet portalNav()}
  <nav aria-label="Portale" class="portal-nav" class:vertical={sideNav} class:more-open={moreOpen}>
    <a href="/spots" aria-current={publicPortal && !toolPage && spotView === 'feed' ? 'page' : undefined} onclick={event => openSpotView(event, 'feed')}>{publicPortal ? t('navSpots') : 'Spot in diretta'}</a>
    {#if publicPortal}
      <a class="extra" href="/spots?view=research" aria-current={!toolPage && spotView === 'research' ? 'page' : undefined} onclick={event => openSpotView(event, 'research')}>{t('spotResearch')}</a>
      <a class="extra" href="/spots?view=alerts" aria-current={!toolPage && spotView === 'alerts' ? 'page' : undefined} onclick={event => openSpotView(event, 'alerts')}>{t('radioAlerts')}</a>
      <a class="extra" href="/spots?view=propagation" aria-current={!toolPage && spotView === 'propagation' ? 'page' : undefined} onclick={event => openSpotView(event, 'propagation')}>{t('navPropagation')}</a>
      <a class="extra" href="/spots?view=map" aria-current={!toolPage && spotView === 'map' ? 'page' : undefined} onclick={event => openSpotView(event, 'map')}>{t('navMap')}</a>
      <a href="/spots?view=rbn" aria-current={!toolPage && spotView === 'rbn' ? 'page' : undefined} onclick={event => openSpotView(event, 'rbn')} class="extra">RBN</a>
    {/if}
    {#if publicPortal}<a class="stats-link extra" href="/statistiche" aria-current={statsPage ? 'page' : undefined}>{t('navStats')}</a>{/if}
    {#if publicPortal}<a href="/telegram" aria-current={telegramPage ? 'page' : undefined}>Telegram</a>{/if}
    {#if publicPortal}<a class="extra" href="/supporto" aria-current={supportPage ? 'page' : undefined}>{t('navSupport')}</a>{/if}
    <a href="/collegati" aria-current={joinPage || confirmPage ? 'page' : undefined}>{publicPortal ? t('navJoin') : 'Contatti'}</a>
  </nav>
{/snippet}

{#if publicPortal}<EffectsLayer />{/if}
{#if !mobilePage}
<header>
  <div class="brandline">
    <a class="brand" href="/spots"><img class="brand-logo" src={currentTheme() === 'dark' ? '/brand/dxregia-logo-dark.svg' : '/brand/dxregia-logo.svg'} alt="DXRegia" width="112" height="34"></a>
    {#if publicPortal}<button class="more" type="button" aria-label="Menu" aria-expanded={moreOpen} onclick={event => { event.stopPropagation(); moreOpen = !moreOpen }}>
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M4 7h16M4 12h16M4 17h16"/></svg>
    </button>{/if}
    {#if publicPortal}
      <span class="sep" aria-hidden="true">–</span>
      {#if toolPage}<span class="page">{t('spotsTitle')}</span>
      {:else}<h1 id="spots-title" class="page">{t('spotsTitle')}</h1>{/if}
    {/if}
  </div>
  {#if sideNav && !toolPage}<div class="head-news"><NewsTicker inline /></div>{/if}
  <div class="tools">
  {#if !sideNav}{@render portalNav()}{/if}
  {#if publicPortal}<Clocks />{/if}
  {#if publicPortal && !toolPage}
    <button class="tool" type="button" aria-pressed={soundOn()} title={soundOn() ? t('soundOn') : t('soundOff')} aria-label={soundOn() ? t('soundOn') : t('soundOff')} onclick={toggleSound}>
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M4 9.5v5h3.5L12 18.5v-13L7.5 9.5z" fill="currentColor" stroke="none"/>
        {#if soundOn()}<path d="M15.5 9a4.2 4.2 0 0 1 0 6"/><path d="M18 6.5a8 8 0 0 1 0 11"/>{:else}<path d="M16 9.5l5 5M21 9.5l-5 5"/>{/if}
      </svg>
    </button>
  {/if}
  {#if publicPortal && canInstall()}
    <button class="tool" type="button" title={t('installApp')} aria-label={t('installApp')} onclick={onInstall}>
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="7" y="2.5" width="10" height="19" rx="2.5"/><path d="M12 8v6m0 0l-2.5-2.5M12 14l2.5-2.5"/></svg>
    </button>
  {/if}
  <div class="lang">
    <button class="tool" type="button" aria-haspopup="menu" aria-expanded={themeOpen} title={t('themeMenu')} aria-label={t('themeMenu')}
      onclick={event => { event.stopPropagation(); langOpen = false; themeOpen = !themeOpen }}>
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        {#if currentTheme() === 'dark'}<path d="M20 14.5A8.5 8.5 0 0 1 9.5 4 8.5 8.5 0 1 0 20 14.5z"/>{:else}<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2.5M12 19v2.5M2.5 12H5M19 12h2.5M5.3 5.3l1.8 1.8M16.9 16.9l1.8 1.8M5.3 18.7l1.8-1.8M16.9 7.1l1.8-1.8"/>{/if}
      </svg>
    </button>
    {#if themeOpen}
      <ul class="lang-menu" role="menu" aria-label={t('themeMenu')}>
        {#each themeChoices as [value, label] (value)}
          <li role="none">
            <button type="button" role="menuitemradio" aria-checked={themePreference() === value} onclick={() => { setThemePreference(value); themeOpen = false }}>{t(label)}</button>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
  {#if true}
    <div class="lang">
      <button class="lang-btn" type="button" aria-haspopup="menu" aria-expanded={langOpen} title={t('langLabel')} aria-label={t('langLabel')}
        onclick={event => { event.stopPropagation(); themeOpen = false; langOpen = !langOpen }}>
        <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="9"/><path d="M3 12h18"/><path d="M12 3c2.6 2.6 3.9 5.6 3.9 9s-1.3 6.4-3.9 9c-2.6-2.6-3.9-5.6-3.9-9S9.4 5.6 12 3z"/>
        </svg>
      </button>
      {#if langOpen}
        <ul class="lang-menu" role="menu" aria-label={t('langLabel')}>
          {#each languages as language (language.code)}
            <li role="none">
              <button type="button" role="menuitemradio" aria-checked={lang() === language.code}
                onclick={() => { setLang(language.code); langOpen = false }}>
                <img src={'/flags/' + (language.code === 'en' ? 'gb' : language.code) + '.svg'} alt="" width="22" height="16" />
                {language.name}
              </button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
  </div>
</header>
{/if}
{#if iosHint && publicPortal}
  <p class="install-hint" role="status">{t('installIos')}</p>
{/if}

{#snippet toolContent()}
  {#if confirmPage}
    <RegisterConfirm connection={registrationConnection} />
  {:else if joinPage}
    <Join start={joinStart} {registrationOpen} connection={registrationConnection} node={nodeName} />
  {:else if telegramPage}
    <TelegramPage />
  {:else if supportPage}
    <SupportPage />
  {:else}
    <ClusterStats />
  {/if}
{/snippet}
{#if toolPage && sideNav}
  <div class="tool-shell">
    <aside class="tool-side">{@render portalNav()}</aside>
    <div class="tool-body">{@render toolContent()}</div>
  </div>
  <div class="tool-foot"><SiteFooter /></div>
{:else if toolPage}
  {@render toolContent()}
  <div class="tool-foot"><SiteFooter /></div>
{:else if publicPortal}
  <Spots activePage={spotView} nav={sideNav ? portalNav : undefined} />
{:else}
<main class:phone-main={mobilePage}>
  {#snippet phoneApp()}<Mobile />{/snippet}
  {#snippet nodeStatus()}
    <Dashboard {status} {failed} {refresh} />
  {/snippet}
  <Auth onSaved={refresh} {nodeStatus} phone={mobilePage ? phoneApp : undefined} />
</main>
{/if}

<style>
  :global(*) { box-sizing: border-box; }
  :global(html) { color-scheme: light; scrollbar-gutter: stable; }
  /* Il piè di pagina (versione e autore) resta in fondo alla finestra anche quando la pagina è corta. */
  :global(#app) { display: flex; flex-direction: column; min-height: 100vh; }
  main { display: flex; flex-direction: column; flex: 1 0 auto; }
  :global(body) {
    margin: 0;
    padding-bottom: env(safe-area-inset-bottom);
    min-width: 280px;
    min-height: 100vh;
    font: 15px/1.5 system-ui, sans-serif;
  }
  header {
    display: flex;
    align-items: baseline;
    gap: 18px;
    background: #ffffffe6;
    border-bottom: 1px solid #a9c3d088;
    padding: calc(8px + env(safe-area-inset-top)) clamp(12px, 2vw, 32px) 8px;
  }
  .tool { display: inline-grid; place-items: center; width: 40px; min-height: 40px; padding: 0; border-radius: 50%; --button-face: #ffffffd9; --button-edge: #a4bccb; --button-ink: #214e80; box-shadow: none; }
  .tool[aria-pressed=false] { --button-ink: #7d8fa0; }
  .lang { position: relative; align-self: center; }
  .lang-btn { display: inline-grid; place-items: center; width: 40px; min-height: 40px; padding: 0; border-radius: 50%; --button-face: #ffffffd9; --button-edge: #a4bccb; --button-ink: #214e80; box-shadow: none; }
  .lang-menu { position: absolute; right: 0; top: calc(100% + 8px); z-index: 20; min-width: 170px; margin: 0; padding: 6px; list-style: none; border: 1px solid #b9c9d7; border-radius: 12px; background: #fffffff2; backdrop-filter: blur(10px); box-shadow: 0 12px 28px #143a5933; }
  .lang-menu button { display: flex; align-items: center; gap: 10px; width: 100%; min-height: 40px; padding: 4px 10px; border: 0; border-radius: 8px; box-shadow: none; background: none; color: #234968; font-weight: 600; text-align: left; }
  .lang-menu button:hover:not(:disabled) { background: #e7f0f7; transform: none; filter: none; }
  .lang-menu button[aria-checked=true] { background: #dcebf6; color: #143a60; }
  .lang-menu img { border: 1px solid #15263826; border-radius: 2px; object-fit: cover; }
  header .brand { display: inline-flex; gap: 9px; align-items: center; padding: 0; font-size: 1.25rem; font-weight: 800; line-height: 1; color: #143a60; }
  .brand-logo { display: block; height: 34px; width: auto; }
  header { justify-content: space-between; align-items: center; flex-wrap: wrap; }
  header nav { display: flex; flex-wrap: wrap; gap: .35rem; min-width: 0; }
  header nav a { white-space: nowrap; }
  header .tool, header .lang { flex: none; }
  header button:hover:not(:disabled), header button:active:not(:disabled) { transform: none; }
  :global(html.auth-card-view) .brandline { visibility: hidden; }
  .brandline { display: flex; align-items: center; gap: 10px; min-width: 0; }
  .sep { color: #8aa3b5; font-size: 1.25rem; line-height: 1; }
  .page { margin: 0; font-size: 1.25rem; font-weight: 650; line-height: 1; color: #2a516f; white-space: nowrap; }
  .tools { display: flex; align-items: center; gap: .5rem; margin-left: auto; min-width: 0; }
  .more { display: none; }
  .head-news { flex: 1 1 0; min-width: 0; max-width: 1100px; margin: 0 auto; }
  .portal-nav.vertical { display: grid; gap: 1px; padding: 5px; border: 1px solid #b9cbd9; border-radius: 10px; background: #ffffffa8; }
  .portal-nav.vertical a { display: block; padding: .3rem .6rem; border-radius: 7px; font-size: .84rem; font-weight: 650; color: #234968; text-decoration: none; }
  .portal-nav.vertical a:hover, .portal-nav.vertical a[aria-current=page] { background: #e7f0f7; color: #143a60; }
  .portal-nav.vertical .stats-link { background: transparent; }
  .tool-shell { display: grid; grid-template-columns: 224px minmax(0, 1fr); gap: 12px; align-items: start; padding: 24px clamp(14px, 2vw, 36px) 0; }
  .tool-foot { margin-top: auto; padding: 12px clamp(14px, 2vw, 36px) 16px; }
  .tool-side { position: sticky; top: 8px; }
  .tool-body { min-width: 0; }
  .tool-body :global(main) { padding-top: 0; }
  .pull { position: fixed; z-index: 60; top: 0; left: 50%; margin: 6px 0 0 -80px; width: 160px; padding: 6px 10px; border-radius: 999px; background: #143a60e6; color: #fff; font-size: .85rem; font-weight: 650; text-align: center; pointer-events: none; }
  @media (max-width: 640px) {
    header { position: relative; background: #ffffff; flex-wrap: wrap; gap: 2px 6px; padding: calc(5px + env(safe-area-inset-top)) calc(10px + env(safe-area-inset-right)) 5px calc(10px + env(safe-area-inset-left)); backdrop-filter: none; }
    .sep, .page { display: none; }
    .brand-logo { height: 28px; }
    .brandline { flex: none; gap: 6px; }
    .tools { flex: 1; min-width: 0; flex-wrap: nowrap; justify-content: flex-end; margin-left: 0; gap: .25rem; }
    .lang-btn, .tool, .more { width: 34px; min-height: 34px; }
    .more { display: inline-grid; place-items: center; padding: 0; border-radius: 50%; --button-face: #ffffffd9; --button-edge: #a4bccb; --button-ink: #214e80; box-shadow: none; }
    header nav { display: none; position: absolute; z-index: 40; top: 100%; left: 10px; flex-direction: column; flex-wrap: nowrap; gap: 2px; min-width: 200px; padding: 6px; background: #fffffff5; border: 1px solid #b9c9d7; border-radius: 12px; box-shadow: 0 12px 28px #143a5940; }
    header nav.more-open { display: flex; }
    header nav a { padding: .7rem .9rem; font-size: 1rem; text-align: left; }
    header nav a.extra { display: none; }
  }
  header a { color: #234968; font-weight: 650; padding: .55rem .8rem; border-radius: .5rem; text-decoration: none; }
  header a:hover, header a[aria-current=page] { background: #e7f0f7; color: #143a60; }
  header .stats-link { background: #dcecf8; }
  main.phone-main { padding: 0; }
  main { width: 100%; padding: 24px clamp(14px, 2vw, 36px); }
  .install-hint { margin: 8px auto 0; max-width: 560px; padding: 10px 14px; border: 1px solid #9db8cc; border-radius: 12px; background: #ffffffee; color: #143a60; font-size: .92rem; text-align: center; }
</style>
