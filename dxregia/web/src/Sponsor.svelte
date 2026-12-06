<script lang="ts">
  import { t, lang } from './i18n.svelte'

  // Ogni banner si può chiudere: la scelta vale 7 giorni su questo browser.
  const week = 7 * 24 * 3600 * 1000
  const hiddenNow = (key: string) => {
    try { return Date.now() - Number(localStorage.getItem(key) ?? 0) < week } catch { return false }
  }
  let auroraHidden = $state(hiddenNow('dxregia-sponsor-closed'))
  let telegramHidden = $state(hiddenNow('dxregia-telegram-banner-closed'))
  const close = (key: string, done: () => void) => {
    done()
    try { localStorage.setItem(key, String(Date.now())) } catch { /* solo una comodità */ }
  }
  const modes = ['FT8', 'FT4', 'JT65', 'Q65', 'MSK144', 'WSPR', 'PSK31', 'RTTY', 'CW', 'SSTV']
  const site = $derived('https://aurora.iu3wjq.com/' + (['it', 'es', 'de', 'fr'].includes(lang()) ? lang() : 'en') + '/')
</script>

{#if !auroraHidden || !telegramHidden}
  <div class="banners" class:single={auroraHidden || telegramHidden}>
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
  </div>
{/if}

<style>
  .banners { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; margin: 0 0 10px; }
  .banners.single { grid-template-columns: minmax(0, 1fr); }
  .card { position: relative; display: flex; align-items: center; gap: 12px; min-width: 0; box-sizing: border-box; padding: 8px 40px 8px 12px; border-radius: 12px; color: #fff; border: 1px solid #ffffff33; box-shadow: 0 6px 18px #0b2a3a40; }
  .aurora { background: linear-gradient(100deg, #0b4a52 0%, #1f7a6d 55%, #38a878 100%); }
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
  @media (max-width: 1100px) { .banners { grid-template-columns: minmax(0, 1fr); } }
</style>
