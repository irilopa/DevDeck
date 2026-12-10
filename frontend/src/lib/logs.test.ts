import { describe, expect, test } from 'bun:test'
import { appendLines, detectLevel, highlight, levelsOf, logFileName, matches, shortTime, toPlainText } from './logs'
import type { LogLine } from './types'

const L = (text: string, ts = '', err = false): LogLine => ({ text, ts, err })

describe('highlight', () => {
  test('sin consulta devuelve todo sin marcar', () => {
    expect(highlight('hola', '')).toEqual([{ text: 'hola', hit: false }])
    expect(highlight('hola', '   ')).toEqual([{ text: 'hola', hit: false }])
  })
  test('marca todas las coincidencias sin distinguir mayúsculas y conserva el texto original', () => {
    const segs = highlight('Error: error fatal ERROR', 'error')
    expect(segs.filter((s) => s.hit).map((s) => s.text)).toEqual(['Error', 'error', 'ERROR'])
    expect(segs.map((s) => s.text).join('')).toBe('Error: error fatal ERROR')
  })
  test('sin coincidencias', () => {
    expect(highlight('abc', 'zzz')).toEqual([{ text: 'abc', hit: false }])
  })
  test('los metacaracteres de regexp se tratan como texto', () => {
    const segs = highlight('a.b a*b (x)', '.*')
    expect(segs.every((s) => !s.hit)).toBe(true)
    expect(highlight('f(x) [0]', '(x)').some((s) => s.hit && s.text === '(x)')).toBe(true)
  })
  test('texto vacío', () => {
    expect(highlight('', 'a')).toEqual([{ text: '', hit: false }])
  })
})

test('matches', () => {
  expect(matches(L('Conexión OK'), 'conexión')).toBe(true)
  expect(matches(L('Conexión OK'), 'fallo')).toBe(false)
  expect(matches(L('x'), '')).toBe(true)
})

describe('appendLines', () => {
  const lines = (n: number, from = 0) => Array.from({ length: n }, (_, i) => L(`l${from + i}`))
  test('añade sin pasarse', () => {
    expect(appendLines(lines(2), lines(2, 2), 10)).toHaveLength(4)
  })
  test('descarta las más antiguas al superar el máximo', () => {
    const out = appendLines(lines(5), lines(3, 5), 6)
    expect(out.map((l) => l.text)).toEqual(['l2', 'l3', 'l4', 'l5', 'l6', 'l7'])
  })
  test('un lote mayor que el máximo se recorta por el principio', () => {
    expect(appendLines([], lines(10), 4).map((l) => l.text)).toEqual(['l6', 'l7', 'l8', 'l9'])
  })
})

test('shortTime', () => {
  expect(shortTime('')).toBe('')
  expect(shortTime('basura')).toBe('')
  expect(shortTime('2026-12-06T14:00:00.123456789Z')).toMatch(/^\d{2}:\d{2}:\d{2}\.\d{3}$/)
})

test('toPlainText', () => {
  expect(toPlainText([])).toBe('')
  expect(toPlainText([L('a', '2026-12-06T14:00:00Z'), L('b')])).toBe('2026-12-06T14:00:00Z a\nb\n')
})

describe('logFileName', () => {
  const when = new Date(2026, 11, 6, 14, 5)
  test('estampa de fecha', () => expect(logFileName('web', when)).toBe('web-20261206-1405.log'))
  test.each([
    ['../../etc/passwd', 'etc_passwd'],
    ['a b/c', 'a_b_c'],
    ['', 'contenedor'],
    ['...', 'contenedor'],
  ])('sanea %p', (input, base) => expect(logFileName(input, when)).toBe(`${base}-20261206-1405.log`))
})

describe('niveles', () => {
  test('detecta los formatos habituales', () => {
    expect(detectLevel(L('2024-01-01 ERROR conexión rechazada'))).toBe(4)
    expect(detectLevel(L('[warn] disco casi lleno'))).toBe(3)
    expect(detectLevel(L('time=… level=info msg="arrancado"'))).toBe(2)
    expect(detectLevel(L('{"level":"debug","msg":"x"}'))).toBe(1)
    expect(detectLevel(L('panic: runtime error'))).toBe(4)
    expect(detectLevel(L('GET /errors 200'))).toBe(0)
    expect(detectLevel(L('information about nothing'))).toBe(0)
  })
  test('solo mira el comienzo de la línea', () => {
    expect(detectLevel(L('x'.repeat(130) + ' ERROR'))).toBe(0)
  })
  test('las continuaciones sin nivel heredan el de la anterior', () => {
    const lines = [L('INFO inicio'), L('ERROR fallo'), L('  at main.go:12'), L('Caused by: x'), L('WARN lento'), L('GET /health 200')]
    expect(levelsOf(lines)).toEqual([2, 4, 4, 4, 3, 0])
    expect(levelsOf([L('sin nivel')])).toEqual([0])
  })
})
