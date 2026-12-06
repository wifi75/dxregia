import './glass.css'
import './controls.css'
import './theme.css'
import './theme.svelte'
import { mount } from 'svelte'

// Una risposta 401 dalle API del pannello significa sessione scaduta: il pannello torna all'accesso.
const nativeFetch = window.fetch.bind(window)
window.fetch = async (...args: Parameters<typeof fetch>) => {
  const response = await nativeFetch(...args)
  if (response.status === 401) {
    const input = args[0]
    const url = typeof input === 'string' ? input : input instanceof URL ? input.pathname : input.url
    if (new URL(url, location.href).pathname.startsWith('/api/') && !/\/api\/auth(\/|$)/.test(url)) {
      window.dispatchEvent(new Event('dxregia-unauthorized'))
    }
  }
  return response
}
// Gli aggiornamenti periodici (da 5 secondi in su) si fermano quando la scheda è in secondo piano o il telefono è bloccato:
// niente richieste inutili al nodo e meno batteria. Gli orologi al secondo continuano e al ritorno tutto riparte da solo.
const nativeInterval = window.setInterval.bind(window)
window.setInterval = ((handler: TimerHandler, delay?: number, ...args: unknown[]) => {
  if (typeof handler !== 'function' || delay === undefined || delay < 5000) return nativeInterval(handler, delay, ...args)
  return nativeInterval(() => { if (!document.hidden) handler(...args) }, delay)
}) as typeof window.setInterval
// Dopo un aggiornamento i nomi dei file cambiano: un browser con la pagina vecchia non trova più la parte richiesta.
// Si ricarica una sola volta per prendere la versione nuova.
window.addEventListener('vite:preloadError', () => {
  try {
    if (sessionStorage.getItem('dxregia-reloaded')) return
    sessionStorage.setItem('dxregia-reloaded', '1')
  } catch { return }
  location.reload()
})
import App from './App.svelte'

mount(App, { target: document.getElementById('app')! })

// Service worker: serve all'installazione come app e per aprire il portale anche senza rete.
if ('serviceWorker' in navigator && location.protocol === 'https:') {
  window.addEventListener('load', () => { void navigator.serviceWorker.register('/sw.js').catch(() => {}) })
}
