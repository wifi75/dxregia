<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from './i18n.svelte'
  import LoggerGuide from './LoggerGuide.svelte'
  import TelegramGuide from './TelegramGuide.svelte'

  let { connection }: { connection?: { Host: string; Port: number } } = $props()

  let state = $state<'working' | 'ok' | 'bad' | 'expired' | 'refused' | 'pending'>('working')
  let call = $state('')
  let password = $state('')
  let host = $state('')
  let port = $state(0)
  let days = $state(2)
  let cluster = $state('logger')
  let node = $state('')
  let copied = $state(false)

  // Il link si conferma con una richiesta POST dalla pagina: i programmi che aprono i link nelle email non registrano nulla.
  onMount(async () => {
    const token = new URLSearchParams(location.search).get('token') ?? ''
    try {
      const response = await fetch('/api/register/confirm', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ Token: token }),
      })
      if (response.status === 410) { state = 'expired'; return }
      if (!response.ok) { state = 'bad'; return }
      const data = await response.json() as { Call: string; Result: string; Password?: string; Host?: string; Port?: number; Days?: number; Cluster?: string; Node?: string }
      call = data.Call
      password = data.Password ?? ''
      host = data.Host || connection?.Host || ''
      port = data.Port || connection?.Port || 0
      days = data.Days ?? 2
      cluster = data.Cluster || 'logger'
      node = data.Node ?? ''
      state = data.Result === 'Registrato' ? 'ok' : data.Result ? 'refused' : 'pending'
    } catch {
      state = 'bad'
    }
  })

  async function copyPassword() {
    try { await navigator.clipboard.writeText(password); copied = true; setTimeout(() => { copied = false }, 2000) } catch { /* appunti non disponibili */ }
  }
  function download(name: string, text: string) {
    const link = document.createElement('a')
    link.href = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }))
    link.download = name
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 1000)
  }
  const dxScript = () => `timeout 15
connect telnet ${host} ${port}
'ogin: ' '${call}'
'assword:' '${password}'
client ${node} telnet
`
  const kindName = $derived(({ dxspider: 'DXSpider', cc: 'CC Cluster', ar: 'AR-Cluster', logger: '' } as Record<string, string>)[cluster] ?? '')
  const plainData = () => `Server: ${host}
Port: ${port}
Login: ${call}
Password: ${password}
`
</script>

<main>
  <h1>{t('confTitle')}</h1>
  <p class="glass-panel box" role="status" data-state={state}>
    {#if state === 'working'}{t('confWorking')}
    {:else if state === 'ok'}{t('confOk', { call })}
    {:else if state === 'expired'}{t('confExpired')}
    {:else if state === 'refused'}{t('confRefused')}
    {:else if state === 'pending'}{t('confPending')}
    {:else}{t('confBad')}{/if}
  </p>
  {#if state === 'ok' && password}
    <section class="glass-panel creds" aria-labelledby="creds-title">
      <h2 id="creds-title">{t('credTitle')}</h2>
      <dl>
        {#if host}<div><dt>{t('credServer')}</dt><dd><code>{host}</code></dd></div>{/if}
        {#if port}<div><dt>{t('credPort')}</dt><dd><code>{port}</code></dd></div>{/if}
        <div><dt>{t('credLogin')}</dt><dd><code>{call}</code></dd></div>
        <div><dt>{t('credPassword')}</dt><dd><code class="secret">{password}</code> <button type="button" class="copy" onclick={copyPassword}>{copied ? t('credCopied') : t('credCopy')}</button></dd></div>
      </dl>
      <p class="once">{t('credOnce')}</p>
      {#if days > 0}<p class="note">{t('credExpiry', { days })}</p>{/if}
    </section>
    {#if cluster !== 'logger'}
      <section class="glass-panel creds" aria-labelledby="conf-title">
        <h2 id="conf-title">{t('regConfigTitle', { kind: kindName })}</h2>
        {#if cluster === 'dxspider' && host && port}
          <pre class="script">{dxScript()}</pre>
          <div class="files"><button type="button" onclick={() => download(node.toLowerCase() || `${call}-connect`, dxScript())}>{t('regConfigDownload')}</button></div>
        {:else}
          <p>{t('regConfigOther', { kind: kindName })}</p>
          <div class="files"><button type="button" onclick={() => download(`${call}-dxregia.txt`, plainData())}>{t('regConfigDownload')}</button></div>
        {/if}
      </section>
    {/if}
  {/if}
  {#if state === 'ok' && cluster === 'logger'}<LoggerGuide connection={host && port ? { Host: host, Port: port } : connection} {call} /><TelegramGuide />{/if}
  <p><a href="/spots">{t('confBack')}</a></p>
</main>

<style>
  main { width: 100%; max-width: 560px; margin: 0 auto; padding: 22px clamp(14px, 2vw, 36px); }
  h1 { margin: 0 0 .8rem; font-size: 1.6rem; color: #143a60; }
  .box { padding: 18px 20px; margin: 0 0 1rem; font-size: 1.05rem; line-height: 1.5; }
  .box[data-state=ok] { border-left: 5px solid #2fa36b; }
  .box[data-state=bad], .box[data-state=expired], .box[data-state=refused] { border-left: 5px solid #c5483d; }
  a { color: #175c82; font-weight: 600; }
  .creds { padding: 16px 18px; margin: 0 0 1rem; }
  .creds h2 { margin: 0 0 8px; font-size: 1.15rem; color: #143a60; }
  .creds dl { display: grid; gap: 4px; margin: 0; padding: 9px 10px; background: #ffffff8c; border: 1px solid #b9ccdb; border-radius: 8px; }
  .creds dl div { display: grid; grid-template-columns: minmax(90px, 1fr) minmax(0, 2.4fr); gap: 8px; }
  .creds dt { color: #456074; } .creds dd { margin: 0; font-weight: 650; overflow-wrap: anywhere; }
  .secret { font-size: 1.05rem; letter-spacing: .04em; }
  .copy { margin-inline-start: 6px; min-height: 28px; padding: 0 10px; font-size: .8rem; }
  .once { margin: 8px 0 0; color: #8a4b00; font-weight: 600; }
  .script { margin: 6px 0 10px; padding: 10px 12px; overflow-x: auto; background: #0f2438; color: #d6e6f5; border-radius: 8px; font-size: .85rem; }
  .files { display: flex; flex-wrap: wrap; gap: 8px; }
  .note { margin: 8px 0 0; color: #456074; font-size: .86rem; }
</style>
