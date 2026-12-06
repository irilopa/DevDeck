import type { AppState, Container, ContainerAction, ContainerStat, DockerStatus, LogBatch, LogEnd, Proc, Snapshot } from './types'

// Simulador para `bun run dev` en un navegador normal, sin Wails ni Go.
// Se descarta del bundle de producción cuando backend.ts detecta el runtime real.

const CORES = 12
const LEN = 120
const walk = (v: number, step: number, lo = 0, hi = 100) =>
  Math.min(hi, Math.max(lo, v + (Math.random() - 0.5) * step))

const NAMES = ['brave', 'code', 'gnome-shell', 'Xwayland', 'dockerd', 'postgres', 'node', 'pipewire', 'firefox', 'slack', 'containerd', 'bun']

export function createMock(intervalSec = 2) {
  let cpu = 28
  let mem = 36
  let swap = 4
  const cores = Array.from({ length: CORES }, () => Math.random() * 40)
  const h = { cpu: [] as number[], mem: [] as number[], swap: [] as number[] }
  const procs: Proc[] = NAMES.map((name, i) => ({
    pid: 1200 + i * 137,
    name,
    cpu: Math.random() * 30,
    rss: (200 + Math.random() * 2600) * 2 ** 20,
    memPercent: 0,
  }))
  const TOTAL = 31.2 * 2 ** 30

  function tick(): Snapshot {
    cpu = walk(cpu, 14)
    mem = walk(mem, 1.2, 20, 92)
    swap = walk(swap, 0.4, 0, 30)
    for (let i = 0; i < cores.length; i++) cores[i] = walk(cores[i], 40)
    for (const [k, v] of [['cpu', cpu], ['mem', mem], ['swap', swap]] as const) {
      h[k].push(v)
      if (h[k].length > LEN) h[k].shift()
    }
    for (const p of procs) {
      p.cpu = walk(p.cpu, 10, 0, 180)
      p.rss = Math.max(5e7, p.rss + (Math.random() - 0.5) * 4e7)
      p.memPercent = (p.rss / TOTAL) * 100
    }
    const used = (mem / 100) * TOTAL
    return {
      at: Date.now(),
      cpuTotal: cpu,
      cpuCores: [...cores],
      mem: { total: TOTAL, used, available: TOTAL - used, cached: 6.4 * 2 ** 30, usedPercent: mem },
      swap: { total: 8 * 2 ** 30, used: (swap / 100) * 8 * 2 ** 30, usedPercent: swap },
      disks: [
        { device: '/dev/nvme0n1p5', mount: '/', fsType: 'ext4', total: 118 * 2 ** 30, used: 99 * 2 ** 30, usedPercent: 84 },
        { device: '/dev/nvme0n1p1', mount: '/boot/efi', fsType: 'vfat', total: 1 * 2 ** 30, used: 0.1 * 2 ** 30, usedPercent: 10 },
      ],
      load: [cpu / 25, cpu / 28, cpu / 30],
      uptimeSec: 3 * 86400 + 4 * 3600 + 12 * 60 + Math.floor(performance.now() / 1000),
      topCpu: [...procs].sort((a, b) => b.cpu - a.cpu).slice(0, 10).map((p) => ({ ...p })),
      topMem: [...procs].sort((a, b) => b.rss - a.rss).slice(0, 10).map((p) => ({ ...p })),
      history: { cpu: [...h.cpu], mem: [...h.mem], swap: [...h.swap] },
      historyLen: LEN,
      intervalSec,
    }
  }

  // Precarga historial para que la gráfica no empiece vacía en dev.
  for (let i = 0; i < 90; i++) tick()

  const state: AppState = { theme: 'dark', refreshSeconds: intervalSec, lastTab: 'dashboard', version: 'dev' }
  return { tick, state, killed: new Set<number>() }
}


// Simulador de Docker para `bun run dev` fuera de Wails. Usa `?docker=permission`
// o `?docker=no-daemon` en la URL para ver los avisos de error, y `?docker=empty`
// para el estado vacío.
type DockerEvents = {
  status: DockerStatus
  containers: Container[]
  stats: Record<string, ContainerStat>
  logs: LogBatch
  logsEnd: LogEnd
}

