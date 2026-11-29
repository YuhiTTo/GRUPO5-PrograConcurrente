import { useEffect, useState } from 'react'

export type Theme = 'light' | 'dark'
const key = 'sircp.tema'

export function initialTheme(): Theme {
  const stored = localStorage.getItem(key)
  if (stored === 'light' || stored === 'dark') return stored
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function useTheme() {
  const [theme, setTheme] = useState<Theme>(initialTheme)

  useEffect(() => {
    document.documentElement.dataset.theme = theme
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', theme === 'dark' ? '#070c19' : '#0d1630')
    localStorage.setItem(key, theme)
  }, [theme])

  return { theme, toggle: () => setTheme((value) => (value === 'dark' ? 'light' : 'dark')) }
}
