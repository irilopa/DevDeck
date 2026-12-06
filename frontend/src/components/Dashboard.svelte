<script lang="ts">
  import { backend } from '../lib/session'
  import { confirmDialog } from '../lib/confirm.svelte'
  import { bytes, clock, level, percent, uptime } from '../lib/format'
  import { t } from '../lib/i18n'
  import { toast } from '../lib/toast.svelte'
  import type { Proc, Snapshot } from '../lib/types'
  import Chart from './Chart.svelte'
  import CoreBars from './CoreBars.svelte'
  import Meter from './Meter.svelte'
  import ProcessTable from './ProcessTable.svelte'

  let { snap, error = '' }: { snap: Snapshot | null; error?: string } = $props()

  const cap = $derived(snap?.historyLen ?? 120)
  const secs = $derived((snap?.intervalSec ?? 2) * cap)
  const fmtLoad = (l: number) => l.toFixed(2)

  const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))

  async function endProcess(p: Proc) {
    const ok = await confirmDialog({
      title: t('proc.end.title'),
      message: t('proc.end.msg', p.name, p.pid),
      confirmLabel: t('proc.end'),
      danger: true,
    })
    if (!ok) return
    try {
      await backend.terminate(p.pid)
    } catch (e) {
      toast(t('proc.error', String(e instanceof Error ? e.message : e)))
      return
    }
    await sleep(3000)
    if (!(await backend.alive(p.pid))) return
    const force = await confirmDialog({
      title: t('proc.kill.title'),
      message: t('proc.kill.msg', p.name, p.pid),
      confirmLabel: t('proc.kill'),
      danger: true,
    })
    if (!force) return
    try {
      await backend.kill(p.pid)
    } catch (e) {
      toast(t('proc.error', String(e instanceof Error ? e.message : e)))
    }
  }
</script>

