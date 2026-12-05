<script lang="ts">
  import { t } from './i18n.svelte'
  let { always = false }: { always?: boolean } = $props()
  let botName = $state('')
  void fetch('/api/telegram/bot').then(async response => {
    if (response.ok) botName = (await response.json()).Name ?? ''
  }).catch(() => {})
</script>

{#if botName || always}
  <aside class="glass-panel telegram-guide" aria-labelledby="telegram-guide-title">
    <h2 id="telegram-guide-title">{t('tgTitle')}</h2>
    <p>{t('tgIntro')}</p>
    <ol>
      <li>{t('tgStep1')}</li>
      <li>{t('tgStep2')}</li>
      <li>{t('tgStep3')}</li>
    </ol>
    {#if botName}
      <p><a class="open" href={'https://t.me/' + botName} target="_blank" rel="noopener noreferrer">{t('tgOpen')} · @{botName}</a></p>
    {:else}
      <p class="note">{t('tgInactive')}</p>
    {/if}
    <p class="note">{t('tgNote')}</p>
  </aside>
{/if}

<style>
  .telegram-guide { padding: clamp(14px, 2vw, 20px); }
  h2 { color: #143a60; font-size: 1.16rem; margin: 0 0 8px; }
  p { margin: 5px 0; color: #325369; }
  ol { margin: 8px 0; padding-inline-start: 20px; color: #325369; }
  li { padding-bottom: 4px; }
  .open { color: #175c82; font-weight: 700; }
  .note { color: #456074; font-size: .84rem; }
</style>
