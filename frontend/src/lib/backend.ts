import { createDockerMock, createMock, createNetMock, createServicesMock } from './mock'
import type {
  AppState, ComposeActionName, ComposeEvent, ComposeProject, Container, ContainerAction, ContainerStat, DockerImage, DockerNetwork,
  AlertEvent, AlertRecord, ContainerDiagnosis, DnsResult, DnsType, EnvVar, PinKind, Pins, Proc, Scope, ServiceActionName, ServiceUnit, Settings, ToolVersion, DockerStatus, DockerVolume, NetSnapshot, NetSockets, PingResult, PortCheck, LogBatch, LogEnd, NetworkDetail, PruneKind, PrunePreview, PruneResult, PullProgress, Snapshot,
} from './types'

// Contrato con el backend Go (internal/api.Bridge). Wails inyecta
// `window.go.api.Bridge.*` y `window.runtime`; fuera de Wails se usa el simulador.

interface Bound {
  GetState(): Promise<AppState>
  SetActiveTab(id: string): Promise<void>
  Refresh(): Promise<void>
  Terminate(pid: number): Promise<void>
  Kill(pid: number): Promise<void>
  Alive(pid: number): Promise<boolean>
  SearchProcesses(query: string): Promise<Proc[]>
  TogglePin(kind: string, id: string): Promise<Pins>
  DockerRefresh(): Promise<void>
  ListContainers(): Promise<Container[]>
  DiagnoseContainer(id: string): Promise<ContainerDiagnosis>
  RevealContainerEnv(id: string, name: string): Promise<string>
  ContainerAction(id: string, action: string): Promise<void>
  OpenTerminal(id: string): Promise<void>
  OpenURL(rawURL: string): Promise<void>
  CopyText(text: string): Promise<void>
  SaveText(suggestedName: string, content: string): Promise<string>
  StartLogs(id: string, tail: number): Promise<string>
  StopLogs(stream: string): Promise<void>
  ListImages(): Promise<DockerImage[]>
  ListVolumes(): Promise<DockerVolume[]>
  ListNetworks(): Promise<DockerNetwork[]>
  InspectNetwork(id: string): Promise<NetworkDetail>
  RemoveImage(id: string): Promise<void>
  RemoveVolume(name: string): Promise<void>
  RemoveNetwork(id: string): Promise<void>
  PullImage(ref: string): Promise<void>
  CancelPull(ref: string): Promise<void>
  PrunePreview(kind: string): Promise<PrunePreview>
  PruneApply(kind: string, ids: string[]): Promise<PruneResult>
  ListCompose(): Promise<ComposeProject[]>
  ComposeAction(project: string, action: string): Promise<void>
  StartComposeLogs(project: string, tail: number): Promise<string>
  OpenProjectFolder(project: string): Promise<void>
  OpenProjectTerminal(project: string): Promise<void>
  NetworkRefresh(): Promise<void>
  SetNetworkSub(sub: string): Promise<void>
  PingHost(host: string, count: number): Promise<PingResult>
  LookupDNS(host: string, rtype: string): Promise<DnsResult>
  CheckPort(host: string, port: number): Promise<PortCheck>
  PublicIP(): Promise<string>
  SetPublicIPEnabled(on: boolean): Promise<void>
  ListServices(scope: string): Promise<ServiceUnit[]>
  ServiceAction(scope: string, unit: string, action: string): Promise<void>
  StartServiceLogs(scope: string, unit: string, tail: number): Promise<string>
  ListEnv(): Promise<EnvVar[]>
  RevealEnv(name: string): Promise<string>
  ToolVersions(): Promise<ToolVersion[]>
  GetSettings(): Promise<Settings>
  SaveSettings(s: Settings): Promise<Settings>
  ExportDiagnostics(): Promise<string>
  AlertHistory(): Promise<AlertRecord[]>
  ClearAlertHistory(): Promise<void>
  Quit(): Promise<void>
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
  changed: 'docker:changed',
  netSnapshot: 'net:snapshot',
  netSockets: 'net:sockets',
  netError: 'net:error',
  alert: 'alert',
  pull: 'docker:pull',
  compose: 'docker:compose',
} as const

