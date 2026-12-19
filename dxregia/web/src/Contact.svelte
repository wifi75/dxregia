<script lang="ts">
  import { dxccFlags } from './dxccFlags'
  import { untrack } from 'svelte'
  import { t, lang, locale } from './i18n.svelte'

  let { fixedKind, node = '' }: { fixedKind?: 'message' | 'partner'; node?: string } = $props()
  let kind = $state<'message' | 'partner'>(untrack(() => fixedKind) ?? 'partner')
  let remotePassword = $state('')
  let nodeAsksPassword = $state(false)
  type Reply = { Auto?: boolean; Existing?: boolean; Connected?: boolean; Node?: string; Host?: string; Port?: number; Call?: string; Password?: string }
  let reply = $state<Reply>()
  let copied = $state(false)
  const script = $derived(reply?.Password && reply.Host ? [
    'connect telnet ' + reply.Host + ' ' + reply.Port,
    "'login' '" + reply.Call + "'",
    "'password:' '" + reply.Password + "'",
    'client ' + (reply.Node ?? '') + ' telnet',
  ].join('\n') : '')
  async function copyPassword() {
    try { await navigator.clipboard.writeText(reply?.Password ?? ''); copied = true; setTimeout(() => copied = false, 2500) } catch { /* si seleziona a mano */ }
  }
  function download() {
    if (!reply) return
    const lines = [t('cardTitle'), '', t('cardNode') + ': ' + (reply.Node ?? ''), t('cardHost') + ': ' + (reply.Host ?? ''), t('cardPort') + ': ' + (reply.Port ?? ''),
      t('cardLogin') + ': ' + (reply.Call ?? ''), t('cardPassword') + ': ' + (reply.Password ?? ''), '', ...(software === 'dxspider' ? [t('cardScript') + ':', script, ''] : [t('cardNoScript'), '']), ]
    const url = URL.createObjectURL(new Blob([lines.join('\n')], { type: 'text/plain;charset=utf-8' }))
    const link = Object.assign(document.createElement('a'), { href: url, download: 'dxregia-' + (reply.Node ?? 'nodo') + '.txt' })
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  }
  let call = $state('')
  let contact = $state('')
  let email = $state('')
  let country = $state('')
  let name = $state('')
  let software = $state('dxspider')
  let host = $state('')
  let mode = $state<'in' | 'out' | ''>('')
  const callOk = $derived(/^[A-Za-z0-9]+[0-9][A-Za-z0-9]+-([1-9]|1[0-5])$/.test(call.trim()))
  let port = $state<number>()
  let message = $state('')
  let pending = $state(false)
  let sent = $state(false)
  let problem = $state('')
  // Controllo mentre si compila: se il nodo è già registrato non serve inviare nulla.
  let existing = $state<{ Connected: boolean } | null>(null)
  let checked = ''
  async function checkNode() {
    const value = call.trim().toUpperCase()
    if (kind !== 'partner' || value === checked) return
    checked = value
    existing = null
    if (!/^[A-Z0-9]+[0-9][A-Z0-9]+-([1-9]|1[0-5])$/.test(value)) return
    try {
      const result = await fetch('/api/partner-check?call=' + encodeURIComponent(value))
      if (!result.ok || value !== checked) return
      const data = await result.json()
      existing = data.Existing ? { Connected: !!data.Connected } : null
    } catch { /* il controllo è un aiuto: l'invio lo rifà comunque */ }
  }

  // Elenco dei paesi con il nome nella lingua scelta. Serve solo al sysop per rispondere nella lingua giusta.
  const codes = [...new Set(Object.values(dxccFlags))].filter(code => /^[a-z]{2}$/.test(code) && code !== 'un')
  let countries = $derived.by(() => {
    let names: Intl.DisplayNames | undefined
    try { names = new Intl.DisplayNames([locale()], { type: 'region' }) } catch { /* ripiega sul codice */ }
    return codes
      .map(code => ({ code, label: names?.of(code.toUpperCase()) ?? code.toUpperCase() }))
      .sort((a, b) => a.label.localeCompare(b.label, locale()))
  })

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    if (pending) return
    problem = ''
    if (kind === 'partner') {
      call = call.trim().toUpperCase()
      if (!/^[A-Z0-9]+[0-9][A-Z0-9]+-([1-9]|1[0-5])$/.test(call)) { problem = t('errNodeCall'); return }
      if (!mode) { problem = t('errMode'); return }
      if (mode === 'out' && (!host.trim() || !port)) { problem = t('errHostPort'); return }
    }
    pending = true
    try {
      const result = await fetch('/api/contact', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          Kind: kind, Call: call, Contact: contact, Email: email, Country: country.toUpperCase(), Lang: lang(),
          RemotePassword: kind === 'partner' && mode === 'out' && nodeAsksPassword ? remotePassword.trim() : '', Software: kind === 'partner' ? software : '', Name: kind === 'partner' ? name : '', Host: kind === 'partner' && mode === 'out' ? host.trim() : '', Port: kind === 'partner' && mode === 'out' ? (port ?? 0) : 0, Message: message,
        }),
      })
      if (!result.ok) {
        const text = (await result.text()).trim()
        problem = result.status === 404 ? t('errUnavailable') : text === 'email-domain' ? t('errEmailDomain') : text
        return
      }
      reply = await result.json().catch(() => undefined)
      sent = true
    } catch {
      problem = t('errServer')
    } finally {
      pending = false
    }
  }
