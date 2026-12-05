<script lang="ts">
  import { t } from './i18n.svelte'
  let { full = false }: { full?: boolean } = $props()
  let botName = $state('')
  void fetch('/api/telegram/bot').then(async response => {
    if (response.ok) botName = (await response.json()).Name ?? ''
  }).catch(() => {})
</script>

{#if full}
  <div class="guide">
    <section class="glass-panel block">
      <h2>{t('tgCanTitle')}</h2>
      <ul><li>{t('tgCan1')}</li><li>{t('tgCan2')}</li><li>{t('tgCan3')}</li><li>{t('tgCan4')}</li></ul>
    </section>
    <section class="glass-panel block">
      <h2>{t('tgNeedTitle')}</h2>
      <ol><li>{t('tgNeed1')} <a href="/registrazione">{t('tgRegister')}</a>.</li><li>{t('tgNeed2')}</li></ol>
    </section>
    <section class="glass-panel block">
      <h2>{t('tgHowTitle')}</h2>
      <ol><li>{t('tgHow1')}</li><li>{t('tgHow2')}</li><li>{t('tgHow3')}</li><li>{t('tgHow4')}</li></ol>
      {#if botName}
        <p><a class="open" href={'https://t.me/' + botName} target="_blank" rel="noopener noreferrer">{t('tgOpen')} · @{botName}</a></p>
      {:else}
        <p class="note">{t('tgInactive')}</p>
      {/if}
    </section>
    <section class="glass-panel block">
      <h2>{t('tgThenTitle')}</h2>
      <ul class="cmds"><li>{t('tgThen1')}</li><li>{t('tgThen2')}</li><li>{t('tgThen3')}</li><li>{t('tgThen4')}</li></ul>
      <p class="note">{t('tgNote')}</p>
    </section>
  </div>
{:else if botName}
  <aside class="glass-panel block" aria-labelledby="telegram-guide-title">
    <h2 id="telegram-guide-title">{t('tgTitle')}</h2>
    <p>{t('tgIntro')}</p>
    <p><a class="open" href="/telegram">{t('tgMore')} →</a></p>
  </aside>
{/if}

<style>
  .guide { display: grid; gap: 14px; }
  .block { padding: clamp(14px, 2vw, 20px); }
  h2 { color: #143a60; font-size: 1.16rem; margin: 0 0 8px; }
  p { margin: 5px 0; color: #325369; }
  ul, ol { margin: 8px 0; padding-inline-start: 22px; color: #325369; }
  li { padding-bottom: 5px; }
  .cmds { list-style: none; padding: 0; }
  .cmds li { font-family: ui-monospace, monospace; font-size: .9rem; }
  .open { color: #175c82; font-weight: 700; }
  a { color: #175c82; font-weight: 650; }
  .note { color: #456074; font-size: .86rem; }
</style>
