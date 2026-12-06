<script lang="ts">
  import { onMount } from 'svelte'
  import { readSetupImport } from './setupImport'
  import type { SetupFields } from './setupImport'

  let available = $state(false)
  let alreadySaved = $state(false)
  let fixedPort = $state(false)
  let result = $state<{ started: boolean; port: number }>()
  let { onSaved }: { onSaved: () => void } = $props()
  let pending = $state(false)
  let error = $state('')
  let form = $state<SetupFields>({
    node: '', sysop: '', locator: '', port: 7300, name: '', qth: '', email: '', advertisedHost: '',
  })
  let profile = $state<SetupFields>()
  let profileDraft = $state<SetupFields>()
  let profileError = $state('')
  let profileMessage = $state('')
  let savingProfile = $state(false)
  let postponed = $state(false)
  let imported = $state('')
  let step = $state(1)
  const dash = (value?: string | number) => (value === undefined || value === '' ? '—' : String(value))
  const coords = $derived(profile && profile.latitude !== undefined && profile.longitude !== undefined && (profile.latitude !== 0 || profile.longitude !== 0) ? [Number(profile.latitude).toFixed(6), Number(profile.longitude).toFixed(6)] : undefined)

  async function importConfig(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    if (!file) return
    error = ''
    imported = ''
    try {
      if (file.size > 256 * 1024) throw new Error('Il file supera 256 KB.')
      const fields = readSetupImport(await file.text())
      if (fixedPort) delete fields.port
      form = { ...form, ...fields }
      imported = 'Campi riconosciuti: ' + Object.keys(fields).length + '. Controlla i valori prima di applicare.'
    } catch (reason) {
      error = reason instanceof Error ? reason.message : 'Impossibile leggere il file.'
    } finally {
      input.value = ''
    }
  }

  onMount(async () => {
    try {
      const [response, savedProfile] = await Promise.all([
        fetch('/api/setup', { cache: 'no-store' }), fetch('/api/node-settings', { cache: 'no-store' }),
      ])
      if (savedProfile.ok && savedProfile.status !== 204) profile = await savedProfile.json()
      if (response.ok && response.headers.get('content-type')?.includes('application/json')) {
        const setup = await response.json()
        available = setup.available === true
        fixedPort = setup.fixedPort === true
        if (setup.suggestedPort) form.port = setup.suggestedPort
        if (setup.saved) {
          form = { ...form, ...setup.saved }
          alreadySaved = true
        }
      }
    } catch {
      // The diagnostic page can run without the setup service.
    }
  })

  function exportSettings() {
    if (!profile) return
    const objectURL = URL.createObjectURL(new Blob([JSON.stringify(profile, null, 2)], { type: 'application/json' }))
    const link = document.createElement('a')
    link.href = objectURL
    link.download = 'dxregia-config.json'
    link.click()
    setTimeout(() => URL.revokeObjectURL(objectURL), 1000)
  }

  function editProfile() {
    if (!profile) return
    profileDraft = { ...profile }
    profileError = ''
    profileMessage = ''
  }

  async function updateProfile(event: SubmitEvent) {
    event.preventDefault()
    if (!profileDraft || savingProfile) return
    savingProfile = true
    profileError = ''
    try {
      const response = await fetch('/api/node-settings', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(profileDraft),
      })
      if (!response.ok) {
        profileError = (await response.text()).trim() || 'Impossibile salvare il profilo.'
        return
      }
      profile = await response.json()
      profileDraft = undefined
      profileMessage = 'Profilo salvato. DXSpider lo legge al prossimo aggiornamento.'
    } catch {
      profileError = 'Il servizio non risponde.'
    } finally {
      savingProfile = false
    }
  }

  async function save(event: SubmitEvent) {
    event.preventDefault()
    if (pending) return
    if (step === 1 && !alreadySaved) {
      step = 2
      return
    }
    pending = true
    error = ''
    try {
      const response = await fetch('/api/setup', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(form),
      })
      if (!response.ok) {
        if (response.status === 503) alreadySaved = true
        error = (await response.text()).trim() || 'Salvataggio non riuscito.'
        return
      }
      result = await response.json()
      profile = { ...form }
      onSaved()
      available = false
    } catch {
      error = 'Il pannello non riesce a raggiungere il servizio di configurazione.'
    } finally {
      pending = false
    }
  }