export interface Backend {
  readonly mock: boolean
  getState(): Promise<AppState>
  setActiveTab(id: string): Promise<void>
  refresh(): Promise<void>
  terminate(pid: number): Promise<void>
  kill(pid: number): Promise<void>
  alive(pid: number): Promise<boolean>
  searchProcesses(query: string): Promise<Proc[]>
  togglePin(kind: PinKind, id: string): Promise<Pins>
  onSnapshot(cb: (s: Snapshot) => void): () => void
  onSnapshotError(cb: (msg: string) => void): () => void
  quit(): void

  dockerRefresh(): Promise<void>
  listContainers(): Promise<Container[]>
  diagnoseContainer(id: string): Promise<ContainerDiagnosis>
  revealContainerEnv(id: string, name: string): Promise<string>
  containerAction(id: string, action: ContainerAction): Promise<void>
  openTerminal(id: string): Promise<void>
  openUrl(url: string): Promise<void>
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

  listImages(): Promise<DockerImage[]>
  listVolumes(): Promise<DockerVolume[]>
  listNetworks(): Promise<DockerNetwork[]>
  inspectNetwork(id: string): Promise<NetworkDetail>
  removeImage(id: string): Promise<void>
  removeVolume(name: string): Promise<void>
  removeNetwork(id: string): Promise<void>
  pullImage(ref: string): Promise<void>
  cancelPull(ref: string): Promise<void>
  prunePreview(kind: PruneKind): Promise<PrunePreview>
  pruneApply(kind: PruneKind, ids: string[]): Promise<PruneResult>
  listCompose(): Promise<ComposeProject[]>
  composeAction(project: string, action: ComposeActionName): Promise<void>
  startComposeLogs(project: string, tail: number): Promise<string>
  openProjectFolder(project: string): Promise<void>
  openProjectTerminal(project: string): Promise<void>
  listServices(scope: Scope): Promise<ServiceUnit[]>
  serviceAction(scope: Scope, unit: string, action: ServiceActionName): Promise<void>
  startServiceLogs(scope: Scope, unit: string, tail: number): Promise<string>
  listEnv(): Promise<EnvVar[]>
  revealEnv(name: string): Promise<string>
  toolVersions(): Promise<ToolVersion[]>
  getSettings(): Promise<Settings>
  saveSettings(s: Settings): Promise<Settings>
  exportDiagnostics(): Promise<string>
  alertHistory(): Promise<AlertRecord[]>
  clearAlertHistory(): Promise<void>
  onAlert(cb: (a: AlertEvent) => void): () => void
  networkRefresh(): Promise<void>
  setNetworkSub(sub: string): Promise<void>
  pingHost(host: string, count: number): Promise<PingResult>
  lookupDns(host: string, type: DnsType): Promise<DnsResult>
  checkPort(host: string, port: number): Promise<PortCheck>
  publicIp(): Promise<string>
  setPublicIpEnabled(on: boolean): Promise<void>
  onNetSnapshot(cb: (s: NetSnapshot) => void): () => void
  onNetSockets(cb: (s: NetSockets) => void): () => void
  onNetError(cb: (msg: string) => void): () => void
  onDockerChanged(cb: () => void): () => void
  onDockerPull(cb: (p: PullProgress) => void): () => void
  onDockerCompose(cb: (e: ComposeEvent) => void): () => void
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
    searchProcesses: (q) => b.SearchProcesses(q),
    togglePin: (k, id) => b.TogglePin(k, id),
    onSnapshot: (cb) => rt.EventsOn(SNAPSHOT_EVENT, cb),
    onSnapshotError: (cb) => rt.EventsOn(SNAPSHOT_ERROR_EVENT, cb),
    quit: () => void b.Quit(),
    dockerRefresh: () => b.DockerRefresh(),
    listContainers: () => b.ListContainers(),
    diagnoseContainer: (id) => b.DiagnoseContainer(id),
    revealContainerEnv: (id, name) => b.RevealContainerEnv(id, name),
    containerAction: (id, a) => b.ContainerAction(id, a),
    openTerminal: (id) => b.OpenTerminal(id),
    openUrl: (u) => b.OpenURL(u),
    copyText: (t) => b.CopyText(t),
    saveText: (n, c) => b.SaveText(n, c),
    startLogs: (id, tail) => b.StartLogs(id, tail),
    stopLogs: (s) => b.StopLogs(s),
    onDockerStatus: (cb) => rt.EventsOn(EV.status, cb),
    onDockerContainers: (cb) => rt.EventsOn(EV.containers, cb),
    onDockerStats: (cb) => rt.EventsOn(EV.stats, cb),
    onDockerLogs: (cb) => rt.EventsOn(EV.logs, cb),
    onDockerLogsEnd: (cb) => rt.EventsOn(EV.logsEnd, cb),
    listImages: () => b.ListImages(),
    listVolumes: () => b.ListVolumes(),
    listNetworks: () => b.ListNetworks(),
    inspectNetwork: (id) => b.InspectNetwork(id),
    removeImage: (id) => b.RemoveImage(id),
    removeVolume: (n) => b.RemoveVolume(n),
    removeNetwork: (id) => b.RemoveNetwork(id),
    pullImage: (r) => b.PullImage(r),
    cancelPull: (r) => b.CancelPull(r),
    prunePreview: (k) => b.PrunePreview(k),
    pruneApply: (k, ids) => b.PruneApply(k, ids),
    listCompose: () => b.ListCompose(),
    composeAction: (p, a) => b.ComposeAction(p, a),
    startComposeLogs: (p, tail) => b.StartComposeLogs(p, tail),
    openProjectFolder: (p) => b.OpenProjectFolder(p),
    openProjectTerminal: (p) => b.OpenProjectTerminal(p),
    listServices: (sc) => b.ListServices(sc),
    serviceAction: (sc, u, a) => b.ServiceAction(sc, u, a),
    startServiceLogs: (sc, u, tail) => b.StartServiceLogs(sc, u, tail),
    listEnv: () => b.ListEnv(),
    revealEnv: (n) => b.RevealEnv(n),
    toolVersions: () => b.ToolVersions(),
    getSettings: () => b.GetSettings(),
    saveSettings: (x) => b.SaveSettings(x),
    exportDiagnostics: () => b.ExportDiagnostics(),
    alertHistory: () => b.AlertHistory(),
    clearAlertHistory: () => b.ClearAlertHistory(),
    onAlert: (cb) => rt.EventsOn(EV.alert, cb),
    networkRefresh: () => b.NetworkRefresh(),
    setNetworkSub: (sub) => b.SetNetworkSub(sub),
    pingHost: (h, n) => b.PingHost(h, n),
    lookupDns: (h, t) => b.LookupDNS(h, t),
    checkPort: (h, p) => b.CheckPort(h, p),
    publicIp: () => b.PublicIP(),
    setPublicIpEnabled: (on) => b.SetPublicIPEnabled(on),
    onNetSnapshot: (cb) => rt.EventsOn(EV.netSnapshot, cb),
    onNetSockets: (cb) => rt.EventsOn(EV.netSockets, cb),
    onNetError: (cb) => rt.EventsOn(EV.netError, cb),
    onDockerChanged: (cb) => rt.EventsOn(EV.changed, cb),
    onDockerPull: (cb) => rt.EventsOn(EV.pull, cb),
    onDockerCompose: (cb) => rt.EventsOn(EV.compose, cb),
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
  const nk = createNetMock()
  const sv = createServicesMock(dk)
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
      if (id === 'network') nk.start()
      else nk.stop()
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
    searchProcesses: async (q) => m.searchProcesses(q),
    togglePin: async (k, id) => m.togglePin(k, id),
    onSnapshot: (cb) => {
      subs.add(cb)
      return () => subs.delete(cb)
    },
    onSnapshotError: () => () => {},
    quit: async () => console.info('[mock] quit'),
    dockerRefresh: async () => dk.refresh(),
    listContainers: async () => dk.containers(),
    diagnoseContainer: (id) => delay(undefined).then(() => dk.diagnose(id)),
    revealContainerEnv: (id, name) => delay(undefined).then(() => dk.revealEnv(id, name)),
    containerAction: (id, a) => dk.action(id, a),
    openTerminal: async (id) => console.info('[mock] terminal', id),
    openUrl: async (u) => {
      console.info('[mock] openUrl', u)
      if (typeof window !== 'undefined') window.open(u, '_blank', 'noopener,noreferrer')
    },
    copyText: async (t) => void navigator.clipboard?.writeText(t).catch(() => {}),
    saveText: async (n) => `/home/usuario/${n}`,
    startLogs: async (id) => dk.startLogs(id),
    stopLogs: async (s) => dk.stopLogs(s),
    onDockerStatus: (cb) => dk.on('status', cb),
    onDockerContainers: (cb) => dk.on('containers', cb),
    onDockerStats: (cb) => dk.on('stats', cb),
    onDockerLogs: (cb) => dk.on('logs', cb),
    onDockerLogsEnd: (cb) => dk.on('logsEnd', cb),
    listImages: async () => dk.images(),
    listVolumes: async () => dk.volumes(),
    listNetworks: async () => dk.networks(),
    inspectNetwork: async (id) => dk.inspectNetwork(id),
    removeImage: (id) => dk.remove('images', id),
    removeVolume: (n) => dk.remove('volumes', n),
    removeNetwork: (id) => dk.remove('networks', id),
    pullImage: async (r) => dk.pull(r),
    cancelPull: async (r) => dk.cancelPull(r),
    prunePreview: async (k) => dk.prunePreview(k),
    pruneApply: async (k, ids) => dk.pruneApply(k, ids),
    listCompose: async () => dk.compose(),
    composeAction: async (p, a) => dk.composeAction(p, a),
    startComposeLogs: async (p) => dk.startLogs(p),
    openProjectFolder: async (p) => console.info('[mock] openProjectFolder', p),
    openProjectTerminal: async (p) => console.info('[mock] openProjectTerminal', p),
    listServices: async (sc) => sv.list(sc),
    serviceAction: (sc, u, a) => sv.action(sc, u, a),
    startServiceLogs: async (_sc, u) => sv.logs(u),
    listEnv: async () => sv.env(),
    revealEnv: async (n) => sv.revealEnv(n),
    toolVersions: async () => sv.tools(),
    getSettings: async () => sv.settings(m.state),
    saveSettings: async (x) => sv.save(m.state, x),
    exportDiagnostics: async () => '/home/usuario/devdeck-diagnostico.txt',
    alertHistory: async () => sv.alertHistory(),
    clearAlertHistory: async () => sv.clearAlertHistory(),
    onAlert: (cb) => sv.onAlert(cb),
    networkRefresh: async () => nk.refresh(),
    setNetworkSub: async () => {},
    pingHost: (h, n) => nk.ping(h, n),
    lookupDns: (h, t) => nk.dns(h, t),
    checkPort: (h, p) => nk.port(h, p),
    publicIp: () => nk.publicIp(m.state.publicIpEnabled),
    setPublicIpEnabled: async (on) => void (m.state.publicIpEnabled = on),
    onNetSnapshot: (cb) => nk.on('snapshot', cb),
    onNetSockets: (cb) => nk.on('sockets', cb),
    onNetError: (cb) => nk.on('error', cb),
    onDockerChanged: (cb) => dk.on('changed', cb),
    onDockerPull: (cb) => dk.on('pull', cb),
    onDockerCompose: (cb) => dk.on('compose', cb),
  }
}

export function createBackend(): Backend {
  const bound = window.go?.api?.Bridge
  const rt = window.runtime
  return bound && rt ? wailsBackend(bound, rt) : mockBackend()
}
