<script lang="ts">
  import { onMount } from 'svelte'

  type Recipient = { Email: string; Lang: string; NextAt?: string; LastSent?: string }
  type Entry = { Email: string; Lang: string; Status: string; At: string; Auto: boolean }
  type State = { Enabled: boolean; Every: string; Hour: number; Day: number; Recipients: Recipient[]; Log: Entry[]; Languages: string[]; MailReady: boolean; SentToday: number; Limit: number }
  const languageNames: Record<string, string> = { it: 'Italiano', en: 'English', es: 'Español', de: 'Deutsch', fr: 'Français', pt: 'Português' }
  const weekdays: [number, string][] = [[1, 'lunedì'], [2, 'martedì'], [3, 'mercoledì'], [4, 'giovedì'], [5, 'venerdì'], [6, 'sabato'], [0, 'domenica']]
  const monthDays = Array.from({ length: 28 }, (_, index) => index + 1)
  // Passando da settimanale a mensile (o al contrario) il giorno scelto non ha più senso: si riparte dal primo.
  function everyChanged() { if (state) state.Day = 1 }
  const everyNames: Record<string, string> = { week: 'Ogni settimana', '2weeks': 'Ogni due settimane', month: 'Ogni mese' }

  let state = $state<State>()
  let error = $state('')
  let busy = $state(false)
  let sendMessage = $state('')
  let saveMessage = $state('')
  let oneEmail = $state('')
  let oneLang = $state('en')
  let newEmail = $state('')
  let newLang = $state('en')
  let previewLang = $state('en')
  let preview = $state<{ Subject: string; HTML: string }>()
  let showPreview = $state(false)

  async function load() {
    try {
      const response = await fetch('/api/invite', { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error()
      state = await response.json()
      error = ''
    } catch {
      error = 'Impossibile leggere le impostazioni degli inviti.'
    }
  }

  async function loadPreview() {
    try {
      const response = await fetch('/api/invite/preview?lang=' + encodeURIComponent(previewLang), { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (response.ok) preview = await response.json()
    } catch { /* l'anteprima è un di più */ }
  }

  async function sendNow(event: SubmitEvent) {
    event.preventDefault()
    if (busy) return
    busy = true
    sendMessage = error = ''
    try {
      const response = await fetch('/api/invite/send', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ Email: oneEmail.trim(), Lang: oneLang }), signal: AbortSignal.timeout(30000),
      })
      if (!response.ok) { error = (await response.text()).trim(); return }
      sendMessage = 'Invito inviato a ' + oneEmail.trim() + '.'
      oneEmail = ''
      await load()
    } catch {
      error = 'Impossibile inviare l’invito.'
    } finally {
      busy = false
    }
  }

  function addRecipient() {
    if (!state || !newEmail.trim()) return
    const email = newEmail.trim().toLowerCase()
    if (!state.Recipients.some(item => item.Email === email)) state.Recipients = [...state.Recipients, { Email: email, Lang: newLang }]
    newEmail = ''
  }
  function removeRecipient(email: string) {
    if (state) state.Recipients = state.Recipients.filter(item => item.Email !== email)
  }

  async function save(event: SubmitEvent) {
    event.preventDefault()
    if (!state || busy) return
    busy = true
    saveMessage = error = ''
    try {
      const response = await fetch('/api/invite', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' }, signal: AbortSignal.timeout(40000),
        body: JSON.stringify({ Enabled: state.Enabled, Every: state.Every, Day: Number(state.Day), Hour: Number(state.Hour), Recipients: state.Recipients.map(item => ({ Email: item.Email, Lang: item.Lang })) }),
      })
      if (!response.ok) { error = (await response.text()).trim(); return }
      saveMessage = 'Invio automatico salvato.'
      await load()
    } catch {
      error = 'Impossibile salvare l’invio automatico.'
    } finally {
      busy = false
    }
  }

  const when = (value?: string) => value && !value.startsWith('0001') ? new Date(value).toLocaleString('it-IT', { dateStyle: 'short', timeStyle: 'short' }) : '—'
  onMount(() => { void load(); void loadPreview() })
</script>

