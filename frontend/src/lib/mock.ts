import { t } from './i18n'
import type {
  AlertEvent, AlertRecord, ContainerDiagnosis, EnvVar, Scope, ServiceActionName, ServiceUnit, Settings, ToolVersion,
  DnsResult, DnsType, ListenPort, NetConn, NetIface, NetSnapshot, NetSockets, PingResult, PortCheck,
  AppState, ComposeEvent, ComposeProject, Container, ContainerAction, ContainerStat, DockerImage, DockerNetwork, DockerStatus, DockerVolume,
  LogBatch, LogEnd, LogLine, NetworkDetail, Proc, PruneKind, PrunePreview, PruneResult, PullProgress, Snapshot,
} from './types'

// Simulador para `bun run dev` en un navegador normal, sin Wails ni Go.
// Se descarta del bundle de producción cuando backend.ts detecta el runtime real.

const CORES = 12
const LEN = 120
const walk = (v: number, step: number, lo = 0, hi = 100) =>
  Math.min(hi, Math.max(lo, v + (Math.random() - 0.5) * step))

const NAMES = ['brave', 'code', 'gnome-shell', 'Xwayland', 'dockerd', 'postgres', 'node', 'pipewire', 'firefox', 'slack', 'containerd', 'bun']
const CMDS: Record<string, string> = {
  node: 'node ./node_modules/.bin/vite --port 5173',
  bun: 'bun run dev --hot',
  postgres: 'postgres -D /var/lib/postgresql/16/main',
  dockerd: '/usr/bin/dockerd -H fd:// --containerd=/run/containerd/containerd.sock',
  code: '/usr/share/code/code --no-sandbox /home/usuario/proyectos/app',
}

const searchParams = () => new URLSearchParams(typeof location !== 'undefined' ? location.search : '')

