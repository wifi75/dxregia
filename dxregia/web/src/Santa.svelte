<script lang="ts">
  import { onMount } from 'svelte'

  // Babbo Natale che cammina sul bordo alto della tabella: compare in un punto, fa qualche passo, sparisce e riappare altrove.
  // Cammina solo nella parte destra del bordo, dove sopra la tabella non c'è testo.
  let left = $state(60)
  let facing = $state(1)
  let shown = $state(false)
  let walking = $state(false)
  let placing = $state(true)

  onMount(() => {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
    let stopped = false
    const wait = (ms: number) => new Promise<void>(done => setTimeout(done, ms))
    void (async () => {
      await wait(2500)
      while (!stopped) {
        // Si posiziona senza animazione (invisibile), poi compare e cammina davvero fino al punto d'arrivo.
        placing = true
        facing = Math.random() < 0.5 ? 1 : -1
        left = facing === 1 ? 38 + Math.random() * 14 : 78 + Math.random() * 12
        await wait(120)
        placing = false
        shown = true
        await wait(300)
        walking = true
        left = left + facing * (22 + Math.random() * 10)
        await wait(9500)
        walking = false
        shown = false
        await wait(7000 + Math.random() * 9000)
      }
    })()
    return () => { stopped = true }
  })
</script>

<div class="santa" class:shown class:walking class:placing style:left={left + '%'} style:--face={facing} aria-hidden="true">
  <svg viewBox="0 0 44 70" width="35" height="56">
    <defs>
      <linearGradient id="sc" x1="0" x2="1"><stop offset="0" stop-color="#e23b3b" /><stop offset=".55" stop-color="#c91f2a" /><stop offset="1" stop-color="#8e1119" /></linearGradient>
      <linearGradient id="sb" x1="0" x2="1"><stop offset="0" stop-color="#ffffff" /><stop offset="1" stop-color="#d9dfe6" /></linearGradient>
      <radialGradient id="sf" cx=".4" cy=".35" r=".8"><stop offset="0" stop-color="#ffe0c4" /><stop offset="1" stop-color="#e9b48f" /></radialGradient>
    </defs>
    <ellipse cx="22" cy="67.5" rx="13" ry="2" fill="#0003" />
    <g class="leg back"><path d="M13 44h8l-1 17h-7z" fill="#8e1119" /><path d="M11 60h10c2 0 3 2 3 4v2H10v-4c0-1 .5-2 1-2z" fill="#1d1d1f" /><rect x="10" y="59" width="12" height="2.6" rx="1" fill="#fff" /></g>
    <g class="leg front"><path d="M23 44h8l1 17h-8z" fill="url(#sc)" /><path d="M22 60h10c1 0 2 1 2 3v3H21v-4c0-1 .5-2 1-2z" fill="#1d1d1f" /><rect x="22" y="59" width="12" height="2.6" rx="1" fill="#fff" /></g>
    <path d="M9 24c0-6 5-10 13-10s13 4 13 10l2 22c0 2-2 3-4 3H11c-2 0-4-1-4-3z" fill="url(#sc)" />
    <path d="M7 45h30v4.5c0 1-1 2-2 2H9c-1 0-2-1-2-2z" fill="url(#sb)" />
    <rect x="20.2" y="17" width="3.6" height="33" fill="url(#sb)" opacity=".95" />
    <path d="M8.5 37h27v4h-27z" fill="#1d1d1f" /><rect x="19" y="36.3" width="6" height="5.4" rx="1" fill="#e8c547" /><rect x="20.6" y="37.8" width="2.8" height="2.4" rx=".5" fill="#1d1d1f" />
    <g class="arm"><path d="M33 20c4 1 7 6 7 12l-3 6-4-2 1-5c-1-3-2-5-3-6z" fill="#b01a24" /><rect x="34.5" y="34" width="6.5" height="3.6" rx="1.6" fill="url(#sb)" /><circle cx="38.4" cy="40" r="3" fill="#2c2c30" /></g>
    <ellipse cx="22" cy="12.5" rx="8.6" ry="8.4" fill="url(#sf)" />
    <circle cx="16.6" cy="14.2" r="1.8" fill="#f08f8f" opacity=".55" /><circle cx="27.4" cy="14.2" r="1.8" fill="#f08f8f" opacity=".55" />
    <path d="M17 11.2q1.6-1.2 3 0M24 11.2q1.6-1.2 3 0" stroke="#4a3426" stroke-width="1" fill="none" stroke-linecap="round" />
    <circle cx="18.5" cy="12" r=".95" fill="#222" /><circle cx="25.5" cy="12" r=".95" fill="#222" />
    <ellipse cx="22" cy="14.8" rx="1.9" ry="1.5" fill="#e79a7e" />
    <path d="M12.2 13.5c-2 7 1.5 14 9.8 14s11.8-7 9.8-14c-1.5 3-4 4-6.5 3.6-1.2 1-2.2 1.4-3.3 1.4s-2.1-.4-3.3-1.4c-2.5.4-5-.6-6.5-3.6z" fill="url(#sb)" />
    <path d="M15.5 17.4c2-.9 4-.4 6.5 1 2.5-1.4 4.5-1.9 6.5-1-1.8 2.6-4.4 2.4-6.5 1.2-2.1 1.200-4.700 1.400-6.500-1.200z" fill="#fff" />
    <path d="M22 18.6c-1 2-.6 3.700 0 4.600" stroke="#c7ced8" stroke-width=".7" fill="none" />
    <path d="M12.8 11.800C13 5.200 17 1.800 22 1.800c4.600 0 8.600 2.600 9.200 9.600-2.500-1.500-5.500-2.400-9.200-2.400s-6.700.9-9.200 2.800z" fill="url(#sc)" />
    <path d="M11.600 9.500c3-3 6.500-1.900 10.400-1.900s7.400-1.100 10.400 1.900c.9 1 .5 3.500-.9 3.500-3-2.200-6.200-3.200-9.500-3.200s-6.500 1-9.500 3.200c-1.400 0-1.800-2.500-.9-3.500z" fill="url(#sb)" />
    <path d="M30 4.600c4 .5 6.500 3.400 6.500 7.600l-1.800.4c-.3-3-1.600-5-4.700-6z" fill="#c91f2a" /><circle cx="36" cy="14" r="2.800" fill="url(#sb)" />
  </svg>
</div>

<style>
  .santa { position: absolute; top: -52px; z-index: 5; pointer-events: none; opacity: 0; transform: scaleX(var(--face)); transition: left 9.5s linear, opacity .6s ease; }
  .santa.placing { transition: none; }
  .santa.shown { opacity: 1; }
  .santa svg { display: block; }
  .santa.walking svg { animation: bob .6s ease-in-out infinite; }
  .santa.walking .arm { animation: swing 1.2s ease-in-out infinite; transform-origin: 34px 21px; }
  .santa.walking .leg.back { animation: step .6s ease-in-out infinite; transform-origin: 17px 44px; }
  .santa.walking .leg.front { animation: step .6s ease-in-out infinite reverse; transform-origin: 27px 44px; }
  @keyframes bob { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-2px); } }
  @keyframes swing { 0%, 100% { transform: rotate(-9deg); } 50% { transform: rotate(9deg); } }
  @keyframes step { 0%, 100% { transform: rotate(-16deg); } 50% { transform: rotate(16deg); } }
</style>
