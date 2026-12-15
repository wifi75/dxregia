<script lang="ts">
  import { untrack } from 'svelte'
  import { t } from './i18n.svelte'
  import type { Key } from './translations'
  import Contact from './Contact.svelte'
  import Register from './Register.svelte'

  // Un solo ingresso per chi vuole collegarsi: tre scelte chiare, poi il modulo giusto.
  let { start = null, registrationOpen = true, connection, node = '' }: { start?: 'ham' | 'node' | 'msg' | null; registrationOpen?: boolean; connection?: { Host: string; Port: number }; node?: string } = $props()
  type Choice = 'ham' | 'node' | 'msg'
  type Card = { id: Choice; title: Key; text: Key }
  let choice = $state<Choice | null>(untrack(() => (start && (start !== 'ham' || registrationOpen) ? start : null)))
  // /registrazione: la scheda radioamatore compare solo dopo la risposta di /api/register/status.
  let waitingHam = untrack(() => start === 'ham')
  $effect(() => {
    if (waitingHam && registrationOpen && choice === null) { choice = 'ham'; waitingHam = false }
  })
  const cards = $derived<Card[]>([
    ...(registrationOpen ? [{ id: 'ham' as const, title: 'joinHamTitle' as const, text: 'joinHamText' as const }] : []),
    { id: 'node', title: 'joinNodeTitle', text: 'joinNodeText' },
    { id: 'msg', title: 'joinMsgTitle', text: 'joinMsgText' },
  ])
</script>

<section class="join">
  <h1>{t('joinTitle')}</h1>
  <p class="lead">{t('joinIntro')}</p>
  <div class="cards" role="radiogroup" aria-label={t('joinTitle')}>
    {#each cards as card (card.id)}
      <button type="button" class="card {card.id}" class:on={choice === card.id} role="radio" aria-checked={choice === card.id} onclick={() => { choice = card.id }}>
        <strong>{t(card.title)}</strong><span>{t(card.text)}</span>
      </button>
    {/each}
  </div>
</section>

{#if choice === 'ham'}
  <Register {connection} />
{:else if choice === 'node'}
  <Contact fixedKind="partner" {node} />
{:else if choice === 'msg'}
  <Contact fixedKind="message" />
{/if}

<style>
  .join { width: 100%; max-width: 900px; margin: 0 auto; padding: 22px clamp(14px, 2vw, 36px) 0; box-sizing: border-box; }
  h1 { margin: 0 0 4px; font-size: 1.5rem; }
  .lead { margin: 0 0 12px; color: #485b6d; }
  .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 230px), 1fr)); gap: 10px; }
  .card { display: grid; gap: 4px; align-content: start; text-align: left; padding: 14px 16px; min-height: 0; border: 1.5px solid #b9c9d7; border-radius: 12px; background: #ffffffa6; box-shadow: none; color: #14293a; font: inherit; cursor: pointer; }
  .card strong { font-size: 1.05rem; }
  .card span { color: #485b6d; font-size: .9rem; font-weight: 450; }
  .card.ham { border-color: #8fb4de; background: #edf4fd; }
  .card.node { border-color: #7fc7a6; background: #eefaf3; }
  .card.msg { border-color: #e6bd7a; background: #fff6e6; }
  .card.ham.on { border-color: #214e80; background: #d9e8fa; box-shadow: 0 0 0 3px #214e8030; }
  .card.node.on { border-color: #1a7a55; background: #d8f3e5; box-shadow: 0 0 0 3px #1a7a5530; }
  .card.msg.on { border-color: #b4690e; background: #ffe9c2; box-shadow: 0 0 0 3px #b4690e30; }
  .card:focus-visible { outline: 2px solid #214e80; outline-offset: 2px; }
</style>