export function createMock(intervalSec = 2) {
  let cpu = 28
  let mem = 36
  let swap = 4
  const cores = Array.from({ length: CORES }, () => Math.random() * 40)
  const h = { cpu: [] as number[], mem: [] as number[], swap: [] as number[] }
  const procs: Proc[] = NAMES.map((name, i) => ({
    pid: 1200 + i * 137,
    name,
    cmdline: CMDS[name] ?? `/usr/bin/${name}`,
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

  const state: AppState = {
    theme: 'dark', refreshSeconds: intervalSec, lastTab: 'dashboard', version: 'dev',
    publicIpEnabled: false, servicesEnabled: searchParams().get('os') !== 'windows',
    pins: { containers: ['app-web-1'], compose: ['app'], services: ['docker.service'] },
  }
  const searchProcesses = (q: string): Proc[] => {
    const n = q.trim().toLowerCase()
    if (!n) return []
    return procs
      .filter((p) => p.name.toLowerCase().includes(n) || (p.cmdline ?? '').toLowerCase().includes(n) || String(p.pid).includes(n))
      .sort((a, b) => b.cpu - a.cpu)
      .map((p) => ({ ...p }))
  }
  const togglePin = (kind: keyof AppState['pins'], id: string) => {
    const list = state.pins[kind]
    state.pins[kind] = list.includes(id) ? list.filter((x) => x !== id) : [...list, id]
    return structuredClone(state.pins)
  }
  return { tick, state, killed: new Set<number>(), searchProcesses, togglePin }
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
  changed: void
  pull: PullProgress
  compose: ComposeEvent
}

export function createDockerMock() {
  const mode = searchParams().get('docker') ?? 'ok'
  const subs: { [K in keyof DockerEvents]: Set<(v: DockerEvents[K]) => void> } = {
    status: new Set(), containers: new Set(), stats: new Set(), logs: new Set(), logsEnd: new Set(),
    changed: new Set(), pull: new Set(), compose: new Set(),
  }
  const emit = <K extends keyof DockerEvents>(k: K, v: DockerEvents[K]) => subs[k].forEach((cb) => cb(v))
  const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))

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
    emit('changed', undefined)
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
    '\x1b[32mINFO\x1b[0m GET /health 200 2ms',
    '{"level":"info","method":"GET","path":"/api/users?limit=50","status":200,"ms":18}',
    'POST /api/login 401 4ms',
    'connection pool: 8 active, 2 idle',
    'cache hit ratio 0.93',
    '\x1b[33mWARN\x1b[0m slow query took 412ms: SELECT * FROM orders',
    'job 4821 finished in 1.2s',
    '\x1b[31mERROR\x1b[0m upstream timed out (110: Connection timed out)',
    '{"level":"error","service":"payments","code":"ETIMEDOUT","retry":true}',
  ]
  function startLogs(id: string) {
    const stream = 'log-' + nextLog++
    let n = 0
    const emitLines = (count: number) => {
      const lines = Array.from({ length: count }, () => {
        const text = SAMPLE[(n++) % SAMPLE.length]
        const svc = list.find((c) => c.id === id)?.name ?? (id === 'app' ? ['web-1', 'db-1', 'cache-1'][n % 3] : id)
        return { ts: new Date().toISOString(), err: text.includes('ERROR') || text.includes('"error"'), text: `[${svc}] ${text}` }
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


  const hex = () => Array.from({ length: 64 }, () => '0123456789abcdef'[Math.floor(Math.random() * 16)]).join('')
  const mkImg = (tags: string[], mb: number, inUse = 0, days = 3): DockerImage => {
    const id = 'sha256:' + hex()
    return { id, shortId: id.slice(7, 19), tags, size: mb * 2 ** 20, created: Date.now() / 1000 - days * 86400, inUse }
  }
  let imgs: DockerImage[] = mode === 'empty' ? [] : [
    mkImg(['node:22-alpine'], 182, 1, 9), mkImg(['postgres:16-alpine'], 276, 1, 20), mkImg(['redis:7'], 117, 1, 40),
    mkImg(['caddy:2'], 49, 1, 5), mkImg(['debian:trixie'], 120, 0, 60), mkImg(['my-org/worker:latest', 'my-org/worker:v4'], 640, 1, 1),
    mkImg([], 312, 0, 11), mkImg([], 88, 0, 30),
  ]
  const mkVol = (name: string, mb: number, inUse: number, project = ''): DockerVolume => ({
    name, driver: 'local', mountpoint: `/var/lib/docker/volumes/${name}/_data`, created: '2026-11-20T10:00:00Z', project, size: mb * 2 ** 20, inUse,
  })
  let vols: DockerVolume[] = mode === 'empty' ? [] : [
    mkVol('app_pgdata', 1450, 1, 'app'), mkVol('app_redis', 12, 1, 'app'), mkVol('caddy_data', 3, 1),
    mkVol('old_experiment_data', 240, 0), mkVol(hex(), 4, 0),
  ]
  const mkNet = (name: string, driver: string, subnets: string[], containers: number, builtin = false, project = ''): DockerNetwork => {
    const id = hex()
    return { id, shortId: id.slice(0, 12), name, driver, scope: 'local', internal: false, subnets, project, containers, builtin }
  }
  let nets: DockerNetwork[] = mode === 'empty' ? [] : [
    mkNet('bridge', 'bridge', ['172.17.0.0/16'], 1, true), mkNet('host', 'host', [], 0, true), mkNet('none', 'null', [], 0, true),
    mkNet('app_default', 'bridge', ['172.18.0.0/16'], 3, false, 'app'), mkNet('old_default', 'bridge', ['172.19.0.0/16'], 0),
  ]
  const projects: ComposeProject[] = mode === 'empty' ? [] : [
    { name: 'app', workingDir: '/home/usuario/proyectos/app', files: ['/home/usuario/proyectos/app/compose.yml'], services: ['cache', 'db', 'web'], running: 3, total: 4, busy: false },
    { name: 'vaultwarden', workingDir: '/home/usuario/vaultwarden', files: ['/home/usuario/vaultwarden/docker-compose.yml'], services: ['caddy', 'vaultwarden'], running: 0, total: 2, busy: false },
  ]
  const unused = (kind: PruneKind) =>
    kind === 'images' ? imgs.filter((i) => !i.tags.length && !i.inUse).map((i) => ({ id: i.id, label: i.shortId, size: i.size }))
    : kind === 'volumes' ? vols.filter((v) => !v.inUse).map((v) => ({ id: v.name, label: v.name, size: v.size }))
    : nets.filter((n) => !n.builtin && !n.containers).map((n) => ({ id: n.id, label: n.name, size: -1 }))
  const drop = (kind: PruneKind, id: string) => {
    if (kind === 'images') imgs = imgs.filter((i) => i.id !== id)
    else if (kind === 'volumes') vols = vols.filter((v) => v.name !== id)
    else nets = nets.filter((n) => n.id !== id)
  }
  const pulls = new Map<string, ReturnType<typeof setInterval>>()

  return {
    start, stop, action, startLogs, stopLogs,
    containers: () => structuredClone(list),
    diagnose(id: string): ContainerDiagnosis {
      const c = list.find((item) => item.id === id)
      if (!c) throw new Error(t('diagnosis.missing'))
      const failed = c.state === 'exited' && c.status.startsWith('Exited (1)')
      return {
        state: c.state, health: c.status.includes('(healthy)') ? 'healthy' : '',
        exitCode: c.state === 'exited' ? (failed ? 1 : 0) : null,
        restartCount: failed ? 3 : 0, oomKilled: false, error: '',
        startedAt: new Date(Date.now() - 7200_000).toISOString(),
        finishedAt: c.state === 'exited' ? new Date(Date.now() - 360_000).toISOString() : '',
        command: 'docker-entrypoint.sh ' + c.name,
        healthLog: failed ? [{ exitCode: 1, output: 'connection refused on 127.0.0.1' }] : [],
        mounts: c.project ? [{ source: `${c.project}_data`, destination: '/var/lib/data', type: 'volume', rw: true }] : [],
        networks: [{ network: c.project ? `${c.project}_default` : 'bridge', ipv4: '172.18.0.2', ipv6: '' }],
        env: [
          { name: 'NODE_ENV', value: 'development', secret: false },
          { name: 'PORT', value: '3000', secret: false },
          { name: 'DATABASE_PASSWORD', value: '', secret: true },
        ],
      }
    },
    revealEnv(_id: string, name: string): string {
      if (name === 'DATABASE_PASSWORD') return 'valor-de-ejemplo-demo'
      throw new Error(`variable ${name} no encontrada`)
    },
    emitLog: (stream: string, lines: LogLine[]) => emit('logs', { stream, lines }),
    trackLog: (id: string, t: ReturnType<typeof setInterval>) => void logTimers.set(id, t),
    refresh: () => publish(),
    images: () => structuredClone(imgs),
    volumes: () => structuredClone(vols),
    networks: () => structuredClone(nets),
    compose: () => structuredClone(projects),
    inspectNetwork(id: string): NetworkDetail {
      const n = nets.find((x) => x.id === id)
      if (!n) throw new Error('No such network')
      return {
        ...structuredClone(n), gateways: n.subnets.map((s) => s.replace('0/16', '1')), created: '2026-11-20 10:00', labels: n.project ? { 'com.docker.compose.project': n.project } : {},
        options: {}, endpoints: Array.from({ length: n.containers }, (_, i) => ({ name: `app-web-${i + 1}`, ipv4: `172.18.0.${i + 2}/16`, ipv6: '', mac: `02:42:ac:12:00:0${i + 2}` })),
      }
    },
    async remove(kind: PruneKind, id: string) {
      await wait(300)
      const item = unused(kind).find((u) => u.id === id)
      if (!item) throw new Error('resource is in use')
      drop(kind, id)
      emit('changed', undefined)
    },
    prunePreview(kind: PruneKind): PrunePreview {
      const items = unused(kind)
      return { kind, items, bytes: items.reduce((n, i) => n + Math.max(i.size, 0), 0), exact: items.every((i) => i.size >= 0) }
    },
    async pruneApply(kind: PruneKind, ids: string[]): Promise<PruneResult> {
      await wait(500)
      const items = unused(kind).filter((i) => ids.includes(i.id))
      items.forEach((i) => drop(kind, i.id))
      emit('changed', undefined)
      return { removed: items.length, freed: items.reduce((n, i) => n + Math.max(i.size, 0), 0), failed: [] }
    },
    pull(ref: string) {
      if (ref.includes('fail')) {
        emit('pull', { ref, status: 'Pulling', percent: 0, done: false })
        setTimeout(() => emit('pull', { ref, status: '', percent: 0, done: true, error: 'pull access denied for ' + ref + ', repository does not exist' }), 700)
        return
      }
      let pct = 0
      const t = setInterval(() => {
        pct = Math.min(100, pct + 4 + Math.random() * 9)
        const done = pct >= 100
        emit('pull', { ref, status: done ? 'Descarga completada' : `a3c1f2: Downloading`, percent: pct, done })
        if (done) {
          clearInterval(t)
          pulls.delete(ref)
          imgs = [mkImg([ref.includes(':') ? ref : ref + ':latest'], 60 + Math.random() * 200, 0, 0), ...imgs]
          emit('changed', undefined)
        }
      }, 250)
      pulls.set(ref, t)
    },
    cancelPull(ref: string) {
      const t = pulls.get(ref)
      if (!t) return
      clearInterval(t)
      pulls.delete(ref)
      emit('pull', { ref, status: '', percent: 0, done: true, error: 'descarga cancelada' })
    },
    composeAction(name: string, action: string) {
      const p = projects.find((x) => x.name === name)
      if (!p) throw new Error('no existe el proyecto')
      p.busy = true
      emit('compose', { project: name, action, state: 'running' })
      setTimeout(() => {
        p.busy = false
        if (name === 'vaultwarden' && action === 'up') {
          emit('compose', { project: name, action, state: 'error', error: 'compose up falló: exit status 1', output: 'Network vaultwarden_default  Creating\nError response from daemon: Pool overlaps with other one on this address space' })
          return
        }
        p.running = action === 'up' || action === 'build' || action === 'start' || action === 'restart' ? p.total : action === 'stop' || action === 'down' ? 0 : p.running
        emit('compose', { project: name, action, state: 'ok', output: `Container ${name}-web-1  ${action}ed` })
        emit('changed', undefined)
      }, 1400)
    },
    on<K extends keyof DockerEvents>(k: K, cb: (v: DockerEvents[K]) => void) {
      subs[k].add(cb)
      return () => void subs[k].delete(cb)
    },
  }
}


// Simulador de la pestaña Red. `?net=empty` muestra los estados vacíos.
type NetEvents = { snapshot: NetSnapshot; sockets: NetSockets; error: string }

export function createNetMock() {
  const mode = searchParams().get('net') ?? 'ok'
  const subs: { [K in keyof NetEvents]: Set<(v: NetEvents[K]) => void> } = { snapshot: new Set(), sockets: new Set(), error: new Set() }
  const emit = <K extends keyof NetEvents>(k: K, v: NetEvents[K]) => subs[k].forEach((cb) => cb(v))
  const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))
  const CAP = 120

  const defs = [
    { name: 'wlp3s0', virtual: false, addrs: ['192.168.1.42/24', 'fe80::1c2:3ff:fe4a:5b6c/64'], base: 900_000 },
    { name: 'enp5s0', virtual: false, addrs: [], base: 0, up: false },
    { name: 'docker0', virtual: true, addrs: ['172.17.0.1/16'], base: 20_000 },
    { name: 'br-3f2a9c1d', virtual: true, addrs: ['172.18.0.1/16'], base: 60_000 },
    { name: 'lo', virtual: false, loopback: true, addrs: ['127.0.0.1/8'], base: 5_000 },
  ]
  const ifaces: NetIface[] = defs.map((d) => ({
    name: d.name, up: d.up ?? true, loopback: d.loopback ?? false, virtual: d.virtual, mac: '3c:6a:a7:12:34:56', mtu: 1500, addrs: d.addrs,
    rxBytes: 0, txBytes: 0, rxRate: 0, txRate: 0, rxHist: [], txHist: [],
  }))
  let tick = 0
  const snapshot = (): NetSnapshot => {
    tick++
    for (const [i, f] of ifaces.entries()) {
      const base = defs[i].base * (f.up ? 1 : 0)
      const wave = 1 + 0.6 * Math.sin(tick / 6 + i)
      f.rxRate = base * wave * (0.6 + Math.random() * 0.8) * (tick % 23 === 0 ? 6 : 1)
      f.txRate = base * 0.25 * wave * (0.5 + Math.random())
      f.rxBytes += f.rxRate
      f.txBytes += f.txRate
      f.rxHist = [...f.rxHist, f.rxRate].slice(-CAP)
      f.txHist = [...f.txHist, f.txRate].slice(-CAP)
    }
    return { at: Date.now(), ifaces: structuredClone(ifaces), localIps: ['192.168.1.42'], historyLen: CAP, intervalSec: 2 }
  }

  const lp = (port: number, process: string, pid: number, exposed: boolean, proto = 'tcp'): ListenPort => ({
    proto, port, addrs: exposed ? ['0.0.0.0', '::'] : ['127.0.0.1'], pid, process, exposed,
  })
  const sockets = (): NetSockets => mode === 'empty' ? { listening: [], conns: [], truncated: false } : {
    listening: [lp(22, '', 0, true), lp(53, 'systemd-resolved', 812, false), lp(631, 'cupsd', 1120, false), lp(3000, 'node', 20411, true), lp(5353, 'avahi-daemon', 902, true, 'udp'),
      lp(5432, 'postgres', 1885, false), lp(8080, 'java', 30112, true), lp(9229, 'node', 20411, false)],
    conns: ([
      ['brave', 'ESTABLISHED', '192.168.1.42:51822', '142.250.184.78:443'], ['brave', 'ESTABLISHED', '192.168.1.42:51830', '151.101.1.69:443'],
      ['slack', 'ESTABLISHED', '192.168.1.42:44210', '3.121.18.7:443'], ['code', 'ESTABLISHED', '127.0.0.1:38111', '127.0.0.1:3000'],
      ['node', 'ESTABLISHED', '127.0.0.1:3000', '127.0.0.1:38111'], ['brave', 'TIME_WAIT', '192.168.1.42:51700', '104.18.4.1:443'],
      ['', 'CLOSE_WAIT', '192.168.1.42:39000', '34.107.243.93:443'],
    ] as const).map(([process, state, local, remote]) => ({ proto: 'tcp', process, state, local, remote, pid: process ? 1000 : 0 }) as NetConn),
    truncated: false,
  }

  let timer: ReturnType<typeof setInterval> | undefined
  const start = () => {
    emit('snapshot', snapshot())
    emit('sockets', sockets())
    timer = setInterval(() => emit('snapshot', snapshot()), 2000)
  }
  return {
    start,
    stop() { clearInterval(timer); timer = undefined },
    refresh() { emit('snapshot', snapshot()); emit('sockets', sockets()) },
    async ping(host: string, count: number): Promise<PingResult> {
      await wait(900)
      if (host.endsWith('.bad')) throw new Error('ping falló: ping: ' + host + ': Name or service not known')
      const lost = host === '10.255.255.1' ? count : 0
      return { sent: count, received: count - lost, lossPct: (lost / count) * 100, minMs: lost ? 0 : 11.2, avgMs: lost ? 0 : 12.5, maxMs: lost ? 0 : 14.1, output: `${count} packets transmitted, ${count - lost} received, ${(lost / count) * 100}% packet loss, time ${count * 1000}ms` }
    },
    async dns(host: string, type: DnsType): Promise<DnsResult> {
      await wait(400)
      const recs: Record<DnsType, string[]> = { A: ['93.184.216.34'], AAAA: ['2606:2800:220:1:248:1893:25c8:1946'], MX: ['10 mail.' + host + '.'], NS: ['ns1.' + host + '.', 'ns2.' + host + '.'], TXT: ['v=spf1 -all'], CNAME: [] }
      return { type, records: host.endsWith('.bad') ? [] : recs[type], elapsedMs: 23.4 }
    },
    async port(host: string, port: number): Promise<PortCheck> {
      await wait(500)
      if (port === 443 || port === 22) return { open: true, reason: 'open', latencyMs: 18.7, detail: '' }
      if (port === 8081) return { open: false, reason: 'timeout', latencyMs: 4000, detail: 'i/o timeout' }
      return { open: false, reason: 'refused', latencyMs: 1.2, detail: `dial tcp ${host}:${port}: connect: connection refused` }
    },
    async publicIp(enabled: boolean) {
      if (!enabled) throw new Error('la consulta de IP pública está desactivada')
      await wait(500)
      return '203.0.113.7'
    },
    on<K extends keyof NetEvents>(k: K, cb: (v: NetEvents[K]) => void) {
      subs[k].add(cb)
      return () => void subs[k].delete(cb)
    },
  }
}

// Simulador de Servicios, Entorno y Ajustes.
type LogSink = { emitLog: (stream: string, lines: LogLine[]) => void; trackLog: (id: string, t: ReturnType<typeof setInterval>) => void }

export function createServicesMock(sink: LogSink) {
  const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))
  const mk = (name: string, description: string, active: string, sub: string, enabled: string): ServiceUnit => ({ name, description, load: 'loaded', active, sub, enabled })
  const system: ServiceUnit[] = [
    mk('accounts-daemon.service', 'Accounts Service', 'active', 'running', 'enabled'),
    mk('apparmor.service', 'Load AppArmor profiles', 'failed', 'failed', 'enabled'),
    mk('bluetooth.service', 'Bluetooth service', 'active', 'running', 'enabled'),
    mk('cups.service', 'CUPS Scheduler', 'active', 'running', 'enabled'),
    mk('docker.service', 'Docker Application Container Engine', 'active', 'running', 'enabled'),
    mk('nginx.service', 'A high performance web server', 'inactive', 'dead', 'disabled'),
    mk('ssh.service', 'OpenBSD Secure Shell server', 'active', 'running', 'enabled'),
    mk('cloud-init.service', 'Initial cloud-init job', 'active', 'exited', 'enabled'),
    mk('rarely-used.service', 'Servicio instalado y nunca cargado', 'inactive', 'dead', 'disabled'),
    mk('masked-example.service', 'masked-example.service', 'inactive', 'dead', 'masked'),
  ]
  const user: ServiceUnit[] = [
    mk('pipewire.service', 'PipeWire Multimedia Service', 'active', 'running', 'enabled'),
    mk('dbus.service', 'D-Bus User Message Bus', 'active', 'running', 'static'),
  ]
  const lists = { system, user }
  const alertMode = searchParams().get('alerts')
  const history: AlertRecord[] = alertMode === 'demo'
    ? [{ key: 'disk:/', label: 'Disco /', value: 94, threshold: 90, at: Date.now() - 3_600_000, critical: false }]
    : []
  let n = 1
  return {
    list: (sc: Scope) => structuredClone(lists[sc]),
    async action(sc: Scope, unit: string, action: ServiceActionName) {
      await wait(500)
      const u = lists[sc].find((x) => x.name === unit)
      if (!u) throw new Error('Unit not found')
      if (sc === 'system' && unit === 'cups.service' && action !== 'enable') throw new Error('autorización denegada: Failed to ' + action + ' ' + unit + ': Access denied')
      if (action === 'start' || action === 'restart') { u.active = 'active'; u.sub = 'running' }
      else if (action === 'stop') { u.active = 'inactive'; u.sub = 'dead' }
      else u.enabled = action === 'enable' ? 'enabled' : 'disabled'
    },
    logs(unit: string) {
      const id = 'svc-' + n++
      const MSG = ['Started ' + unit + '.', 'Listening on 0.0.0.0:22', 'Accepted publickey for usuario from 192.168.1.20', 'pam_unix(sshd:session): session opened', 'Connection closed by 192.168.1.20 port 51822']
      let i = 0
      const emit = (count: number) => sink.emitLog(id, Array.from({ length: count }, () => {
        const text = MSG[i++ % MSG.length]
        return { ts: new Date().toISOString(), err: i % 11 === 0, text: i % 11 === 0 ? 'error: kex_exchange_identification: read: Connection reset' : text }
      }))
      setTimeout(() => emit(40), 60)
      sink.trackLog(id, setInterval(() => emit(1), 1200))
      return id
    },
    env: (): EnvVar[] => [
      { name: 'EDITOR', value: 'code --wait', secret: false }, { name: 'GITHUB_TOKEN', value: '', secret: true },
      { name: 'HOME', value: '/home/usuario', secret: false }, { name: 'LANG', value: 'es_ES.UTF-8', secret: false },
      { name: 'PATH', value: '/home/usuario/.bun/bin:/home/usuario/go/bin:/usr/local/bin:/usr/bin:/bin', secret: false },
      { name: 'SSH_AUTH_SOCK', value: '', secret: true }, { name: 'SHELL', value: '/bin/bash', secret: false },
    ],
    revealEnv: (name: string): string => {
      const secrets: Record<string, string> = { GITHUB_TOKEN: 'ghp_exampleexampleexample1234', SSH_AUTH_SOCK: '/run/user/1000/keyring/ssh' }
      if (name in secrets) return secrets[name]
      throw new Error(`variable ${name} no encontrada`)
    },
    tools: (): ToolVersion[] => [
      { name: 'Git', version: 'git version 2.50.1', path: '/usr/bin/git', found: true }, { name: 'Go', version: 'go version go1.27.4 linux/amd64', path: '/home/usuario/sdk/go/bin/go', found: true },
      { name: 'Node.js', version: '', path: '', found: false }, { name: 'Bun', version: '1.4.5', path: '/home/usuario/.bun/bin/bun', found: true },
      { name: 'Python', version: 'Python 3.13.3', path: '/usr/bin/python3', found: true }, { name: 'Docker', version: 'Docker version 29.9.2, build 1a2b3c4', path: '/usr/bin/docker', found: true },
      { name: 'Docker Compose', version: 'Docker Compose version v5.6.1', path: '/usr/bin/docker', found: true }, { name: 'Rust', version: '', path: '', found: false },
    ],
    settings: (st: AppState): Settings => ({
      theme: st.theme, refreshSeconds: st.refreshSeconds, cpu: 90, ram: 90, disk: 90, minimizeToTray: false, notifications: true,
      containerAlerts: true, ignoredMounts: '',
      publicIpEnabled: st.publicIpEnabled, trayAvailable: searchParams().get('tray') !== 'no',
      configPath: '~/.config/devdeck/config.json', logPath: '~/.local/state/devdeck/devdeck.log', version: st.version,
    }),
    save(st: AppState, x: Settings): Settings {
      if (x.refreshSeconds < 1 || x.refreshSeconds > 10) throw new Error('el intervalo debe estar entre 1 y 10 segundos')
      Object.assign(st, { theme: x.theme, refreshSeconds: x.refreshSeconds, publicIpEnabled: x.publicIpEnabled })
      return x
    },
    alertHistory: () => [...history],
    clearAlertHistory: () => { history.length = 0 },
    onAlert(cb: (a: AlertEvent) => void) {
      if (alertMode === 'empty') return () => {}
      // Demostración: una alerta a los 6 s de abrir la interfaz.
      const timer = setTimeout(() => {
        const record = { key: 'cpu', label: 'CPU', value: 96, threshold: 90, critical: true }
        history.unshift({ ...record, at: Date.now() })
        cb({ ...record, title: 'DevDeck: CPU al 96 %', body: 'Supera el umbral configurado del 90 %.' })
      }, 6000)
      return () => clearTimeout(timer)
    },
  }
}