</script>

{#if available || result || profile}
  <section class="glass-panel sysop" aria-labelledby="setup-title">
    {#if result}
      <h2 id="setup-title">Configurazione completata</h2>
      <p role="status" class="ok">{result.started ? 'DXSpider è attivo su 127.0.0.1:' + result.port + '.' : 'Configurazione DXSpider salvata.'}</p>
    {:else if available}
      <header class="head">
        <div>
          <h2 id="setup-title">Prima configurazione del nodo</h2>
          <p class="lead">Servono pochi dati: chi sei e come si chiama il tuo nodo. Dopo il salvataggio questa pagina diventa la scheda del tuo sysop, con tutti i dati sempre consultabili.</p>
        </div>
        <ol class="steps" aria-label="Passi">
          <li class:on={step === 1 || alreadySaved}><span>1</span> Identità</li>
          <li class:on={step === 2 || alreadySaved}><span>2</span> Rete</li>
        </ol>
      </header>
      {#if postponed}
        <p>Configurazione rimandata. Puoi riprenderla da qui.</p>
        <button type="button" onclick={() => postponed = false}>Riprendi configurazione</button>
      {:else}
        {#if !alreadySaved}
          <details class="import">
            <summary>Ho già un nodo DXSpider: importa la configurazione</summary>
            <label>File di configurazione <input type="file" accept=".pm,.json,.conf,.txt" onchange={importConfig} /></label>
            <p class="hint">Puoi scegliere prima DXVars.pm e poi Listeners.pm. I dati importati compilano il modulo e puoi correggerli prima di salvare.</p>
          </details>
          {#if imported}<p role="status" class="ok">{imported}</p>{/if}
        {/if}
        <form onsubmit={save}>
          {#if step === 1 && !alreadySaved}
            <h3>Passo 1 · Il nodo e il sysop</h3>
            <div class="fields">
              <label>Nominativo del nodo <small>con il suffisso, ad esempio IU3ABC-2</small><input bind:value={form.node} maxlength="12" required placeholder="IU3ABC-2" /></label>
              <label>Indicativo del sysop <small>il tuo nominativo</small><input bind:value={form.sysop} maxlength="12" required placeholder="IU3ABC" /></label>
              <label>Nome del sysop<input bind:value={form.name} maxlength="120" /></label>
              <label>Email del sysop<input type="email" bind:value={form.email} maxlength="254" /></label>
              <label>Località (QTH)<input bind:value={form.qth} maxlength="120" /></label>
              <label>Locator <small>6 caratteri, ad esempio JN55AA</small><input bind:value={form.locator} maxlength="6" required placeholder="JN55AA" /></label>
              <label>Latitudine <small>facoltativa</small><input type="number" bind:value={form.latitude} min="-90" max="90" step="any" /></label>
              <label>Longitudine <small>facoltativa</small><input type="number" bind:value={form.longitude} min="-180" max="180" step="any" /></label>
            </div>
            <p class="hint">Se lasci vuote le coordinate si usa il centro del locator. Nominativo del nodo, indicativo del sysop e porta non si cambiano più dopo la prima configurazione.</p>
          {:else}
            <h3>Passo 2 · Rete e avvio</h3>
            <p class="hint">Nodo {form.node} · Sysop {form.sysop} · Locator {form.locator}</p>
            <div class="fields">
              <label>Host pubblico <small>l’indirizzo con cui gli altri raggiungono il tuo nodo</small><input bind:value={form.advertisedHost} maxlength="253" readonly={alreadySaved} placeholder="cluster.example.org" /></label>
              <label>Porta Telnet <small>{fixedPort ? 'fissata dall’installatore' : 'la porta su cui ricevi gli utenti'}</small><input type="number" bind:value={form.port} min="1" max="65535" readonly={alreadySaved || fixedPort} required /></label>
            </div>
            {#if fixedPort}<p class="hint">La porta Telnet corrisponde a quella pubblicata dall’installatore.</p>{/if}
            <p class="hint">Il servizio web del pannello usa la porta {window.location.port || (window.location.protocol === 'https:' ? '443' : '80')} in questa sessione.</p>
          {/if}
          {#if error}<p class="error" role="alert">{error}</p>{/if}
          <div class="actions">
            {#if step === 2 && !alreadySaved}<button class="secondary" type="button" onclick={() => step = 1}>Indietro</button>{/if}
            <button disabled={pending}>{pending ? 'Configurazione in corso…' : alreadySaved ? 'Riprova avvio' : step === 1 ? 'Continua' : 'Applica configurazione'}</button>
            {#if !alreadySaved}<button class="secondary" type="button" onclick={() => postponed = true}>Configura più tardi</button>{/if}
          </div>
        </form>
      {/if}
    {:else if profile}
      <header class="head">
        <div>
          <h2 id="setup-title">Il mio nodo e il mio sysop</h2>
          <p class="lead">Questi sono i dati con cui il nodo si presenta agli altri. Quelli con il lucchetto restano fissi dopo la prima configurazione.</p>
        </div>
        <span class="badge">{profile.node}</span>
      </header>
      {#if profileMessage}<p role="status" class="ok">{profileMessage}</p>{/if}
      {#if profileDraft}
        <form onsubmit={updateProfile}>
          <div class="fields">
            <label>Nome del sysop<input bind:value={profileDraft.name} maxlength="120" /></label>
            <label>Email<input type="email" bind:value={profileDraft.email} maxlength="254" /></label>
            <label>Località (QTH)<input bind:value={profileDraft.qth} maxlength="120" /></label>
            <label>Locator<input bind:value={profileDraft.locator} maxlength="6" required /></label>
            <label>Latitudine<input type="number" bind:value={profileDraft.latitude} min="-90" max="90" step="any" /></label>
            <label>Longitudine<input type="number" bind:value={profileDraft.longitude} min="-180" max="180" step="any" /></label>
            <label>Host pubblico<input bind:value={profileDraft.advertisedHost} maxlength="253" /></label>
          </div>
          <p class="hint">Lascia vuote entrambe le coordinate per calcolarle dal locator.</p>
          {#if profileError}<p class="error" role="alert">{profileError}</p>{/if}
          <div class="actions">
            <button disabled={savingProfile}>{savingProfile ? 'Salvataggio…' : 'Salva profilo'}</button>
            <button type="button" class="secondary" disabled={savingProfile} onclick={() => profileDraft = undefined}>Annulla</button>
          </div>
        </form>
      {:else}
        <div class="cards">
          <article class="card">
            <h3>Il nodo</h3>
            <dl>
              <div><dt>Nominativo del nodo <span class="lock" title="Fissato alla prima configurazione">🔒</span></dt><dd>{profile.node}</dd></div>
              <div><dt>Porta Telnet <span class="lock" title="Fissata alla prima configurazione">🔒</span></dt><dd>{profile.port}</dd></div>
              <div><dt>Host pubblico</dt><dd>{dash(profile.advertisedHost)}</dd></div>
              <div><dt>Locator</dt><dd>{dash(profile.locator)}</dd></div>
            </dl>
          </article>
          <article class="card">
            <h3>Il sysop</h3>
            <dl>
              <div><dt>Indicativo <span class="lock" title="Fissato alla prima configurazione">🔒</span></dt><dd>{profile.sysop}</dd></div>
              <div><dt>Nome</dt><dd>{dash(profile.name)}</dd></div>
              <div><dt>Email</dt><dd>{dash(profile.email)}</dd></div>
              <div><dt>Località (QTH)</dt><dd>{dash(profile.qth)}</dd></div>
              <div><dt>Coordinate</dt><dd>{coords ? coords.join(', ') : 'calcolate dal locator'}</dd></div>
            </dl>
          </article>
        </div>
        <details class="written">
          <summary>Come è scritto nel nodo (DXVars.pm)</summary>
          <pre>$mycall = '{profile.node}';
$myalias = '{profile.sysop}';
$mylocator = '{profile.locator}';
$myname = '{profile.name || profile.sysop}';
$myqth = '{profile.qth || profile.locator}';
$myemail = '{profile.email ?? ''}';
$mylatitude = {coords ? coords[0] : '(dal locator)'};
$mylongitude = {coords ? coords[1] : '(dal locator)'};</pre>
          <p class="hint">DXSpider legge questi valori all’avvio. Le modifiche fatte qui arrivano al nodo al prossimo aggiornamento.</p>
        </details>
        <div class="actions">
          <button type="button" onclick={editProfile}>Modifica i dati</button>
          <button type="button" class="secondary" onclick={exportSettings}>Scarica configurazione JSON</button>
        </div>
      {/if}
    {/if}
  </section>
{/if}

<style>
  section { margin-top: 20px; padding: 18px; }
  h2 { margin: 0 0 6px; font-size: 1.25rem; color: #143a60; }
  h3 { margin: 14px 0 8px; font-size: 1rem; }
  .head { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; flex-wrap: wrap; margin-bottom: 8px; }
  .lead { margin: 0; color: #456074; max-width: 60ch; }
  .badge { padding: 4px 12px; border-radius: 999px; background: #143a60; color: #fff; font-weight: 700; letter-spacing: .03em; }
  .steps { display: flex; gap: 8px; margin: 0; padding: 0; list-style: none; }
  .steps li { display: flex; align-items: center; gap: 6px; padding: 4px 12px 4px 6px; border-radius: 999px; background: #e3ecf4; color: #5b6e80; font-weight: 650; font-size: .88rem; }
  .steps li span { display: grid; place-items: center; width: 22px; height: 22px; border-radius: 50%; background: #b9ccdb; color: #fff; font-size: .8rem; }
  .steps li.on { background: #dcebf6; color: #143a60; }
  .steps li.on span { background: #175c82; }
  .fields { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 230px), 1fr)); gap: 12px 16px; }
  label { display: grid; gap: 4px; font-weight: 650; }
  label small { color: #5b6e80; font-weight: 500; }
  input { color: #182636; border: 1px solid #aab8c5; border-radius: 6px; min-height: 44px; padding: 8px; font: inherit; }
  input[readonly] { background: #eef3f8; color: #5b6e80; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 14px; }
  :is(button, input):focus-visible { outline: 2px solid #214e80; outline-offset: 3px; }
  button:disabled { opacity: .7; cursor: wait; }
  .import { margin-bottom: 14px; padding: 10px; border: 1px solid #d7dfe7; border-radius: 8px; }
  .import summary { cursor: pointer; font-weight: 650; }
  .import label { margin-top: 8px; }
  .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr)); gap: 14px; margin-top: 10px; }
  .card { padding: 14px 16px; border: 1px solid #b9ccdb; border-radius: 12px; background: #ffffff8c; }
  .card h3 { margin: 0 0 8px; color: #143a60; }
  dl { display: grid; gap: 8px; margin: 0; }
  dl div { display: grid; grid-template-columns: minmax(120px, 1fr) minmax(0, 1.6fr); gap: 8px; padding-bottom: 6px; border-bottom: 1px solid #dbe6ee; }
  dt { color: #485b6d; font-size: .88rem; }
  dd { margin: 0; font-weight: 650; overflow-wrap: anywhere; }
  .lock { font-size: .8rem; }
  .written { margin-top: 14px; padding: 10px 12px; border: 1px solid #d7dfe7; border-radius: 8px; }
  .written summary { cursor: pointer; font-weight: 650; }
  pre { margin: 8px 0; padding: 10px 12px; overflow-x: auto; background: #0f2438; color: #d6e6f5; border-radius: 8px; font-size: .85rem; }
  .hint { margin: 6px 0 0; color: #5b6e80; font-size: .88rem; }
  .ok { color: #167b50; font-weight: 650; }
  .error { color: #9b2424; }
</style>
