// Effetti grafici di festa del portale: li sceglie il sysop dal pannello, qui si leggono dal nodo.
export const effects = $state({ Snow: false, Lights: false, Santa: false, Sleigh: false, WireStyle: '' })

export async function loadEffects() {
  try {
    const response = await fetch('/api/effects', { signal: AbortSignal.timeout(6000) })
    if (response.ok) Object.assign(effects, await response.json())
  } catch { /* senza risposta restano spenti */ }
}
