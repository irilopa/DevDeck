import { bytes } from './format'
import { publishedPort } from './dockerutil'
import type { Container, ListenPort, NetConn } from './types'

/** «1.2 MiB/s». */
export const rate = (bps: number) => bytes(bps) + '/s'

/**
 * Techo de una gráfica de tráfico: el pico redondeado a 1, 2, 5 × 10^n, con un
 * mínimo para que el ruido de unos pocos bytes no llene la gráfica.
 */
export function niceMax(hist: number[], floor = 1000): number {
  const peak = Math.max(floor, ...hist)
  const exp = 10 ** Math.floor(Math.log10(peak))
  for (const m of [1, 2, 5, 10]) if (peak <= m * exp) return m * exp
  return 10 * exp
}

const SERVICES: Record<number, string> = {
  20: 'FTP datos', 21: 'FTP', 22: 'SSH', 25: 'SMTP', 53: 'DNS', 67: 'DHCP', 80: 'HTTP', 110: 'POP3', 123: 'NTP', 143: 'IMAP', 443: 'HTTPS',
  445: 'SMB', 631: 'IPP (CUPS)', 993: 'IMAPS', 1883: 'MQTT', 3000: 'Dev server', 3306: 'MySQL', 5173: 'Vite', 5353: 'mDNS', 5432: 'PostgreSQL',
  5672: 'RabbitMQ', 6379: 'Redis', 8000: 'HTTP alt.', 8080: 'HTTP alt.', 8443: 'HTTPS alt.', 9200: 'Elasticsearch', 27017: 'MongoDB',
}
export const wellKnown = (port: number) => SERVICES[port] ?? ''

const has = (q: string, ...f: string[]) => {
  const n = q.trim().toLowerCase()
  return !n || f.some((x) => x.toLowerCase().includes(n))
}
export const filterPorts = (l: ListenPort[], q: string) =>
  l.filter((p) => has(q, String(p.port), p.process, String(p.pid), p.proto, wellKnown(p.port), ...p.addrs))
export const filterConns = (l: NetConn[], q: string, onlyEstablished: boolean) =>
  l.filter((c) => (!onlyEstablished || c.state === 'ESTABLISHED') && has(q, c.process, c.local, c.remote, c.state, String(c.pid)))

// Mismas reglas que el backend (netmon.ValidHost); la validación real está en Go.
const LABEL = '[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?'
const HOST = new RegExp(`^${LABEL}(?:\\.${LABEL})*$`)
const IPV4 = /^(?:\d{1,3}\.){3}\d{1,3}$/
const IPV6 = /^[0-9a-fA-F:]+$/
export function validHost(h: string): boolean {
  h = h.trim()
  if (!h || h.length > 253) return false
  if (h.includes(':')) return IPV6.test(h) && h.split(':').length >= 3
  return IPV4.test(h) || HOST.test(h)
}
export const validPort = (n: number) => Number.isInteger(n) && n >= 1 && n <= 65535

/** Pérdida de paquetes → nivel de color semántico. */
export function lossLevel(pct: number): 'ok' | 'warn' | 'danger' {
  return pct === 0 ? 'ok' : pct < 50 ? 'warn' : 'danger'
}

/** Procesos que nunca se ofrecen para cerrar desde «liberar puerto». */
export const canFree = (p: ListenPort) => p.pid > 1

/**
 * Contenedor que publica este puerto, si el proceso que escucha es el proxy de
 * Docker (o no se ve, porque es de root). Un proceso normal del equipo que use
 * el mismo número no cuenta: ese se cierra como cualquier otro.
 */
export function containerForPort(p: ListenPort, containers: readonly Container[]): Container | null {
  if (p.proto !== 'tcp' && p.proto !== 'tcp6') return null
  if (p.pid > 0 && !/^(docker-proxy|rootlessport|rootlesskit)/.test(p.process)) return null
  return containers.find((c) => c.state === 'running' && c.ports.some((s) => publishedPort(s)?.port === p.port)) ?? null
}
