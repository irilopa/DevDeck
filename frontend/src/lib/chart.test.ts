import { describe, expect, test } from 'bun:test'
import { areaPath, linePath, seriesPoints } from './chart'

describe('seriesPoints', () => {
  test('vacío o tamaño inválido', () => {
    expect(seriesPoints([], 10, 100, 50)).toEqual([])
    expect(seriesPoints([1], 10, 0, 50)).toEqual([])
    expect(seriesPoints([1], 1, 100, 50)).toEqual([])
  })
  test('alinea a la derecha', () => {
    const p = seriesPoints([10, 20], 11, 100, 50)
    expect(p[1].x).toBeCloseTo(100)
    expect(p[0].x).toBeCloseTo(90)
  })
  test('el inset deja hueco a la derecha para el punto', () => {
    const p = seriesPoints([10, 20], 11, 100, 50, 100, 3, 8)
    expect(p[1].x).toBeCloseTo(92)
  })
  test('100 % toca arriba y 0 % abajo (con margen)', () => {
    const [a, b] = seriesPoints([100, 0], 2, 100, 50, 100, 3)
    expect(a.y).toBe(3)
    expect(b.y).toBe(47)
  })
  test('valores fuera de rango se recortan', () => {
    const [a, b] = seriesPoints([-50, 500], 2, 100, 50, 100, 0)
    expect(a.y).toBe(50)
    expect(b.y).toBe(0)
  })
})

describe('linePath', () => {
  test('0, 1 y n puntos', () => {
    expect(linePath([])).toBe('')
    expect(linePath([{ x: 1, y: 2 }])).toBe('M1.00,2.00')
    const pts = seriesPoints([10, 50, 20, 80], 4, 90, 60)
    const d = linePath(pts)
    expect(d.startsWith('M')).toBe(true)
    expect(d.match(/C/g)?.length).toBe(3)
  })
  test('no sobreoscila: los puntos de control quedan en el rango de los vecinos', () => {
    const pts = seriesPoints([10, 90, 90, 10, 10, 90], 6, 100, 100, 100, 0)
    const d = linePath(pts)
    const ys = [...d.matchAll(/[ ,](-?\d+\.\d+)(?=[ C]|$)/g)].map((m) => Number(m[1]))
    const lo = Math.min(...pts.map((p) => p.y))
    const hi = Math.max(...pts.map((p) => p.y))
    // Se comprueba el segmento plano 90→90: su tangente es 0, sin picos.
    expect(Math.min(...ys)).toBeGreaterThanOrEqual(lo - 1e-6)
    expect(Math.max(...ys)).toBeLessThanOrEqual(hi + 1e-6)
  })
  test('serie constante produce línea recta', () => {
    const d = linePath(seriesPoints([50, 50, 50], 3, 100, 50))
    const ys = new Set([...d.matchAll(/,(\d+\.\d+)/g)].map((m) => m[1]))
    expect(ys.size).toBe(1)
  })
})

describe('areaPath', () => {
  test('cierra hasta la base', () => {
    const pts = seriesPoints([10, 20], 2, 100, 50)
    const d = areaPath(pts, 50)
    expect(d.endsWith('Z')).toBe(true)
    expect(d).toContain('L100.00,50.00')
  })
  test('menos de dos puntos no dibuja área', () => {
    expect(areaPath(seriesPoints([10], 2, 100, 50), 50)).toBe('')
  })
})
