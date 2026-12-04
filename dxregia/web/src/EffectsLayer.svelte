<script lang="ts">
  import { onMount } from 'svelte'
  import { effects } from './fx.svelte'

  // Neve, luci e slitta: livello fisso sopra la pagina che non cattura mai il mouse. Con «riduci movimento» non parte nulla.
  const still = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
  let canvas = $state<HTMLCanvasElement>()
  const colors = ['#e5383b', '#2fb170', '#f2b705', '#3a86e8']
  const bulbs = Array.from({ length: 48 }, (_, i) => colors[i % 4])
  let sleighKey = $state(0)

  $effect(() => {
    if (still || !effects.Snow || !canvas) return
    const element = canvas
    const context = element.getContext('2d')
    if (!context) return
    let width = 0
    let height = 0
    let frame = 0
    const flakes: { x: number; y: number; r: number; v: number; d: number }[] = []
    const resize = () => {
      width = element.width = window.innerWidth
      height = element.height = window.innerHeight
      const wanted = Math.min(140, Math.round(width / 14))
      while (flakes.length < wanted) flakes.push({ x: Math.random() * width, y: Math.random() * height, r: 1.5 + Math.random() * 2.6, v: 0.4 + Math.random() * 0.9, d: Math.random() * Math.PI * 2 })
      flakes.length = wanted
    }
    const draw = () => {
      context.clearRect(0, 0, width, height)
      for (const flake of flakes) {
        flake.d += 0.012
        flake.y += flake.v
        flake.x += Math.sin(flake.d) * 0.5
        if (flake.y > height + 6) { flake.y = -6; flake.x = Math.random() * width }
        context.beginPath()
        context.arc(flake.x, flake.y, flake.r, 0, Math.PI * 2)
        context.fillStyle = '#ffffffee'
        context.fill()
        context.strokeStyle = '#8fb8d8'
        context.lineWidth = 0.7
        context.stroke()
      }
      frame = requestAnimationFrame(draw)
    }
    resize()
    window.addEventListener('resize', resize)
    frame = requestAnimationFrame(draw)
    return () => { cancelAnimationFrame(frame); window.removeEventListener('resize', resize) }
  })

  onMount(() => {
    if (still) return
    sleighKey++
    const timer = setInterval(() => { if (effects.Sleigh && !document.hidden) sleighKey++ }, 40000)
    return () => clearInterval(timer)
  })
</script>

{#if !still}
  {#if effects.Snow}<canvas bind:this={canvas} class="snow" aria-hidden="true"></canvas>{/if}
  {#if effects.Lights}
    <div class="lights" aria-hidden="true">
      {#each bulbs as color, i (i)}<i style:--c={color} style:--i={i} style:left={(i + 0.5) * (100 / bulbs.length) + '%'}></i>{/each}
    </div>
  {/if}
  {#if effects.Sleigh}
    {#key sleighKey}
      <div class="sleigh" aria-hidden="true">
        <svg viewBox="0 0 120 40" width="96" height="32">
          <path d="M44 31h50c6 0 8-6 4-9" fill="none" stroke="#7a3b12" stroke-width="2" stroke-linecap="round" />
          <rect x="52" y="14" width="32" height="13" rx="3" fill="#d62828" />
          <circle cx="66" cy="9" r="5" fill="#f6d2b0" />
          <path d="M60 8a6 6 0 0 1 12 0z" fill="#d62828" />
          <path d="M8 26l12-9m0 0l-2-7m2 7l8-4m-8 4l6 9v6" fill="none" stroke="#6b3e1c" stroke-width="2" stroke-linecap="round" />
          <path d="M28 22h24" stroke="#c9a227" stroke-width="1.5" />
        </svg>
      </div>
    {/key}
  {/if}
{/if}

<style>
  .snow { position: fixed; inset: 0; width: 100vw; height: 100vh; z-index: 80; pointer-events: none; }
  .lights { position: fixed; top: 0; left: 0; right: 0; height: 16px; z-index: 70; pointer-events: none; border-top: 1px solid #3b5a45; }
  .lights i { position: absolute; top: 2px; width: 7px; height: 10px; margin-left: -3px; border-radius: 50% 50% 55% 55%; background: var(--c); box-shadow: 0 0 6px 1px var(--c); animation: blink 1.6s ease-in-out infinite; animation-delay: calc(var(--i) * -0.23s); }
  @keyframes blink { 0%, 100% { opacity: 1; } 50% { opacity: .35; } }
  .sleigh { position: fixed; top: 14px; left: 0; z-index: 75; pointer-events: none; animation: fly 14s linear forwards; }
  @keyframes fly { from { transform: translateX(-120px); } 50% { transform: translateX(50vw) translateY(6px); } to { transform: translateX(calc(100vw + 40px)) translateY(-2px); } }
</style>
