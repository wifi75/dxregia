<script lang="ts">
  import { onMount } from 'svelte'

  // Babbo Natale che cammina sul bordo alto della tabella: compare in un punto, fa qualche passo, sparisce e riappare altrove.
  // Cammina solo nella parte destra del bordo, dove sopra la tabella non c'è testo.
  let left = $state(60)
  let facing = $state(1)
  let shown = $state(false)
  let walking = $state(false)

  onMount(() => {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
    let stopped = false
    const wait = (ms: number) => new Promise<void>(done => setTimeout(done, ms))
    void (async () => {
      await wait(2500)
      while (!stopped) {
        facing = Math.random() < 0.5 ? 1 : -1
        left = 42 + Math.random() * 40
        shown = true
        await wait(80)
        walking = true
        left = Math.max(40, Math.min(92, left + facing * (10 + Math.random() * 10)))
        await wait(9000)
        walking = false
        shown = false
        await wait(7000 + Math.random() * 9000)
      }
    })()
    return () => { stopped = true }
  })
</script>

<div class="santa" class:shown class:walking style:left={left + '%'} style:--face={facing} aria-hidden="true">
  <svg viewBox="0 0 30 44" width="26" height="38">
    <g class="leg back"><rect x="9" y="30" width="5" height="10" rx="2" fill="#b3202a" /><rect x="8" y="38" width="8" height="4" rx="2" fill="#2b2b2b" /></g>
    <g class="leg front"><rect x="16" y="30" width="5" height="10" rx="2" fill="#d62828" /><rect x="15" y="38" width="8" height="4" rx="2" fill="#2b2b2b" /></g>
    <rect x="7" y="14" width="16" height="19" rx="5" fill="#d62828" />
    <rect x="7" y="25" width="16" height="3" fill="#2b2b2b" /><rect x="13" y="24.5" width="4" height="4" fill="#e8c547" />
    <circle cx="15" cy="11" r="6" fill="#f6d2b0" />
    <path d="M9 12c0 6 3 9 6 9s6-3 6-9c-2 2-10 2-12 0z" fill="#fff" />
    <path d="M8.5 9a6.5 6.5 0 0 1 13 0z" fill="#d62828" /><rect x="8" y="8" width="14" height="3" rx="1.5" fill="#fff" /><circle cx="22" cy="5" r="2.2" fill="#fff" />
  </svg>
</div>

<style>
  .santa { position: absolute; top: -34px; z-index: 5; pointer-events: none; opacity: 0; transform: scaleX(var(--face)); transition: left 9s linear, opacity .6s ease; }
  .santa.shown { opacity: 1; }
  .santa svg { display: block; }
  .santa.walking svg { animation: bob .5s ease-in-out infinite; }
  .santa.walking .leg.back { animation: step .5s ease-in-out infinite; transform-origin: 11px 30px; }
  .santa.walking .leg.front { animation: step .5s ease-in-out infinite reverse; transform-origin: 18px 30px; }
  @keyframes bob { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-2px); } }
  @keyframes step { 0%, 100% { transform: rotate(-16deg); } 50% { transform: rotate(16deg); } }
</style>
