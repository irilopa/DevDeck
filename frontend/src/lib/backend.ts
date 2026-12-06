import { createDockerMock, createMock } from './mock'
import type { AppState, Container, ContainerAction, ContainerStat, DockerStatus, LogBatch, LogEnd, Snapshot } from './types'

// Contrato con el backend Go (internal/api.Bridge). Wails inyecta
// `window.go.api.Bridge.*` y `window.runtime`; fuera de Wails se usa el simulador.

interface Bound {
  GetState(): Promise<AppState>
  SetActiveTab(id: string): Promise<void>
  Refresh(): Promise<void>
  Terminate(pid: number): Promise<void>
  Kill(pid: number): Promise<void>
  Alive(pid: number): Promise<boolean>
  DockerRefresh(): Promise<void>
  ContainerAction(id: string, action: string): Promise<void>
  OpenTerminal(id: string): Promise<void>
  CopyText(text: string): Promise<void>
  SaveText(suggestedName: string, content: string): Promise<string>
  StartLogs(id: string, tail: number): Promise<string>
  StopLogs(stream: string): Promise<void>
}
interface WailsRuntime {
  EventsOn(name: string, cb: (...data: any[]) => void): () => void
  Quit(): void
}
declare global {
  interface Window {
    go?: { api?: { Bridge?: Bound } }
    runtime?: WailsRuntime
  }
}

export const SNAPSHOT_EVENT = 'snapshot'
export const SNAPSHOT_ERROR_EVENT = 'snapshot:error'
const EV = {
  status: 'docker:status',
  containers: 'docker:containers',
  stats: 'docker:stats',
  logs: 'docker:logs',
  logsEnd: 'docker:logs:end',
} as const

export interface Backend {
  readonly mock: boolean
  getState(): Promise<AppState>
  setActiveTab(id: string): Promise<void>
  refresh(): Promise<void>
  terminate(pid: number): Promise<void>
  kill(pid: number): Promise<void>
  alive(pid: number): Promise<boolean>
  onSnapshot(cb: (s: Snapshot) => void): () => void
  onSnapshotError(cb: (msg: string) => void): () => void
  quit(): void

  dockerRefresh(): Promise<void>
  containerAction(id: string, action: ContainerAction): Promise<void>
  openTerminal(id: string): Promise<void>
  copyText(text: string): Promise<void>
  /** Devuelve la ruta guardada, o '' si el usuario canceló. */
  saveText(suggestedName: string, content: string): Promise<string>
  startLogs(id: string, tail: number): Promise<string>
  stopLogs(stream: string): Promise<void>
  onDockerStatus(cb: (s: DockerStatus) => void): () => void
  onDockerContainers(cb: (c: Container[]) => void): () => void
  onDockerStats(cb: (s: Record<string, ContainerStat>) => void): () => void
  onDockerLogs(cb: (b: LogBatch) => void): () => void
  onDockerLogsEnd(cb: (e: LogEnd) => void): () => void
}

function wailsBackend(b: Bound, rt: WailsRuntime): Backend {
  return {
    mock: false,
    getState: () => b.GetState(),
    setActiveTab: (id) => b.SetActiveTab(id),
    refresh: () => b.Refresh(),
    terminate: (pid) => b.Terminate(pid),
    kill: (pid) => b.Kill(pid),
    alive: (pid) => b.Alive(pid),
    onSnapshot: (cb) => rt.EventsOn(SNAPSHOT_EVENT, cb),
    onSnapshotError: (cb) => rt.EventsOn(SNAPSHOT_ERROR_EVENT, cb),
    quit: () => rt.Quit(),
    dockerRefresh: () => b.DockerRefresh(),
    containerAction: (id, a) => b.ContainerAction(id, a),
    openTerminal: (id) => b.OpenTerminal(id),
    copyText: (t) => b.CopyText(t),
    saveText: (n, c) => b.SaveText(n, c),
    startLogs: (id, tail) => b.StartLogs(id, tail),
    stopLogs: (s) => b.StopLogs(s),
    onDockerStatus: (cb) => rt.EventsOn(EV.status, cb),
    onDockerContainers: (cb) => rt.EventsOn(EV.containers, cb),
    onDockerStats: (cb) => rt.EventsOn(EV.stats, cb),
    onDockerLogs: (cb) => rt.EventsOn(EV.logs, cb),
    onDockerLogsEnd: (cb) => rt.EventsOn(EV.logsEnd, cb),
  }
}

function mockBackend(): Backend {
  const m = createMock()
  let timer: ReturnType<typeof setInterval> | undefined
  const subs = new Set<(s: Snapshot) => void>()
  const emit = () => {
    const s = m.tick()
    subs.forEach((cb) => cb(s))
  }
  const start = () => {
    if (!timer) timer = setInterval(emit, m.state.refreshSeconds * 1000)
    emit()
  }
  const stop = () => {
    clearInterval(timer)
    timer = undefined
  }
  const dk = createDockerMock()
  const delay = <T>(v: T, ms = 120) => new Promise<T>((r) => setTimeout(() => r(v), ms))
  return {
    mock: true,
    getState: () => delay(m.state, 0),
    setActiveTab: async (id) => {
      m.state.lastTab = id
      if (id === 'dashboard') start()
      else stop()
      if (id === 'docker') dk.start()
      else dk.stop()
    },
    refresh: async () => emit(),
    terminate: async (pid) => {
      if (pid === 1) throw new Error('pid 1: proceso protegido')
      m.killed.add(pid)
      await delay(undefined)
    },
    kill: async (pid) => {
      m.killed.add(pid)
      await delay(undefined)
    },
    alive: async (pid) => pid % 2 === 0 && m.killed.has(pid), // los pares "se resisten" a SIGTERM
    onSnapshot: (cb) => {
      subs.add(cb)
      return () => subs.delete(cb)
    },
    onSnapshotError: () => () => {},
    quit: () => console.info('[mock] quit'),
    dockerRefresh: async () => dk.refresh(),
    containerAction: (id, a) => dk.action(id, a),
    openTerminal: async (id) => console.info('[mock] terminal', id),
    copyText: async (t) => void navigator.clipboard?.writeText(t).catch(() => {}),
    saveText: async (n) => `/home/usuario/${n}`,
    startLogs: async (id) => dk.startLogs(id),
    stopLogs: async (s) => dk.stopLogs(s),
    onDockerStatus: (cb) => dk.on('status', cb),
    onDockerContainers: (cb) => dk.on('containers', cb),
    onDockerStats: (cb) => dk.on('stats', cb),
    onDockerLogs: (cb) => dk.on('logs', cb),
    onDockerLogsEnd: (cb) => dk.on('logsEnd', cb),
  }
}

export function createBackend(): Backend {
  const bound = window.go?.api?.Bridge
  const rt = window.runtime
  return bound && rt ? wailsBackend(bound, rt) : mockBackend()
}
