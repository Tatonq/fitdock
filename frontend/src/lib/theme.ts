// Light / dark theme. The choice is saved in the settings database; localStorage
// only keeps a copy so the first paint uses the right theme before settings load.
import { useSyncExternalStore } from 'react'

export type ThemePref = 'system' | 'light' | 'dark'

const KEY = 'fitdock-theme'
const media = typeof window !== 'undefined' && window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null
const listeners = new Set<() => void>()

function normalize(v: unknown): ThemePref {
  return v === 'light' || v === 'dark' ? v : 'system'
}

function stored(): ThemePref {
  try {
    return normalize(localStorage.getItem(KEY))
  } catch {
    return 'system'
  }
}

let pref: ThemePref = stored()

function apply() {
  const dark = pref === 'dark' || (pref === 'system' && !!media?.matches)
  const root = document.documentElement
  root.classList.toggle('dark', dark)
  root.style.colorScheme = dark ? 'dark' : 'light'
  listeners.forEach((l) => l())
}

media?.addEventListener?.('change', () => {
  if (pref === 'system') apply()
})

/** Applies the cached theme; call once before the first render. */
export function initTheme() {
  apply()
}

/** Switches the theme now and caches the choice for the next start. */
export function setThemePref(p: unknown) {
  pref = normalize(p)
  try {
    localStorage.setItem(KEY, pref)
  } catch {
    // Storage can be unavailable; the database still holds the choice.
  }
  apply()
}

export function getThemePref(): ThemePref {
  return pref
}

function subscribe(l: () => void) {
  listeners.add(l)
  return () => listeners.delete(l)
}

/** True while the dark theme is showing (follows the system when set to "system"). */
export function useDark(): boolean {
  return useSyncExternalStore(subscribe, () => document.documentElement.classList.contains('dark'))
}
