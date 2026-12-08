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

  async function save(event: SubmitEvent) {
    event.preventDefault()
    if (busy) return
    busy = true
    error = message = ''
    try {
      const response = await fetch('/api/locator-lookup', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...form, HamQTHPassword: hamPassword, QRZPassword: qrzPassword }),
      })
      if (!response.ok) { error = (await response.text()).trim(); return }
      apply(await response.json())
      message = 'Salvato. Usa «Prova» per vedere cosa risponde ogni servizio.'
    } catch {
      error = 'Impossibile salvare.'
    } finally {
      busy = false
    }
  }

  async function test() {
    if (busy) return
    busy = true
    error = message = ''
    results = []
    try {
      const response = await fetch('/api/locator-lookup/test', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ Call: testCall }),
      })
      if (!response.ok) { error = (await response.text()).trim(); return }
      results = (await response.json()).Results ?? []
    } catch {
      error = 'Prova non riuscita.'
    } finally {
      busy = false
    }
  }
</script>

<section class="glass-panel" aria-labelledby="loc-title">
  <h2 id="loc-title">Posizione dei radioamatori collegati</h2>
  <p class="intro">Con i tuoi account gratuiti HamQTH e/o QRZ.com il nodo cerca, una sola volta e con calma, il locator di chi si collega, così sulla mappa ognuno ha il suo fascio verso dove si trova davvero. Sulla mappa pubblica si vede solo il quadrato di circa 100 km, mai l’indirizzo.</p>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if message}<p role="status">{message}</p>{/if}
  <form onsubmit={save}>
    <label class="check"><input type="checkbox" bind:checked={form.Enabled} /> Cerca i locator</label>
    <div class="fields">
      <label>HamQTH · nominativo <input bind:value={form.HamQTHCall} maxlength="40" autocomplete="off" /></label>
      <label>HamQTH · password {view?.HamQTHPasswordSet ? '(salvata, lascia vuoto per tenerla)' : ''} <input type="password" bind:value={hamPassword} maxlength="200" autocomplete="new-password" /></label>
      <label>QRZ.com · utente <input bind:value={form.QRZUser} maxlength="40" autocomplete="off" /></label>
      <label>QRZ.com · password {view?.QRZPasswordSet ? '(salvata, lascia vuoto per tenerla)' : ''} <input type="password" bind:value={qrzPassword} maxlength="200" autocomplete="new-password" /></label>
    </div>
    <div class="actions"><button disabled={busy}>{busy ? 'Attendi…' : 'Salva'}</button></div>
  </form>

  <h3>Prova</h3>
  <div class="actions">
    <label>Nominativo da cercare <input bind:value={testCall} maxlength="20" placeholder="vuoto = il tuo nodo" /></label>
    <button class="secondary" type="button" disabled={busy} onclick={test}>Prova</button>
  </div>
  {#each results as result (result.Provider)}
    <p role="status" class:bad={!result.OK}><strong>{result.Provider}:</strong> {result.Message}</p>
  {/each}
  {#if view}
    <p class="muted">In memoria: {view.Cached} nominativi, {view.Found} con locator.{view.LastError ? ' Ultimo errore: ' + view.LastError : ''}</p>
  {/if}
  <p class="muted">Le password restano solo sul server, in un file riservato, e non vengono mai mostrate di nuovo. I risultati sono ricordati 30 giorni (3 se non trovati).</p>
</section>

<style>
  section { margin-top: 20px; padding: 16px; }
  h2 { margin: 0; font-size: 1.15rem; }
  h3 { margin: 22px 0 8px; font-size: 1rem; }
  .intro, .muted { color: #485b6d; margin: 6px 0; }
  form { display: grid; gap: 14px; margin-top: 10px; }
  .fields { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr)); gap: 12px 16px; }
  label { display: grid; min-width: 0; gap: 5px; font-weight: 600; }
  .check { display: flex; align-items: center; gap: 8px; }
  .actions { display: flex; flex-wrap: wrap; align-items: end; gap: 10px; }
  input:not([type=checkbox]) { min-width: 0; padding: 8px; border: 1px solid #aab8c5; border-radius: 4px; font: inherit; min-height: 44px; }
  .bad, [role=alert] { color: #9b2424; }
  :is(button,input):focus-visible { outline: 2px solid #214e80; outline-offset: 2px; }
</style>
