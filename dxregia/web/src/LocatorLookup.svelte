<script lang="ts">
  import { onMount } from 'svelte'

  type View = { Enabled: boolean; HamQTHCall: string; HamQTHKeySet: boolean; HamQTHPasswordSet: boolean; QRZUser: string; QRZPasswordSet: boolean; Cached: number; Found: number; LastError: string }
  let view = $state<View | null>(null)
  let form = $state({ Enabled: false, HamQTHCall: '', QRZUser: '' })
  let hamPassword = $state('')
  let qrzPassword = $state('')
  let testCall = $state('')
  let results = $state<{ Provider: string; OK: boolean; Message: string }[]>([])
  let busy = $state(false)
  let error = $state('')
  let message = $state('')

  function apply(next: View) {
    view = next
    form = { Enabled: next.Enabled, HamQTHCall: next.HamQTHCall, QRZUser: next.QRZUser }
    hamPassword = qrzPassword = ''
  }

  onMount(async () => {
    try {
      const response = await fetch('/api/locator-lookup', { cache: 'no-store' })
      if (!response.ok) throw new Error()
      apply(await response.json())
    } catch {
      error = 'Impossibile leggere le impostazioni.'
    }
  })

  type Result = { Provider: string; OK: boolean; Accepted: boolean; Message: string }
  let led = $state<Record<string, { tone: string; text: string }>>({})

  // Ogni servizio si salva e si verifica da solo: un errore su uno non tocca l'altro.
  async function save(provider: 'hamqth' | 'qrz', event?: Event) {
    event?.preventDefault()
    if (busy) return
    busy = true
    error = message = ''
    const name = provider === 'hamqth' ? 'HamQTH' : 'QRZ'
    led[name] = { tone: 'neutral', text: 'Verifica in corso…' }
    try {
      const response = await fetch('/api/locator-lookup', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...form, HamQTHPassword: hamPassword, QRZPassword: qrzPassword, Only: provider }),
      })
      if (!response.ok) { error = (await response.text()).trim(); delete led[name]; return }
      // Ciò che è stato scritto per l'altro servizio non è stato salvato: resta nei campi.
      const other = { HamQTHCall: form.HamQTHCall, QRZUser: form.QRZUser, hamPassword, qrzPassword }
      apply(await response.json())
      if (provider === 'hamqth') { form.QRZUser = other.QRZUser; qrzPassword = other.qrzPassword }
      else { form.HamQTHCall = other.HamQTHCall; hamPassword = other.hamPassword }
      await verify(provider)
    } catch {
      error = 'Impossibile salvare.'
      delete led[name]
    } finally {
      busy = false
    }
  }

  // Interroga davvero il servizio con l'account salvato e accende il suo LED.
  async function verify(provider: 'hamqth' | 'qrz') {
    const response = await fetch('/api/locator-lookup/test', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ Call: testCall, Provider: provider }),
    })
    if (!response.ok) { delete led[provider === 'hamqth' ? 'HamQTH' : 'QRZ']; message = (await response.text()).trim(); return }
    const results: Result[] = (await response.json()).Results ?? []
    for (const r of results) led[r.Provider] = { tone: r.OK ? 'green' : r.Accepted ? 'amber' : 'red', text: r.OK ? 'OK, a posto: ' + r.Message : r.Message }
  }

  async function test(provider: 'hamqth' | 'qrz') {
    if (busy) return
    busy = true
    error = message = ''
    try { await verify(provider) } catch { error = 'Prova non riuscita.' } finally { busy = false }
  }
</script>

