import { beforeEach, describe, expect, it, vi } from 'vitest'

// The module reads matchMedia when it loads, so mock it first and import fresh.
async function load(systemDark: boolean) {
  vi.resetModules()
  window.matchMedia = vi.fn().mockReturnValue({ matches: systemDark, addEventListener: vi.fn() }) as unknown as typeof window.matchMedia
  return import('./theme')
}

describe('theme', () => {
  beforeEach(() => {
    localStorage.clear()
    document.documentElement.className = ''
  })

  it('follows the system by default', async () => {
    const t = await load(true)
    t.initTheme()
    expect(t.getThemePref()).toBe('system')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('light and dark override the system and are cached', async () => {
    const t = await load(true)
    t.setThemePref('light')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    t.setThemePref('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(localStorage.getItem('fitdock-theme')).toBe('dark')
  })

  it('treats unknown values as system', async () => {
    const t = await load(false)
    t.setThemePref('blue')
    expect(t.getThemePref()).toBe('system')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })
})
