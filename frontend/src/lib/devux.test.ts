import { describe, expect, test } from 'bun:test'
import { groupByProject, matchPortToContainer, parsePublishedPort, sortContainers, sortProjects } from './dockerutil'
import { compileRegex, extractService, highlight, isErrorLike, matches, parseAnsi, stripAnsi, toPlainText, tryFormatJson } from './logs'
import { sortUnits } from './svcutil'
import type { ComposeProject, Container, ListenPort, ServiceUnit } from './types'

describe('parsePublishedPort y cruce Puerto-Contenedor', () => {
  test('parsea puertos publicados en host y genera URL en TCP', () => {
    expect(parsePublishedPort('3000→3000/tcp')).toEqual({
      raw: '3000→3000/tcp', host: 'localhost', hostPort: 3000, proto: 'tcp', address: 'localhost:3000', url: 'http://localhost:3000',
    })
    expect(parsePublishedPort('127.0.0.1:8443→443/tcp')).toEqual({
      raw: '127.0.0.1:8443→443/tcp', host: '127.0.0.1', hostPort: 8443, proto: 'tcp', address: '127.0.0.1:8443', url: 'https://127.0.0.1:8443',
    })
    expect(parsePublishedPort('443→443/udp')?.url).toBeNull()
    expect(parsePublishedPort('6379/tcp')).toBeNull()
  })

  test('cruza puerto en escucha con contenedor en marcha', () => {
    const cs: Container[] = [
      { id: '1', shortId: '1', name: 'api', image: 'node', state: 'running', status: 'Up', ports: ['3000→3000/tcp'], project: 'app', created: 0 },
      { id: '2', shortId: '2', name: 'old', image: 'node', state: 'exited', status: 'Exited', ports: ['8080→8080/tcp'], project: '', created: 0 },
    ]
    const p3000: ListenPort = { proto: 'tcp', port: 3000, addrs: ['0.0.0.0'], pid: 123, process: 'docker-proxy', exposed: true }
    const p8080: ListenPort = { proto: 'tcp', port: 8080, addrs: ['127.0.0.1'], pid: 456, process: 'java', exposed: false }
    expect(matchPortToContainer(p3000, cs)?.name).toBe('api')
    expect(matchPortToContainer(p8080, cs)).toBeNull()
  })
})

describe('fijados y agrupación por Compose', () => {
  const mkC = (name: string, state: string, project = ''): Container => ({
    id: name, shortId: name, name, image: 'img', state, status: state, ports: [], project, created: 0,
  })

  test('sortContainers coloca fijados primero', () => {
    const list = [mkC('alpha', 'running'), mkC('zebra', 'exited'), mkC('beta', 'running')]
    expect(sortContainers(list, ['zebra']).map((c) => c.name)).toEqual(['zebra', 'alpha', 'beta'])
  })

  test('groupByProject agrupa por proyecto y deja independientes al final', () => {
    const groups = groupByProject([mkC('solo', 'running'), mkC('b-1', 'running', 'beta'), mkC('a-1', 'running', 'alpha'), mkC('a-2', 'exited', 'alpha')])
    expect(groups.map((g) => g.project)).toEqual(['alpha', 'beta', ''])
    expect(groups[0].items.map((c) => c.name)).toEqual(['a-1', 'a-2'])
  })

  test('sortProjects y sortUnits priorizan fijados', () => {
    const projects: ComposeProject[] = [
      { name: 'zeta', workingDir: '', files: [], services: [], running: 0, total: 1, busy: false },
      { name: 'alpha', workingDir: '', files: [], services: [], running: 1, total: 1, busy: false },
    ]
    expect(sortProjects(projects, ['zeta']).map((p) => p.name)).toEqual(['zeta', 'alpha'])

    const units: ServiceUnit[] = [
      { name: 'nginx.service', description: '', load: 'loaded', active: 'inactive', sub: 'dead', enabled: 'disabled' },
      { name: 'apparmor.service', description: '', load: 'loaded', active: 'failed', sub: 'failed', enabled: 'enabled' },
    ]
    expect(sortUnits(units, ['nginx.service']).map((u) => u.name)).toEqual(['nginx.service', 'apparmor.service'])
  })
})

describe('visor de logs avanzado (ANSI, regex, JSON, servicio, errores)', () => {
  test('parseAnsi traduce colores SGR y stripAnsi limpia escapes', () => {
    const raw = '\x1b[1;31mERROR\x1b[0m fallo de red'
    expect(stripAnsi(raw)).toBe('ERROR fallo de red')
    const runs = parseAnsi(raw)
    expect(runs).toEqual([
      { text: 'ERROR', tone: 'danger', bold: true, dim: false },
      { text: ' fallo de red', tone: undefined, bold: false, dim: false },
    ])
    expect(toPlainText([{ ts: '2026-01-01T00:00:00Z', err: true, text: raw }])).toBe('2026-01-01T00:00:00Z ERROR fallo de red\n')
  })

  test('extractService y tryFormatJson funcionan con líneas de Compose', () => {
    const line = '[api-1] {"level":"error","code":500}'
    expect(extractService(line)).toBe('api-1')
    const formatted = tryFormatJson(line)
    expect(formatted).toContain('"code": 500')
    expect(tryFormatJson('[api-1] texto normal')).toBeNull()
  })

  test('regex, isErrorLike y highlight', () => {
    expect(compileRegex('[unclosed').error).not.toBe('')
    expect(matches({ ts: '', err: false, text: 'GET /api/v2/users 200' }, 'v\\d+/users', true)).toBe(true)
    expect(highlight('GET 500 error', '\\d{3}', true)).toEqual([
      { text: 'GET ', hit: false },
      { text: '500', hit: true },
      { text: ' error', hit: false },
    ])
    expect(isErrorLike({ ts: '', err: false, text: 'WARN slow query' })).toBe(true)
    expect(isErrorLike({ ts: '', err: false, text: 'GET /health 200' })).toBe(false)
  })
})
