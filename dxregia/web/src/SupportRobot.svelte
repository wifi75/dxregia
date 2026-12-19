<script lang="ts">
  import { onMount } from 'svelte'

  type Robot = { Enabled: boolean; Hour: number; LastRun: string; Findings: Record<string, { Code: string; At: number }> | null }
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

  async function save(event: SubmitEvent) {
    event.preventDefault()
    if (!robot || busy) return
    busy = true
    message = error = ''
    try {
      const response = await fetch('/api/support-robot', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ Enabled: robot.Enabled, Hour: Number(robot.Hour) }), signal: AbortSignal.timeout(8000),
      })
      if (!response.ok) {
        error = (await response.text()).trim()
        return
      }
      message = 'Assistenza partner salvata.'
    } catch {
      error = 'Impossibile salvare l’assistenza partner.'
    } finally {
      busy = false
    }
  }

  onMount(() => { void load() })
</script>

<section class="glass-panel" aria-labelledby="support-robot">
  <h1 id="support-robot">Assistenza automatica ai partner</h1>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if robot}
    <p class="hint">Una volta al giorno il robot controlla i partner scollegati che il tuo nodo deve chiamare, legge i log e fa le prove dal nodo, e quando il problema è nella configurazione del partner gli scrive la soluzione nella sua lingua. Non scrive se il problema non è suo, e non ripete lo stesso messaggio. Le email le trovi in Rete › Storico email partner. È attiva di base.</p>
    <form onsubmit={save}>
      <fieldset disabled={busy}>
        <legend>Controllo giornaliero</legend>
        <label class="choice"><input type="checkbox" bind:checked={robot.Enabled} /> Attiva il controllo giornaliero dei partner scollegati</label>
        <label class="minutes">Ora del controllo (UTC)
          <select bind:value={robot.Hour}>
            {#each Array.from({ length: 24 }, (_, hour) => hour) as hour}<option value={hour}>{String(hour).padStart(2, '0')}:00</option>{/each}
          </select>
        </label>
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
</section>

<style>
  section h1 { margin: 0 0 1rem; }
  h2 { margin: 1.25rem 0 .4rem; font-size: 1.05rem; }
  form { display: grid; justify-items: start; gap: .85rem; margin-top: .85rem; }
  fieldset { min-width: 0; width: min(100%, 32rem); margin: 0; padding: .75rem 1rem; border: 1px solid #b7cad7; border-radius: 8px; }
  legend { font-weight: 700; padding: 0 .35rem; }
  .choice, .minutes { display: flex; align-items: center; gap: .55rem; margin: .35rem 0; }
  .hint { margin: 0; color: #4a6174; font-size: .9rem; max-width: 42rem; }
  .findings { margin: .55rem 0 0; padding-left: 1.1rem; }
  [role='alert'] { color: #a02527; }
</style>
