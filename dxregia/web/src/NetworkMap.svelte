<script lang="ts">
  import { onMount } from 'svelte'
  import { dxccFlags } from './dxccFlags'
  import { landPath, countryCenter } from './worldMap'

  // Mappa della rete: il nodo al centro, i nodi partner collegati con un raggio animato e i radioamatori in telnet raggruppati per paese.
  // I dati sono quelli di /api/presence (stesso snapshot del pannello), aggiornati ogni 10 secondi.
  type Channel = { Call: string; Kind: string; State: string; Since: number; Outbound: boolean; DXCC?: number }
  type Snapshot = { PartnerConnect?: boolean; Channels?: Channel[]; PartnerDXCC?: Record<string, number> }
  let { nodeCall = '' }: { nodeCall?: string } = $props()

  let snapshot = $state<Snapshot>({})
  let failed = $state(false)
  let calm = $state(false)
  let updated = $state(0)

  async function load() {
    try {
      const response = await fetch('/api/presence', { cache: 'no-store', signal: AbortSignal.timeout(6000) })
      if (!response.ok) throw new Error()
      snapshot = await response.json()
      failed = false
      updated = Date.now()
    } catch { failed = true }
  }
  onMount(() => {
    calm = matchMedia('(prefers-reduced-motion: reduce)').matches
    void load()
    const timer = setInterval(() => { if (document.visibilityState === 'visible') void load() }, 10000)
    return () => clearInterval(timer)
  })

  // Il nodo è in Italia: se un giorno serve altrove basta cambiare questo punto.
  const home: [number, number] = countryCenter['it'] ?? [12.5, 42.5]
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
    return list.sort((a, b) => a.call.localeCompare(b.call))
  })

  type Ham = { call: string; flag: string; since: number }
  const hams = $derived.by(() => {
    const seen = new Set<string>()
    const list: Ham[] = []
    for (const channel of snapshot.Channels ?? []) {
      if ((channel.Kind !== 'telnet' && channel.Kind !== 'user') || seen.has(channel.Call)) continue
      seen.add(channel.Call)
      list.push({ call: channel.Call, flag: (channel.DXCC && dxccFlags[channel.DXCC]) || '', since: channel.Since })
    }
    return list.sort((a, b) => a.call.localeCompare(b.call))
  })
  const hamCountries = $derived.by(() => {
    const groups: Record<string, { flag: string; calls: string[]; x: number; y: number }> = {}
    for (const ham of hams) {
      const center = countryCenter[flagBase(ham.flag)]
      if (!center) continue
      const base = point(center)
      groups[ham.flag] ??= { flag: ham.flag, calls: [], x: base.x, y: base.y }
      groups[ham.flag].calls.push(ham.call)
    }
    return Object.values(groups)
  })

  const here = point(home)
  // Arco che parte dal nodo e si alza verso l'alto in proporzione alla distanza.
  function arc(x: number, y: number) {
    const mx = (here.x + x) / 2
    const my = (here.y + y) / 2 - Math.hypot(x - here.x, y - here.y) * 0.28
    return `M${here.x} ${here.y} Q${mx} ${my} ${x} ${y}`
  }
  const upCount = $derived(places.filter(place => place.up).length)
  function since(seconds: number) {
    if (!seconds) return ''
    const minutes = Math.max(0, Math.round((Date.now() / 1000 - seconds) / 60))
    return minutes < 60 ? minutes + ' min' : Math.floor(minutes / 60) + ' h ' + (minutes % 60) + ' min'
  }
</script>

