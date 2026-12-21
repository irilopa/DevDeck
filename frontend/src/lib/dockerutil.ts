import type { ComposeProject, Container, DockerImage, DockerNetwork, DockerVolume, ListenPort } from './types'

/** Ordena: fijados primero, luego en marcha, en pausa y el resto; por nombre dentro de cada grupo. */
export function sortContainers(list: Container[], pinned: string[] = []): Container[] {
  const pinSet = new Set(pinned)
  const rank = (c: Container) => (c.state === 'running' ? 0 : c.state === 'paused' ? 1 : 2)
  return [...list].sort((a, b) => {
    const pa = pinSet.has(a.name) ? 0 : 1
    const pb = pinSet.has(b.name) ? 0 : 1
    return pa - pb || rank(a) - rank(b) || a.name.localeCompare(b.name)
  })
}

export function sortProjects(list: ComposeProject[], pinned: string[] = []): ComposeProject[] {
  const pinSet = new Set(pinned)
  return [...list].sort((a, b) => {
    const pa = pinSet.has(a.name) ? 0 : 1
    const pb = pinSet.has(b.name) ? 0 : 1
    return pa - pb || a.name.localeCompare(b.name)
  })
}

export interface ContainerGroup {
  project: string // '' para contenedores independientes
  items: Container[]
}

/** Agrupa contenedores por proyecto Compose (independientes al final). */
export function groupByProject(list: Container[]): ContainerGroup[] {
  const map = new Map<string, Container[]>()
  for (const c of list) {
    const key = c.project || ''
    const arr = map.get(key)
    if (arr) arr.push(c)
    else map.set(key, [c])
  }
  const groups: ContainerGroup[] = []
  const keys = [...map.keys()].sort((a, b) => {
    if (!a) return 1
    if (!b) return -1
    return a.localeCompare(b)
  })
  for (const k of keys) {
    groups.push({ project: k, items: map.get(k)! })
  }
  return groups
}

export interface PublishedPort {
  raw: string
  host: string
  hostPort: number
  proto: string
  address: string
  url: string | null
}

/**
 * Parsea un mapeo de puerto como `3000→3000/tcp` o `127.0.0.1:5432→5432/tcp`.
 * Devuelve null si el puerto no está publicado en el host (p. ej. `6379/tcp`).
 */
export function parsePublishedPort(spec: string): PublishedPort | null {
  const m = spec.trim().match(/^(?:([^:]+):)?(\d+)→\d+\/(tcp|udp)$/i)
  if (!m) return null
  const host = m[1] && m[1] !== '0.0.0.0' && m[1] !== '::' ? m[1] : 'localhost'
  const hostPort = Number.parseInt(m[2], 10)
  const proto = m[3].toLowerCase()
  if (!Number.isInteger(hostPort) || hostPort < 1 || hostPort > 65535) return null
  const address = `${host}:${hostPort}`
  const isHttps = hostPort === 443 || hostPort === 8443
  const url = proto === 'tcp' ? `${isHttps ? 'https' : 'http'}://${address}` : null
  return { raw: spec, host, hostPort, proto, address, url }
}

/** Cruza un puerto en escucha del sistema con el contenedor Docker que lo publica. */
export function matchPortToContainer(p: ListenPort, containers: Container[] | null): Container | null {
  if (!containers || !containers.length) return null
  for (const c of containers) {
    if (c.state !== 'running') continue
    for (const raw of c.ports) {
      const parsed = parsePublishedPort(raw)
      if (parsed && parsed.hostPort === p.port && parsed.proto === p.proto.toLowerCase()) {
        return c
      }
    }
  }
  return null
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
