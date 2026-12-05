<script lang="ts">
  import { t } from './i18n.svelte'
  import TelegramGuide from './TelegramGuide.svelte'
</script>

<main class="telegram-page">
  <h1>{t('tgTitle')}</h1>
  <p class="lead">{t('tgIntro')}</p>
  <TelegramGuide full />
</main>

<style>
  .telegram-page { width: 100%; max-width: 760px; margin: 0 auto; padding: 24px clamp(14px, 2vw, 36px); }
  .lead { margin: 0 0 1rem; color: #3b566d; }
  h1 { margin: 0 0 1rem; font-size: 1.6rem; color: #143a60; }
</style>
