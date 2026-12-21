import type { LogLine } from './types'

/** Máximo de líneas que se conservan en memoria por visor. */
export const MAX_LINES = 5000
/** Máximo de líneas que se dibujan a la vez; el resto sigue en memoria. */
export const MAX_RENDER = 1500

export interface Segment { text: string; hit: boolean }
export interface AnsiRun { text: string; tone?: string; bold?: boolean; dim?: boolean }

// eslint-disable-next-line no-control-regex
const ANSI_CSI = /\x1b\[([0-9;]*)([A-Za-z])/g
const SERVICE_PREFIX = /^\[([^\]]+)\]\s*/
const ERROR_LEVEL_RE = /\b(error|err|fatal|panic|exception|fail(?:ed)?|warn(?:ing)?)\b/i

const ANSI_TONES: Record<number, string> = {
  30: 'muted', 90: 'muted',
  31: 'danger', 91: 'danger',
  32: 'ok', 92: 'ok',
  33: 'warn', 93: 'warn',
  34: 'info', 94: 'info',
  35: 'accent', 95: 'accent',
  36: 'info', 96: 'info',
}

/** Elimina códigos de escape ANSI para búsquedas, detección JSON y exportado limpio. */
export function stripAnsi(text: string): string {
  return text.replace(ANSI_CSI, '')
}

/** Convierte secuencias SGR ANSI en fragmentos estilizados seguros (sin HTML crudo). */
export function parseAnsi(text: string): AnsiRun[] {
  const runs: AnsiRun[] = []
  let tone: string | undefined
  let bold = false
  let dim = false
  let last = 0
  ANSI_CSI.lastIndex = 0
  let m: RegExpExecArray | null
  while ((m = ANSI_CSI.exec(text)) !== null) {
    if (m.index > last) {
      runs.push({ text: text.slice(last, m.index), tone, bold, dim })
    }
    last = m.index + m[0].length
    if (m[2] !== 'm') continue
    const codes = (m[1] || '0').split(';').map((n) => Number.parseInt(n || '0', 10))
    for (const c of codes) {
      if (c === 0) { tone = undefined; bold = false; dim = false }
      else if (c === 1) bold = true
      else if (c === 2) dim = true
      else if (c === 22) { bold = false; dim = false }
      else if (c === 39) tone = undefined
      else if (c in ANSI_TONES) tone = ANSI_TONES[c]
    }
  }
  if (last < text.length) {
    runs.push({ text: text.slice(last), tone, bold, dim })
  }
  return runs.length ? runs : [{ text }]
}

/** Extrae el nombre del servicio si la línea sigue el formato `[servicio] texto` de Compose. */
export function extractService(text: string): string {
  const clean = stripAnsi(text)
  const m = clean.match(SERVICE_PREFIX)
  return m ? m[1] : ''
}

/** Intenta formatear como JSON si la línea (o el cuerpo tras `[servicio] `) es un objeto o array JSON. */
export function tryFormatJson(text: string): string | null {
  const clean = stripAnsi(text).replace(SERVICE_PREFIX, '').trim()
  if (clean.length < 2) return null
  const first = clean[0]
  const last = clean[clean.length - 1]
  if (!((first === '{' && last === '}') || (first === '[' && last === ']'))) return null
  try {
    const parsed = JSON.parse(clean)
    if (parsed && typeof parsed === 'object') {
      return JSON.stringify(parsed, null, 2)
    }
  } catch {
    // no es JSON válido
  }
  return null
}

/** Indica si una línea es de stderr o contiene marcadores habituales de error/advertencia. */
export function isErrorLike(line: LogLine): boolean {
  return line.err || ERROR_LEVEL_RE.test(stripAnsi(line.text))
}

/** Compila una expresión regular segura; devuelve error si la sintaxis es inválida. */
export function compileRegex(query: string): { re: RegExp | null; error: string } {
  const q = query.trim()
  if (!q) return { re: null, error: '' }
  try {
    return { re: new RegExp(q, 'gi'), error: '' }
  } catch (e) {
    return { re: null, error: e instanceof Error ? e.message : String(e) }
  }
}

/** Parte `text` en trozos marcando las coincidencias de `query`, sin distinguir mayúsculas. */
export function highlight(text: string, query: string, useRegex = false): Segment[] {
  const q = query.trim()
  if (!q) return [{ text, hit: false }]
  if (useRegex) {
    const { re } = compileRegex(q)
    if (!re) return [{ text, hit: false }]
    const out: Segment[] = []
    let last = 0
    let m: RegExpExecArray | null
    while ((m = re.exec(text)) !== null) {
      if (m[0].length === 0) {
        re.lastIndex++
        continue
      }
      if (m.index > last) out.push({ text: text.slice(last, m.index), hit: false })
      out.push({ text: m[0], hit: true })
      last = m.index + m[0].length
    }
    if (last < text.length) out.push({ text: text.slice(last), hit: false })
    return out.length ? out : [{ text, hit: false }]
  }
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

export function matches(line: LogLine, query: string, useRegex = false): boolean {
  const q = query.trim()
  if (!q) return true
  const clean = stripAnsi(line.text)
  if (useRegex) {
    const { re } = compileRegex(q)
    return re ? re.test(clean) : true
  }
  return clean.toLowerCase().includes(q.toLowerCase())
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

/** Texto plano de las líneas, sin códigos ANSI y con marca de tiempo completa, listo para copiar o guardar. */
export function toPlainText(lines: LogLine[]): string {
  return lines.map((l) => {
    const clean = stripAnsi(l.text)
    return l.ts ? `${l.ts} ${clean}` : clean
  }).join('\n') + (lines.length ? '\n' : '')
}

/** Nombre de fichero seguro para un registro: solo letras, cifras, punto, guion y guion bajo. */
export function logFileName(container: string, now = new Date()): string {
  const safe = container.replace(/[^a-zA-Z0-9._-]+/g, '_').replace(/^[._-]+/, '') || 'contenedor'
  const p = (n: number) => String(n).padStart(2, '0')
  const stamp = `${now.getFullYear()}${p(now.getMonth() + 1)}${p(now.getDate())}-${p(now.getHours())}${p(now.getMinutes())}`
  return `${safe}-${stamp}.log`
}