<section class="glass-panel" aria-labelledby="invite-title">
  <h1 id="invite-title">Invita altri nodi</h1>
  <p class="hint">Un’email già pronta, graficamente curata, che presenta in breve DXRegia, spiega che ci si può collegare in ingresso o in uscita e che il sistema manda da solo la configurazione adatta al programma del partner. Scegli tu a chi, quando e ogni quanto.</p>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if state}
    {#if !state.MailReady}<p role="alert">Il server di posta non è configurato: in Sistema › Server di posta puoi impostarlo.</p>{/if}

    <h2>Invia adesso</h2>
    <form onsubmit={sendNow}>
      <div class="row">
        <label>Email del destinatario <input type="email" bind:value={oneEmail} required maxlength="254" autocomplete="off" spellcheck="false" /></label>
        <label>Lingua
          <select bind:value={oneLang}>{#each state.Languages as code}<option value={code}>{languageNames[code] ?? code}</option>{/each}</select>
        </label>
        <button disabled={busy || !state.MailReady}>Invia</button>
      </div>
      {#if sendMessage}<p role="status">{sendMessage}</p>{/if}
      <p class="hint">Oggi hai inviato {state.SentToday} inviti su {state.Limit} possibili.</p>
    </form>

    <h2>Invio automatico</h2>
    <form onsubmit={save}>
      <fieldset disabled={busy}>
        <legend>Invia in automatico agli indirizzi dell’elenco</legend>
        <label class="choice"><input type="checkbox" bind:checked={state.Enabled} /> Attiva l’invio automatico</label>
        <div class="row">
          <label>Frequenza
            <select bind:value={state.Every} onchange={everyChanged}>{#each Object.entries(everyNames) as [value, name]}<option {value}>{name}</option>{/each}</select>
          </label>
          {#if state.Every === 'month'}
            <label>Giorno del mese
              <select bind:value={state.Day}>{#each monthDays as day}<option value={day}>{day}</option>{/each}</select>
            </label>
          {:else}
            <label>Giorno della settimana
              <select bind:value={state.Day}>{#each weekdays as [value, name]}<option {value}>{name}</option>{/each}</select>
            </label>
          {/if}
          <label>Ora (UTC)
            <select bind:value={state.Hour}>{#each Array.from({ length: 24 }, (_, hour) => hour) as hour}<option value={hour}>{String(hour).padStart(2, '0')}:00</option>{/each}</select>
          </label>
        </div>
        <p class="hint">Ogni indirizzo riceve l’email una volta per periodo, nel giorno e all’ora scelti (il giorno del mese arriva al 28, così esiste in ogni mese). Un indirizzo appena aggiunto riceve il primo invito alla prossima ora scelta. L’ora è UTC: le 10:00 UTC sono le 11:00 in Italia d’inverno.</p>
        <div class="row">
          <label>Aggiungi un indirizzo <input type="email" bind:value={newEmail} maxlength="254" autocomplete="off" spellcheck="false" /></label>
          <label>Lingua
            <select bind:value={newLang}>{#each state.Languages as code}<option value={code}>{languageNames[code] ?? code}</option>{/each}</select>
          </label>
          <button type="button" class="small" onclick={addRecipient}>Aggiungi all’elenco</button>
        </div>
        {#if state.Recipients?.length}
          <table>
            <thead><tr><th>Indirizzo</th><th>Lingua</th><th>Ultimo invio</th><th>Prossimo invio</th><th></th></tr></thead>
            <tbody>
              {#each state.Recipients ?? [] as recipient (recipient.Email)}
                <tr>
                  <td>{recipient.Email}</td>
                  <td>
                    <select bind:value={recipient.Lang} aria-label={'Lingua per ' + recipient.Email}>{#each state.Languages as code}<option value={code}>{languageNames[code] ?? code}</option>{/each}</select>
                  </td>
                  <td>{when(recipient.LastSent)}</td>
                  <td>{state.Enabled ? when(recipient.NextAt) : 'Spento'}</td>
                  <td><button type="button" class="small" onclick={() => removeRecipient(recipient.Email)}>Togli</button></td>
                </tr>
              {/each}
            </tbody>
          </table>
        {:else}
          <p class="hint">L’elenco è vuoto: aggiungi gli indirizzi a cui vuoi scrivere, per esempio quelli di liste di sysop o di club, e poi salva.</p>
        {/if}
      </fieldset>
      <button disabled={busy}>Salva</button>
      {#if saveMessage}<p role="status">{saveMessage}</p>{/if}
    </form>

    <h2>Anteprima dell’email</h2>
    <div class="row">
      <label>Lingua
        <select bind:value={previewLang} onchange={() => void loadPreview()}>{#each state.Languages as code}<option value={code}>{languageNames[code] ?? code}</option>{/each}</select>
      </label>
      <button type="button" class="small" onclick={() => showPreview = !showPreview}>{showPreview ? 'Nascondi' : 'Mostra'} l’anteprima</button>
    </div>
    {#if showPreview && preview}
      <p class="subject"><span>Oggetto:</span> {preview.Subject}</p>
      <iframe title="Anteprima dell’email di invito" sandbox="" srcdoc={preview.HTML}></iframe>
    {/if}

    <h2>Ultimi invii</h2>
    {#if state.Log?.length}
      <ul class="log">
        {#each state.Log ?? [] as entry}
          <li><strong>{entry.Email}</strong> — {entry.Status} · {when(entry.At)} · {entry.Auto ? 'automatico' : 'a mano'} · {languageNames[entry.Lang] ?? entry.Lang}</li>
        {/each}
      </ul>
    {:else}
      <p class="hint">Non hai ancora inviato inviti.</p>
    {/if}
  {:else if !error}
    <p role="status">Caricamento…</p>
  {/if}
</section>

<style>
  section h1 { margin: 0 0 .6rem; }
  h2 { margin: 1.4rem 0 .4rem; font-size: 1.05rem; }
  form { display: grid; justify-items: start; gap: .8rem; margin-top: .5rem; }
  fieldset { min-width: 0; width: min(100%, 52rem); margin: 0; padding: .75rem 1rem; border: 1px solid #b7cad7; border-radius: 8px; }
  legend { font-weight: 700; padding: 0 .35rem; }
  .row { display: flex; flex-wrap: wrap; align-items: end; gap: .8rem; margin: .4rem 0; }
  .row label { display: grid; gap: .25rem; }
  .choice { display: flex; align-items: center; gap: .55rem; margin: .35rem 0; }
  .hint { margin: .3rem 0; color: #4a6174; font-size: .9rem; max-width: 42rem; }
  .small { padding: .3rem .75rem; font-size: .88rem; }
  table { border-collapse: collapse; margin-top: .6rem; width: 100%; font-size: .92rem; }
  th, td { text-align: left; padding: .35rem .5rem; border-bottom: 1px solid #d9e3ec; }
  iframe { width: min(100%, 44rem); height: 38rem; border: 1px solid #b7cad7; border-radius: 8px; background: #fff; }
  .subject span { font-weight: 700; }
  .log { margin: .4rem 0 0; padding-left: 1.1rem; }
  [role='alert'] { color: #a02527; }
</style>
