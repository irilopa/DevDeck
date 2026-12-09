<script lang="ts">
  import { backend } from '../lib/session'
  import { bytes, clock, level, percent, uptime } from '../lib/format'
  import { t } from '../lib/i18n'
  import { endProcessFlow } from '../lib/proc'
  import type { Proc, Snapshot } from '../lib/types'
  import Chart from './Chart.svelte'
  import CoreBars from './CoreBars.svelte'
  import Icon from './Icon.svelte'
  import Meter from './Meter.svelte'
  import ProcessTable from './ProcessTable.svelte'

  let { snap, error = '' }: { snap: Snapshot | null; error?: string } = $props()

  const cap = $derived(snap?.historyLen ?? 120)
  const secs = $derived((snap?.intervalSec ?? 2) * cap)
  const fmtLoad = (l: number) => l.toFixed(2)

  const endProcess = (p: Proc) => void endProcessFlow(p.name, p.pid)
</script>

<header class="page-heading">
  <div>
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
  </div>
  <button type="button" class="btn refresh" aria-label={t('dash.refresh')} onclick={() => backend.refresh()} title={`${t('dash.refresh')} (F5)`}>
    <Icon name="restart" size={16} /><span>{t('dash.refresh')}</span>
  </button>
</header>

{#if snap}
  <div class="dash">
    <div class="grid">
      <section class="card cpu" aria-labelledby="h-cpu">
        <div class="card-head">
          <h2 id="h-cpu">{t('dash.cpu')}</h2>
          <span class="caption">{t('dash.cpu.sub', snap.cpuCores.length, snap.load.map(fmtLoad).join(' · '))}</span>
        </div>
        <p class="big num" class:danger={level(snap.cpuTotal) === 'danger'}>{percent(snap.cpuTotal)}</p>
        <div class="plot hero">
          <Chart data={snap.history.cpu} capacity={cap} color="var(--series-cpu)" axis={percent} emphasis label={t('dash.chart.cpu', percent(snap.cpuTotal), secs)} />
        </div>
        <div class="chart-time num caption" aria-hidden="true">
          <span>{t('dash.window', secs / 60)}</span><span>{t('dash.now')}</span>
        </div>
        <div class="pad cores">
          <p class="caption cores-title">{t('dash.cores')}</p>
          <CoreBars cores={snap.cpuCores} />
        </div>
      </section>

      <section class="card mem" aria-labelledby="h-mem">
        <div class="card-head">
          <h2 id="h-mem">{t('dash.mem')}</h2>
          <span class="caption num">{percent(snap.mem.usedPercent)}</span>
        </div>
        <div class="pad mem-value">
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

      <div class="readouts">
        <section class="readout" aria-labelledby="h-swap">
          <div class="readout-head">
            <h2 id="h-swap">{t('dash.swap')}</h2>
            {#if snap.swap.total > 0}<span class="caption num">{percent(snap.swap.usedPercent)}</span>{/if}
          </div>
          <div class="readout-body">
            {#if snap.swap.total === 0}
              <p class="muted">{t('dash.swap.none')}</p>
            {:else}
              <p class="readout-value num">{bytes(snap.swap.used)} <span class="muted of">/ {bytes(snap.swap.total)}</span></p>
            {/if}
          </div>
          {#if snap.swap.total > 0}
            <div class="plot low">
              <Chart data={snap.history.swap} capacity={cap} color="var(--series-swap)" grid={false} dot={false} label={t('dash.chart.swap', percent(snap.swap.usedPercent))} />
            </div>
          {/if}
        </section>
        <section class="readout" aria-labelledby="h-sys">
          <div class="readout-head"><h2 id="h-sys">{t('dash.system')}</h2></div>
          <div class="readout-body">
            <p class="caption">{t('dash.uptime')}</p>
            <p class="readout-value num">{uptime(snap.uptimeSec)}</p>
            <p class="caption load-title">{t('dash.load')}</p>
            <dl class="load">
              <div><dd class="num">{fmtLoad(snap.load[0])}</dd><dt class="caption">{t('dash.load.1')}</dt></div>
              <div><dd class="num">{fmtLoad(snap.load[1])}</dd><dt class="caption">{t('dash.load.5')}</dt></div>
              <div><dd class="num">{fmtLoad(snap.load[2])}</dd><dt class="caption">{t('dash.load.15')}</dt></div>
            </dl>
          </div>
        </section>
        <section class="readout" aria-labelledby="h-disks">
          <div class="readout-head"><h2 id="h-disks">{t('dash.disks')}</h2></div>
          <ul class="disk-list">
            {#each snap.disks as d (d.mount)}
              <li>
                <div class="disk-row">
                  <span class="num mount" title={d.device}>{d.mount}</span>
                  <span class="caption num">{percent(d.usedPercent)}</span>
                </div>
                <Meter value={d.usedPercent} label={d.mount} />
                <p class="disk-space caption num">{bytes(d.used)} / {bytes(d.total)}</p>
              </li>
            {:else}
              <li class="muted">{t('dash.disks.empty')}</li>
            {/each}
          </ul>
        </section>
      </div>

      <section class="procs" aria-labelledby="h-pc">
        <div class="process-head"><h2 id="h-pc">{t('dash.top.cpu')}</h2></div>
        <div class="process-table"><ProcessTable caption={t('dash.top.cpu')} rows={snap.topCpu} metric="cpu" onend={endProcess} /></div>
      </section>
      <section class="procs" aria-labelledby="h-pm">
        <div class="process-head"><h2 id="h-pm">{t('dash.top.mem')}</h2></div>
        <div class="process-table"><ProcessTable caption={t('dash.top.mem')} rows={snap.topMem} metric="ram" onend={endProcess} /></div>
      </section>
    </div>
  </div>
{/if}

<style>
  .status { display: flex; align-items: center; gap: 8px; overflow-wrap: anywhere; }
  .status.warn { color: var(--warn); }
  .status.fail { color: var(--danger); }
  .live { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 25%, transparent); }

  .dash { container-type: inline-size; container-name: dash; }
  .grid { display: grid; gap: var(--gap); grid-template-columns: minmax(0, 1fr); }
  @container dash (min-width: 580px) {
    .grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .cpu, .mem, .readouts { grid-column: 1 / -1; }
  }
  @container dash (min-width: 760px) {
    .grid { grid-template-columns: repeat(6, minmax(0, 1fr)); }
    .cpu { grid-column: span 4; }
    .mem { grid-column: span 2; }
    .procs { grid-column: span 3; }
  }

  .card { display: flex; flex-direction: column; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); overflow: clip; min-inline-size: 0; }
  .cpu { border-color: color-mix(in oklab, var(--series-cpu) 38%, var(--outline)); }
  .card-head { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: 4px 12px; padding: 15px var(--pad) 0; }
  h2 { font-size: 0.9rem; font-weight: 650; }
  .pad { padding: 12px var(--pad) var(--pad); }
  .procs { min-inline-size: 0; border-block-start: 1px solid var(--outline-strong); }
  .process-head { padding: 11px 8px 4px; }
  .process-table { min-inline-size: 0; }
  .readouts { display: grid; background: var(--surface); border-block: 1px solid var(--outline); }
  .readout { min-inline-size: 0; padding: 10px 14px; }
  .readout + .readout { border-block-start: 1px solid var(--outline); }
  .readout-head { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; margin-block-end: 4px; }
  .readout-body { display: grid; gap: 3px; }
  @container dash (min-width: 640px) {
    .readouts { grid-template-columns: minmax(0, 0.9fr) minmax(0, 1fr) minmax(0, 1.3fr); }
    .readout + .readout { border-block-start: 0; border-inline-start: 1px solid var(--outline); }
  }

  .plot { position: relative; }
  .plot.hero { block-size: clamp(90px, 15dvh, 140px); margin-inline: var(--pad); }
  .chart-time { display: flex; justify-content: space-between; margin: 5px var(--pad) 8px calc(var(--pad) + 46px); }
  .plot.mid { flex: 1; min-block-size: 104px; margin-inline: var(--pad); }
  .plot.low { block-size: 35px; margin-block-start: 3px; }
  .big { margin: 8px var(--pad) 4px; color: var(--series-cpu); font-size: clamp(2.35rem, 1.65rem + 2.2vw, 3.4rem); font-weight: 550; line-height: 1.06; letter-spacing: -0.065em; }
  .big.danger { color: var(--danger); }
  .metric { font-size: var(--fs-metric-s); font-weight: 500; letter-spacing: -0.02em; line-height: 1.2; }
  .readout-value { font-size: var(--fs-title); font-weight: 600; }
  .of { font-size: var(--fs-body); font-weight: 400; }
  .mem-value { padding-block-start: 14px; }
  .cores { background: color-mix(in oklab, var(--surface-raised) 55%, var(--surface)); border-block-start: 1px solid var(--outline); }
  .cores-title { margin-block-end: 8px; }

  .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(88px, 100%), 1fr)); gap: 12px; border-block-start: 1px solid var(--outline); }
  dd { margin: 0; font-size: var(--fs-body); }
  .load-title { margin-block-start: 3px; }
  .load { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
  .load div { display: flex; flex-direction: column-reverse; }

  .disk-list { display: grid; gap: 6px; }
  .disk-row { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; margin-block-end: 2px; }
  .disk-space { margin-block-start: 2px; overflow-wrap: anywhere; }
  .mount { font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  @media (max-width: 560px) {
    .refresh { inline-size: var(--hit); padding: 0; }
    .refresh span { display: none; }
  }
</style>
