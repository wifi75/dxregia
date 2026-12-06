<script lang="ts">
  import { t, lang } from './i18n.svelte'
  import LoggerGuide from './LoggerGuide.svelte'
  import TelegramGuide from './TelegramGuide.svelte'

  let { connection }: { connection?: { Host: string; Port: number } } = $props()

  let call = $state('')
  let name = $state('')
  let qth = $state('')
  let locator = $state('')
  let email = $state('')
  let cluster = $state('logger')
  const kinds = [
    { id: 'logger', name: 'regClusterLogger', hint: 'regKindLoggerHint' },
    { id: 'dxspider', name: 'regClusterDx', hint: 'regKindDxHint' },
    { id: 'cc', name: 'regClusterCc', hint: 'regKindCcHint' },
    { id: 'ar', name: 'regClusterAr', hint: 'regKindArHint' },
  ] as const
  let website = $state('') // campo trappola: le persone non lo vedono
  let busy = $state(false)
  let sent = $state(false)
  let error = $state('')
  // Recupero dei dati di collegamento: basta il nominativo, il link arriva all'email già registrata.
  let recCall = $state('')
  let recWebsite = $state('')
  let recBusy = $state(false)
  let recDone = $state(false)
  let recError = $state('')
  async function recover(event: SubmitEvent) {
    event.preventDefault()
    if (recBusy) return
    recError = ''
    recBusy = true
    try {
      const response = await fetch('/api/register/recover', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Call: recCall, Lang: lang(), Website: recWebsite }),
      })
      if (response.ok) recDone = true
      else recError = response.status === 400 ? t('regInvalid') : t('regError')
    } catch {
      recError = t('regError')
    } finally {
      recBusy = false
    }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    if (busy) return
    error = ''
    busy = true
    try {
      const response = await fetch('/api/register', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ Call: call, Name: name, QTH: qth, Locator: locator, Email: email, Cluster: cluster, Lang: lang(), Website: website }),
      })
      if (response.ok) {
        sent = true
      } else {
        error = ({ 400: t('regInvalid'), 409: t('regTaken'), 429: t('regLimit'), 502: t('regMailFail'), 503: t('regDown') } as Record<number, string>)[response.status] ?? t('regError')
      }
    } catch {
      error = t('regError')
    } finally {
      busy = false
    }
  }
</script>

