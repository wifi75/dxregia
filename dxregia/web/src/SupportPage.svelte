<script lang="ts">
  import { onMount } from 'svelte'
  import { lang, t } from './i18n.svelte'

  type Problem = { Code: string; Title: string; Intro: string; Steps: string[] }
  type Guide = { StepsTitle: string; Problems: Problem[] }
  let guide = $state<Guide>()
  let failed = $state(false)
  let loadedFor = ''

  async function load(code: string) {
    loadedFor = code
    try {
      const response = await fetch('/api/support-guide?lang=' + encodeURIComponent(code), { signal: AbortSignal.timeout(8000) })
      if (!response.ok) throw new Error()
      const next = await response.json()
      if (loadedFor === code) { guide = next; failed = false }
    } catch {
      if (loadedFor === code) failed = true
    }
  }

  onMount(() => { void load(lang()) })
  $effect(() => { const code = lang(); if (code !== loadedFor) void load(code) })
</script>

<main class="support-page">
  <h1>{t('supportTitle')}</h1>
  <p class="lead">{t('supportIntro')}</p>
  {#if failed && !guide}<p role="alert">{t('supportError')}</p>{/if}
  {#if guide}
    <p class="note">{t('supportPlaceholders')}</p>
    {#each guide.Problems as problem (problem.Code)}
      <details class="problem" id={problem.Code}>
        <summary>{problem.Title}</summary>
        <p>{problem.Intro}</p>
        <h2>{guide.StepsTitle}</h2>
        <ol>{#each problem.Steps as step}<li>{step}</li>{/each}</ol>
      </details>
    {/each}
    <p class="other">{t('supportOther')} <a href="/collegati">{t('navJoin')}</a></p>
  {:else if !failed}
    <p role="status">…</p>
  {/if}
</main>

<style>
  .support-page { width: 100%; max-width: 760px; margin: 0 auto; padding: 24px clamp(14px, 2vw, 36px); }
  h1 { margin: 0 0 1rem; font-size: 1.6rem; color: #143a60; }
  .lead { margin: 0 0 1rem; color: #3b566d; }
  .note { margin: 0 0 1rem; font-size: .9rem; color: #4a6174; }
  .problem { margin: 0 0 .6rem; padding: .7rem 1rem; border: 1px solid #b7cad7; border-radius: 8px; background: #fbfdff; }
  .problem summary { cursor: pointer; font-weight: 700; color: #143a60; }
  .problem p { margin: .6rem 0 0; }
  .problem h2 { margin: .9rem 0 .3rem; font-size: 1rem; }
  .problem ol { margin: 0; padding-left: 1.3rem; }
  .problem li { margin: .3rem 0; }
  .other { margin-top: 1.2rem; }
  [role='alert'] { color: #a02527; }
</style>
