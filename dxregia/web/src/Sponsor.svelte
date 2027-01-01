<script lang="ts">
  import { onMount } from 'svelte'
  import { t, lang } from './i18n.svelte'
  import { effects } from './fx.svelte'

  // Ogni banner si può chiudere: la scelta vale 7 giorni su questo browser.
  const week = 7 * 24 * 3600 * 1000
  const hiddenNow = (key: string) => {
    try { return Date.now() - Number(localStorage.getItem(key) ?? 0) < week } catch { return false }
  }
  let auroraHidden = $state(hiddenNow('dxregia-sponsor-closed'))
  let telegramHidden = $state(hiddenNow('dxregia-telegram-banner-closed'))
  let lotwHidden = $state(hiddenNow('dxregia-superlotw-banner-closed'))
  const shown = $derived([auroraHidden, telegramHidden, lotwHidden].filter(hidden => !hidden).length)
  const close = (key: string, done: () => void) => {
    done()
    try { localStorage.setItem(key, String(Date.now())) } catch { /* solo una comodità */ }
  }
  // La slitta attraversa la striscia dei banner da sinistra a destra, ogni tanto.
  const still = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
  let sleighKey = $state(0)
  onMount(() => {
    if (still) return
    const first = setTimeout(() => { sleighKey++ }, 3000)
    const timer = setInterval(() => { if (effects.Sleigh && !document.hidden) sleighKey++ }, 40000)
    return () => { clearTimeout(first); clearInterval(timer) }
  })
  const modes = ['FT8', 'FT4', 'JT65', 'Q65', 'MSK144', 'WSPR', 'PSK31', 'RTTY', 'CW', 'SSTV']
  const site = $derived('https://aurora.iu3wjq.com/' + (['it', 'es', 'de', 'fr'].includes(lang()) ? lang() : 'en') + '/')
</script>

