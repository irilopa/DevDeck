import { describe, expect, test } from 'bun:test'
import { filterContainers, primaryAction, sortContainers } from './dockerutil'
import type { Container } from './types'

const mk = (name: string, state: string, extra: Partial<Container> = {}): Container => ({
  id: name + '0'.repeat(12), shortId: (name + '000000000000').slice(0, 12), name, image: 'img', state,
  status: state, ports: [], project: '', created: 0, ...extra,
})

const list = [
  mk('zeta', 'exited'),
  mk('beta', 'running', { image: 'postgres:16', project: 'app', ports: ['5432→5432/tcp'] }),
  mk('alpha', 'paused'),
  mk('gamma', 'running', { image: 'redis:7' }),
]

describe('sortContainers', () => {
  test('en marcha, luego en pausa, luego el resto; por nombre dentro de cada grupo', () => {
    expect(sortContainers(list).map((c) => c.name)).toEqual(['beta', 'gamma', 'alpha', 'zeta'])
  })
  test('no modifica el original', () => {
    const copy = [...list]
    sortContainers(list)
    expect(list).toEqual(copy)
  })
})

describe('filterContainers', () => {
  test.each([
    ['', 'all', 4],
    ['', 'running', 2],
    ['', 'stopped', 2], // pausado también cuenta como no en marcha
    ['postgres', 'all', 1],
    ['APP', 'all', 1], // proyecto, sin distinguir mayúsculas
    ['5432', 'all', 1], // puertos
    ['  redis  ', 'all', 1],
    ['redis', 'stopped', 0],
    ['nada', 'all', 0],
  ] as const)('«%s» + %s → %d', (q, st, n) => {
    expect(filterContainers(list, q, st)).toHaveLength(n)
  })
})

test.each<[string, 'stop' | 'unpause' | 'start']>([
  ['running', 'stop'],
  ['paused', 'unpause'],
  ['exited', 'start'],
  ['created', 'start'],
  ['dead', 'start'],
])('acción principal de %s es %s', (state, want) => expect(primaryAction(state)).toBe(want))
