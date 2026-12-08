// Tema chiaro, scuro o automatico: la scelta resta nel browser; in automatico si segue quello del sistema.
const key = 'dxregia-theme'
export type ThemePreference = 'auto' | 'light' | 'dark'

function saved(): ThemePreference {
  try {
    const value = localStorage.getItem(key)
    if (value === 'light' || value === 'dark') return value
  } catch { /* si usa il tema del sistema */ }
  return 'auto'
}

const system = matchMedia('(prefers-color-scheme: dark)')
let preference = $state<ThemePreference>(saved())
let systemDark = $state(system.matches)
// Il colore della barra di stato (iPhone) segue l'intestazione: opaca bianca di giorno, scura di notte.
function paintStatusBar() {
  const meta = document.querySelector('meta[name=theme-color]')
  if (location.pathname.startsWith('/admin')) return // l'app Admin tiene il suo colore arancione
  if (meta) meta.setAttribute('content', document.documentElement.dataset.theme === 'dark' ? '#08111a' : '#ffffff')
}
const effective = () => preference === 'auto' ? (systemDark ? 'dark' : 'light') : preference
document.documentElement.dataset.theme = effective()
paintStatusBar()
system.addEventListener('change', event => {
  systemDark = event.matches
  document.documentElement.dataset.theme = effective()
paintStatusBar()
})

export const currentTheme = () => effective()
export const themePreference = () => preference

export function setThemePreference(next: ThemePreference) {
  preference = next
  document.documentElement.dataset.theme = effective()
paintStatusBar()
  try {
    if (next === 'auto') localStorage.removeItem(key)
    else localStorage.setItem(key, next)
  } catch { /* solo una comodità */ }
}

// Per il pannello telefono: passa da chiaro a scuro e viceversa.
export const toggleTheme = () => setThemePreference(effective() === 'dark' ? 'light' : 'dark')
