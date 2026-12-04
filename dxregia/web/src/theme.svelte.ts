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
const effective = () => preference === 'auto' ? (systemDark ? 'dark' : 'light') : preference
document.documentElement.dataset.theme = effective()
system.addEventListener('change', event => {
  systemDark = event.matches
  document.documentElement.dataset.theme = effective()
})

export const currentTheme = () => effective()
export const themePreference = () => preference

export function setThemePreference(next: ThemePreference) {
  preference = next
  document.documentElement.dataset.theme = effective()
  try {
    if (next === 'auto') localStorage.removeItem(key)
    else localStorage.setItem(key, next)
  } catch { /* solo una comodità */ }
}

// Per il pannello telefono: passa da chiaro a scuro e viceversa.
export const toggleTheme = () => setThemePreference(effective() === 'dark' ? 'light' : 'dark')
