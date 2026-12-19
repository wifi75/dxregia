<script lang="ts">
  import { onMount } from 'svelte'

  type Robot = { Enabled: boolean; Hours: number[]; LastRun: string; Findings: Record<string, { Code: string; At: number }> | null }
  const causes: Record<string, string> = {
    'no-host': 'Non ha indicato l’host: deve chiamarci lui',
    dns: 'Il nome dell’host non si risolve',
    private: 'Indirizzo privato, non raggiungibile da fuori',
    'cdn-proxy': 'Dietro un proxy Cloudflare che non inoltra il telnet',
    'port-refused': 'Porta chiusa',
    'port-timeout': 'Nessuna risposta: firewall o porta non aperta',
    'no-login-prompt': 'Porta aperta ma nessun nodo risponde al login',
    'password-rejected': 'Arriva fino a noi ma la password viene rifiutata',
    'password-missing': 'Si collega ma non invia la password',
    'wrong-callsign': 'Si presenta con un nominativo diverso da quello registrato',
    reachable: 'Il nodo risponde: controlla password e indicativo',
  }
  type Item = { Code: string; Subject: string; Title: string; Intro: string; Steps: string[] }
  type Catalog = { Lang: string; Languages: string[]; StepsTitle: string; ResolvedSubject: string; ResolvedText: string; Problems: Item[] }
  const languageNames: Record<string, string> = { it: 'Italiano', en: 'English', es: 'Español', de: 'Deutsch', fr: 'Français', pt: 'Português' }
  // Una sola stringa: il traduttore del pannello lavora su un nodo di testo intero.
  const catalogHint = 'Ogni problema ha la sua email, nella lingua del partner. Qui leggi i testi veri; le parole tra graffe ({call}, {node}, {host}, {port}…) il robot le sostituisce con i dati di quel partner.'
  let catalog = $state<Catalog>()
  let catalogLang = $state('it')
  async function loadCatalog() {
    try {
      const response = await fetch('/api/support-robot/catalog?lang=' + encodeURIComponent(catalogLang), { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (response.ok) catalog = await response.json()
    } catch { /* l'elenco è un di più: se non arriva il resto della pagina funziona lo stesso */ }
  }
  let robot = $state<Robot>()
  let busy = $state(false)
  let error = $state('')
  let message = $state('')

  async function load() {
    try {
      const response = await fetch('/api/support-robot', { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error()
      robot = await response.json()
      error = ''
    } catch {
      error = 'Impossibile leggere lo stato dell’assistenza automatica.'
    }
  }

  const maxChecks = 8
  function addCheck() {
    if (!robot || robot.Hours.length >= maxChecks) return
    const taken = new Set(robot.Hours.map(Number))
    const free = Array.from({ length: 24 }, (_, hour) => hour).find(hour => hour > Math.max(...taken) && !taken.has(hour)) ?? Array.from({ length: 24 }, (_, hour) => hour).find(hour => !taken.has(hour)) ?? 0
    robot.Hours = [...robot.Hours, free]
  }
  function removeCheck(index: number) {
    if (!robot || robot.Hours.length <= 1) return
    robot.Hours = robot.Hours.filter((_, position) => position !== index)
  }

  async function save(event: SubmitEvent) {
    event.preventDefault()
    if (!robot || busy) return
    busy = true
    message = error = ''
    try {
      const response = await fetch('/api/support-robot', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ Enabled: robot.Enabled, Hours: robot.Hours.map(Number) }), signal: AbortSignal.timeout(8000),
      })
      if (!response.ok) {
        error = (await response.text()).trim()
        return
      }
      message = 'Assistenza partner salvata.'
      await load()
    } catch {
      error = 'Impossibile salvare l’assistenza partner.'
    } finally {
      busy = false
    }
  }

  onMount(() => { void load(); void loadCatalog() })
</script>

<section class="glass-panel" aria-labelledby="support-robot">
  <h1 id="support-robot">Assistenza automatica ai partner</h1>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if robot}
    <p class="hint">Ogni giorno, agli orari che scegli, il robot controlla i partner scollegati che il tuo nodo deve chiamare, legge i log e fa le prove dal nodo, e quando il problema è nella configurazione del partner gli scrive la soluzione nella sua lingua. Non scrive se il problema non è suo, e non ripete lo stesso messaggio: più controlli al giorno servono a scoprire prima i problemi, non a mandare più email. Le email le trovi in Rete › Storico email partner. È attiva di base.</p>
    <form onsubmit={save}>
      <fieldset disabled={busy}>
        <legend>Controllo giornaliero</legend>
        <label class="choice"><input type="checkbox" bind:checked={robot.Enabled} /> Attiva il controllo giornaliero dei partner scollegati</label>
        <p class="hint">Orari dei controlli (UTC). Puoi averne da 1 a 8 al giorno.</p>
        {#each robot.Hours as _, index}
          <div class="check">
            <label class="minutes">Controllo {index + 1}
              <select bind:value={robot.Hours[index]}>
                {#each Array.from({ length: 24 }, (_, hour) => hour) as hour}<option value={hour}>{String(hour).padStart(2, '0')}:00</option>{/each}
              </select>
            </label>
            <button type="button" class="small" disabled={robot.Hours.length <= 1} onclick={() => removeCheck(index)}>Togli</button>
          </div>
        {/each}
        <button type="button" class="small" disabled={robot.Hours.length >= maxChecks} onclick={addCheck}>Aggiungi un controllo</button>
      </fieldset>
      <button disabled={busy}>Salva</button>
      {#if message}<p role="status">{message}</p>{/if}
    </form>
    <h2>Ultimo giro</h2>
    {#if robot.LastRun}<p class="hint">Ultimo controllo: {robot.LastRun}</p>{:else}<p class="hint">Il primo controllo non è ancora stato fatto.</p>{/if}
    {#if robot.Findings && Object.keys(robot.Findings).length}
      <ul class="findings">
        {#each Object.entries(robot.Findings).sort(([a], [b]) => a.localeCompare(b)) as [call, finding]}
          <li><strong>{call}</strong> — {causes[finding.Code] ?? finding.Code}</li>
        {/each}
      </ul>
    {:else if robot.LastRun}
      <p class="hint">Nessun partner da assistere nell’ultimo controllo.</p>
    {/if}
  {:else if !error}
    <p role="status">Caricamento…</p>
  {/if}
  {#if catalog}
    <h2>Problemi che il robot riconosce e cosa scrive al partner</h2>
    <p class="hint">{catalogHint}</p>
    <label class="minutes">Lingua dei testi
      <select bind:value={catalogLang} onchange={() => void loadCatalog()}>
        {#each catalog.Languages as code}<option value={code}>{languageNames[code] ?? code}</option>{/each}
      </select>
    </label>
    <ol class="catalog">
      {#each catalog.Problems as problem (problem.Code)}
        <li>
          <details>
            <summary><strong>{causes[problem.Code] ?? problem.Code}</strong></summary>
            <p class="subject"><span>Oggetto:</span> {problem.Subject}</p>
            <p>{problem.Intro}</p>
            <p class="steps-title">{catalog.StepsTitle}</p>
            <ul>{#each problem.Steps as step}<li>{step}</li>{/each}</ul>
          </details>
        </li>
      {/each}
      <li>
        <details>
          <summary><strong>Quando il partner torna collegato</strong></summary>
          <p class="subject"><span>Oggetto:</span> {catalog.ResolvedSubject}</p>
          <p>{catalog.ResolvedText}</p>
        </details>
      </li>
    </ol>
  {/if}
</section>

<style>
  section h1 { margin: 0 0 1rem; }
  h2 { margin: 1.25rem 0 .4rem; font-size: 1.05rem; }
  form { display: grid; justify-items: start; gap: .85rem; margin-top: .85rem; }
  fieldset { min-width: 0; width: min(100%, 32rem); margin: 0; padding: .75rem 1rem; border: 1px solid #b7cad7; border-radius: 8px; }
  legend { font-weight: 700; padding: 0 .35rem; }
  .choice, .minutes { display: flex; align-items: center; gap: .55rem; margin: .35rem 0; }
  .hint { margin: 0; color: #4a6174; font-size: .9rem; max-width: 42rem; }
  .check { display: flex; align-items: center; gap: .8rem; margin: .35rem 0; }
  .small { padding: .3rem .75rem; font-size: .88rem; }
  .findings { margin: .55rem 0 0; padding-left: 1.1rem; }
  .catalog { margin: .8rem 0 0; padding-left: 1.3rem; max-width: 46rem; }
  .catalog li { margin: .45rem 0; }
  .catalog details { border: 1px solid #b7cad7; border-radius: 8px; padding: .5rem .8rem; background: #fbfdff; }
  .catalog summary { cursor: pointer; }
  .catalog p { margin: .5rem 0 0; }
  .catalog ul { margin: .3rem 0 0; padding-left: 1.2rem; }
  .subject span, .steps-title { font-weight: 700; }
  [role='alert'] { color: #a02527; }
</style>
