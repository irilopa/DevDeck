export interface Mem { total: number; used: number; available: number; cached: number; usedPercent: number }
export interface Swap { total: number; used: number; usedPercent: number }
export interface Disk { device: string; mount: string; fsType: string; total: number; used: number; usedPercent: number }
export interface Proc { pid: number; name: string; cpu: number; rss: number; memPercent: number }

export interface Snapshot {
  at: number // epoch ms
  cpuTotal: number
  cpuCores: number[]
  mem: Mem
  swap: Swap
  disks: Disk[]
  load: [number, number, number]
  uptimeSec: number
  topCpu: Proc[]
  topMem: Proc[]
  history: { cpu: number[]; mem: number[]; swap: number[] }
  historyLen: number
  intervalSec: number
  warning?: string
}

export type ThemeSetting = 'dark' | 'light' | 'system'

export interface AppState {
  theme: ThemeSetting
  refreshSeconds: number
  lastTab: string
  version: string
  publicIpEnabled: boolean
  servicesEnabled: boolean
}

export type TabId = 'dashboard' | 'docker' | 'network' | 'services' | 'alerts' | 'settings'

export type ContainerState = 'running' | 'paused' | 'exited' | 'created' | 'restarting' | 'dead' | 'removing' | string

export interface Container {
  id: string
  shortId: string
  name: string
  image: string
  state: ContainerState
  status: string
  ports: string[]
  project: string
  created: number
}

export interface ContainerStat {
  cpu: number
  memUsed: number
  memLimit: number
  memPercent: number
  netRx: number
  netTx: number
}

export interface ContainerDiagnosis {
  state: ContainerState
  health: string
  exitCode: number | null
  restartCount: number
  oomKilled: boolean
  error: string
}

export type DockerStatusCode = 'ok' | 'no-daemon' | 'permission' | 'unknown'
export interface DockerStatus { code: DockerStatusCode; detail: string; host: string }

export interface LogLine { ts: string; err: boolean; text: string }
export interface LogBatch { stream: string; lines: LogLine[] }
export interface LogEnd { stream: string; error?: string }

export type ContainerAction = 'start' | 'stop' | 'restart' | 'pause' | 'unpause' | 'remove'

export interface DockerImage { id: string; shortId: string; tags: string[]; size: number; created: number; inUse: number }
export interface DockerVolume { name: string; driver: string; mountpoint: string; created: string; project: string; size: number; inUse: number }
export interface DockerNetwork {
  id: string; shortId: string; name: string; driver: string; scope: string; internal: boolean
  subnets: string[]; project: string; containers: number; builtin: boolean
}
export interface NetworkEndpoint { name: string; ipv4: string; ipv6: string; mac: string }
export interface NetworkDetail extends DockerNetwork {
  gateways: string[]; created: string; labels: Record<string, string>; options: Record<string, string>; endpoints: NetworkEndpoint[]
}
export interface PullProgress { ref: string; status: string; percent: number; done: boolean; error?: string }

export type PruneKind = 'images' | 'volumes' | 'networks'
export interface Prunable { id: string; label: string; size: number }
export interface DiskItem { total: number; active: number; size: number; reclaimable: number }
export interface DockerDiskUsage { images: DiskItem; containers: DiskItem; volumes: DiskItem; buildCache: DiskItem }
export interface PrunePreview { kind: PruneKind; items: Prunable[]; bytes: number; exact: boolean }
export interface PruneResult { removed: number; freed: number; failed: { label: string; error: string }[] }

export type ComposeActionName = 'up' | 'down' | 'stop' | 'start' | 'restart' | 'pull'
export interface ComposeProject {
  name: string; workingDir: string; files: string[]; services: string[]; running: number; total: number; busy: boolean
  saved: boolean // abierto a mano desde su fichero compose
}
export interface ComposeEvent { project: string; action: string; state: 'running' | 'ok' | 'error'; output?: string; error?: string }

export interface NetIface {
  name: string; up: boolean; loopback: boolean; virtual: boolean; mac: string; mtu: number; addrs: string[]
  rxBytes: number; txBytes: number; rxRate: number; txRate: number; rxHist: number[]; txHist: number[]
}
export interface NetSnapshot { at: number; ifaces: NetIface[]; localIps: string[]; historyLen: number; intervalSec: number; warning?: string }
export interface ListenPort { proto: string; port: number; addrs: string[]; pid: number; process: string; exposed: boolean }
export interface NetConn { proto: string; local: string; remote: string; state: string; pid: number; process: string }
export interface NetSockets { listening: ListenPort[]; conns: NetConn[]; truncated: boolean }
export interface PingResult { sent: number; received: number; lossPct: number; minMs: number; avgMs: number; maxMs: number; output: string }
export interface DnsResult { type: string; records: string[]; elapsedMs: number }
export interface PortCheck { open: boolean; reason: 'open' | 'refused' | 'timeout' | 'unreachable' | 'dns' | 'error'; latencyMs: number; detail: string }
export type DnsType = 'A' | 'AAAA' | 'MX' | 'NS' | 'TXT' | 'CNAME'

export type Scope = 'system' | 'user'
export interface ServiceUnit { name: string; description: string; load: string; active: string; sub: string; enabled: string }
export type ServiceActionName = 'start' | 'stop' | 'restart' | 'enable' | 'disable'
export interface EnvVar { name: string; value: string; secret: boolean }
/** source: 'shell' = como en una terminal nueva; 'process' = las del propio DevDeck. */
export interface EnvList { source: 'shell' | 'process'; shell?: string; reason?: string; vars: EnvVar[] }
export interface ToolVersion { name: string; version: string; path: string; found: boolean }
export interface Settings {
  theme: ThemeSetting; refreshSeconds: number; cpu: number; ram: number; disk: number
  /** Umbral propio por punto de montaje; los que no están usan `disk`. */
  diskMounts: Record<string, number>
  minimizeToTray: boolean; notifications: boolean; publicIpEnabled: boolean
  trayAvailable: boolean; configPath: string
  /** Solo lectura: puntos de montaje detectados. */
  mounts: string[]
}
export interface AlertEvent { key: string; label: string; value: number; threshold: number; title: string; body: string; critical: boolean }
export interface AlertRecord { key: string; label: string; value: number; threshold: number; at: number; critical: boolean }
