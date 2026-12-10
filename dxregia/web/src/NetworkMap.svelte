<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from './i18n.svelte'
  import { dxccFlags } from './dxccFlags'
  import { landPath, countryCenter } from './worldMap'

  // Mappa della rete: il nodo al centro, i nodi partner collegati con un raggio animato e i radioamatori in telnet raggruppati per paese.
  // I dati sono quelli di /api/presence (stesso snapshot del pannello), aggiornati ogni 3 secondi (il server risponde «non modificato» se non è cambiato nulla).
  type Channel = { Call: string; Kind: string; State: string; Since: number; Outbound: boolean; DXCC?: number; Grid?: string; PosLat?: number; PosLon?: number }
  type Snapshot = { NodeCall?: string; Home?: { Lat: number; Lon: number } | null; PartnerConnect?: boolean; Channels?: Channel[]; Sources?: string[]; PartnerDXCC?: Record<string, number> }
  let { nodeCall: given = '' }: { nodeCall?: string } = $props()

  let snapshot = $state<Snapshot>({})
  const nodeCall = $derived(given || snapshot.NodeCall || '')
  let failed = $state(false)
  let calm = $state(false)
  let updated = $state(0)

  async function load() {
    try {
      const response = await fetch('/api/network-map', { cache: 'no-cache', signal: AbortSignal.timeout(6000) })
      if (response.status === 304) { failed = false; updated = Date.now(); return }
      if (!response.ok) throw new Error()
      snapshot = await response.json()
      failed = false
      updated = Date.now()
    } catch { failed = true }
  }
  onMount(() => {
    calm = matchMedia('(prefers-reduced-motion: reduce)').matches
    void load()
    const timer = setInterval(() => { if (document.visibilityState === 'visible') void load() }, 3000)
    const visible = () => { if (document.visibilityState === 'visible') void load() }
    document.addEventListener('visibilitychange', visible)
    return () => { clearInterval(timer); document.removeEventListener('visibilitychange', visible) }
  })

  // Il nodo sta dove dice la configurazione (locator o coordinate); senza dati si usa il centro dell'Italia.
  const home = $derived<[number, number]>(snapshot.Home ? [snapshot.Home.Lon, snapshot.Home.Lat] : (countryCenter['it'] ?? [12.5, 42.5]))
  const point = (lonlat: [number, number]) => ({ x: lonlat[0] + 180, y: 90 - lonlat[1] })
  const flagBase = (code: string) => code.split('-')[0]

  type Place = { call: string; flag: string; x: number; y: number; up: boolean; out: boolean; dxcc?: number }
  const places = $derived.by(() => {
    const list: Place[] = []
    const used: Record<string, number> = {}
    for (const channel of snapshot.Channels ?? []) {
      if (channel.Kind !== 'node') continue
      const dxcc = channel.DXCC || snapshot.PartnerDXCC?.[channel.Call]
      const flag = (dxcc && dxccFlags[dxcc]) || ''
      const center = countryCenter[flagBase(flag)]
      if (!center) continue
      const index = used[flag] = (used[flag] ?? -1) + 1
      const base = point(center)
      // Più nodi nello stesso paese si dispongono in cerchio attorno al centro.
      const angle = index * 2.4
      const radius = index === 0 ? 0 : 2.4 + index * 0.5
      list.push({ call: channel.Call, flag, x: base.x + Math.cos(angle) * radius, y: base.y + Math.sin(angle) * radius, up: channel.State === 'normal', out: !!channel.Outbound, dxcc })
    }
    // Prima i collegamenti in uscita (OUT), poi quelli in ingresso (IN), infine i non collegati.
    return list.sort((a, b) => groupOf(a) - groupOf(b) || a.call.localeCompare(b.call))
  })
  function groupOf(place: Place) { return place.up ? (place.out ? 0 : 1) : 2 }
  const groupName = (place: Place) => ['OUT', 'IN', t('mapDown')][groupOf(place)]

  type Ham = { call: string; flag: string; since: number; pos?: [number, number]; grid?: string }
  const hams = $derived.by(() => {
    const seen = new Set<string>()
    const list: Ham[] = []
    for (const channel of snapshot.Channels ?? []) {
      if ((channel.Kind !== 'telnet' && channel.Kind !== 'user') || seen.has(channel.Call)) continue
      seen.add(channel.Call)
      list.push({ call: channel.Call, flag: (channel.DXCC && dxccFlags[channel.DXCC]) || '', since: channel.Since, pos: channel.Grid && channel.PosLat !== undefined && channel.PosLon !== undefined ? [channel.PosLon, channel.PosLat] : undefined, grid: channel.Grid })
    }
    return list.sort((a, b) => a.call.localeCompare(b.call))
  })
  // Chi ha un locator noto sta nel suo quadrato; gli altri al centro del paese. Chi condivide il punto si dispone a spirale.
  const hamCountries = $derived.by(() => {
    const groups: Record<string, { key: string; calls: { call: string; flag: string }[]; x: number; y: number }> = {}
    for (const ham of hams) {
      const center = ham.pos ?? countryCenter[flagBase(ham.flag)]
      if (!center) continue
      const base = point(center)
      const key = ham.pos ? 'sq:' + ham.grid : 'cc:' + ham.flag
      groups[key] ??= { key, calls: [], x: base.x, y: base.y }
      groups[key].calls.push({ call: ham.call, flag: ham.flag })
    }
    return Object.values(groups)
  })
  const credit = $derived((snapshot.Sources ?? []).map(name => name === 'QRZ' ? 'QRZ.com' : name + '.com').join(' / '))

  const here = $derived(point(home))
  // Ogni mappa si ingrandisce sulla zona dei suoi collegamenti, con lo stesso rapporto 360:138 del planisfero intero.
  type View = { x: number; y: number; w: number; h: number; k: number }
  function fit(points: { x: number; y: number }[]): View {
    const all = [here, ...points]
    const minX = Math.min(...all.map(p => p.x)), maxX = Math.max(...all.map(p => p.x))
    const minY = Math.min(...all.map(p => p.y)), maxY = Math.max(...all.map(p => p.y))
    const pad = Math.max(10, Math.max(maxX - minX, maxY - minY) * 0.18)
    const w = Math.min(360, Math.max(maxX - minX + 2 * pad, (maxY - minY + 2 * pad) * 2.6, 70))
    const h = w / 2.6
    const x = Math.min(Math.max((minX + maxX) / 2 - w / 2, 0), 360 - w)
    const y = Math.min(Math.max((minY + maxY) / 2 - h / 2, 0), 180 - h)
    return { x, y, w, h, k: w / 360 }
  }
  // Zoom: ogni mappa ha il suo ingrandimento (z) e lo spostamento (dx, dy) rispetto all'inquadratura automatica.
  type Zoom = { z: number; dx: number; dy: number }
  let zoom = $state<{ p: Zoom; h: Zoom }>({ p: { z: 1, dx: 0, dy: 0 }, h: { z: 1, dx: 0, dy: 0 } })
  function applyZoom(v: View, zm: Zoom): View {
    const w = v.w / zm.z, h = v.h / zm.z
    const x = Math.min(Math.max(v.x + v.w / 2 + zm.dx - w / 2, 0), 360 - w)
    const y = Math.min(Math.max(v.y + v.h / 2 + zm.dy - h / 2, 0), 180 - h)
    return { x, y, w, h, k: w / 360 }
  }
  // Nominativi dei partner: quelli vicini non si sovrappongono, si dispongono sopra e sotto il cerchio.
  const labelDy = $derived.by(() => {
    const u = partnerView.k * 1.3
    const size = 2.6 * u
    const taken: { x0: number; x1: number; y0: number; y1: number }[] = []
    const out: Record<string, number> = {}
    const steps = [-3.6, 5.6, -6.6, 8.6, -9.6, 11.6, -12.6, 14.6]
    const order = [...places].sort((a, b) => a.x - b.x || a.y - b.y)
    for (const place of order) {
      const half = place.call.length * size * 0.33
      let chosen = steps[0]
      for (const step of steps) {
        const y = place.y + step * u
        const box = { x0: place.x - half, x1: place.x + half, y0: y - size * 0.85, y1: y + size * 0.2 }
        if (!taken.some(o => box.x0 < o.x1 && box.x1 > o.x0 && box.y0 < o.y1 && box.y1 > o.y0)) { chosen = step; break }
      }
      const y = place.y + chosen * u
      taken.push({ x0: place.x - half, x1: place.x + half, y0: y - size * 0.85, y1: y + size * 0.2 })
      out[place.call] = chosen
    }
    return out
  })
  const baseP = $derived(fit(places))
  const baseH = $derived(fit(hamCountries))
  const partnerView = $derived(applyZoom(baseP, zoom.p))
  const hamView = $derived(applyZoom(baseH, zoom.h))
  const baseOf = (which: 'p' | 'h') => (which === 'p' ? baseP : baseH)
  // Riporta lo spostamento dentro i bordi della mappa, così il trascinamento non resta «bloccato» oltre il margine.
  function settle(which: 'p' | 'h', z: number, dx: number, dy: number) {
    const b = baseOf(which)
    const v = applyZoom(b, { z, dx, dy })
    // A ingrandimento 1 si torna sempre alla vista normale, senza spostamenti residui.
    zoom[which] = z <= 1.001 ? { z: 1, dx: 0, dy: 0 } : { z, dx: v.x + v.w / 2 - (b.x + b.w / 2), dy: v.y + v.h / 2 - (b.y + b.h / 2) }
  }
  function zoomAt(which: 'p' | 'h', factor: number, fx = 0.5, fy = 0.5) {
    const b = baseOf(which), cur = zoom[which]
    const v = applyZoom(b, cur)
    const z = Math.min(40, Math.max(1, cur.z * factor))
    const w = b.w / z, h = b.h / z
    settle(which, z, v.x + fx * v.w - fx * w + w / 2 - (b.x + b.w / 2), v.y + fy * v.h - fy * h + h / 2 - (b.y + b.h / 2))
  }
  function zoomable(node: SVGSVGElement, which: 'p' | 'h') {
    const pointers = new Map<number, { x: number; y: number }>()
    let pinch = 0
    const spread = () => { const [a, b] = [...pointers.values()]; return Math.hypot(a.x - b.x, a.y - b.y) }
    function wheel(event: WheelEvent) {
      // Senza ingrandimento la rotellina scorre la pagina; si ingrandisce solo con la rotellina in avanti.
      if (zoom[which].z <= 1 && event.deltaY > 0) return
      event.preventDefault()
      const box = node.getBoundingClientRect()
      zoomAt(which, event.deltaY < 0 ? 1.3 : 1 / 1.3, (event.clientX - box.left) / box.width, (event.clientY - box.top) / box.height)
    }
    function down(event: PointerEvent) {
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY })
      if (zoom[which].z > 1 || pointers.size > 1) node.setPointerCapture(event.pointerId)
      if (pointers.size === 2) pinch = spread()
    }
    function move(event: PointerEvent) {
      const before = pointers.get(event.pointerId)
      if (!before) return
      const box = node.getBoundingClientRect()
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY })
      if (pointers.size === 2) {
        const now = spread()
        if (pinch > 0 && now > 0) {
          const [a, b] = [...pointers.values()]
          zoomAt(which, now / pinch, ((a.x + b.x) / 2 - box.left) / box.width, ((a.y + b.y) / 2 - box.top) / box.height)
        }
        pinch = now
      } else if (pointers.size === 1 && zoom[which].z > 1) {
        const v = applyZoom(baseOf(which), zoom[which])
        const cur = zoom[which]
        settle(which, cur.z, cur.dx - (event.clientX - before.x) * v.w / box.width, cur.dy - (event.clientY - before.y) * v.h / box.height)
      }
    }
    function up(event: PointerEvent) { pointers.delete(event.pointerId); pinch = 0 }
    node.addEventListener('wheel', wheel, { passive: false })
    const reset = () => { zoom[which] = { z: 1, dx: 0, dy: 0 } }
    node.addEventListener('dblclick', reset)
    node.addEventListener('pointerdown', down)
    node.addEventListener('pointermove', move)
    node.addEventListener('pointerup', up)
    node.addEventListener('pointercancel', up)
    return { destroy() {
      node.removeEventListener('wheel', wheel)
      node.removeEventListener('dblclick', reset)
      node.removeEventListener('pointerdown', down)
      node.removeEventListener('pointermove', move)
      node.removeEventListener('pointerup', up)
      node.removeEventListener('pointercancel', up)
    } }
  }

  // Stile dei fili: sei varianti, scelta ricordata nel browser.
  const linkStyles = ['flow', 'comet', 'beam', 'ripple', 'dots', 'neon'] as const
  type LinkStyle = (typeof linkStyles)[number]
  const styleKey = 'dxregia-map-links'
  let linkStyle = $state<LinkStyle>('comet')
  try { const saved = localStorage.getItem(styleKey); if (saved && (linkStyles as readonly string[]).includes(saved)) linkStyle = saved as LinkStyle } catch { /* resta quello di base */ }
  function pickStyle(next: LinkStyle) { linkStyle = next; try { localStorage.setItem(styleKey, next) } catch { /* solo una comodità */ } }
  const styleNames = $derived(t('mapStyleNames').split('|'))
  // Arco che parte dal nodo e si alza verso l'alto in proporzione alla distanza.
  function arc(x: number, y: number, lift = 0.28) {
    const mx = (here.x + x) / 2
    const my = (here.y + y) / 2 - Math.hypot(x - here.x, y - here.y) * lift
    return `M${here.x} ${here.y} Q${mx} ${my} ${x} ${y}`
  }
  const upCount = $derived(places.filter(place => place.up).length)
  function since(seconds: number) {
    if (!seconds) return ''
    const minutes = Math.max(0, Math.round((Date.now() / 1000 - seconds) / 60))
    return minutes < 60 ? minutes + ' min' : Math.floor(minutes / 60) + ' h ' + (minutes % 60) + ' min'
  }
