const UNITS = ['KiB', 'MiB', 'GiB', 'TiB', 'PiB'] as const

/** Unidades binarias, como `free` y `df -h`. */
export function bytes(n: number): string {
  if (!Number.isFinite(n) || n < 0) return '–'
  if (n < 1024) return `${Math.round(n)} B`
  let v = n / 1024
  let i = 0
  while (v >= 1024 && i < UNITS.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(1)} ${UNITS[i]}`
}

export function percent(p: number, digits = 0): string {
  return Number.isFinite(p) ? `${p.toFixed(digits)} %` : '–'
}

/** "3 d 4 h 12 min", omitiendo las unidades iniciales a cero. */
export function uptime(sec: number): string {
  const total = Math.max(0, Math.floor(sec / 60))
  const d = Math.floor(total / 1440)
  const h = Math.floor((total % 1440) / 60)
  const m = total % 60
  if (d > 0) return `${d} d ${h} h ${m} min`
  if (h > 0) return `${h} h ${m} min`
  return `${m} min`
}

export type Level = 'ok' | 'warn' | 'danger'

/** Umbrales compartidos con el backend de colores semánticos. */
export function level(pct: number): Level {
  if (pct >= 85) return 'danger'
  if (pct >= 60) return 'warn'
  return 'ok'
}

export function clock(ms: number): string {
  return new Date(ms).toLocaleTimeString('es-ES', { hour12: false })
}
