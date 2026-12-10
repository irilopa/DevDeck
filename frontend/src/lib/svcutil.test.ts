import { describe, expect, test } from 'bun:test'
import type { UnitHealth } from './svcutil'
import { canStart, canStop, canToggleEnable, filterUnits, health, maskValue, shortName, sortUnits } from './svcutil'
import type { ServiceUnit } from './types'

const u = (name: string, active: string, sub: string, enabled = 'enabled', description = ''): ServiceUnit => ({ name, description, load: 'loaded', active, sub, enabled })

test.each<[ServiceUnit, UnitHealth]>([
  [u('a', 'active', 'running'), 'running'], [u('a', 'active', 'exited'), 'exited'], [u('a', 'failed', 'failed'), 'failed'],
  [u('a', 'inactive', 'dead'), 'inactive'], [u('a', 'activating', 'start'), 'transition'], [u('a', 'reloading', 'reload'), 'transition'],
])('health %#', (unit, want) => expect(health(unit)).toBe(want))

const list = [u('zz.service', 'inactive', 'dead', 'disabled'), u('bb.service', 'active', 'running', 'enabled', 'Base de datos'), u('aa.service', 'failed', 'failed'), u('cc.service', 'active', 'exited')]

test('sortUnits: fallidos primero, luego activos, luego el resto', () => {
  expect(sortUnits(list).map((x) => x.name)).toEqual(['aa.service', 'bb.service', 'cc.service', 'zz.service'])
})

describe('filterUnits', () => {
  test.each([
    ['', 'all', 4], ['', 'active', 2], ['', 'failed', 1], ['', 'inactive', 1],
    ['base', 'all', 1], ['DISABLED', 'all', 1], ['exited', 'all', 1], ['aa', 'failed', 1], ['aa', 'active', 0],
  ] as const)('«%s» %s → %i', (q, f, n) => expect(filterUnits(list, q, f)).toHaveLength(n))
})

test('acciones disponibles según estado', () => {
  expect(canStart(u('a', 'inactive', 'dead'))).toBe(true)
  expect(canStart(u('a', 'active', 'running'))).toBe(false)
  expect(canStart(u('a', 'inactive', 'dead', 'masked'))).toBe(false)
  expect(canStop(u('a', 'active', 'running'))).toBe(true)
  expect(canStop(u('a', 'inactive', 'dead'))).toBe(false)
  expect(canToggleEnable(u('a', 'active', 'running', 'static'))).toBe(false)
  expect(canToggleEnable(u('a', 'active', 'running', 'disabled'))).toBe(true)
})

test('shortName y maskValue', () => {
  expect(shortName('ssh.service')).toBe('ssh')
  expect(maskValue('')).toBe('')
  expect(maskValue('abc')).toBe('•••')
  expect(maskValue('x'.repeat(50))).toHaveLength(12) // no revela la longitud real
})

import { createDockerMock, createMock, createServicesMock } from './mock'

describe('mock de entorno, diagnóstico y alertas', () => {
  test('oculta secretos en env() y los revela bajo demanda con revealEnv()', () => {
    const dk = createDockerMock()
    const sv = createServicesMock(dk)
    const token = sv.env().find((v) => v.name === 'GITHUB_TOKEN')
    expect(token?.secret).toBe(true)
    expect(token?.value).toBe('')
    expect(sv.revealEnv('GITHUB_TOKEN')).toContain('ghp_')
    expect(() => sv.revealEnv('NO_EXISTE')).toThrow()
  })

  test('diagnose devuelve información extendida y clearAlertHistory vacía alertas', () => {
    const m = createMock()
    const dk = createDockerMock()
    const sv = createServicesMock(dk)
    const settings = sv.settings(m.state)
    expect(settings.containerAlerts).toBe(true)
    expect(settings.logPath).toContain('devdeck.log')
    sv.clearAlertHistory()
    expect(sv.alertHistory()).toEqual([])
  })
})
