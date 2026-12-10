import { describe, expect, test } from 'bun:test'
import { fold, matchCommands, type Command } from './palette'

const cmd = (id: string, group: Command['group'], label: string, extra: Partial<Command> = {}): Command => ({ id, group, label, run: () => {}, ...extra })

const cmds = [
  cmd('t-docker', 'nav', 'Ir a Docker'),
  cmd('t-img', 'nav', 'Ir a Docker · Imágenes'),
  cmd('c-web-logs', 'container', 'Registros de app-web-1', { hint: 'node:22' }),
  cmd('c-web-restart', 'container', 'Reiniciar app-web-1', { hint: 'node:22' }),
  cmd('s-ssh', 'service', 'Reiniciar servicio ssh', { keywords: 'ssh.service OpenBSD Secure Shell' }),
  cmd('a-quit', 'app', 'Salir de DevDeck', { keywords: 'cerrar ctrl+q' }),
]
const ids = (q: string) => matchCommands(cmds, q).map((c) => c.id)

describe('matchCommands', () => {
  test('sin búsqueda devuelve todo en orden de lista, agrupado por tipo', () => {
    expect(ids('')).toEqual(['t-docker', 't-img', 'a-quit', 'c-web-logs', 'c-web-restart', 's-ssh'])
  })
  test('todas las palabras deben aparecer, en cualquier orden', () => {
    expect(ids('web reiniciar')).toEqual(['c-web-restart'])
    expect(ids('reiniciar')).toEqual(['c-web-restart', 's-ssh'])
  })
  test('ignora tildes y mayúsculas, y busca en pista y palabras clave', () => {
    expect(ids('IMAGENES')).toEqual(['t-img'])
    expect(ids('node')).toEqual(['c-web-logs', 'c-web-restart'])
    expect(ids('secure shell')).toEqual(['s-ssh'])
    expect(ids('cerrar')).toEqual(['a-quit'])
  })
  test('lo que empieza igual va antes', () => {
    expect(ids('registros')[0]).toBe('c-web-logs')
    expect(ids('sal')[0]).toBe('a-quit')
  })
  test('respeta el límite', () => {
    expect(matchCommands(cmds, '', 2)).toHaveLength(2)
  })
  test('fold', () => {
    expect(fold('Árbol ÑU')).toBe('arbol nu')
  })
})
