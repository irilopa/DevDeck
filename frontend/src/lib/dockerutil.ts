import type { ComposeProject, Container, DockerImage, DockerNetwork, DockerVolume } from './types'

/** Ordena: favoritos primero; dentro de cada grupo, en marcha, en pausa y el resto, y después por nombre. */
export function sortContainers(list: Container[], favorites: readonly string[] = []): Container[] {
  const fav = new Set(favorites)
  const rank = (c: Container) => (fav.has(c.name) ? 0 : 3) + (c.state === 'running' ? 0 : c.state === 'paused' ? 1 : 2)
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

export interface PublishedPort { host: string; port: number }

/**
 * Lee un puerto tal como lo formatea el backend («8080→80/tcp»,
 * «127.0.0.1:5432→5432/tcp») y devuelve dónde escucha en el equipo. Los
 * puertos sin publicar («80/tcp») y los UDP no se pueden abrir en el navegador.
 */
export function publishedPort(s: string): PublishedPort | null {
  const m = /^(?:(.+):)?(\d+)→\d+\/tcp$/.exec(s)
  if (!m) return null
  const port = Number(m[2])
  if (port < 1 || port > 65535) return null
  return { host: m[1] ?? 'localhost', port }
}

/** Dirección que se abrirá; IPv6 entre corchetes. */
export function portHref(p: PublishedPort): string {
  const host = p.host === '0.0.0.0' || p.host === '::' ? 'localhost' : p.host.includes(':') ? `[${p.host}]` : p.host
  return `http://${host}:${p.port}/`
}

/** Qué acción principal ofrece cada estado. */
export function primaryAction(state: string): 'stop' | 'unpause' | 'start' {
  if (state === 'running') return 'stop'
  if (state === 'paused') return 'unpause'
  return 'start'
}

// ---- imágenes, volúmenes, redes, compose ----


// Mismas reglas que el backend (dockerx.ValidRef): la validación real está en Go,
// esta copia solo permite avisar antes de enviar.
const REF = /^[a-zA-Z0-9][a-zA-Z0-9._/:@-]{0,254}$/
export const validRef = (r: string) => REF.test(r.trim())

const has = (q: string, ...fields: string[]) => {
  const n = q.trim().toLowerCase()
  return !n || fields.some((f) => f.toLowerCase().includes(n))
}

export const imageName = (i: DockerImage) => i.tags[0] ?? '<none>'
export const filterImages = (l: DockerImage[], q: string) => l.filter((i) => has(q, ...i.tags, i.shortId))
export const filterVolumes = (l: DockerVolume[], q: string) => l.filter((v) => has(q, v.name, v.project, v.driver))
export const filterNetworks = (l: DockerNetwork[], q: string) => l.filter((n) => has(q, n.name, n.driver, n.project, ...n.subnets))
export const filterProjects = (l: ComposeProject[], q: string) => l.filter((p) => has(q, p.name, p.workingDir, ...p.services))

/** Tamaño de un volumen; el daemon puede no informarlo (-1). */
export const sizeOrDash = (n: number, fmt: (n: number) => string) => (n < 0 ? '–' : fmt(n))

export type ProjectState = 'running' | 'partial' | 'stopped'
export function projectState(p: ComposeProject): ProjectState {
  if (p.running === 0) return 'stopped'
  return p.running >= p.total ? 'running' : 'partial'
}

/** «hace 3 días», «hace 2 h», … a partir de un instante UNIX en segundos. */
export function age(unixSec: number, nowMs = Date.now()): string {
  const s = Math.max(0, Math.floor(nowMs / 1000 - unixSec))
  if (s < 60) return 'ahora'
  const units: [number, string][] = [[86400 * 365, 'a'], [86400 * 30, 'mes'], [86400, 'd'], [3600, 'h'], [60, 'min']]
  for (const [sec, label] of units) {
    if (s >= sec) {
      const n = Math.floor(s / sec)
      return `hace ${n} ${label === 'mes' && n > 1 ? 'meses' : label}`
    }
  }
  return 'ahora'
}
