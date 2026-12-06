import { describe, expect, test } from 'bun:test'
import { bytes, level, percent, uptime, type Level } from './format'

describe('bytes', () => {
  test.each([
    [0, '0 B'],
    [1023, '1023 B'],
    [1024, '1.0 KiB'],
    [1536, '1.5 KiB'],
    [1 << 20, '1.0 MiB'],
    [5 * 2 ** 30, '5.0 GiB'],
    [3 * 2 ** 40, '3.0 TiB'],
    [-1, '–'],
    [NaN, '–'],
  ])('%p → %p', (n, want) => expect(bytes(n)).toBe(want))
})

describe('uptime', () => {
  test.each([
    [30, '0 min'],
    [300, '5 min'],
    [5400, '1 h 30 min'],
    [27 * 3600 + 180, '1 d 3 h 3 min'],
  ])('%p s → %p', (s, want) => expect(uptime(s)).toBe(want))
})

describe('level', () => {
  test.each<[number, Level]>([
    [0, 'ok'],
    [59.9, 'ok'],
    [60, 'warn'],
    [84.9, 'warn'],
    [85, 'danger'],
    [100, 'danger'],
  ])('%p %% → %p', (p, want) => expect(level(p)).toBe(want))
})

test('percent', () => {
  expect(percent(41.6)).toBe('42 %')
  expect(percent(41.64, 1)).toBe('41.6 %')
  expect(percent(NaN)).toBe('–')
})
