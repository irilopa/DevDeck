import type { ServiceUnit } from './types'

export type UnitHealth = 'running' | 'exited' | 'failed' | 'inactive' | 'transition'

/** Estado visual de una unidad: colores semánticos (verde, ámbar, rojo, gris). */
export function health(u: ServiceUnit): UnitHealth {
  if (u.active === 'failed') return 'failed'
  if (u.active === 'activating' || u.active === 'deactivating' || u.active === 'reloading') return 'transition'
  if (u.active === 'active') return u.sub === 'exited' ? 'exited' : 'running'
  return 'inactive'
}

export type SvcFilter = 'all' | 'active' | 'failed' | 'inactive'

export function filterUnits(list: ServiceUnit[], q: string, f: SvcFilter): ServiceUnit[] {
  const n = q.trim().toLowerCase()
  return list.filter((u) => {
    const h = health(u)
    if (f === 'active' && h !== 'running' && h !== 'exited' && h !== 'transition') return false
    if (f === 'failed' && h !== 'failed') return false
    if (f === 'inactive' && h !== 'inactive') return false
    return !n || [u.name, u.description, u.sub, u.enabled].some((x) => x.toLowerCase().includes(n))
  })
}

/** Fijados primero, después los fallidos (lo que hay que mirar), activos y el resto; por nombre dentro de cada grupo. */
export function sortUnits(list: ServiceUnit[], pinned: string[] = []): ServiceUnit[] {
  const pinSet = new Set(pinned)
  const rank: Record<UnitHealth, number> = { failed: 0, transition: 1, running: 2, exited: 3, inactive: 4 }
  return [...list].sort((a, b) => {
    const pa = pinSet.has(a.name) ? 0 : 1
    const pb = pinSet.has(b.name) ? 0 : 1
    return pa - pb || rank[health(a)] - rank[health(b)] || a.name.localeCompare(b.name)
  })
}

/** Acciones que tienen sentido según el estado actual. */
export function canStart(u: ServiceUnit) { return u.active !== 'active' && u.enabled !== 'masked' && u.load !== 'masked' }
export function canStop(u: ServiceUnit) { return u.active === 'active' || u.active === 'activating' }
export function canToggleEnable(u: ServiceUnit) { return ['enabled', 'disabled'].includes(u.enabled) }

/** Texto para mostrar en lugar del nombre técnico sin el sufijo. */
export const shortName = (n: string) => n.replace(/\.service$/, '')

/** Oculta el valor de una variable secreta salvo que se pida verla. */
export const maskValue = (v: string) => (v ? '•'.repeat(Math.min(v.length, 12)) : '')