<section class="glass-panel" aria-labelledby="loc-title">
  <h2 id="loc-title">Posizione dei radioamatori collegati</h2>
  <p class="intro">Con i tuoi account gratuiti HamQTH e/o QRZ.com il nodo cerca il locator di chi si collega in telnet e dei nodi partner collegati (i loro indicativi vanno a questi servizi), lo ricorda 30 giorni (3 se non lo trova) e così sulla mappa ognuno sta dove si trova. Sulla mappa pubblica si vede solo il quadrato di circa 100 km.</p>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if message}<p role="status">{message}</p>{/if}
  <form onsubmit={(event) => event.preventDefault()}>
    <label class="check"><input type="checkbox" bind:checked={form.Enabled} /> Cerca i locator dei radioamatori collegati</label>
    <div class="row">
      <span class="svc"><span class="led" data-tone={led.HamQTH?.tone ?? 'neutral'} aria-hidden="true"></span>HamQTH</span>
      <label>Nominativo <input bind:value={form.HamQTHCall} maxlength="40" autocomplete="off" /></label>
      <label>Password <input type="password" bind:value={hamPassword} maxlength="200" autocomplete="new-password" placeholder={view?.HamQTHPasswordSet ? 'salvata' : ''} /></label>
      <button type="button" disabled={busy} onclick={() => save('hamqth')}>Salva e verifica</button>
      <p class="res" data-tone={led.HamQTH?.tone ?? 'neutral'}>{led.HamQTH?.text ?? (view?.HamQTHPasswordSet ? 'Salvato, non ancora verificato.' : 'Non configurato.')}</p>
    </div>
    <div class="row">
      <span class="svc"><span class="led" data-tone={led.QRZ?.tone ?? 'neutral'} aria-hidden="true"></span>QRZ.com</span>
      <label>Utente <input bind:value={form.QRZUser} maxlength="40" autocomplete="off" /></label>
      <label>Password <input type="password" bind:value={qrzPassword} maxlength="200" autocomplete="new-password" placeholder={view?.QRZPasswordSet ? 'salvata' : ''} /></label>
      <button type="button" disabled={busy} onclick={() => save('qrz')}>Salva e verifica</button>
      <p class="res" data-tone={led.QRZ?.tone ?? 'neutral'}>{led.QRZ?.text ?? (view?.QRZPasswordSet ? 'Salvato, non ancora verificato.' : 'Non configurato.')}</p>
    </div>
    <div class="actions">
      <label class="small">Nominativo di prova <input bind:value={testCall} maxlength="20" placeholder="il tuo nodo" /></label>
      <button class="secondary" type="button" disabled={busy} onclick={() => { void test('hamqth'); }}>Riprova HamQTH</button>
      <button class="secondary" type="button" disabled={busy} onclick={() => { void test('qrz'); }}>Riprova QRZ</button>
    </div>
  </form>
  <p class="legend"><span class="led" data-tone="green" aria-hidden="true"></span>accettato e locator trovato <span class="led" data-tone="amber" aria-hidden="true"></span>accettato ma senza locator <span class="led" data-tone="red" aria-hidden="true"></span>rifiutato o non raggiungibile</p>
  {#if view}
    <p class="muted">In memoria: {view.Cached} nominativi, {view.Found} con locator.{view.LastError ? ' Ultimo errore: ' + view.LastError : ''}</p>
  {/if}
  <p class="muted">Le password restano solo sul server, in un file riservato. Risultati ricordati 30 giorni (3 se non trovati).</p>
</section>

<style>
  section { margin-top: 20px; padding: 16px; }
  h2 { margin: 0; font-size: 1.15rem; }
  .intro, .muted { color: #485b6d; margin: 6px 0; }
  form { display: grid; gap: 12px; margin-top: 10px; }
  .check { display: flex; align-items: center; gap: 8px; font-weight: 600; }
  .row { display: grid; grid-template-columns: 110px 170px 170px 140px minmax(0, 1fr); align-items: end; gap: 10px 14px; }
  .svc { display: flex; align-items: center; gap: 8px; font-weight: 700; min-height: 44px; }
  label { display: grid; min-width: 0; gap: 4px; font-weight: 600; white-space: nowrap; }
  .small input { width: 150px; }
  .actions { display: flex; flex-wrap: wrap; align-items: end; gap: 10px 14px; }
  input:not([type=checkbox]) { min-width: 0; width: 100%; box-sizing: border-box; padding: 8px; border: 1px solid #aab8c5; border-radius: 4px; font: inherit; min-height: 44px; }
  .row button { min-height: 44px; }
  .res { margin: 0; min-height: 44px; display: flex; align-items: center; font-size: .9rem; color: #485b6d; }
  .res[data-tone=green] { color: #136c43; font-weight: 600; } .res[data-tone=amber] { color: #8a5a00; } .res[data-tone=red] { color: #9b2424; }
  .led { display: inline-block; width: 13px; height: 13px; flex: 0 0 13px; border-radius: 50%; background: #708391; box-shadow: 0 0 0 3px #70839123; }
  .led[data-tone=green] { background: #1fa86b; box-shadow: 0 0 0 3px #1fa86b44, 0 0 8px #1fa86b; }
  .led[data-tone=amber] { background: #e08a1a; box-shadow: 0 0 0 3px #e08a1a33; }
  .led[data-tone=red] { background: #d23b3b; box-shadow: 0 0 0 3px #d23b3b33; }
  .legend { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 8px; margin: 8px 0; font-size: .85rem; color: #485b6d; }
  .legend .led { width: 10px; height: 10px; flex-basis: 10px; margin-left: 10px; }
  [role=alert] { color: #9b2424; }
  :is(button,input):focus-visible { outline: 2px solid #214e80; outline-offset: 2px; }
  @media (max-width: 760px) { .row { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); } .svc, .res { grid-column: 1 / -1; } }
</style>
