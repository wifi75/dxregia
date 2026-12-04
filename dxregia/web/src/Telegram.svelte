<script lang="ts">
  import { onMount } from 'svelte'

  type Command = { Name: string; Description: string; Action: string; Text: string }
  type View = { Enabled: boolean; NotifyDown: boolean; NotifyBack: boolean; NotifyRequest: boolean; NotifySummary: boolean; TokenSet: boolean; TokenEnd: string; ChatIDs: number[]; Commands: Command[]; Builtins: { Name: string; Description: string }[]; Actions: Record<string, string> }
  let { section }: { section: 'config' | 'comandi' } = $props()

  let view = $state<View>()
  let enabled = $state(false)
  let token = $state('')
  let notify = $state({ NotifyDown: false, NotifyBack: false, NotifyRequest: false, NotifySummary: false })
  let chatIDs = $state<number[]>([])
  let commands = $state<Command[]>([])
  let newChat = $state('')
  let found = $state<{ ID: number; Name: string }[]>([])
  let busy = $state(false)
  let error = $state('')
  let message = $state('')

  async function load() {
    busy = true
    error = ''
    try {
      const response = await fetch('/api/telegram', { cache: 'no-store', signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error()
      view = await response.json() as View
      enabled = view.Enabled
      notify = { NotifyDown: view.NotifyDown, NotifyBack: view.NotifyBack, NotifyRequest: view.NotifyRequest, NotifySummary: view.NotifySummary }
      chatIDs = [...view.ChatIDs]
      commands = view.Commands.map(command => ({ ...command, Text: command.Text ?? '' }))
    } catch {
      error = 'Impossibile leggere la configurazione Telegram.'
    } finally {
      busy = false
    }
  }

  async function request(path: string, method: string, body?: unknown, timeout = 25000) {
    const response = await fetch(path, {
      method, signal: AbortSignal.timeout(timeout),
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    if (!response.ok) throw new Error((await response.text()).trim() || 'Operazione non riuscita.')
    return response
  }

  async function save(event?: SubmitEvent) {
    event?.preventDefault()
    if (busy) return false
    busy = true
    message = error = ''
    try {
      await request('/api/telegram', 'PUT', { Enabled: enabled, Token: token, ChatIDs: chatIDs, Commands: commands, ...notify }, 8000)
      token = ''
      message = 'Salvato.'
      await load()
      return true
    } catch (problem) {
      error = problem instanceof Error ? problem.message : 'Impossibile salvare.'
      return false
    } finally {
      busy = false
    }
  }

  async function test() {
    if (!(await save())) return
    busy = true
    message = error = ''
    try {
      await request('/api/telegram/test', 'POST')
      message = 'Messaggio di prova inviato: controlla Telegram.'
    } catch (problem) {
      error = problem instanceof Error ? problem.message : 'Invio non riuscito.'
    } finally {
      busy = false
    }
  }

  async function findChats() {
    busy = true
    message = error = ''
    try {
      found = await (await request('/api/telegram/chats', 'POST')).json()
      if (found.length === 0) error = 'Nessuna chat trovata. Scrivi un messaggio al bot su Telegram e riprova.'
    } catch (problem) {
      error = problem instanceof Error ? problem.message : 'Ricerca non riuscita.'
    } finally {
      busy = false
    }
  }

  function addChat(id: number) {
    if (Number.isSafeInteger(id) && id !== 0 && !chatIDs.includes(id) && chatIDs.length < 5) chatIDs = [...chatIDs, id]
    newChat = ''
  }

  function addCommand() {
    commands = [...commands, { Name: '', Description: '', Action: 'text', Text: '' }]
  }

  onMount(() => { void load() })
</script>

{#if section === 'config'}
  <section class="glass-panel" aria-labelledby="tg-config">
    <h1 id="tg-config">Telegram · Configurazione</h1>
    {#if error}<p role="alert">{error}</p>{/if}
    {#if view}
      <ol class="steps">
        <li>Su Telegram apri <strong>@BotFather</strong>, scrivi <code>/newbot</code> e segui le domande: ti darà un <strong>token</strong>.</li>
        <li>Incolla il token qui sotto e salva. Poi scrivi un messaggio qualsiasi al tuo bot.</li>
        <li>Premi «Cerca le mie chat» e aggiungi la tua: solo le chat autorizzate possono dare comandi.</li>
      </ol>
      <form onsubmit={save}>
        <label class="field">Token del bot
          <input type="password" autocomplete="off" spellcheck="false" maxlength="80" bind:value={token} disabled={busy}
            placeholder={view.TokenSet ? 'Token salvato (…' + view.TokenEnd + '): lascia vuoto per tenerlo' : '123456789:AA…'} />
        </label>
        <fieldset disabled={busy}>
          <legend>Chat autorizzate</legend>
          {#if chatIDs.length === 0}<p class="hint">Nessuna chat: il bot non risponderà a nessuno.</p>{/if}
          <ul class="chips">
            {#each chatIDs as id (id)}
              <li>{id} <button type="button" class="secondary" aria-label={'Rimuovi la chat ' + id} onclick={() => chatIDs = chatIDs.filter(item => item !== id)}>×</button></li>
            {/each}
          </ul>
          <div class="row">
            <input type="text" inputmode="numeric" aria-label="Identificativo della chat" placeholder="Identificativo chat" bind:value={newChat} />
            <button type="button" class="secondary" onclick={() => addChat(Number(newChat))}>Aggiungi</button>
            <button type="button" class="secondary" onclick={findChats}>Cerca le mie chat</button>
          </div>
          {#each found as chat (chat.ID)}
            <p class="found"><span>{chat.Name || 'Chat'} · {chat.ID}</span> <button type="button" class="secondary" onclick={() => addChat(chat.ID)}>Autorizza</button></p>
          {/each}
        </fieldset>
        <fieldset disabled={busy}>
          <legend>Avvisi su Telegram</legend>
          <label class="choice"><input type="checkbox" bind:checked={notify.NotifyDown} /> Un nodo partner resta scollegato</label>
          <label class="choice"><input type="checkbox" bind:checked={notify.NotifyBack} /> Un nodo partner torna collegato</label>
          <label class="choice"><input type="checkbox" bind:checked={notify.NotifyRequest} /> Nuova richiesta o messaggio dal portale</label>
          <label class="choice"><input type="checkbox" bind:checked={notify.NotifySummary} /> Riepilogo giornaliero del nodo (dopo le 06:00 UTC)</label>
          <p class="hint">Si sommano alle email e funzionano anche senza server di posta. Gli avvisi partner usano l'attesa in minuti scelta in Server di posta › Email. Servono il bot attivo e una chat autorizzata.</p>
        </fieldset>
        <label class="choice"><input type="checkbox" bind:checked={enabled} /> Bot attivo (risponde ai comandi delle chat autorizzate)</label>
        <div class="row">
          <button disabled={busy}>Salva</button>
          <button type="button" class="secondary" disabled={busy} onclick={test}>Salva e invia un messaggio di prova</button>
        </div>
      </form>
      <p class="hint">Il token resta sul server in un file riservato e non viene mai mostrato. Per cambiarlo incollane uno nuovo.</p>
    {:else if busy}
      <p role="status">Caricamento…</p>
    {:else}
      <button type="button" class="secondary" onclick={load}>Riprova</button>
    {/if}
    {#if message}<p role="status">{message}</p>{/if}
  </section>
{:else}
  <section class="glass-panel" aria-labelledby="tg-cmd">
    <h1 id="tg-cmd">Telegram · Gestione comandi</h1>
    {#if error}<p role="alert">{error}</p>{/if}
    {#if view}
      <h2>Comandi di serie</h2>
      <table>
        <thead><tr><th>Comando</th><th>Cosa fa</th></tr></thead>
        <tbody>{#each view.Builtins as item (item.Name)}<tr><td><code>/{item.Name}</code></td><td>{item.Description}</td></tr>{/each}</tbody>
      </table>
      <h2>I tuoi comandi</h2>
      <p class="hint">Scegli un nome (minuscole, numeri e «_») e cosa deve rispondere. Non eseguono comandi sul server: ogni azione è una di quelle elencate.</p>
      <form onsubmit={save}>
        {#each commands as command, index (index)}
          <fieldset class="command" disabled={busy}>
            <div class="row">
              <label>Comando <input type="text" maxlength="32" bind:value={command.Name} placeholder="frequenze" required /></label>
              <label>Azione
                <select bind:value={command.Action}>
                  {#each Object.entries(view.Actions) as [value, label] (value)}<option {value}>{label}</option>{/each}
                </select>
              </label>
              <button type="button" class="secondary" onclick={() => commands = commands.filter((_, i) => i !== index)}>Elimina</button>
            </div>
            <label>Descrizione (compare in /aiuto) <input type="text" maxlength="100" bind:value={command.Description} /></label>
            {#if command.Action === 'text'}
              <label>Testo della risposta <textarea rows="3" maxlength="1000" bind:value={command.Text}></textarea></label>
            {/if}
          </fieldset>
        {/each}
        <div class="row">
          <button type="button" class="secondary" onclick={addCommand} disabled={busy || commands.length >= 30}>Aggiungi comando</button>
          <button disabled={busy}>Salva comandi</button>
        </div>
      </form>
      {#if !view.Enabled}<p class="hint">Il bot non è attivo: attivalo in Telegram › Configurazione.</p>{/if}
    {:else if busy}
      <p role="status">Caricamento…</p>
    {:else}
      <button type="button" class="secondary" onclick={load}>Riprova</button>
    {/if}
    {#if message}<p role="status">{message}</p>{/if}
  </section>
{/if}

<style>
  section h1 { margin: 0 0 1rem; }
  h2 { margin: 1.2rem 0 .5rem; font-size: 1.05rem; }
  form { display: grid; gap: .85rem; justify-items: start; }
  .steps { margin: 0 0 1rem; padding-left: 1.2rem; display: grid; gap: .3rem; }
  .field, label { display: grid; gap: .3rem; }
  input:not([type=checkbox]), select, textarea { min-width: 0; min-height: 40px; padding: 8px 12px; color: #182636; background: #fff; border: 1px solid #9fb8ca; border-radius: 8px; font: inherit; }
  input:not([type=checkbox]):focus-visible, select:focus-visible, textarea:focus-visible, button:focus-visible { outline: 2px solid #214e80; outline-offset: 2px; }
  input[type=checkbox] { width: 20px; height: 20px; accent-color: #1f6fa8; }
  .field { width: 100%; }
  .field input { width: 100%; }
  .row input[type=text] { width: min(100%, 22rem); }
  textarea { resize: vertical; }
  fieldset { min-width: 0; width: 100%; box-sizing: border-box; margin: 0; padding: .75rem 1rem; border: 1px solid #b7cad7; border-radius: 8px; display: grid; gap: .6rem; }
  legend { font-weight: 700; padding: 0 .35rem; }
  .row { display: flex; flex-wrap: wrap; align-items: end; gap: .5rem; }
  .choice { display: flex; align-items: center; gap: .55rem; }
  .chips { display: flex; flex-wrap: wrap; gap: .4rem; margin: 0; padding: 0; list-style: none; }
  .chips li { display: inline-flex; align-items: center; gap: .4rem; padding: 0 .3rem 0 .75rem; min-height: 40px; border: 1px solid #9fb8ca; border-radius: 8px; background: #fff; font-variant-numeric: tabular-nums; }
  .chips li button.secondary { min-height: 28px; width: 28px; padding: 0; border: 0; border-radius: 6px; background: transparent; color: #5b7487; font-size: 1.1rem; line-height: 1; }
  .chips li button.secondary:hover:not(:disabled) { background: #e6f0f7; color: #a02527; }
  .found { display: flex; align-items: center; justify-content: space-between; gap: .5rem; margin: 0; }
  .command textarea, .command input[type=text] { width: 100%; }
  .command label { width: 100%; }
  .command .row label { width: auto; }
  table { width: 100%; border-collapse: collapse; }
  th, td { text-align: left; padding: .4rem .5rem; border-bottom: 1px solid #c4d6e3; }
  .hint { margin: 0; color: #4a6174; font-size: .86rem; }
  [role='alert'] { color: #a02527; }
</style>