<main class="registration">
  <div class="reg-head">
    <h1>{t('regTitle')}</h1>
    {#if !sent}<p class="intro">{t('regIntro')}</p>{/if}
  </div>
  <div class="registration-form">
  {#if sent}
    <p class="done glass-panel" role="status">{t('regSent')}</p>
    <p><a href="/spots">{t('confBack')}</a></p>
  {:else}
    <p class="guide-link"><a href="#logger-guide-title">{t('regLoggerTitle')}</a></p>
    <form class="glass-panel glass-enter" onsubmit={submit}>
      <fieldset class="kinds">
        <legend>{t('regCluster')}</legend>
        {#each kinds as kind}
          <label class="kind" class:on={cluster === kind.id}>
            <input type="radio" name="cluster" value={kind.id} bind:group={cluster} disabled={busy} />
            <span class="kind-text"><strong>{t(kind.name)}</strong><small>{t(kind.hint)}</small></span>
          </label>
        {/each}
        <p class="kinds-note">{t('regClusterHint')}</p>
      </fieldset>
      <label>{t('regCall')}
        <input bind:value={call} required maxlength="10" autocapitalize="characters" autocomplete="username" spellcheck="false" style:text-transform="uppercase" disabled={busy} />
      </label>
      <label>{t('regName')}
        <input bind:value={name} required maxlength="100" autocomplete="given-name" disabled={busy} />
      </label>
      <div class="location">
        <label>{t('regQTH')}
          <input bind:value={qth} required maxlength="100" autocomplete="address-level2" disabled={busy} />
        </label>
        <label>{t('regLocator')}
          <input bind:value={locator} required maxlength="6" pattern={'[A-Ra-r]{2}[0-9]{2}([A-Xa-x]{2})?'} placeholder="JN55TE" autocapitalize="characters" spellcheck="false" style:text-transform="uppercase" disabled={busy} />
        </label>
      </div>
      <label>{t('regEmail')}
        <input type="email" bind:value={email} required maxlength="254" autocomplete="email" disabled={busy} />
        <small>{t('regNote')}</small>
      </label>
      <label class="trap" aria-hidden="true">Website
        <input bind:value={website} tabindex="-1" autocomplete="off" />
      </label>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <button disabled={busy}>{busy ? t('regSending') : t('regSubmit')}</button>
    </form>
    <section class="recover glass-panel" aria-labelledby="recover-title">
      <h2 id="recover-title">{t('recTitle')}</h2>
      {#if recDone}
        <p role="status">{t('recSent')}</p>
      {:else}
        <p>{t('recHint')}</p>
        <form onsubmit={recover}>
          <label>{t('regCall')}
            <input bind:value={recCall} required maxlength="10" autocapitalize="characters" autocomplete="username" spellcheck="false" style:text-transform="uppercase" disabled={recBusy} />
          </label>
          <label class="trap" aria-hidden="true">Website <input bind:value={recWebsite} tabindex="-1" autocomplete="off" /></label>
          <button disabled={recBusy}>{t('recSend')}</button>
        </form>
        {#if recError}<p class="error" role="alert">{recError}</p>{/if}
      {/if}
    </section>
  {/if}
  </div>
  <div class="logger-wrap"><LoggerGuide {connection} /></div>
  <div class="tg-wrap"><TelegramGuide /></div>
</main>

<style>
  .registration { width: 100%; max-width: 1080px; margin: 0 auto; padding: 24px clamp(14px, 2vw, 36px); display: grid; grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr); align-items: stretch; gap: 20px; }
  @media (max-width: 720px) { .registration { grid-template-columns: 1fr; } }
  .reg-head, .tg-wrap { grid-column: 1 / -1; }
  .reg-head { text-align: center; max-width: 720px; margin: 0 auto; }
  .registration-form, .logger-wrap { display: grid; }
  .registration-form > form, .logger-wrap > :global(aside) { align-self: stretch; }
  form, .logger-wrap :global(.logger-guide) { padding: 20px 22px; }
  h1 { margin: 0 0 .6rem; font-size: 1.6rem; color: #143a60; }
  .guide-link { margin: 0 0 1rem; }
  @media (min-width: 721px) { .guide-link { display: none; } }
  /* Sul telefono i dati per il logger non servono: gli spot si inviano dal logger sul PC. */
  @media (max-width: 720px) { .logger-wrap, .guide-link { display: none; } }
  .intro { margin: 0 0 1rem; color: #3b566d; }
  form, .done { display: grid; gap: 14px; padding: 20px 22px; align-content: start; }
  label { display: grid; gap: 4px; font-weight: 600; min-width: 0; }
  input { padding: 8px 10px; min-height: 42px; border: 1px solid #aab8c5; border-radius: 6px; font: inherit; font-weight: 450; min-width: 0; }
  .location { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: 12px; }
  @media (max-width: 440px) { .location { grid-template-columns: 1fr; } }
  small { color: #5b6e80; font-weight: 400; }
  .error { margin: 0; color: #b3261e; font-weight: 600; }
  .recover { display: grid; gap: 10px; margin-top: 16px; padding: 16px 20px; }
  .recover h2 { margin: 0; font-size: 1.05rem; color: #143a60; }
  .recover p { margin: 0; color: #3b566d; }
  .recover form { padding: 0; background: none; border: 0; box-shadow: none; display: flex; flex-wrap: wrap; align-items: end; gap: 10px; }
  .recover form label { flex: 1 1 180px; }
  .kinds { display: grid; gap: 8px; margin: 0; padding: 0; border: 0; min-width: 0; }
  .kinds legend { padding: 0; margin-bottom: 6px; font-weight: 700; color: #143a60; }
  .kind { display: flex; align-items: flex-start; gap: 10px; padding: 10px 12px; border: 1px solid #b9ccdb; border-radius: 10px; background: #ffffffa8; cursor: pointer; font-weight: 400; }
  .kind input { width: 18px; min-height: 0; margin-top: 3px; accent-color: #175c82; }
  .kind-text { display: grid; gap: 2px; min-width: 0; }
  .kind-text strong { color: #143a60; }
  .kind-text small { color: #4a6174; }
  .kind.on { border-color: #175c82; background: #e3f0f8; box-shadow: 0 0 0 2px #175c8233; }
  .kinds-note { margin: 2px 0 0; color: #3b566d; font-size: .88rem; }
  .trap { position: absolute; left: -9999px; width: 1px; height: 1px; overflow: hidden; }
  form button { justify-self: start; }
  a { color: #175c82; font-weight: 600; }
</style>
