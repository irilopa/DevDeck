export interface Pt { x: number; y: number }

const clamp = (v: number, lo: number, hi: number) => Math.min(Math.max(v, lo), hi)
const f = (n: number) => n.toFixed(2)

/**
 * Convierte una serie en puntos alineados a la derecha sobre una ventana de
 * `capacity` muestras: la gráfica "crece" desde el borde derecho hasta llenarse.
 */
export function seriesPoints(data: number[], capacity: number, w: number, h: number, max = 100, pad = 3, inset = 0): Pt[] {
  const n = data.length
  if (n === 0 || w <= 0 || h <= 0 || capacity < 2 || max <= 0) return []
  const right = w - inset
  const step = right / (capacity - 1)
  const x0 = right - (n - 1) * step
  return data.map((v, i) => ({ x: x0 + i * step, y: pad + (h - 2 * pad) * (1 - clamp(v / max, 0, 1)) }))
}

/**
 * Curva cúbica monótona (Fritsch–Carlson): suaviza sin sobreoscilar, de modo
 * que la línea nunca supera el máximo ni baja del mínimo de sus vecinos.
 */
export function linePath(p: Pt[]): string {
  const n = p.length
  if (n === 0) return ''
  if (n === 1) return `M${f(p[0].x)},${f(p[0].y)}`

  const dx: number[] = []
  const m: number[] = []
  for (let i = 0; i < n - 1; i++) {
    dx[i] = p[i + 1].x - p[i].x
    m[i] = (p[i + 1].y - p[i].y) / dx[i]
  }
  const t: number[] = new Array(n)
  t[0] = m[0]
  t[n - 1] = m[n - 2]
  for (let i = 1; i < n - 1; i++) t[i] = m[i - 1] * m[i] <= 0 ? 0 : (m[i - 1] + m[i]) / 2
  for (let i = 0; i < n - 1; i++) {
    if (m[i] === 0) {
      t[i] = 0
      t[i + 1] = 0
      continue
    }
    const a = t[i] / m[i]
    const b = t[i + 1] / m[i]
    const s = a * a + b * b
    if (s > 9) {
      const tau = 3 / Math.sqrt(s)
      t[i] = tau * a * m[i]
      t[i + 1] = tau * b * m[i]
    }
  }

  let d = `M${f(p[0].x)},${f(p[0].y)}`
  for (let i = 0; i < n - 1; i++) {
    const k = dx[i] / 3
    d += `C${f(p[i].x + k)},${f(p[i].y + t[i] * k)} ${f(p[i + 1].x - k)},${f(p[i + 1].y - t[i + 1] * k)} ${f(p[i + 1].x)},${f(p[i + 1].y)}`
  }
  return d
}

/** Área cerrada hasta la base `h` para el relleno degradado. */
export function areaPath(p: Pt[], h: number): string {
  if (p.length < 2) return ''
  return `${linePath(p)}L${f(p[p.length - 1].x)},${f(h)}L${f(p[0].x)},${f(h)}Z`
}