<header class="head">
  <h1>{t('tab.dashboard')}</h1>
  <p class="caption status" class:warn={snap?.warning} class:fail={error && !snap}>
    {#if !snap && error}
      {t('dash.failed', error)}
    {:else if !snap}
      {t('dash.loading')}
    {:else if snap.warning}
      {snap.warning}
    {:else}
      <span class="live" aria-hidden="true"></span>{t('dash.updated', clock(snap.at), snap.intervalSec)}
    {/if}
  </p>
</header>

{#if snap}
  <div class="dash">
  <div class="grid">
    <!-- CPU: protagonista. La gráfica ocupa el panel y la cifra se superpone. -->
    <section class="card cpu" aria-labelledby="h-cpu">
      <div class="card-head">
        <h2 id="h-cpu">{t('dash.cpu')}</h2>
        <span class="caption">{t('dash.cpu.sub', snap.cpuCores.length, snap.load.map(fmtLoad).join(' · '))}</span>
      </div>
      <div class="plot hero">
        <p class="big num" class:danger={level(snap.cpuTotal) === 'danger'}>{percent(snap.cpuTotal)}</p>
        <Chart data={snap.history.cpu} capacity={cap} color="var(--series-cpu)" label={t('dash.chart.cpu', percent(snap.cpuTotal), secs)} />
      </div>
      <div class="pad">
        <p class="caption cores-title">{t('dash.cores')}</p>
        <CoreBars cores={snap.cpuCores} />
      </div>
    </section>

    <section class="card mem" aria-labelledby="h-mem">
      <div class="card-head">
        <h2 id="h-mem">{t('dash.mem')}</h2>
        <span class="caption num">{percent(snap.mem.usedPercent)}</span>
      </div>
      <div class="pad">
        <p class="metric num">{bytes(snap.mem.used)} <span class="muted of">/ {bytes(snap.mem.total)}</span></p>
      </div>
      <div class="plot mid">
        <Chart data={snap.history.mem} capacity={cap} color="var(--series-mem)" label={t('dash.chart.mem', percent(snap.mem.usedPercent), secs)} />
      </div>
      <dl class="pad stats">
        <div><dt class="caption">{t('dash.mem.available')}</dt><dd class="num">{bytes(snap.mem.available)}</dd></div>
        <div><dt class="caption">{t('dash.mem.cached')}</dt><dd class="num">{bytes(snap.mem.cached)}</dd></div>
      </dl>
    </section>

    <section class="card swap" aria-labelledby="h-swap">
      <div class="card-head">
        <h2 id="h-swap">{t('dash.swap')}</h2>
        {#if snap.swap.total > 0}<span class="caption num">{percent(snap.swap.usedPercent)}</span>{/if}
      </div>
      <div class="pad grow">
        {#if snap.swap.total === 0}
          <p class="muted">{t('dash.swap.none')}</p>
        {:else}
          <p class="metric-s num">{bytes(snap.swap.used)} <span class="muted of">/ {bytes(snap.swap.total)}</span></p>
          <Meter value={snap.swap.usedPercent} label={t('dash.swap')} />
        {/if}
      </div>
      {#if snap.swap.total > 0}
        <div class="plot low">
          <Chart data={snap.history.swap} capacity={cap} color="var(--series-swap)" grid={false} dot={false} label={t('dash.chart.swap', percent(snap.swap.usedPercent))} />
        </div>
      {/if}
    </section>

    <section class="card sys" aria-labelledby="h-sys">
      <div class="card-head"><h2 id="h-sys">{t('dash.system')}</h2></div>
      <div class="pad grow">
        <p class="caption">{t('dash.uptime')}</p>
        <p class="metric-s num">{uptime(snap.uptimeSec)}</p>
        <p class="caption load-title">{t('dash.load')}</p>
        <dl class="load">
          <div><dd class="num">{fmtLoad(snap.load[0])}</dd><dt class="caption">{t('dash.load.1')}</dt></div>
          <div><dd class="num">{fmtLoad(snap.load[1])}</dd><dt class="caption">{t('dash.load.5')}</dt></div>
          <div><dd class="num">{fmtLoad(snap.load[2])}</dd><dt class="caption">{t('dash.load.15')}</dt></div>
        </dl>
      </div>
    </section>

    <section class="card disks" aria-labelledby="h-disks">
      <div class="card-head"><h2 id="h-disks">{t('dash.disks')}</h2></div>
      <ul class="pad disk-list">
        {#each snap.disks as d (d.mount)}
          <li>
            <div class="disk-row">
              <span class="num mount" title={d.device}>{d.mount}</span>
              <span class="caption num">{bytes(d.used)} / {bytes(d.total)} · {percent(d.usedPercent)}</span>
            </div>
            <Meter value={d.usedPercent} label={d.mount} />
          </li>
        {:else}
          <li class="muted">{t('dash.disks.empty')}</li>
        {/each}
      </ul>
    </section>

    <section class="card procs" aria-labelledby="h-pc">
      <div class="card-head"><h2 id="h-pc">{t('dash.top.cpu')}</h2></div>
      <div class="pad flush"><ProcessTable caption={t('dash.top.cpu')} rows={snap.topCpu} metric="cpu" onend={endProcess} /></div>
    </section>
    <section class="card procs" aria-labelledby="h-pm">
      <div class="card-head"><h2 id="h-pm">{t('dash.top.mem')}</h2></div>
      <div class="pad flush"><ProcessTable caption={t('dash.top.mem')} rows={snap.topMem} metric="ram" onend={endProcess} /></div>
    </section>
  </div>
  </div>
{/if}

<style>
  .head { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; margin-block-end: var(--gap); }
  h1 { font-size: 20px; font-weight: 650; letter-spacing: -0.015em; }
  .status { display: flex; align-items: center; gap: 8px; }
  .status.warn { color: var(--warn); }
  .status.fail { color: var(--danger); }
  .live { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 25%, transparent); }

  /* El ancho de la rejilla, no el de la ventana, decide las columnas:
     1 (apilado) → 2 → 6 (CPU 4 + memoria 2, tres paneles de 2, dos tablas de 3). */
  .dash { container-type: inline-size; container-name: dash; }
  .grid { display: grid; gap: var(--gap); grid-template-columns: minmax(0, 1fr); }
  @container dash (min-width: 680px) {
    .grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .cpu { grid-column: 1 / -1; }
  }
  @container dash (min-width: 1000px) {
    .grid { grid-template-columns: repeat(6, minmax(0, 1fr)); }
    .cpu { grid-column: span 4; }
    .mem, .swap, .sys, .disks { grid-column: span 2; }
    .procs { grid-column: span 3; }
  }

  .card { display: flex; flex-direction: column; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); overflow: clip; min-inline-size: 0; }
  .card-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; padding: 14px var(--pad) 0; }
  h2 { font-size: var(--fs-caption); font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase; color: var(--text-muted); }
  .pad { padding: 12px var(--pad) var(--pad); }
  .pad.flush { padding-block-start: 4px; padding-block-end: 8px; }
  .grow { flex: 1; display: grid; gap: 8px; align-content: start; }

  .plot { position: relative; }
  .plot.hero { block-size: 188px; margin-block-start: 4px; }
  .plot.mid { flex: 1; min-block-size: 96px; }
  .plot.low { flex: 1; min-block-size: 56px; }
  .big { position: absolute; z-index: 1; inset-block-start: 4px; inset-inline-start: var(--pad); font-size: var(--fs-metric); font-weight: 500; line-height: 1.1; letter-spacing: -0.03em; pointer-events: none; }
  .big.danger { color: var(--danger); }
  .metric { font-size: var(--fs-metric-s); font-weight: 500; letter-spacing: -0.02em; line-height: 1.2; }
  .metric-s { font-size: var(--fs-metric-s); font-weight: 500; line-height: 1.2; letter-spacing: -0.02em; }
  .of { font-size: var(--fs-body); font-weight: 400; }
  .cores-title { margin-block-end: 8px; }

  .stats { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
  dd { margin: 0; font-size: var(--fs-body); }
  .load-title { margin-block-start: 12px; }
  .load { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
  .load div { display: flex; flex-direction: column-reverse; padding: 8px 10px; background: var(--surface-raised); border-radius: var(--radius-s); }

  .disk-list { display: grid; gap: 14px; }
  .disk-row { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; margin-block-end: 6px; }
  .mount { font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  @container dash (max-width: 520px) { .big { font-size: 32px; } }
</style>
