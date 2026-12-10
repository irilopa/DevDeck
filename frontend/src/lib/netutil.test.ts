import { describe, expect, test } from 'bun:test'
import { canFree, containerForPort, filterConns, filterPorts, lossLevel, niceMax, rate, validHost, validPort, wellKnown } from './netutil'
import type { Container, ListenPort, NetConn } from './types'

describe('niceMax', () => {
  test.each([
    [[], 1000], [[10, 20], 1000], [[1500], 2000], [[4500], 5000], [[5001], 10000], [[1_200_000], 2_000_000], [[900_000, 100], 1_000_000],
  ])('%j → %i', (h, want) => expect(niceMax(h)).toBe(want))
  test('nunca queda por debajo del pico', () => {
    for (const p of [1025, 3333, 77_777, 123_456_789]) expect(niceMax([p])).toBeGreaterThanOrEqual(p)
  })
})

test('rate', () => expect(rate(2048)).toBe('2.0 KiB/s'))

test('wellKnown', () => {
  expect(wellKnown(22)).toBe('SSH')
  expect(wellKnown(54321)).toBe('')
})

const lp = (port: number, process: string, pid = 10, addrs = ['0.0.0.0']): ListenPort => ({ proto: 'tcp', port, addrs, pid, process, exposed: true })
test('filterPorts', () => {
  const l = [lp(22, '', 0), lp(5432, 'postgres'), lp(8080, 'java', 5, ['::'])]
  expect(filterPorts(l, '')).toHaveLength(3)
  expect(filterPorts(l, '5432')).toHaveLength(1)
  expect(filterPorts(l, 'POSTGRES')).toHaveLength(1)
  expect(filterPorts(l, 'ssh')).toHaveLength(1) // por nombre de servicio
  expect(filterPorts(l, '::')).toHaveLength(1)
})

test('filterConns', () => {
  const c = (state: string, process = 'brave'): NetConn => ({ proto: 'tcp', local: '1.1.1.1:1', remote: '2.2.2.2:443', state, pid: 1, process })
  const l = [c('ESTABLISHED'), c('TIME_WAIT'), c('ESTABLISHED', 'slack')]
  expect(filterConns(l, '', true)).toHaveLength(2)
  expect(filterConns(l, '', false)).toHaveLength(3)
  expect(filterConns(l, 'slack', true)).toHaveLength(1)
  expect(filterConns(l, '2.2.2.2', false)).toHaveLength(3)
})

describe('validHost', () => {
  test.each(['example.com', 'a.b-c.d', 'localhost', '192.168.1.1', '::1', '2001:db8::1', '  example.com  '])('acepta %p', (h) => expect(validHost(h)).toBe(true))
  test.each(['', '-v', '--help', 'a b', 'a;b', '$(id)', 'a/b', 'exa_mple.com', '.com', 'a..b', 'http://x', 'a'.repeat(64) + '.com', ':'])('rechaza %p', (h) => expect(validHost(h)).toBe(false))
})

test('validPort', () => {
  for (const [p, ok] of [[0, false], [1, true], [65535, true], [65536, false], [-1, false], [1.5, false], [NaN, false]] as const) expect(validPort(p)).toBe(ok)
})

test('lossLevel', () => {
  expect(lossLevel(0)).toBe('ok')
  expect(lossLevel(25)).toBe('warn')
  expect(lossLevel(100)).toBe('danger')
})

test('canFree no ofrece procesos desconocidos ni el init', () => {
  expect(canFree(lp(80, 'nginx', 0))).toBe(false)
  expect(canFree(lp(80, 'init', 1))).toBe(false)
  expect(canFree(lp(80, 'nginx', 4242))).toBe(true)
})

describe('containerForPort', () => {
  const c = (name: string, ports: string[], state = 'running') =>
    ({ id: name, shortId: name, name, image: 'img', state, status: '', ports, project: '', created: 0 }) as Container
  const cs = [c('web', ['3000→3000/tcp']), c('parado', ['8080→80/tcp'], 'exited'), c('dns', ['53→53/udp'])]
  const lp = (port: number, process: string, pid: number, proto = 'tcp') => ({ proto, port, addrs: [], pid, process, exposed: true })
  test('el proxy de Docker o un proceso invisible apuntan al contenedor', () => {
    expect(containerForPort(lp(3000, 'docker-proxy', 99), cs)?.name).toBe('web')
    expect(containerForPort(lp(3000, '', 0), cs)?.name).toBe('web')
  })
  test('un proceso normal, un contenedor parado o UDP no cuentan', () => {
    expect(containerForPort(lp(3000, 'node', 1234), cs)).toBeNull()
    expect(containerForPort(lp(8080, '', 0), cs)).toBeNull()
    expect(containerForPort(lp(53, '', 0, 'udp'), cs)).toBeNull()
  })
})