export function createDockerMock() {
  const mode = new URLSearchParams(location.search).get('docker') ?? 'ok'
  const subs: { [K in keyof DockerEvents]: Set<(v: DockerEvents[K]) => void> } = {
    status: new Set(), containers: new Set(), stats: new Set(), logs: new Set(), logsEnd: new Set(),
  }
  const emit = <K extends keyof DockerEvents>(k: K, v: DockerEvents[K]) => subs[k].forEach((cb) => cb(v))

  const mk = (name: string, image: string, state: string, status: string, ports: string[], project = ''): Container => ({
    id: Array.from({ length: 64 }, () => '0123456789abcdef'[Math.floor(Math.random() * 16)]).join(''),
    shortId: '', name, image, state, status, ports, project, created: Date.now() / 1000 - 86400,
  })
  let list: Container[] = mode === 'empty' ? [] : [
    mk('app-web-1', 'node:22-alpine', 'running', 'Up 2 hours (healthy)', ['3000→3000/tcp'], 'app'),
    mk('app-db-1', 'postgres:16-alpine', 'running', 'Up 2 hours (healthy)', ['127.0.0.1:5432→5432/tcp'], 'app'),
    mk('app-cache-1', 'redis:7', 'running', 'Up 2 hours', ['6379/tcp'], 'app'),
    mk('proxy', 'caddy:2', 'running', 'Up 5 hours', ['80→80/tcp', '443→443/tcp', '443→443/udp']),
    mk('worker', 'my-org/worker:latest', 'paused', 'Up 1 hour (Paused)', [], 'app'),
    mk('old-experiment', 'debian:trixie', 'exited', 'Exited (0) 3 days ago', []),
    mk('migrate-once', 'my-org/migrate:v3', 'exited', 'Exited (1) 6 minutes ago', []),
    mk('fresh', 'alpine:3', 'created', 'Created', []),
  ]
  list.forEach((c) => (c.shortId = c.id.slice(0, 12)))

  const status = (): DockerStatus =>
    mode === 'permission' ? { code: 'permission', detail: 'permission denied while trying to connect to the Docker daemon socket', host: 'unix:///var/run/docker.sock' }
    : mode === 'no-daemon' ? { code: 'no-daemon', detail: 'dial unix /var/run/docker.sock: connect: no such file or directory', host: 'unix:///var/run/docker.sock' }
    : { code: 'ok', detail: '', host: 'unix:///var/run/docker.sock' }

  const stats = (): Record<string, ContainerStat> =>
    Object.fromEntries(list.filter((c) => c.state === 'running').map((c) => {
      const limit = 8 * 2 ** 30
      const used = (40 + Math.random() * 600) * 2 ** 20
      return [c.id, { cpu: Math.random() * (c.name.includes('db') ? 12 : 4), memUsed: used, memLimit: limit, memPercent: (used / limit) * 100, netRx: 0, netTx: 0 }]
    }))

  let timer: ReturnType<typeof setInterval> | undefined
  const logTimers = new Map<string, ReturnType<typeof setInterval>>()
  let nextLog = 1

  const publish = () => emit('containers', structuredClone(list))
  const start = () => {
    emit('status', status())
    if (mode === 'permission' || mode === 'no-daemon') return
    publish()
    emit('stats', stats())
    timer = setInterval(() => emit('stats', stats()), 1000)
  }
  const stop = () => {
    clearInterval(timer)
    timer = undefined
    logTimers.forEach((t) => clearInterval(t))
    logTimers.clear()
  }

  async function action(id: string, a: ContainerAction) {
    await new Promise((r) => setTimeout(r, 450))
    const c = list.find((x) => x.id === id)
    if (!c) throw new Error('No such container: ' + id)
    if (c.name === 'proxy' && a === 'remove') throw new Error('cannot remove container "proxy": container is running: stop the container before removing')
    switch (a) {
      case 'start': case 'unpause': case 'restart': c.state = 'running'; c.status = 'Up Less than a second'; break
      case 'stop': c.state = 'exited'; c.status = 'Exited (0) Less than a second ago'; break
      case 'pause': c.state = 'paused'; c.status = 'Up 1 hour (Paused)'; break
      case 'remove': list = list.filter((x) => x.id !== id); break
    }
    publish()
  }

  const SAMPLE = [
    'GET /health 200 2ms', 'GET /api/users?limit=50 200 18ms', 'POST /api/login 401 4ms',
    'connection pool: 8 active, 2 idle', 'cache hit ratio 0.93', 'WARN slow query took 412ms: SELECT * FROM orders',
    'job 4821 finished in 1.2s', 'ERROR upstream timed out (110: Connection timed out)', 'GET /static/app.js 304 1ms',
  ]
  function startLogs(id: string) {
    const stream = 'log-' + nextLog++
    let n = 0
    const emitLines = (count: number) => {
      const lines = Array.from({ length: count }, () => {
        const text = SAMPLE[(n++) % SAMPLE.length]
        return { ts: new Date().toISOString(), err: text.startsWith('ERROR') || text.startsWith('WARN'), text: `[${list.find((c) => c.id === id)?.name ?? id}] ${text}` }
      })
      emit('logs', { stream, lines })
    }
    setTimeout(() => emitLines(60), 80)
    logTimers.set(stream, setInterval(() => emitLines(1 + Math.floor(Math.random() * 3)), 600))
    return stream
  }
  function stopLogs(stream: string) {
    clearInterval(logTimers.get(stream))
    logTimers.delete(stream)
  }

  return {
    start, stop, action, startLogs, stopLogs,
    refresh: () => publish(),
    on<K extends keyof DockerEvents>(k: K, cb: (v: DockerEvents[K]) => void) {
      subs[k].add(cb)
      return () => void subs[k].delete(cb)
    },
  }
}