{#snippet deer(x: number, phase: number)}
  <g transform={`translate(${x} 50)`}>
    <g class="gl b2" style:animation-delay={phase + 's'}><path d="M-17 4l4 0 -2 21-4 0z" fill="#6f4425" /><path d="M-18.500 24h5.500l-.5 3h-5z" fill="#2a1a10" /></g>
    <g class="gl f2" style:animation-delay={phase + 's'}><path d="M13 4l4 0 -1 21-4 0z" fill="#6f4425" /><path d="M11.500 24h5.500l-.5 3h-5z" fill="#2a1a10" /></g>
    <path d="M-21-3q-5 0-5 4 3-1 5-1z" fill="#fff" />
    <ellipse cx="-1" cy="0" rx="21" ry="10.500" fill="url(#fur)" />
    <ellipse cx="0" cy="5" rx="15" ry="4.500" fill="#e7c9a4" opacity=".75" />
    <path d="M12-5l11-13 6 4-8 15z" fill="url(#fur)" />
    <path d="M19-14l3 4" stroke="#f1dcc0" stroke-width="2" opacity=".8" />
    <ellipse cx="29.500" cy="-19" rx="8" ry="5.200" transform="rotate(24 29.500 -19)" fill="url(#fur)" />
    <ellipse cx="35.500" cy="-16" rx="3.800" ry="3" fill="#8a5a33" />
    <circle cx="38.500" cy="-15" r="6" fill="#ff3b30" opacity=".35" /><circle cx="38.500" cy="-15" r="2.700" fill="#ff3b30" /><circle cx="37.700" cy="-15.800" r=".9" fill="#ffd0cc" />
    <circle cx="30" cy="-21" r="1.100" fill="#1a1a1a" />
    <path d="M25-22l-5-7 6 2z" fill="#8a5a33" />
    <path d="M26-24c-2-6 0-10-3-14M24-31c-3 0-5-1-6-4M26-26c3-5 8-8 7-14M30-33c2-1 4-1 5-3" stroke="#e6d3ad" stroke-width="1.700" fill="none" stroke-linecap="round" />
    <path d="M13-6q3 8 0 14" stroke="#c4202d" stroke-width="2.400" fill="none" /><circle cx="14.500" cy="6" r="1.800" fill="#f2c230" />
    <path d="M-20-6 L-2-9" stroke="#c4202d" stroke-width="1.600" opacity=".8" />
    <g class="gl b1" style:animation-delay={(phase + .25) + 's'}><path d="M-12 4l4 0 -1 21-4 0z" fill="#8a5a33" /><path d="M-13.500 24h5.500l-.5 3h-5z" fill="#2a1a10" /></g>
    <g class="gl f1" style:animation-delay={(phase + .25) + 's'}><path d="M17 3l4 0 -1 22-4 0z" fill="#8a5a33" /><path d="M15.500 24h5.500l-.5 3h-5z" fill="#2a1a10" /></g>
  </g>
{/snippet}

{#if shown > 0}
  <div class="banners" class:single={shown === 1}>
  {#if effects.Sleigh && !still}
    {#key sleighKey}
      {#if sleighKey > 0}
        <div class="fly" aria-hidden="true">
          <svg class="sleigh" viewBox="0 0 290 82" height="64">
            <defs>
              <linearGradient id="fur" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#a9743f" /><stop offset="1" stop-color="#6b4222" /></linearGradient>
              <linearGradient id="red" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#e53935" /><stop offset="1" stop-color="#8e1119" /></linearGradient>
              <linearGradient id="wh" x1="0" x2="1"><stop offset="0" stop-color="#fff" /><stop offset="1" stop-color="#d9dfe6" /></linearGradient>
            </defs>
            <path d="M92 44q60-4 96 4M92 50q60 0 100 8" stroke="#5a3a1c" stroke-width="1.200" fill="none" />
            {@render deer(238, 0)}
            {@render deer(172, .3)}
            <path d="M8 66q-4-6 2-8h86q8 0 8 8-12 6-24 4H14q-4 0-6-4z" fill="url(#red)" />
            <path d="M14 70h80q12 0 14-14" stroke="#e8c547" stroke-width="2.600" fill="none" stroke-linecap="round" />
            <path d="M14 70q-10 0-10-8 0-4 4-3" stroke="#e8c547" stroke-width="2.600" fill="none" stroke-linecap="round" />
            <path d="M12 68q-2-24 6-30 4-2 4 4-3 8-2 18z" fill="url(#red)" /><path d="M18 40c4 4 6 12 6 22" stroke="#e8c547" stroke-width="1.400" fill="none" />
            <path d="M24 38h70q8 0 12 14l-4 14H24z" fill="url(#red)" />
            <path d="M28 44h60M28 50q30 6 70 0" stroke="#e8c547" stroke-width="1.500" fill="none" />
            <path d="M16 78h84q10 0 12-12" stroke="#c9a227" stroke-width="2.200" fill="none" stroke-linecap="round" />
            <ellipse cx="34" cy="34" rx="15" ry="13" fill="#8c6a43" /><path d="M28 24q6-6 12 0z" fill="#6f5233" /><circle cx="34" cy="25" r="2.400" fill="#e8c547" />
            <rect x="46" y="28" width="11" height="10" rx="1.500" fill="#2f78d0" /><path d="M46 33h11M51.500 28v10" stroke="#f6e27a" stroke-width="1.600" />
            <rect x="9" y="32" width="9" height="9" rx="1.500" fill="#26b56a" /><path d="M9 36.500h9M13.500 32v9" stroke="#fff" stroke-width="1.400" />
            <path d="M62 38c0-10 3-17 11-17s11 7 11 17z" fill="url(#red)" />
            <rect x="66" y="26" width="6" height="12" fill="url(#wh)" opacity=".9" />
            <path d="M82 26c6 2 10 6 12 10" stroke="#b01a24" stroke-width="6" stroke-linecap="round" fill="none" /><circle cx="95" cy="38" r="3.400" fill="#2c2c30" />
            <ellipse cx="73" cy="12" rx="7.500" ry="7.500" fill="#f1c7a2" />
            <path d="M65 13c-1 7 3 12 8 12s9-5 8-12c-1.500 2-3 2.400-4.500 2-.8 1-2.200 1.500-3.500 1.500s-2.700-.5-3.500-1.500c-1.500.4-3 0-4.500-2z" fill="url(#wh)" />
            <circle cx="70" cy="11" r=".9" fill="#222" /><circle cx="76.500" cy="11" r=".9" fill="#222" /><ellipse cx="73.300" cy="13" rx="1.600" ry="1.200" fill="#e79a7e" />
            <path d="M64.500 10.500C65 4.500 68.500 2 73 2s8.200 2.500 8.800 8.500c-2.500-1.500-5.400-2-8.800-2s-6 .5-8.500 2z" fill="url(#red)" />
            <path d="M63.500 9c3-2.600 6-1.500 9.500-1.500s6.500-1.100 9.500 1.500c.8 1 .4 3-1 3-2.600-1.800-5.500-2.600-8.500-2.600s-5.900.8-8.500 2.600c-1.400 0-1.800-2-1-3z" fill="url(#wh)" />
            <path d="M80 4c4 .4 6 2.800 6 6.500l-1.600.3c-.3-2.600-1.300-4.200-4.400-5z" fill="#c91f2a" /><circle cx="86" cy="12.500" r="2.500" fill="url(#wh)" />
          </svg>
        </div>
      {/if}
    {/key}
  {/if}

    {#if !auroraHidden}
      <aside class="card aurora" aria-label={t('sponsorLabel') + ': Aurora'}>
        <svg class="icon" viewBox="0 0 64 64" width="46" height="46" aria-hidden="true">
          <rect width="64" height="64" rx="12" fill="#0b2233" />
          <g>
            <rect x="9" y="10" width="7" height="34" rx="1.5" fill="#2f78d0" /><rect x="19" y="10" width="7" height="34" rx="1.5" fill="#26b5a0" />
            <rect x="29" y="10" width="7" height="34" rx="1.5" fill="#e6c13c" /><rect x="39" y="10" width="7" height="34" rx="1.5" fill="#26b5a0" />
            <rect x="49" y="10" width="7" height="34" rx="1.5" fill="#2f78d0" />
          </g>
          <text x="32" y="56" text-anchor="middle" font-family="system-ui, sans-serif" font-weight="800" font-size="7.2" fill="#fff" letter-spacing=".5">MULTIMODE</text>
        </svg>
        <div class="body">
          <p class="head"><strong class="name">Aurora</strong><span class="pill free">{t('sponsorFree')}</span><span class="pill fresh">{t('sponsorNew')}</span><span class="tagline">{t('sponsorTitle')}</span></p>
          <ul class="chips" aria-label={t('modes')}>
            {#each modes as mode}<li>{mode}</li>{/each}
            <li class="feat">{t('sponsorAuA')}</li><li class="feat">{t('sponsorAuB')}</li><li class="feat">{t('sponsorAuC')}</li><li class="feat">{t('sponsorAuD')}</li>
          </ul>
        </div>
        <a class="get" href={site} target="_blank" rel="noopener noreferrer">
          <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v12m0 0l-4.5-4.5M12 15l4.5-4.5M4 20h16" /></svg>
          {t('sponsorGet')}
        </a>
        <button class="close" type="button" aria-label={t('sponsorClose')} title={t('sponsorClose')} onclick={() => close('dxregia-sponsor-closed', () => { auroraHidden = true })}>×</button>
      </aside>
    {/if}
    {#if !telegramHidden}
      <aside class="card telegram" aria-label="Telegram">
        <svg class="icon" viewBox="0 0 64 64" width="46" height="46" aria-hidden="true">
          <rect width="64" height="64" rx="14" fill="#fff" fill-opacity=".16" />
          <path d="M52 13 11 29l11 4 4 13 7-6 10 8z" fill="#fff" />
          <path d="m22 33 22-15-17 18z" fill="#2a9fd6" />
        </svg>
        <div class="body">
          <p class="head"><strong class="name">Telegram</strong><span class="pill free">{t('sponsorTgNew')}</span><span class="tagline">{t('sponsorTgTag')}</span></p>
          <ul class="chips">
            <li>{t('sponsorTgA')}</li><li>{t('sponsorTgB')}</li><li>{t('sponsorTgC')}</li><li class="feat">{t('sponsorTgD')}</li><li class="feat">{t('sponsorTg10')}</li>
          </ul>
        </div>
        <a class="get" href="/telegram">{t('sponsorTgGo')}</a>
        <button class="close" type="button" aria-label={t('sponsorClose')} title={t('sponsorClose')} onclick={() => close('dxregia-telegram-banner-closed', () => { telegramHidden = true })}>×</button>
      </aside>
    {/if}
    {#if !lotwHidden}
      <aside class="card lotw" class:last-odd={shown === 3} aria-label="SuperLoTW">
        <img class="icon logo" src="/brand/superlotw-logo-96.png" srcset="/brand/superlotw-logo-96.png 1x, /brand/superlotw-logo-192.png 2x" width="46" height="46" alt="" loading="lazy" />
        <div class="body">
          <p class="head"><strong class="name">SuperLoTW</strong><span class="pill free">{t('sponsorFree')}</span><span class="pill fresh">{t('sponsorLoPill')}</span><span class="tagline">{t('sponsorLoTag')}</span></p>
          <ul class="chips">
            <li>{t('sponsorLoA')}</li><li>{t('sponsorLoB')}</li><li>{t('sponsorLoC')}</li><li class="feat">{t('sponsorLoD')}</li>
          </ul>
        </div>
        <a class="get" href="https://play.google.com/store/apps/details?id=com.tizianocassone.superlotw&utm_source=dxregia" target="_blank" rel="noopener noreferrer">
          <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" fill="currentColor"><path d="M5 3.500v17a1 1 0 0 0 1.500.9l14-8.500a1 1 0 0 0 0-1.800l-14-8.500A1 1 0 0 0 5 3.500z" /></svg>
          {t('sponsorLoGo')}
        </a>
        <button class="close" type="button" aria-label={t('sponsorClose')} title={t('sponsorClose')} onclick={() => close('dxregia-superlotw-banner-closed', () => { lotwHidden = true })}>×</button>
      </aside>
    {/if}
  </div>
{/if}

<style>
  .banners { position: relative; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; margin: 0 0 10px; }
  .banners.single { grid-template-columns: minmax(0, 1fr); }
  .card { position: relative; display: flex; align-items: center; gap: 12px; min-width: 0; box-sizing: border-box; padding: 8px 40px 8px 12px; border-radius: 12px; color: #fff; border: 1px solid #ffffff33; box-shadow: 0 6px 18px #0b2a3a40; }
  .aurora { background: linear-gradient(100deg, #0b4a52 0%, #1f7a6d 55%, #38a878 100%); }
  .lotw { background: linear-gradient(100deg, #10244f 0%, #1c3f86 60%, #2f63b8 100%); }
  .lotw .get { color: #14306b; }
  .icon.logo { object-fit: contain; background: none; box-shadow: none; }
  .banners:not(.single) .last-odd { grid-column: 1 / -1; }
  .telegram { background: linear-gradient(100deg, #1b5f8f 0%, #2a9fd6 60%, #5cc4ee 100%); }
  .icon { flex: none; width: 46px; height: 46px; border-radius: 12px; box-shadow: 0 3px 10px #0005; }
  .body { flex: 1; min-width: 0; }
  .head { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; margin: 0 0 4px; }
  .name { font-size: 1.1rem; line-height: 1; }
  .pill { padding: 1px 8px; border-radius: 999px; font-size: .66rem; font-weight: 800; letter-spacing: .04em; text-transform: uppercase; }
  .free { background: #f6c33a; color: #3a2a00; }
  .fresh { background: #ffd23e; color: #5a2a00; }
  .tagline { font-size: .9rem; font-weight: 650; }
  .chips { display: flex; flex-wrap: wrap; gap: 4px; margin: 0; padding: 0; list-style: none; max-height: 2.7em; overflow: hidden; }
  .chips li { padding: 0 8px; border-radius: 999px; border: 1px solid #ffffff55; background: #ffffff1f; font-size: .7rem; font-weight: 700; line-height: 1.5; }
  .chips .feat { background: #ffffff38; }
  .get { flex: none; display: inline-flex; align-items: center; gap: 6px; padding: 7px 14px; border-radius: 999px; background: #fff; color: #0b3a4a; font-size: .88rem; font-weight: 800; text-decoration: none; box-shadow: 0 3px 10px #0004; }
  .telegram .get { color: #14507a; }
  .get:hover { background: #f1fbf7; }
  .close { position: absolute; top: 6px; right: 8px; display: grid; place-items: center; width: 26px; height: 26px; min-height: 0; padding: 0; border: 0; border-radius: 50%; background: transparent; box-shadow: none; color: #fff; font-size: 1.3rem; line-height: 1; cursor: pointer; }
  .close:hover:not(:disabled) { background: #ffffff2e; transform: none; filter: none; }
  .close:active:not(:disabled) { transform: none; box-shadow: none; }
  @media (max-width: 640px) { .banners { grid-template-columns: minmax(0, 1fr); } }
  .fly { position: absolute; inset: 0; overflow: hidden; pointer-events: none; z-index: 6; border-radius: 12px; }
  .sleigh { position: absolute; top: 50%; left: 0; width: auto; margin-top: -32px; animation: cross 18s linear forwards, hover 1.4s ease-in-out infinite; filter: drop-shadow(0 3px 3px #0006); }
  @keyframes cross { from { left: -300px; } to { left: 100%; } }
  @keyframes hover { 0%, 100% { translate: 0 0; } 50% { translate: 0 -3px; } }
  .gl { animation: gallop .7s ease-in-out infinite; }
  .gl.b1, .gl.f2 { animation-direction: reverse; }
  .gl.b1, .gl.b2 { transform-origin: -13px 5px; }
  .gl.f1, .gl.f2 { transform-origin: 15px 5px; }
  @keyframes gallop { 0%, 100% { transform: rotate(-26deg); } 50% { transform: rotate(26deg); } }
</style>
