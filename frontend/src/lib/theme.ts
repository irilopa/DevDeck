import type { ThemeSetting } from './types'

/** «system» deja que decida el navegador (color-scheme: light dark). */
export function applyTheme(th: ThemeSetting) {
  const root = document.documentElement
  if (th === 'system') root.removeAttribute('data-theme')
  else root.dataset.theme = th
}
