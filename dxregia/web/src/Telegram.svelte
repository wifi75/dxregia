<script lang="ts">
  import { onMount } from 'svelte'

  type Command = { Name: string; Description: string; Action: string; Text: string }
  type Report = { Kind: string; Enabled: boolean; Time: string; Days: number[]; OnlyIfNeeded: boolean }
  const weekdays = [['Lu', 1], ['Ma', 2], ['Me', 3], ['Gi', 4], ['Ve', 5], ['Sa', 6], ['Do', 0]] as const
  type View = { Enabled: boolean; NotifyDown: boolean; NotifyBack: boolean; NotifyRequest: boolean; NotifySummary: boolean; MuteRegistration?: boolean; TokenSet: boolean; TokenEnd: string; ChatIDs: number[]; Commands: Command[]; Reports: Report[]; NotifyUpstream: boolean; Watches: string[]; UsersEnabled: boolean; BotName: string; UserCommands: Record<string, { Off: boolean; Description: string }> | null; UserCommandList: { Name: string; Command: string; Description: string; Group: string }[]; Users: { Call: string; LinkedAt: string; Watches: number }[]; ReportKinds: { Name: string; Description: string; Conditional: boolean }[]; Builtins: { Name: string; Description: string }[]; Actions: Record<string, string> }
  let { section }: { section: 'config' | 'comandi' | 'utenti' | 'ucomandi' } = $props()

  let view = $state<View>()
  let enabled = $state(false)
  let token = $state('')
  let notify = $state({ NotifyDown: false, NotifyBack: false, NotifyRequest: false, NotifySummary: false, NotifyRegistration: true })
  let chatIDs = $state<number[]>([])
  let commands = $state<Command[]>([])
  let reports = $state<Report[]>([])
  let watches = $state<string[]>([])
  let newWatch = $state('')
  let notifyUpstream = $state(false)
  let usersEnabled = $state(false)
  let botName = $state('')
  let userCmds = $state<Record<string, { Off: boolean; Description: string }>>({})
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
      const loaded = await response.json() as View
      view = loaded
      enabled = view.Enabled
      notify = { NotifyDown: view.NotifyDown, NotifyBack: view.NotifyBack, NotifyRequest: view.NotifyRequest, NotifySummary: view.NotifySummary, NotifyRegistration: !view.MuteRegistration }
      chatIDs = [...view.ChatIDs]
      watches = [...view.Watches]
      notifyUpstream = view.NotifyUpstream
      usersEnabled = view.UsersEnabled
      botName = view.BotName ?? ''
      userCmds = Object.fromEntries(view.UserCommandList.map(item => [item.Name, { Off: loaded.UserCommands?.[item.Name]?.Off ?? false, Description: loaded.UserCommands?.[item.Name]?.Description ?? '' }]))
      reports = view.ReportKinds.map(kind => {
        const saved = view!.Reports.find(item => item.Kind === kind.Name)
        return { Kind: kind.Name, Enabled: saved?.Enabled ?? false, Time: saved?.Time ?? '08:00', Days: [...(saved?.Days ?? [])], OnlyIfNeeded: kind.Conditional && (saved?.OnlyIfNeeded ?? true) }
      })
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
      await request('/api/telegram', 'PUT', { Enabled: enabled, Token: token, ChatIDs: chatIDs, Commands: commands, Reports: reports, Watches: watches, NotifyUpstream: notifyUpstream, UsersEnabled: usersEnabled, BotName: botName.trim().replace(/^@/, ''), UserCommands: Object.fromEntries(Object.entries(userCmds).filter(([, v]) => v.Off || v.Description.trim()).map(([k, v]) => [k, { Off: v.Off, Description: v.Description.trim() }])), NotifyDown: notify.NotifyDown, NotifyBack: notify.NotifyBack, NotifyRequest: notify.NotifyRequest, NotifySummary: notify.NotifySummary, MuteRegistration: !notify.NotifyRegistration }, 8000)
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

  let announce = $state('')
  async function sendAnnouncement() {
    const text = announce.trim()
    if (!text || busy) return
    busy = true
    message = error = ''
    try {
      const preview = await (await request('/api/telegram/announce', 'POST', { Text: text, Confirm: false }, 8000)).json()
      if (!preview.Recipients) { error = 'Nessun utente ha collegato Telegram: non c’è nessuno a cui scrivere.'; return }
      if (!confirm('Inviare questo annuncio a ' + preview.Recipients + ' utenti collegati?\n\n' + text)) return
      await request('/api/telegram/announce', 'POST', { Text: text, Confirm: true }, 8000)
      message = 'Annuncio in invio a ' + preview.Recipients + ' utenti.'
      announce = ''
    } catch (problem) {
      error = problem instanceof Error ? problem.message : 'Invio non riuscito.'
    } finally {
      busy = false
    }
  }

  async function unlink(call: string) {
    busy = true
    message = error = ''
    try {
      await request('/api/telegram/users/' + encodeURIComponent(call), 'DELETE', undefined, 8000)
      message = 'Collegamento di ' + call + ' rimosso.'
      await load()
    } catch (problem) {
      error = problem instanceof Error ? problem.message : 'Operazione non riuscita.'
    } finally {
      busy = false
    }
  }

  function addWatch() {
    const value = newWatch.trim().toUpperCase()
    if (/^[A-Z0-9/]{2,15}\*?$/.test(value) && !watches.includes(value) && watches.length < 20) watches = [...watches, value]
    newWatch = ''
  }

  function toggleDay(report: Report, day: number) {
    report.Days = report.Days.includes(day) ? report.Days.filter(item => item !== day) : [...report.Days, day]
  }

  async function sendNow(kind: string) {
    if (!(await save())) return
    busy = true
    message = error = ''
    try {
      await request('/api/telegram/report?kind=' + encodeURIComponent(kind), 'POST', undefined, 45000)
      message = 'Messaggio inviato: controlla Telegram.'
    } catch (problem) {
      error = problem instanceof Error ? problem.message : 'Invio non riuscito.'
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
          <label class="choice"><input type="checkbox" bind:checked={notify.NotifyRegistration} /> Nuovo utente registrato dal web (nominativo, nome, località, programma)</label>
          <label class="choice"><input type="checkbox" bind:checked={notify.NotifySummary} /> Riepilogo giornaliero del nodo (dopo le 06:00 UTC)</label>
          <label class="choice"><input type="checkbox" bind:checked={notifyUpstream} /> Novità di EA3CV: avviso appena pubblica qualcosa sul ramo mojo (controllo ogni 20 minuti)</label>
          <p class="hint">Si sommano alle email e funzionano anche senza server di posta. Gli avvisi partner usano l'attesa in minuti scelta in Server di posta › Email. Servono il bot attivo e una chat autorizzata.</p>
        </fieldset>
        <fieldset disabled={busy}>
          <legend>Allarmi spot</legend>
          <p class="hint">Quando uno di questi nominativi viene spottato, ricevi subito un messaggio, anche a portale chiuso. Usa un nominativo intero (3Y0K) o un prefisso con asterisco (K1*). Puoi gestirli anche da Telegram con <code>/alert</code>, <code>/alerts</code> e <code>/remove</code>. Dopo aver aggiunto o tolto un nominativo qui, premi Salva.</p>
          {#if watches.length === 0}<p class="hint">Nessun nominativo seguito.</p>{/if}
          <ul class="chips">
            {#each watches as item (item)}
              <li>{item} <button type="button" class="secondary" aria-label={'Smetti di seguire ' + item} onclick={() => watches = watches.filter(value => value !== item)}>×</button></li>
            {/each}
          </ul>
          <div class="row">
            <input type="text" aria-label="Nominativo da seguire" placeholder="IU3WJQ oppure K1*" maxlength="16" bind:value={newWatch} onkeydown={event => { if (event.key === 'Enter') { event.preventDefault(); addWatch() } }} />
            <button type="button" class="secondary" onclick={addWatch} disabled={watches.length >= 20}>Aggiungi</button>
          </div>
        </fieldset>
        <fieldset disabled={busy}>
          <legend>Messaggi automatici</legend>
          <p class="hint">Ogni messaggio si può chiedere anche con il suo comando (<code>/news</code>, <code>/stats</code>…). Qui scegli quali far arrivare da soli, a che ora (ora del server) e in quali giorni; senza giorni scelti arriva ogni giorno. I messaggi di controllo (partner, novità, propagazione, spedizioni, backup, risorse) partono di norma solo quando serve: per esempio il backup solo se manca o è fallito, le risorse solo se il disco o la memoria sono quasi esauriti. «Invia ora» manda sempre il messaggio.</p>
          {#each reports as report (report.Kind)}
            <div class="report">
              <label class="choice"><input type="checkbox" bind:checked={report.Enabled} /> <strong>{report.Kind}</strong> <span class="hint">{view.ReportKinds.find(kind => kind.Name === report.Kind)?.Description}</span></label>
              <div class="row when">
                <input type="time" aria-label={'Ora di ' + report.Kind} bind:value={report.Time} required />
                {#each weekdays as [label, day] (day)}
                  <button type="button" class="day" class:on={report.Days.includes(day)} aria-pressed={report.Days.includes(day)} onclick={() => toggleDay(report, day)}>{label}</button>
                {/each}
                <button type="button" class="secondary" onclick={() => sendNow(report.Kind)}>Invia ora</button>
              </div>
              {#if view.ReportKinds.find(kind => kind.Name === report.Kind)?.Conditional}
                <label class="choice small"><input type="checkbox" bind:checked={report.OnlyIfNeeded} /> Invia solo se c'è qualcosa da segnalare (altrimenti arriva sempre, anche per dire che va tutto bene)</label>
              {/if}
            </div>
          {/each}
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
{:else if section === 'utenti' || section === 'ucomandi'}
  <section class="glass-panel" aria-labelledby="tg-users">
    <h1 id="tg-users">{section === 'utenti' ? 'Utenti Telegram · Collegamento e utenti' : 'Utenti Telegram · Comandi degli utenti'}</h1>
    <p class="hint">Questa area riguarda solo gli utenti normali registrati sul nodo, ed è separata dalla gestione Telegram del sysop (gruppo «Telegram»). Il bot e il token si impostano in Telegram › Configurazione.</p>
    {#if error}<p role="alert">{error}</p>{/if}
    {#if view}
      {#if !view.Enabled}<p class="hint">Il bot non è attivo: attivalo in Telegram › Configurazione.</p>{/if}
      <form onsubmit={save}>
        {#if section === 'utenti'}
        <fieldset disabled={busy}>
          <legend>Utenti del portale</legend>
          <label class="choice"><input type="checkbox" bind:checked={usersEnabled} /> Gli utenti registrati sul nodo possono collegare il proprio Telegram</label>
          <p class="hint">Chi è registrato scrive al bot <code>/link NOMINATIVO</code>: il nodo manda un codice all'email della registrazione e la chat si collega solo se il codice torna indietro (serve il server di posta). Gli utenti possono solo seguire i propri nominativi (<code>/alert</code>), cercare spot (<code>/spot</code>) e vedere statistiche, propagazione e spedizioni: non vedono mai i tuoi comandi né i tuoi avvisi. Di ognuno si salvano solo il nominativo, l'identificativo della chat e i suoi allarmi (massimo 10). Spento di default.</p>
          <label class="field">Nome del bot (per il collegamento nel portale)
            <input type="text" maxlength="40" spellcheck="false" placeholder="DXRegia_IU3WJQ_bot" bind:value={botName} />
          </label>
          <p class="hint">Se lo scrivi, il piè di pagina del portale mostra «Bot Telegram» con il collegamento a t.me/… Compare solo con il bot attivo e gli utenti abilitati.</p>
          {#if usersEnabled && view.Users.length}
            <ul class="users">
              {#each view.Users as user (user.Call)}
                <li><strong>{user.Call}</strong> <span class="hint">collegato il {new Date(user.LinkedAt).toLocaleDateString('it-IT')} · {user.Watches} allarmi</span>
                  <button type="button" class="secondary" onclick={() => unlink(user.Call)}>Scollega</button></li>
              {/each}
            </ul>
          {:else if usersEnabled}<p class="hint">Nessun utente collegato.</p>{/if}
        </fieldset>
        <fieldset disabled={busy}>
          <legend>Annuncio agli utenti</legend>
          <p class="hint">Scrivi un messaggio e il bot lo manda a tutti gli utenti che hanno collegato Telegram (non agli altri registrati). Prima di inviare vedi a quanti arriva e devi confermare. Usalo con parsimonia: gli utenti possono silenziare il bot.</p>
          <label class="field">Testo dell’annuncio (massimo 1000 caratteri)
            <textarea rows="4" maxlength="1000" bind:value={announce} placeholder="Esempio: Novità sul portale! Se vuoi una funzione nuova scrivimi qui al bot: /suggest il tuo testo"></textarea>
          </label>
          <button type="button" onclick={sendAnnouncement} disabled={busy || !announce.trim() || !usersEnabled || !view.Enabled}>Invia a tutti gli utenti collegati</button>
        </fieldset>
        {:else}
        <fieldset disabled={busy}>
          <legend>Comandi per gli utenti</legend>
          <p class="hint">Sono i comandi che vedono gli utenti del portale, separati dai tuoi. Tutti attivi di fabbrica: togli la spunta per spegnerne uno, oppure scrivi una descrizione tua (compare nel menu «/» del bot). Collegamento, codice e aiuto restano sempre attivi.</p>
          {#if view}
            {#each [...new Set(view.UserCommandList.map(item => item.Group))] as group (group)}
              <h3 class="group">{group}</h3>
              {#each view.UserCommandList.filter(item => item.Group === group) as item (item.Name)}
                <div class="ucmd">
                  <label class="choice"><input type="checkbox" checked={!userCmds[item.Name]?.Off} onchange={event => { userCmds[item.Name].Off = !event.currentTarget.checked }} /> <code>/{item.Command}</code></label>
                  <input type="text" maxlength="80" placeholder={item.Description} bind:value={userCmds[item.Name].Description} aria-label={'Descrizione di /' + item.Command} />
                </div>
              {/each}
            {/each}
          {/if}
        </fieldset>
        {/if}
        <div class="row">
          <button disabled={busy}>Salva</button>
        </div>
      </form>
    {:else if busy}
      <p role="status">Caricamento…</p>
    {:else}
      <button type="button" class="secondary" onclick={load}>Riprova</button>
    {/if}
    {#if message}<p role="status">{message}</p>{/if}
  </section>
{:else}
  <section class="glass-panel" aria-labelledby="tg-cmd">
    <h1 id="tg-cmd">Telegram · Gestione comandi (sysop)</h1>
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
            <label>Descrizione (compare in /help) <input type="text" maxlength="100" bind:value={command.Description} /></label>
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
  .report { display: grid; gap: .4rem; padding: .5rem 0; border-top: 1px solid #d3e0ea; }
  .report:first-of-type { border-top: 0; }
  .group { margin: .6rem 0 .2rem; font-size: .9rem; color: #2a516f; }
  .ucmd { display: grid; grid-template-columns: 170px minmax(0, 1fr); gap: .6rem; align-items: center; }
  @media (max-width: 560px) { .ucmd { grid-template-columns: 1fr; } }
  .users { display: grid; gap: .4rem; margin: 0; padding: 0; list-style: none; }
  .users li { display: flex; flex-wrap: wrap; align-items: center; gap: .6rem; }
  .small { font-size: .86rem; color: #3a566c; }
  .when input[type=time] { width: 7.5rem; }
  .day { min-height: 36px; min-width: 40px; padding: 0 8px; background: transparent; color: #1d5f8c; border: 1px solid #9fb8ca; }
  .day.on { background: #1d5f8c; color: #fff; border-color: #1d5f8c; }
  .hint { margin: 0; color: #4a6174; font-size: .86rem; }
  [role='alert'] { color: #a02527; }
</style>
