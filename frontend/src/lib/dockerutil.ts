import type { Container } from './types'

/** Ordena: en marcha primero, después por nombre. */
export function sortContainers(list: Container[]): Container[] {
  const rank = (c: Container) => (c.state === 'running' ? 0 : c.state === 'paused' ? 1 : 2)
  return [...list].sort((a, b) => rank(a) - rank(b) || a.name.localeCompare(b.name))
}

export type StateFilter = 'all' | 'running' | 'stopped'

export function filterContainers(list: Container[], query: string, state: StateFilter): Container[] {
  const q = query.trim().toLowerCase()
  return list.filter((c) => {
    if (state === 'running' && c.state !== 'running') return false
    if (state === 'stopped' && c.state === 'running') return false
    if (!q) return true
    return [c.name, c.image, c.shortId, c.project, c.status, ...c.ports].some((f) => f.toLowerCase().includes(q))
  })
}

/** Qué acción principal ofrece cada estado. */
export function primaryAction(state: string): 'stop' | 'unpause' | 'start' {
  if (state === 'running') return 'stop'
  if (state === 'paused') return 'unpause'
  return 'start'
}
