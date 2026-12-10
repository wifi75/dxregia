<script lang="ts">
  import { onMount } from 'svelte'

  // Pagina del pannello: accende e spegne gli effetti di festa del portale pubblico.
  type Config = { Snow: boolean; Lights: boolean; Santa: boolean; Sleigh: boolean; WireStyle: string }
  type EffectKey = 'Snow' | 'Lights' | 'Santa' | 'Sleigh'
  const wireStyles: [string, string][] = [['flow', 'Flusso'], ['comet', 'Cometa'], ['beam', 'Fascio'], ['ripple', 'Onde'], ['dots', 'Particelle'], ['neon', 'Neon']]
  const choices: [EffectKey, string, string][] = [
    ['Snow', 'Neve', 'Fiocchi che cadono su tutta la pagina.'],
    ['Lights', 'Luci di Natale', 'Una fila di lucine colorate lungo il bordo alto.'],
    ['Santa', 'Babbo Natale', 'Cammina sul bordo alto della tabella, sparisce e riappare in un altro punto senza coprire i testi.'],
    ['Sleigh', 'Slitta con la renna', 'Con due renne attraversa ogni tanto la striscia dei banner Aurora e Telegram (se li hai chiusi non passa).'],
  ]
  let config = $state<Config>({ Snow: false, Lights: false, Santa: false, Sleigh: false, WireStyle: '' })
  let loaded = $state(false)
  let busy = $state(false)
  let error = $state('')
  let message = $state('')

  async function load() {
    try {
      const response = await fetch('/api/effects', { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error()
      config = await response.json() as Config
      if (!wireStyles.some(([value]) => value === config.WireStyle)) config.WireStyle = 'comet'
      loaded = true
    } catch {
      error = 'Impossibile leggere gli effetti.'
    }
  }

  async function save(event?: SubmitEvent) {
    event?.preventDefault()
    if (busy) return
    busy = true
    error = message = ''
    try {
      const response = await fetch('/api/effects', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(config), signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error((await response.text()).trim() || 'Operazione non riuscita.')
      message = 'Salvato. Chi ha la pagina aperta li vede al prossimo aggiornamento.'
    } catch (problem) {
      error = problem instanceof Error ? problem.message : 'Impossibile salvare.'
    } finally {
      busy = false
    }
  }

  onMount(() => { void load() })
</script>

<section class="glass-panel" aria-labelledby="fx-title">
  <h1 id="fx-title">Effetti grafici</h1>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if loaded}
    <p class="hint">Scegli quali effetti mostrare sul portale pubblico. Si fermano da soli per chi ha attivato «riduci animazioni» nel proprio dispositivo.</p>
    <form onsubmit={save}>
      <fieldset disabled={busy}>
        <legend>Effetti di Natale</legend>
        {#each choices as [key, label, help] (key)}
          <label class="choice"><input type="checkbox" bind:checked={config[key]} /> <span><strong>{label}</strong><small>{help}</small></span></label>
        {/each}
      </fieldset>
      <fieldset disabled={busy}>
        <legend>Mappa della rete</legend>
        <label class="choice"><span><strong>Stile dei fili</strong><small>Come sono disegnati i collegamenti sulla mappa pubblica e in Rete › Mappa della rete. Vale per tutti i visitatori.</small>
          <select bind:value={config.WireStyle}>{#each wireStyles as [value, label] (value)}<option {value}>{label}</option>{/each}</select></span></label>
      </fieldset>
      <button disabled={busy}>Salva</button>
    </form>
  {:else if !error}
    <p role="status">Caricamento…</p>
  {/if}
  {#if message}<p role="status">{message}</p>{/if}
</section>

<style>
  section h1 { margin: 0 0 1rem; }
  form { display: grid; gap: .85rem; justify-items: start; }
  fieldset { min-width: 0; width: 100%; box-sizing: border-box; margin: 0; padding: .75rem 1rem; border: 1px solid #b7cad7; border-radius: 8px; display: grid; gap: .7rem; }
  legend { font-weight: 700; padding: 0 .35rem; }
  .choice { display: flex; align-items: flex-start; gap: .6rem; }
  .choice span { display: grid; gap: .1rem; }
  .choice small { color: #4a6174; font-size: .84rem; }
  input[type=checkbox] { width: 20px; height: 20px; margin-top: 2px; accent-color: #1f6fa8; }
  .hint { margin: 0 0 .8rem; color: #4a6174; font-size: .9rem; }
  [role='alert'] { color: #a02527; }
</style>