</script>

<section class="netmap" translate="no">
  <h2>{t('navMap')}</h2>
  <p class="lead">
    {t('mapSummary', { up: upCount, total: places.length, hams: hams.length })}
    {#if failed}<span class="warn">· {t('mapRetry')}</span>{/if}
  </p>

  {#snippet wire(x: number, y: number, mode: 'up' | 'down' | 'ham', view: View, id: string)}
    {@const d = arc(x, y)}
    {@const u = view.k * 2.5}
    {@const col = mode === 'ham' ? '#6fc7ff' : '#3df2b4'}
    {#if mode === 'down'}
      <path {d} fill="none" stroke="#f0a23a" stroke-width={0.2 * u} stroke-dasharray={`${0.4 * u} ${1.4 * u}`} stroke-linecap="round" opacity=".6" />
    {:else if mode === 'ham'}
      <linearGradient {id} gradientUnits="userSpaceOnUse" x1={here.x} y1={here.y} x2={x} y2={y}><stop offset="0" stop-color="#ffb12e" /><stop offset="1" stop-color="#6fc7ff" /></linearGradient>
      <path d={arc(x, y)} fill="none" stroke={`url(#${id})`} stroke-width={0.3 * u} stroke-linecap="round">{#if !calm}<animate attributeName="opacity" values="1;.4;1" dur="2.4s" repeatCount="indefinite" />{/if}</path>
    {:else if linkStyle === 'flow'}
      <path {d} fill="none" stroke={col} stroke-width={0.3 * u} stroke-linecap="round" stroke-dasharray={`${2 * u} ${1.5 * u}`}>{#if !calm}<animate attributeName="stroke-dashoffset" from="0" to={-3.5 * u} dur="1s" repeatCount="indefinite" />{/if}</path>
    {:else if linkStyle === 'comet'}
      <path {d} fill="none" stroke={col} stroke-width={0.12 * u} opacity=".4" />
      {#if !calm}<path {d} pathLength="100" fill="none" stroke="#eafff8" stroke-width={0.42 * u} stroke-linecap="round" stroke-dasharray="8 92"><animate attributeName="stroke-dashoffset" from="8" to="-92" dur="2.2s" repeatCount="indefinite" /></path>{/if}
    {:else if linkStyle === 'beam'}
      <linearGradient {id} gradientUnits="userSpaceOnUse" x1={here.x} y1={here.y} x2={x} y2={y}><stop offset="0" stop-color="#ffb12e" /><stop offset="1" stop-color={col} /></linearGradient>
      <path {d} fill="none" stroke={`url(#${id})`} stroke-width={0.35 * u} stroke-linecap="round">{#if !calm}<animate attributeName="opacity" values="1;.45;1" dur="2.4s" repeatCount="indefinite" />{/if}</path>
    {:else if linkStyle === 'ripple'}
      <path {d} fill="none" stroke={col} stroke-width={0.12 * u} opacity=".45" />
      {#if !calm}{#each [0, 1] as step}<circle cx={x} cy={y} r={2 * u} fill="none" stroke={col} stroke-width={0.25 * u}><animate attributeName="r" values={`${2 * u};${9 * u}`} dur="2s" begin={step + 's'} repeatCount="indefinite" /><animate attributeName="opacity" values=".9;0" dur="2s" begin={step + 's'} repeatCount="indefinite" /></circle>{/each}{/if}
    {:else if linkStyle === 'dots'}
      <path {d} fill="none" stroke={col} stroke-width={0.5 * u} stroke-linecap="round" stroke-dasharray={`0.01 ${2.2 * u}`}>{#if !calm}<animate attributeName="stroke-dashoffset" from="0" to={-2.21 * u} dur="1.2s" repeatCount="indefinite" />{/if}</path>
    {:else}
      <path {d} fill="none" stroke={col} stroke-width={1.2 * u} stroke-linecap="round" opacity=".22">{#if !calm}<animate attributeName="opacity" values=".12;.3;.12" dur="2.6s" repeatCount="indefinite" />{/if}</path>
      <path {d} fill="none" stroke="#e9fff8" stroke-width={0.22 * u} stroke-linecap="round" />
    {/if}
  {/snippet}
  {#snippet base(view: View)}
    <defs>
      <radialGradient id="netmap-sea" cx="50%" cy="45%" r="75%"><stop offset="0" stop-color="#12395c" /><stop offset="1" stop-color="#06131f" /></radialGradient>
      <filter id="netmap-glow" x="-30%" y="-30%" width="160%" height="160%"><feGaussianBlur stdDeviation={1.1 * view.k} result="b" /><feMerge><feMergeNode in="b" /><feMergeNode in="SourceGraphic" /></feMerge></filter>
    </defs>
    <rect x="0" y="0" width="360" height="180" fill="url(#netmap-sea)" />
    <image href="/brand/blue-marble.jpg" x="0" y="0" width="360" height="180" preserveAspectRatio="none" />
    <rect x="0" y="0" width="360" height="180" fill="#04101c" opacity=".38" />
    {#each Array.from({ length: 13 }, (_, i) => i * 15) as y}<line x1="0" x2="360" y1={y} y2={y} class="grid" style:stroke-width={0.15 * view.k * 2.5} />{/each}
    {#each Array.from({ length: 25 }, (_, i) => i * 15) as x}<line y1="0" y2="180" x1={x} x2={x} class="grid" style:stroke-width={0.15 * view.k * 2.5} />{/each}
    <path d={landPath} class="land" style:stroke-width={0.18 * view.k * 2.5} />
  {/snippet}
  {#snippet homeMark(view: View)}
    <!-- Il nodo è una piccola spilla arancio: la punta sta sul punto esatto, con un'ombra pulsante a terra. -->
    <g transform={`translate(${here.x} ${here.y}) scale(${view.k * 1.4})`}>
      {#if !calm}<ellipse rx="1" ry=".35" class="home-ring" stroke-width=".3"><animate attributeName="rx" values="1;5" dur="2.4s" repeatCount="indefinite" /><animate attributeName="ry" values=".35;1.7" dur="2.4s" repeatCount="indefinite" /><animate attributeName="opacity" values=".8;0" dur="2.4s" repeatCount="indefinite" /></ellipse>{/if}
      <ellipse rx="1.8" ry=".6" class="home-ring" stroke-width=".3" opacity=".6" />
      <g transform="scale(.16)">
        <path d="M0 0C-9 -12 -10 -17 -10 -22A10 10 0 0 1 10 -22C10 -17 9 -12 0 0Z" class="home" stroke-width="1.2" />
        <circle cy="-22" r="4" class="home-hole" />
      </g>
      <text y="-6.8" class="label home-label" text-anchor="middle" style:font-size="2.4px" style:stroke-width=".55px">{nodeCall || 'Nodo'}</text>
    </g>
  {/snippet}

  <div class="styles" role="group" aria-label={t('mapLinks')}>
    <span>{t('mapLinks')}</span>
    {#each linkStyles as name, i}<button type="button" class:on={linkStyle === name} aria-pressed={linkStyle === name} onclick={() => pickStyle(name)}>{styleNames[i] ?? name}</button>{/each}
  </div>

  <h3 class="block-title">{t('mapPartners')} <span class="n">{upCount}/{places.length}</span></h3>
  <div class="stage" aria-label={t('mapAria')}>
    <svg viewBox={`${partnerView.x} ${partnerView.y} ${partnerView.w} ${partnerView.h}`} role="img" aria-labelledby="netmap-title" preserveAspectRatio="xMidYMid meet" use:zoomable={"p"} style:touch-action={zoom.p.z > 1 ? "none" : "pan-y"} class:zoomed={zoom.p.z > 1}>
      <title id="netmap-title">{t('mapAria')} {nodeCall}</title>
      {@render base(partnerView)}
      {#each places as place, i (place.call)}
        {@render wire(place.x, place.y, place.up ? 'up' : 'down', partnerView, 'wp' + i)}
      {/each}
      {#each places as place (place.call)}
        {@const u = partnerView.k * 1.3}
        <g transform={`translate(${place.x} ${place.y})`}>
          <title>{place.call}{place.up ? '' : ' · ' + t('mapDown')}</title>
          <circle r={2.6 * u} class="node-dot" class:down={!place.up} style:stroke-width={0.45 * u} />
          <image href={'/flags/' + place.flag + '.svg'} x="-18" y="-13" width="36" height="27" transform={`scale(${u / 10})`} preserveAspectRatio="xMidYMid slice" class="flag" />
          <text y={(labelDy[place.call] ?? -3.6) * u} class="label" text-anchor="middle" style:font-size={2.6 * u + 'px'} style:stroke-width={0.6 * u + 'px'}>{place.call}</text>
        </g>
      {/each}
      {@render homeMark(partnerView)}
    </svg>
    <div class="zoom-ctl">
      <button type="button" aria-label={t('mapZoomIn')} title={t('mapZoomIn')} onclick={() => zoomAt('p', 1.6)}>+</button>
      <button type="button" aria-label={t('mapZoomOut')} title={t('mapZoomOut')} onclick={() => zoomAt('p', 1 / 1.6)}>−</button>
      <button type="button" aria-label={t('mapReset')} title={t('mapReset')} disabled={zoom.p.z === 1 && zoom.p.dx === 0 && zoom.p.dy === 0} onclick={() => { zoom.p = { z: 1, dx: 0, dy: 0 } }}>⟲</button>
    </div>
    <ul class="legend" aria-hidden="true">
      <li><i class="k up"></i>{t('mapLegendUp')}</li>
      <li><i class="k off"></i>{t('mapLegendOff')}</li>
    </ul>
  </div>

  <h3 class="block-title">{t('mapHams')} <span class="n">{hams.length}</span></h3>
  <div class="stage" aria-label={t('mapAria')}>
    <svg viewBox={`${hamView.x} ${hamView.y} ${hamView.w} ${hamView.h}`} role="img" aria-label={t('mapHams')} preserveAspectRatio="xMidYMid meet" use:zoomable={"h"} style:touch-action={zoom.h.z > 1 ? "none" : "pan-y"} class:zoomed={zoom.h.z > 1}>
      {@render base(hamView)}
      {#each hamCountries as group (group.key)}
        {@const u = hamView.k * 1.5}
        {#each group.calls as ham, index (ham.call)}
          {@render wire(group.x + Math.cos(index * 2.4) * 2.7 * u * Math.sqrt(index), group.y + Math.sin(index * 2.4) * 2.7 * u * Math.sqrt(index), 'ham', hamView, 'wh' + group.key + index)}
        {/each}
      {/each}
      {#each hamCountries as group (group.key)}
        {@const u = hamView.k * 1.5}
        {#each group.calls as ham, index (ham.call)}
          <!-- Ogni radioamatore ha il suo simbolo: quelli dello stesso paese si dispongono a spirale attorno al centro. -->
          <g transform={`translate(${group.x + Math.cos(index * 2.4) * 2.7 * u * Math.sqrt(index)} ${group.y + Math.sin(index * 2.4) * 2.7 * u * Math.sqrt(index)})`}>
            <title>{ham.call}</title>
            <circle r={1.7 * u} class="ham-dot" style:stroke-width={0.3 * u} />
            {#if ham.flag}<image href={'/flags/' + ham.flag + '.svg'} x="-13" y="-9.7" width="26" height="19.4" transform={`scale(${u / 10})`} preserveAspectRatio="xMidYMid slice" class="flag" />{/if}
          </g>
        {/each}
      {/each}
      {@render homeMark(hamView)}
    </svg>
    <div class="zoom-ctl">
      <button type="button" aria-label={t('mapZoomIn')} title={t('mapZoomIn')} onclick={() => zoomAt('h', 1.6)}>+</button>
      <button type="button" aria-label={t('mapZoomOut')} title={t('mapZoomOut')} onclick={() => zoomAt('h', 1 / 1.6)}>−</button>
      <button type="button" aria-label={t('mapReset')} title={t('mapReset')} disabled={zoom.h.z === 1 && zoom.h.dx === 0 && zoom.h.dy === 0} onclick={() => { zoom.h = { z: 1, dx: 0, dy: 0 } }}>⟲</button>
    </div>
    <ul class="legend" aria-hidden="true"><li><i class="k ham"></i>{t('mapLegendHam')}</li></ul>
  </div>
  {#if credit}<p class="credit">© {credit}</p>{/if}

  <div class="lists">
    <section>
      <h3>{t('mapPartners')} <span class="n">{upCount}/{places.length}</span></h3>
      {#if places.length}
        <ul class="rows">
          {#each places as place, i (place.call)}
            {#if i === 0 || groupOf(places[i - 1]) !== groupOf(place)}<li class="grp" role="presentation">{groupName(place)}</li>{/if}
            <li>
              {#if place.flag}<img src={'/flags/' + place.flag + '.svg'} alt="" width="22" height="16" />{/if}
              <b>{place.call}</b>
              <span class="tag" class:off={!place.up}>{place.up ? (place.out ? 'OUT' : 'IN') : t('mapDown')}</span>
            </li>
          {/each}
        </ul>
      {:else}<p class="empty">{t('mapNoPartners')}</p>{/if}
    </section>
    <section>
      <h3>{t('mapHams')} <span class="n">{hams.length}</span></h3>
      {#if hams.length}
        <ul class="rows ham-rows">
          {#each hams as ham (ham.call)}
            <li>
              {#if ham.flag}<img src={'/flags/' + ham.flag + '.svg'} alt="" width="22" height="16" />{:else}<span class="noflag" aria-hidden="true">🏳️</span>{/if}
              <b>{ham.call}</b>
              {#if since(ham.since)}<span class="since">{since(ham.since)}</span>{/if}
            </li>
          {/each}
        </ul>
      {:else}<p class="empty">{t('mapNoHams')}</p>{/if}
    </section>
  </div>
</section>

<style>
  .credit { margin: 4px 0 0; font-size: .75rem; opacity: .7; text-align: right; }
  .netmap { display: grid; gap: 12px; }
  h2 { margin: 0; font-size: 1.15rem; }
  .lead { margin: 0; color: #3a566c; }
  .warn { color: #8a5a00; }
  .styles { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }
  .styles span { margin-right: 4px; font-size: .8rem; font-weight: 800; letter-spacing: .06em; text-transform: uppercase; color: #1d5d8c; }
  .styles button { margin: 0; min-height: 34px; padding: 4px 12px; border: 1px solid #9db8cb; border-radius: 999px; background: #ffffffc4; box-shadow: none; color: #234968; font: inherit; font-size: .86rem; font-weight: 650; cursor: pointer; }
  .styles button.on { border-color: #176687; background: #176687; color: #fff; }
  .zoom-ctl { position: absolute; top: 10px; right: 10px; display: grid; gap: 4px; }
  .zoom-ctl button { width: 34px; height: 34px; min-height: 0; margin: 0; padding: 0; border: 1px solid #ffffff55; border-radius: 8px; background: #06131fcc; box-shadow: none; color: #fff; font: inherit; font-size: 1.15rem; line-height: 1; cursor: pointer; }
  .zoom-ctl button:disabled { opacity: .4; cursor: default; }
  svg { cursor: zoom-in; }
  svg.zoomed { cursor: grab; }
  .block-title { margin: 6px 0 -4px; font-size: 1rem; }
  .stage { user-select: none; -webkit-user-select: none; position: relative; overflow: hidden; border-radius: 16px; background: #06131f; box-shadow: 0 12px 30px #06131f55, inset 0 0 0 1px #3f7aa855; }
  svg { display: block; width: 100%; height: auto; }
  .grid { stroke: #5aa0d018; stroke-width: .15; }
  .land { fill: none; stroke: #ffffff55; stroke-linejoin: round; }
  .node-dot { fill: #0e3b34; stroke: #3df2b4; stroke-width: .5; }
  .node-dot.down { stroke: #f0a23a; fill: #3a2a0a; }
  .ham-dot { fill: #6fc7ff33; stroke: #6fc7ff; stroke-width: .3; }
  .flag { pointer-events: none; }
  .label { fill: #e8f6ff; font-size: 2.7px; font-weight: 800; letter-spacing: .02em; paint-order: stroke; stroke: #06131f; stroke-width: .7px; }
  .home { fill: #ffb12e; stroke: #fff; filter: drop-shadow(0 0 2px #ffb12e); }
  .home-hole { fill: #0b2233; }
  .home-ring { fill: none; stroke: #ffb12e; stroke-width: .5; }
  .home-label { fill: #ffd98a; font-size: 3.2px; }
  .legend { position: absolute; left: 10px; bottom: 8px; display: flex; flex-wrap: wrap; gap: 4px 14px; margin: 0; padding: 4px 10px; list-style: none; border-radius: 999px; background: #06131fcc; color: #cfe6f6; font-size: .74rem; }
  .legend li { display: flex; align-items: center; gap: 6px; }
  .k { display: inline-block; width: 18px; height: 0; border-top: 3px dashed; }
  .k.up { border-color: #3df2b4; }
  .k.off { border-color: #f0a23a; }
  .k.ham { border-color: #6fc7ff; }
  .lists { display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 12px; }
  .lists section { padding: 12px 14px; border: 1px solid #b9cbd9; border-radius: 14px; background: #ffffffc4; }
  h3 { margin: 0 0 8px; font-size: .95rem; }
  .n { margin-left: 6px; padding: 1px 8px; border-radius: 999px; background: #dcecf8; color: #1d5d8c; font-size: .78rem; }
  .rows { display: grid; gap: 4px 10px; margin: 0; padding: 0; list-style: none; }
  .ham-rows { grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); }
  .rows li.grp { margin-top: 4px; padding: 2px 0; border-bottom: 1px solid #b9cbd9; font-size: .72rem; font-weight: 800; letter-spacing: .1em; color: #1d5d8c; }
  .rows li { display: flex; align-items: center; gap: 8px; min-width: 0; }
  .rows img { border-radius: 2px; box-shadow: 0 0 0 1px #0002; flex: none; }
  .noflag { width: 22px; text-align: center; }
  .tag { margin-left: auto; padding: 0 8px; border-radius: 999px; background: #d6f5e8; color: #0b6b4b; font-size: .72rem; font-weight: 800; }
  .tag.off { background: #fde8c8; color: #8a5a00; }
  .since { margin-left: auto; color: #5a7488; font-size: .74rem; }
  .empty { margin: 0; color: #5a7488; }
</style>
