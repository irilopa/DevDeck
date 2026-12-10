import { describe, expect, test } from 'bun:test'
import { filterContainers, portHref, primaryAction, publishedPort, sortContainers } from './dockerutil'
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
  test('los favoritos van primero, con el mismo orden dentro', () => {
    expect(sortContainers(list, ['zeta', 'gamma', 'no-existe']).map((c) => c.name)).toEqual(['gamma', 'zeta', 'beta', 'alpha'])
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

import { age, filterImages, filterNetworks, filterProjects, filterVolumes, imageName, projectState, sizeOrDash, validRef } from './dockerutil'
import type { ComposeProject, DockerImage, DockerNetwork, DockerVolume } from './types'

describe('validRef', () => {
  test.each([
    ['nginx', true], ['nginx:1.27', true], ['ghcr.io/org/app:v1', true], ['repo@sha256:abc', true], ['  nginx  ', true],
    ['', false], ['--all', false], ['-x', false], ['a b', false], ['x;rm', false], ['$(id)', false],
  ])('%p → %p', (r, ok) => expect(validRef(r)).toBe(ok))
})

const img = (tags: string[], shortId = 'abc123456789'): DockerImage => ({ id: 'sha256:' + shortId, shortId, tags, size: 1, created: 0, inUse: 0 })
test('imágenes: nombre y filtro', () => {
  expect(imageName(img([]))).toBe('<none>')
  expect(imageName(img(['a:1', 'a:2']))).toBe('a:1')
  const l = [img(['redis:7']), img(['pg:16'], 'ffff00001111'), img([])]
  expect(filterImages(l, 'redis')).toHaveLength(1)
  expect(filterImages(l, 'FFFF')).toHaveLength(1)
  expect(filterImages(l, '')).toHaveLength(3)
})

test('volúmenes, redes y proyectos: filtro', () => {
  const v = [{ name: 'app_db', project: 'app', driver: 'local' }, { name: 'x', project: '', driver: 'local' }] as DockerVolume[]
  expect(filterVolumes(v, 'app')).toHaveLength(1)
  const n = [{ name: 'b', driver: 'bridge', project: '', subnets: ['172.18.0.0/16'] }] as DockerNetwork[]
  expect(filterNetworks(n, '172.18')).toHaveLength(1)
  expect(filterNetworks(n, 'nope')).toHaveLength(0)
  const p = [{ name: 'app', workingDir: '/srv/app', services: ['web'] }] as ComposeProject[]
  expect(filterProjects(p, 'web')).toHaveLength(1)
  expect(filterProjects(p, '/srv')).toHaveLength(1)
})

test('projectState', () => {
  const p = (running: number, total: number) => ({ running, total }) as ComposeProject
  expect(projectState(p(0, 3))).toBe('stopped')
  expect(projectState(p(2, 3))).toBe('partial')
  expect(projectState(p(3, 3))).toBe('running')
})

test('sizeOrDash', () => {
  expect(sizeOrDash(-1, String)).toBe('–')
  expect(sizeOrDash(0, (n) => `${n} B`)).toBe('0 B')
})

describe('age', () => {
  const now = 1_000_000_000_000
  const ago = (s: number) => now / 1000 - s
  test.each([
    [5, 'ahora'], [120, 'hace 2 min'], [7200, 'hace 2 h'], [86400 * 3, 'hace 3 d'], [86400 * 65, 'hace 2 meses'], [86400 * 800, 'hace 2 a'],
  ])('%is → %s', (s, want) => expect(age(ago(s), now)).toBe(want))
  test('fechas futuras no dan negativos', () => expect(age(now / 1000 + 99, now)).toBe('ahora'))
})

describe('publishedPort', () => {
  test('lee host y puerto publicados', () => {
    expect(publishedPort('8080→80/tcp')).toEqual({ host: 'localhost', port: 8080 })
    expect(publishedPort('127.0.0.1:5432→5432/tcp')).toEqual({ host: '127.0.0.1', port: 5432 })
    expect(publishedPort('::1:9000→9000/tcp')).toEqual({ host: '::1', port: 9000 })
  })
  test('descarta puertos sin publicar, UDP y valores raros', () => {
    for (const s of ['80/tcp', '53→53/udp', '0→80/tcp', '70000→80/tcp', 'abc']) expect(publishedPort(s)).toBeNull()
  })
  test('portHref usa localhost para todas las interfaces y corchetes en IPv6', () => {
    expect(portHref({ host: 'localhost', port: 8080 })).toBe('http://localhost:8080/')
    expect(portHref({ host: '0.0.0.0', port: 80 })).toBe('http://localhost:80/')
    expect(portHref({ host: '::1', port: 9000 })).toBe('http://[::1]:9000/')
  })
})