</script>

<main>
  {#if !fixedKind}<h1>{t('cTitle')}</h1>{/if}
  {#if sent}
    <div class="glass-panel done" role="status">
      {#if reply?.Existing}
        <h2>{t('existTitle')}</h2>
        <p><strong>{call}</strong> {reply.Connected ? t('existConnected') : t('existPending')}</p>
      {:else if reply?.Auto && reply.Password}
        <h2>{t('cardTitle')}</h2>
        <p>{t('cardLead')}</p>
        <dl class="card">
          <div><dt>{t('cardNode')}</dt><dd>{reply.Node}</dd></div>
          <div><dt>{t('cardHost')}</dt><dd>{reply.Host}</dd></div>
          <div><dt>{t('cardPort')}</dt><dd>{reply.Port}</dd></div>
          <div><dt>{t('cardLogin')}</dt><dd>{reply.Call}</dd></div>
          <div class="wide"><dt>{t('cardPassword')}</dt><dd class="secret">{reply.Password}</dd></div>
        </dl>
        <div class="actions">
          <button type="button" onclick={copyPassword}>{copied ? t('cardCopied') : t('cardCopy')}</button>
          <button type="button" class="secondary" onclick={download}>{t('cardDownload')}</button>
        </div>
        {#if software === 'dxspider'}
          <details open>
            <summary>{t('cardScript')}</summary>
            <pre>{script}</pre>
          </details>
        {:else}
          <p class="hint">{t('cardNoScript')}</p>
        {/if}
        <p class="hint">{t('cardNote')}</p>
      {:else}
        <h2>{t('sentTitle')}</h2>
        <p>{kind === 'partner' ? t('cAutoSent') : t('sentText')}</p>
      {/if}
      <a href="/spots">{t('back')}</a>
    </div>
  {:else}
    <form class="glass-panel glass-enter" onsubmit={submit}>
      <p class="lead">{t('cLead')}</p>

      {#if !fixedKind}
      <div class="kinds" role="radiogroup">
        <label class="kind partner" class:on={kind === 'partner'}>
          <input type="radio" name="kind" value="partner" bind:group={kind} />
          <strong>{t('cKindPartner')}</strong><span>{t('cKindPartnerHint')}</span>
        </label>
        <label class="kind message" class:on={kind === 'message'}>
          <input type="radio" name="kind" value="message" bind:group={kind} />
          <strong>{t('cKindMsg')}</strong><span>{t('cKindMsgHint')}</span>
        </label>
      </div>
      {/if}

      <fieldset>
        <legend>{t('secYou')}</legend>
        <div class="grid three">
          {#if kind === 'message'}<label>{t('fCall')} <input bind:value={call} required maxlength="12" autocapitalize="characters" spellcheck="false" /></label>{/if}
          <label>{t('fName')} <input bind:value={contact} maxlength="120" autocomplete="name" /></label>
          <label>{t('fEmail')} <input bind:value={email} type="email" required maxlength="254" autocomplete="email" /></label>
          <label>{t('fCountry')}
            <span class="country">
              {#if country && codes.includes(country)}<img src={'/flags/' + country + '.svg'} alt="" width="26" height="19" />{/if}
              <select bind:value={country} autocomplete="country">
                <option value="">{t('fCountryNone')}</option>
                {#each countries as item (item.code)}<option value={item.code}>{item.label}</option>{/each}
              </select>
            </span>
          </label>
        </div>
        <p class="hint">{t('fCountryHelp')}</p>
      </fieldset>

      {#if kind === 'partner'}
        <p class="auto" role="note">{t('cAutoNote')}</p>
        <fieldset>
          <legend>{t('secNode')}</legend>
          <label class="software">{t('fSoftware')}
            <select bind:value={software}>
              <option value="dxspider">DXSpider</option>
              <option value="cc">CC Cluster</option>
              <option value="ar">AR-Cluster</option>
              <option value="other">{t('fSoftwareOther')}</option>
            </select>
          </label>
          <div class="grid two">
            <label>{t('fNodeCall')} <input bind:value={call} onblur={checkNode} required maxlength="12" autocapitalize="characters" spellcheck="false" placeholder="PA4JJ-3" pattern={'\\s*[A-Za-z0-9]+[0-9][A-Za-z0-9]+-([1-9]|1[0-5])\\s*'} title={t('errNodeCall')} /></label>
            <label>{t('fNodeName')} <input bind:value={name} maxlength="120" required /></label>
          </div>
          <p class="hint">{t('nodeHelp')}</p>
          <fieldset class="mode">
            <legend>{t('fModeTitle')}</legend>
            <label class="check"><input type="radio" name="mode" value="in" bind:group={mode} required /> <span><strong>{callOk ? t('fModeInCall', { node: node || t('fOurNode'), call: call.trim().toUpperCase() }) : t('fModeIn')}</strong><br /><small>{callOk ? t('fModeInHintCall', { node: node || t('fOurNode'), call: call.trim().toUpperCase() }) : t('fModeInHint', { node: node || t('fOurNode') })}</small></span></label>
            <label class="check"><input type="radio" name="mode" value="out" bind:group={mode} /> <span><strong>{callOk ? t('fModeOutCall', { node: node || t('fOurNode'), call: call.trim().toUpperCase() }) : t('fModeOut')}</strong><br /><small>{callOk ? t('fModeOutHintCall', { node: node || t('fOurNode'), call: call.trim().toUpperCase() }) : t('fModeOutHint', { node: node || t('fOurNode') })}</small></span></label>
          </fieldset>
          {#if mode === 'out'}
            <div class="grid two">
              <label>{t('fHost')} <input bind:value={host} required maxlength="253" spellcheck="false" /></label>
              <label>{t('fPort')} <input type="number" bind:value={port} required min="1" max="65535" /></label>
            </div>
            <label class="check"><input type="checkbox" bind:checked={nodeAsksPassword} /> {t('fRemotePassAsk')}</label>
            {#if nodeAsksPassword}
              <label>{t('fRemotePass')} <input type="password" bind:value={remotePassword} required maxlength="72" pattern={'[A-Za-z0-9]{1,72}'} autocomplete="new-password" spellcheck="false" /></label>
            {/if}
            <p class="hint">{t('fRemotePassHelp')}</p>
          {/if}
        </fieldset>
      {/if}

      <label>{kind === 'partner' ? t('fNotes') : t('fMessage')}
        <textarea bind:value={message} maxlength="3000" rows={kind === 'partner' ? 2 : 4} required={kind === 'message'}></textarea>
      </label>
      {#if problem}<p role="alert">{problem}</p>{/if}
      {#if existing && kind === 'partner'}<p class="hint" role="status"><strong>{t('existTitle')}</strong> {existing.Connected ? t('existConnected') : t('existPending')}</p>{/if}
      <button disabled={pending || (existing !== null && kind === 'partner')}>{pending ? t('sending') : t('send')}</button>
    </form>
  {/if}
</main>

<style>
  .software { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; width: fit-content; max-width: 100%; margin-bottom: 12px; padding: 8px 12px; border: 2px solid #175c82; border-radius: 10px; background: #e3f0f8; font-weight: 700; color: #143a60; }
  .software select { width: auto; min-width: 9rem; max-width: 100%; min-height: 40px; font-size: 1rem; }
  main { width: 100%; max-width: 900px; margin: 0 auto; padding: 22px clamp(14px, 2vw, 36px); }
  h1 { margin: 0 0 14px; font-size: 1.65rem; }
  h2 { margin: 0 0 6px; font-size: 1.2rem; }
  p { margin: 0; }
  form, .done { display: grid; gap: 14px; padding: 18px 20px; }
  .lead { color: #485b6d; }
  .kinds { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr)); gap: 10px; }
  .kind { position: relative; display: grid; gap: 2px; padding: 12px 14px 12px 40px; border: 1.5px solid #b9c9d7; border-radius: 10px; background: #ffffffa6; cursor: pointer; font-weight: 450; }
  .kind input { position: absolute; left: 14px; top: 15px; min-height: auto; width: 16px; height: 16px; accent-color: #214e80; }
  .kind span { color: #485b6d; font-size: .9rem; }
  .kind.partner { border-color: #7fc7a6; background: #eefaf3; }
  .kind.message { border-color: #e6bd7a; background: #fff6e6; }
  .kind.partner.on { border-color: #1a7a55; background: #d8f3e5; box-shadow: 0 0 0 3px #1a7a5530; }
  .kind.message.on { border-color: #b4690e; background: #ffe9c2; box-shadow: 0 0 0 3px #b4690e30; }
  .kind.partner strong { color: #0f5a3e; }
  .kind.message strong { color: #8a4f06; }
  .kind.partner input { accent-color: #1a7a55; }
  .kind.message input { accent-color: #b4690e; }
  fieldset { display: grid; gap: 8px; margin: 0; padding: 0; border: 0; min-width: 0; }
  legend { padding: 0; margin-bottom: 8px; font-weight: 700; color: #143a60; }
  .grid { display: grid; gap: 10px 12px; }
  .grid.two { grid-template-columns: repeat(auto-fit, minmax(min(100%, 190px), 1fr)); }
  .grid.three { grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr)); }
  .hint { color: #485b6d; font-size: .88rem; }
  .card { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 200px), 1fr)); gap: 10px; margin: 0; }
  .card div { display: grid; gap: 2px; padding: 10px 12px; border-radius: 8px; background: #fff; border: 1px solid #c9dcec; }
  .card .wide { grid-column: 1 / -1; background: #fff7d6; border-color: #e0a21a; }
  .card dt { color: #485b6d; font-size: .82rem; font-weight: 700; text-transform: uppercase; letter-spacing: .04em; }
  .card dd { margin: 0; font-weight: 700; overflow-wrap: anywhere; }
  .card .secret { font-family: ui-monospace, Consolas, monospace; font-size: 1.1rem; user-select: all; }
  .actions { display: flex; flex-wrap: wrap; gap: 10px; }
  .secondary { background: #fff; color: #143a60; border: 1px solid #214e80; }
  details pre { margin: 8px 0 0; padding: 10px 12px; border-radius: 8px; background: #14263a; color: #e8f1f9; overflow-x: auto; user-select: all; }
  summary { cursor: pointer; font-weight: 700; color: #143a60; }
  .grid { align-items: end; }
  .auto { padding: 12px 14px; border-radius: 10px; border-left: 5px solid #1fa86b; background: #e6f6ee; color: #12301f; font-weight: 600; line-height: 1.45; }
  label { display: grid; gap: 4px; font-weight: 600; min-width: 0; }
  label.check { display: flex; align-items: center; gap: 8px; font-weight: 600; }
  label.check input { width: 18px; height: 18px; min-height: auto; accent-color: #1a7a55; }
  .country { display: flex; align-items: center; gap: 8px; }
  .country img { border: 1px solid #15263826; border-radius: 2px; object-fit: cover; }
  .country select { flex: 1; width: 100%; min-width: 0; }
  input:not([type=radio]), select, textarea { padding: 8px; min-height: 42px; border: 1px solid #aab8c5; border-radius: 6px; font: inherit; font-weight: 450; min-width: 0; }
  button { justify-self: start; }
  :focus-visible { outline: 2px solid #214e80; outline-offset: 2px; }
  [role=alert] { color: #9b2424; }
</style>