<section class="netmap">
  <h2>Mappa della rete</h2>
  <p class="lead">
    <strong>{upCount}</strong> {upCount === 1 ? 'nodo partner collegato' : 'nodi partner collegati'} su {places.length}
    · <strong>{hams.length}</strong> {hams.length === 1 ? 'radioamatore' : 'radioamatori'} in telnet
    {#if failed}<span class="warn">· aggiornamento non riuscito, riprovo</span>{/if}
  </p>

  <div class="stage" aria-label="Mappa del mondo con i collegamenti del nodo">
    <svg viewBox="0 8 360 138" role="img" aria-labelledby="netmap-title" preserveAspectRatio="xMidYMid meet">
      <title id="netmap-title">Collegamenti del nodo {nodeCall} con i nodi partner e i radioamatori</title>
      <defs>
        <radialGradient id="netmap-sea" cx="50%" cy="45%" r="75%"><stop offset="0" stop-color="#12395c" /><stop offset="1" stop-color="#06131f" /></radialGradient>
        <filter id="netmap-glow" x="-30%" y="-30%" width="160%" height="160%"><feGaussianBlur stdDeviation="1.1" result="b" /><feMerge><feMergeNode in="b" /><feMergeNode in="SourceGraphic" /></feMerge></filter>
      </defs>
      <rect x="0" y="8" width="360" height="138" fill="url(#netmap-sea)" />
      {#each Array.from({ length: 11 }, (_, i) => 8 + i * 14) as y}<line x1="0" x2="360" y1={y} y2={y} class="grid" />{/each}
      {#each Array.from({ length: 24 }, (_, i) => i * 15) as x}<line y1="8" y2="146" x1={x} x2={x} class="grid" />{/each}
      <path d={landPath} class="land" />

      {#each hamCountries as group (group.flag)}
        <path d={arc(group.x, group.y)} class="link ham-link" class:still={calm} />
      {/each}
      {#each places as place (place.call)}
        <path d={arc(place.x, place.y)} class="link" class:down={!place.up} class:still={calm} filter="url(#netmap-glow)" />
        {#if place.up && !calm}
          <circle r="1.4" class="pulse"><animateMotion dur="3.2s" repeatCount="indefinite" path={arc(place.x, place.y)} /></circle>
          {#if !place.out}<circle r="1" class="pulse back"><animateMotion dur="4.1s" repeatCount="indefinite" path={arc(place.x, place.y)} keyPoints="1;0" keyTimes="0;1" calcMode="linear" /></circle>{/if}
        {/if}
      {/each}

      {#each hamCountries as group (group.flag)}
        <g transform={`translate(${group.x} ${group.y})`}>
          <title>{group.calls.join(', ')}</title>
          <circle r={1.6 + Math.min(group.calls.length, 8) * 0.35} class="ham-dot" />
          <image href={'/flags/' + group.flag + '.svg'} x="-2.6" y="-1.9" width="5.2" height="3.9" preserveAspectRatio="xMidYMid slice" class="flag" />
          {#if group.calls.length > 1}<text x="3.4" y="-2" class="count">{group.calls.length}</text>{/if}
        </g>
      {/each}
      {#each places as place (place.call)}
        <g transform={`translate(${place.x} ${place.y})`}>
          <title>{place.call} · {place.up ? 'collegato' : 'non collegato'}</title>
          <circle r="3.4" class="node-dot" class:down={!place.up} />
          <image href={'/flags/' + place.flag + '.svg'} x="-2.6" y="-1.9" width="5.2" height="3.9" preserveAspectRatio="xMidYMid slice" class="flag" />
          <text y="-4.6" class="label" text-anchor="middle">{place.call}</text>
        </g>
      {/each}

      <g transform={`translate(${here.x} ${here.y})`}>
        {#if !calm}<circle r="3" class="home-ring"><animate attributeName="r" values="3;11" dur="2.4s" repeatCount="indefinite" /><animate attributeName="opacity" values=".7;0" dur="2.4s" repeatCount="indefinite" /></circle>{/if}
        <circle r="3.4" class="home" />
        <text y="-5.8" class="label home-label" text-anchor="middle">{nodeCall || 'Nodo'}</text>
      </g>
    </svg>
    <ul class="legend" aria-hidden="true">
      <li><i class="k up"></i>Partner collegato</li>
      <li><i class="k off"></i>Partner non collegato</li>
      <li><i class="k ham"></i>Radioamatori (telnet)</li>
    </ul>
  </div>

  <div class="lists">
    <section>
      <h3>Nodi partner <span class="n">{upCount}/{places.length}</span></h3>
      {#if places.length}
        <ul class="rows">
          {#each places as place (place.call)}
            <li>
              {#if place.flag}<img src={'/flags/' + place.flag + '.svg'} alt="" width="22" height="16" />{/if}
              <b>{place.call}</b>
              <span class="tag" class:off={!place.up}>{place.up ? (place.out ? 'OUT' : 'IN') : 'non collegato'}</span>
            </li>
          {/each}
        </ul>
      {:else}<p class="empty">Nessun nodo partner collegato in questo momento.</p>{/if}
    </section>
    <section>
      <h3>Radioamatori collegati <span class="n">{hams.length}</span></h3>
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
      {:else}<p class="empty">Nessun radioamatore collegato in telnet.</p>{/if}
    </section>
  </div>
</section>

<style>
  .netmap { display: grid; gap: 12px; }
  h2 { margin: 0; font-size: 1.15rem; }
  .lead { margin: 0; color: #3a566c; }
  .warn { color: #8a5a00; }
  .stage { position: relative; overflow: hidden; border-radius: 16px; background: #06131f; box-shadow: 0 12px 30px #06131f55, inset 0 0 0 1px #3f7aa855; }
  svg { display: block; width: 100%; height: auto; }
  .grid { stroke: #5aa0d018; stroke-width: .15; }
  .land { fill: #1d4d73; stroke: #5fb3e6; stroke-width: .18; stroke-linejoin: round; opacity: .95; }
  .link { fill: none; stroke: #3df2b4; stroke-width: .55; stroke-linecap: round; stroke-dasharray: 3 2.4; animation: flow 1.4s linear infinite; }
  .link.down { stroke: #f0a23a; opacity: .55; animation: none; stroke-dasharray: 1 2.2; }
  .ham-link { stroke: #6fc7ff; stroke-width: .3; opacity: .65; stroke-dasharray: 1.2 1.8; animation-duration: 2.2s; }
  .link.still, .still { animation: none; }
  @keyframes flow { to { stroke-dashoffset: -11; } }
  .pulse { fill: #eafff8; filter: drop-shadow(0 0 2px #3df2b4); }
  .pulse.back { fill: #9be7ff; }
  .node-dot { fill: #0e3b34; stroke: #3df2b4; stroke-width: .5; }
  .node-dot.down { stroke: #f0a23a; fill: #3a2a0a; }
  .ham-dot { fill: #6fc7ff33; stroke: #6fc7ff; stroke-width: .3; }
  .flag { pointer-events: none; }
  .count { fill: #fff; font-size: 2.6px; font-weight: 800; paint-order: stroke; stroke: #06131f; stroke-width: .6px; }
  .label { fill: #e8f6ff; font-size: 2.7px; font-weight: 800; letter-spacing: .02em; paint-order: stroke; stroke: #06131f; stroke-width: .7px; }
  .home { fill: #ffb12e; stroke: #fff; stroke-width: .6; filter: drop-shadow(0 0 3px #ffb12e); }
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
  .rows li { display: flex; align-items: center; gap: 8px; min-width: 0; }
  .rows img { border-radius: 2px; box-shadow: 0 0 0 1px #0002; flex: none; }
  .noflag { width: 22px; text-align: center; }
  .tag { margin-left: auto; padding: 0 8px; border-radius: 999px; background: #d6f5e8; color: #0b6b4b; font-size: .72rem; font-weight: 800; }
  .tag.off { background: #fde8c8; color: #8a5a00; }
  .since { margin-left: auto; color: #5a7488; font-size: .74rem; }
  .empty { margin: 0; color: #5a7488; }
</style>
