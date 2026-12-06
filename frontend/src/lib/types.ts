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
}

export type TabId = 'dashboard' | 'docker' | 'network' | 'services' | 'settings'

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

export type DockerStatusCode = 'ok' | 'no-daemon' | 'permission' | 'unknown'
export interface DockerStatus { code: DockerStatusCode; detail: string; host: string }

export interface LogLine { ts: string; err: boolean; text: string }
export interface LogBatch { stream: string; lines: LogLine[] }
export interface LogEnd { stream: string; error?: string }

export type ContainerAction = 'start' | 'stop' | 'restart' | 'pause' | 'unpause' | 'remove'
