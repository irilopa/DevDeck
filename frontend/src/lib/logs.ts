import type { LogLine } from './types'

/** Máximo de líneas que se conservan en memoria por visor. */
export const MAX_LINES = 5000
/** Máximo de líneas que se dibujan a la vez; el resto sigue en memoria. */
export const MAX_RENDER = 1500

export interface Segment { text: string; hit: boolean }

/** Parte `text` en trozos marcando las coincidencias de `query`, sin distinguir mayúsculas. */
export function highlight(text: string, query: string): Segment[] {
  const q = query.trim()
  if (!q) return [{ text, hit: false }]
  const out: Segment[] = []
  const lower = text.toLowerCase()
  const needle = q.toLowerCase()
  let i = 0
  while (i < text.length) {
    const j = lower.indexOf(needle, i)
    if (j < 0) break
    if (j > i) out.push({ text: text.slice(i, j), hit: false })
    out.push({ text: text.slice(j, j + needle.length), hit: true })
    i = j + needle.length
  }
  if (i < text.length) out.push({ text: text.slice(i), hit: false })
  return out.length ? out : [{ text, hit: false }]
}

export function matches(line: LogLine, query: string): boolean {
  const q = query.trim().toLowerCase()
  return !q || line.text.toLowerCase().includes(q)
}

/** Añade líneas respetando el límite de memoria: descarta las más antiguas. */
export function appendLines(current: LogLine[], incoming: LogLine[], max = MAX_LINES): LogLine[] {
  const all = current.length === 0 ? incoming : current.concat(incoming)
  return all.length > max ? all.slice(all.length - max) : all
}

/** Hora local HH:MM:SS.mmm a partir del timestamp RFC 3339 de Docker. */
export function shortTime(ts: string): string {
  if (!ts) return ''
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return ''
  const p = (n: number, w = 2) => String(n).padStart(w, '0')
  return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}.${p(d.getMilliseconds(), 3)}`
}

/** Texto plano de las líneas, con marca de tiempo completa, listo para copiar o guardar. */
export function toPlainText(lines: LogLine[]): string {
  return lines.map((l) => (l.ts ? `${l.ts} ${l.text}` : l.text)).join('\n') + (lines.length ? '\n' : '')
}

/** Nombre de fichero seguro para un registro: solo letras, cifras, punto, guion y guion bajo. */
export function logFileName(container: string, now = new Date()): string {
  const safe = container.replace(/[^a-zA-Z0-9._-]+/g, '_').replace(/^[._-]+/, '') || 'contenedor'
  const p = (n: number) => String(n).padStart(2, '0')
  const stamp = `${now.getFullYear()}${p(now.getMonth() + 1)}${p(now.getDate())}-${p(now.getHours())}${p(now.getMinutes())}`
  return `${safe}-${stamp}.log`
}

/** Gravedad detectada en una línea: 0 sin nivel, 1 depuración, 2 info, 3 aviso, 4 error. */
export type Level = 0 | 1 | 2 | 3 | 4

// Palabras de nivel habituales: «ERROR», «[warn]», «level=info», «"level":"debug"»…
const levelRe = /(?:^|[^a-z0-9])(fatal|panic|emerg(?:ency)?|alert|crit(?:ical)?|err(?:or)?|warn(?:ing)?|notice|info|debug|trace)(?![a-z])/i
const levelOf: Record<string, Level> = {
  fatal: 4, panic: 4, emerg: 4, emergency: 4, alert: 4, crit: 4, critical: 4, err: 4, error: 4,
  warn: 3, warning: 3, notice: 2, info: 2, debug: 1, trace: 1,
}
const levelCache = new WeakMap<LogLine, Level>()

/** Nivel propio de una línea, mirando solo su comienzo para no confundir mensajes que citan «error». */
export function detectLevel(line: LogLine): Level {
  let lv = levelCache.get(line)
  if (lv === undefined) {
    const m = levelRe.exec(line.text.slice(0, 120))
    lv = m ? levelOf[m[1].toLowerCase()] : 0
    levelCache.set(line, lv)
  }
  return lv
}

// Continuaciones de un mensaje anterior: líneas sangradas y trazas de pila.
const continuationRe = /^(?:\s|at |caused by|traceback|\.\.\. \d+ more|goroutine \d+)/i

/**
 * Nivel de cada línea. Las continuaciones sin nivel propio (trazas de pila)
 * heredan el de la línea anterior, para no perderlas al filtrar.
 */
export function levelsOf(lines: readonly LogLine[]): Level[] {
  const out: Level[] = new Array(lines.length)
  let prev: Level = 0
  for (let i = 0; i < lines.length; i++) {
    const lv = detectLevel(lines[i])
    out[i] = lv || (continuationRe.test(lines[i].text) ? prev : 0)
    prev = out[i]
  }
  return out
}
