<script lang="ts">
  import { onMount } from 'svelte'
  import { backend } from '../lib/session'
  import { bytes, clock, level, percent, uptime } from '../lib/format'
  import { t } from '../lib/i18n'
  import { goTab, openComposeLogs, openContainerLogs, openServiceLogs } from '../lib/nav.svelte'
  import { pins } from '../lib/pins.svelte'
  import { endProcessFlow } from '../lib/proc'
  import { shortName } from '../lib/svcutil'
  import type { ComposeProject, Container, Proc, ServiceUnit, Snapshot } from '../lib/types'
  import Chart from './Chart.svelte'
  import CoreBars from './CoreBars.svelte'
  import Icon from './Icon.svelte'
  import Meter from './Meter.svelte'
  import ProcessTable from './ProcessTable.svelte'

  let { snap, error = '' }: { snap: Snapshot | null; error?: string } = $props()

  const cap = $derived(snap?.historyLen ?? 120)
  const secs = $derived((snap?.intervalSec ?? 2) * cap)
  const timeLabels = $derived<[string, string]>([t('dash.window', secs / 60), t('dash.now')])
  const fmtLoad = (l: number) => l.toFixed(2)

  let procQuery = $state('')
  let procResults = $state.raw<Proc[] | null>(null)
  let procSearchEl = $state<HTMLInputElement>()
  let searchSeq = 0

  let pinContainers = $state.raw<Container[]>([])
  let pinCompose = $state.raw<ComposeProject[]>([])
  let pinServices = $state.raw<ServiceUnit[]>([])

  const hasPins = $derived(pins.containers.length + pins.compose.length + pins.services.length > 0)

  async function refreshPinnedSummary() {
    if (!hasPins) return
    if (pins.containers.length) {
      void backend.listContainers().then((cs) => (pinContainers = cs)).catch(() => {})
    }
    if (pins.compose.length) {
      void backend.listCompose().then((ps) => (pinCompose = ps)).catch(() => {})
    }
    if (pins.services.length) {
      void backend.listServices('system').then((us) => (pinServices = us)).catch(() => {})
    }
  }

  $effect(() => {
    void pins.containers.length
    void pins.compose.length
    void pins.services.length
    void refreshPinnedSummary()
  })

  $effect(() => {
    const q = procQuery.trim()
    void snap?.at
    if (!q) {
      procResults = null
      return
    }
    const mine = ++searchSeq
    void backend.searchProcesses(q).then((res) => {
      if (mine === searchSeq) procResults = res
    }).catch(() => {
      if (mine === searchSeq) procResults = []
    })
  })

  onMount(() => {
    const onfind = () => {
      procSearchEl?.focus()
      procSearchEl?.select()
    }
    window.addEventListener('devdeck:find', onfind)
    return () => window.removeEventListener('devdeck:find', onfind)
  })

  const endProcess = (p: Proc) => void endProcessFlow(p.name, p.pid)

  function openPinnedContainer(name: string) {
    const found = pinContainers.find((c) => c.name === name)
    if (found) openContainerLogs(found)
    else goTab('docker', 'containers')
  }

  function openPinnedCompose(name: string) {
    const found = pinCompose.find((p) => p.name === name)
    if (found) openComposeLogs(found)
    else goTab('docker', 'compose')
  }

  function openPinnedService(name: string) {
    const found = pinServices.find((u) => u.name === name)
    if (found) openServiceLogs('system', found)
    else goTab('services')
  }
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

{#if hasPins}
  <section class="pins-bar" aria-labelledby="h-pins">
    <h2 id="h-pins" class="caption pins-title"><Icon name="pin" size={14} />{t('pin.section')}</h2>
    <div class="pins-chips">
      {#each pins.containers as name (name)}
        {@const c = pinContainers.find((x) => x.name === name)}
        <button type="button" class="pin-chip" onclick={() => openPinnedContainer(name)} title={c ? `${c.image} · ${c.status}` : t('pin.kind.container')}>
          <span class="pdot" class:ok={c?.state === 'running'} class:bad={c && c.state !== 'running'}></span>
          <Icon name="docker" size={14} />
          <span class="pname">{name}</span>
        </button>
      {/each}
      {#each pins.compose as name (name)}
        {@const p = pinCompose.find((x) => x.name === name)}
        <button type="button" class="pin-chip" onclick={() => openPinnedCompose(name)} title={p ? `${p.running}/${p.total}` : t('pin.kind.compose')}>
          <span class="pdot" class:ok={p && p.running === p.total && p.total > 0} class:warn={p && p.running > 0 && p.running < p.total}></span>
          <Icon name="layers" size={14} />
          <span class="pname">{name}</span>
          {#if p}<span class="caption num">{p.running}/{p.total}</span>{/if}
        </button>
      {/each}
      {#each pins.services as name (name)}
        {@const u = pinServices.find((x) => x.name === name)}
        <button type="button" class="pin-chip" onclick={() => openPinnedService(name)} title={u?.description || name}>
          <span class="pdot" class:ok={u?.active === 'active'} class:bad={u?.active === 'failed'}></span>
          <Icon name="services" size={14} />
          <span class="pname">{shortName(name)}</span>
        </button>
      {/each}
    </div>
  </section>
{/if}

{#if snap}
  {@const cpuLevel = level(snap.cpuTotal)}
  {@const memLevel = level(snap.mem.usedPercent)}
  <div class="dash">
    <div class="grid">
      <section class="card cpu" aria-labelledby="h-cpu">
        <div class="card-head">
          <h2 id="h-cpu">{t('dash.cpu')}</h2>
          <span class="caption">{t('dash.cpu.sub', snap.cpuCores.length, snap.load.map(fmtLoad).join(' · '))}</span>
        </div>
        <p class="big num" class:warn={cpuLevel === 'warn'} class:danger={cpuLevel === 'danger'}>
          <span>{Math.round(snap.cpuTotal)}</span><span class="unit">%</span>
        </p>
        <div class="plot hero">
          <Chart data={snap.history.cpu} capacity={cap} color="var(--series-cpu)" axis={percent} emphasis {timeLabels} label={t('dash.chart.cpu', percent(snap.cpuTotal), secs)} />
        </div>
        <div class="pad cores">
          <p class="caption cores-title">{t('dash.cores')}</p>
          <CoreBars cores={snap.cpuCores} />
        </div>
      </section>

      <section class="card mem" aria-labelledby="h-mem">
        <div class="card-head">
          <h2 id="h-mem">{t('dash.mem')}</h2>
          <span class="caption num pct-val {memLevel}">{percent(snap.mem.usedPercent)}</span>
        </div>
        <div class="pad mem-value">
          <p class="metric num">{bytes(snap.mem.used)} <span class="muted of">/ {bytes(snap.mem.total)}</span></p>
        </div>
        <div class="plot mid">
          <Chart data={snap.history.mem} capacity={cap} color="var(--series-mem)" {timeLabels} label={t('dash.chart.mem', percent(snap.mem.usedPercent), secs)} />
        </div>
        <dl class="pad stats">
          <div><dt class="caption">{t('dash.mem.available')}</dt><dd class="num">{bytes(snap.mem.available)}</dd></div>
          <div><dt class="caption">{t('dash.mem.cached')}</dt><dd class="num">{bytes(snap.mem.cached)}</dd></div>
        </dl>
      </section>

      <div class="readouts">
        <section class="readout swap-card" aria-labelledby="h-swap">
          <div class="readout-head">
            <h2 id="h-swap">{t('dash.swap')}</h2>
            {#if snap.swap.total > 0}<span class="caption num pct-val {level(snap.swap.usedPercent)}">{percent(snap.swap.usedPercent)}</span>{/if}
          </div>
          <div class="readout-body swap-body">
            {#if snap.swap.total === 0}
              <p class="muted">{t('dash.swap.none')}</p>
            {:else}
              <p class="readout-value num">{bytes(snap.swap.used)} <span class="muted of">/ {bytes(snap.swap.total)}</span></p>
              <Meter value={snap.swap.usedPercent} label={t('dash.swap')} />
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
              {@const dl = level(d.usedPercent)}
              <li>
                <div class="disk-row">
                  <span class="num mount" title={d.device}>{d.mount}</span>
                  <span class="caption num disk-pct {dl}">{percent(d.usedPercent)}</span>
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

      <section class="procs-section" aria-labelledby="h-procs-sec">
        <div class="procs-section-head">
          <h2 id="h-procs-sec">{t('dash.procs')}</h2>
          <label class="field proc-field">
            <Icon name="search" size={16} />
            <input type="search" bind:this={procSearchEl} bind:value={procQuery} placeholder={t('dash.proc.search.ph')} aria-label={t('dash.proc.search')} />
            {#if procResults}
              <span class="caption num">{procResults.length}</span>
            {/if}
          </label>
        </div>

        <div class="procs-grid">
          {#if procQuery.trim() && procResults}
            <section class="procs proc-matches" aria-labelledby="h-psearch">
              <div class="process-head">
                <h3 id="h-psearch">{procResults.length === 1 ? t('dash.proc.result.one') : t('dash.proc.results', procResults.length)}</h3>
              </div>
              {#if procResults.length}
                <div class="process-table"><ProcessTable caption={t('dash.proc.search')} rows={procResults} metric="both" onend={endProcess} /></div>
              {:else}
                <p class="muted no-proc">{t('dash.proc.nomatch', procQuery.trim())}</p>
              {/if}
            </section>
          {:else}
            <section class="procs" aria-labelledby="h-pc">
              <div class="process-head"><h3 id="h-pc">{t('dash.top.cpu')}</h3></div>
              <div class="process-table"><ProcessTable caption={t('dash.top.cpu')} rows={snap.topCpu} metric="cpu" onend={endProcess} /></div>
            </section>
            <section class="procs" aria-labelledby="h-pm">
              <div class="process-head"><h3 id="h-pm">{t('dash.top.mem')}</h3></div>
              <div class="process-table"><ProcessTable caption={t('dash.top.mem')} rows={snap.topMem} metric="ram" onend={endProcess} /></div>
            </section>
          {/if}
        </div>
      </section>
    </div>
  </div>
{/if}

<style>
  .status { display: flex; align-items: center; gap: 8px; overflow-wrap: anywhere; }
  .status.warn { color: var(--warn); }
  .status.fail { color: var(--danger); }
  .live { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 25%, transparent); }

  .pins-bar {
    display: grid; gap: 8px;
    margin-block-end: var(--gap);
    padding: 10px 14px;
    background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius);
    box-shadow: var(--shadow-card);
  }
  .pins-title { display: inline-flex; align-items: center; gap: 6px; font-weight: 600; }
  .pins-chips { display: flex; flex-wrap: wrap; gap: 8px; }
  .pin-chip {
    display: inline-flex; align-items: center; gap: 6px;
    min-block-size: 36px; padding: 0 10px;
    background: var(--surface-raised); color: var(--text);
    border: 1px solid var(--outline); border-radius: var(--radius-s);
    font: inherit; font-size: var(--fs-caption); cursor: pointer;
    transition: border-color 120ms var(--ease), background 120ms var(--ease);
  }
  .pin-chip:hover { border-color: var(--control-accent); background: var(--accent-soft); }
  .pname { font-weight: 600; }
  .pdot { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--text-muted); }
  .pdot.ok { background: var(--ok); }
  .pdot.warn { background: var(--warn); }
  .pdot.bad { background: var(--danger); }

  .dash { container-type: inline-size; container-name: dash; }
  .grid { display: grid; gap: var(--gap); grid-template-columns: minmax(0, 1fr); }
  .procs-section { grid-column: 1 / -1; display: grid; gap: 12px; margin-block-start: 4px; }
  .procs-section-head {
    display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between;
    gap: 10px 16px;
  }
  .procs-section-head h2 { font-size: var(--fs-title); font-weight: 650; }
  .proc-field { inline-size: 100%; max-inline-size: 380px; }
  .procs-grid { display: grid; gap: var(--gap); grid-template-columns: minmax(0, 1fr); }
  @container dash (min-width: 580px) {
    .grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .cpu, .mem, .readouts { grid-column: 1 / -1; }
  }
  @container dash (min-width: 760px) {
    .grid { grid-template-columns: repeat(6, minmax(0, 1fr)); }
    .cpu { grid-column: span 4; }
    .mem { grid-column: span 2; }
    .procs-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .proc-matches { grid-column: 1 / -1; }
  }
  @media (max-width: 580px) {
    .proc-field { max-inline-size: none; }
  }

  .card {
    display: flex; flex-direction: column;
    background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius);
    box-shadow: var(--shadow-card);
    overflow: clip; min-inline-size: 0;
  }
  .cpu { border-color: color-mix(in oklab, var(--series-cpu) 38%, var(--outline)); }
  .card-head { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: 4px 12px; padding: 15px var(--pad) 0; }
  h2 { font-size: 0.9rem; font-weight: 650; }
  .pad { padding: 12px var(--pad) var(--pad); }

  .pct-val.warn, .disk-pct.warn { color: var(--warn); font-weight: 650; }
  .pct-val.danger, .disk-pct.danger { color: var(--danger); font-weight: 650; }

  .procs {
    min-inline-size: 0;
    background: var(--surface);
    border: 1px solid var(--outline);
    border-radius: var(--radius);
    box-shadow: var(--shadow-card);
    overflow: clip;
  }
  .process-head {
    display: flex; align-items: center; justify-content: space-between;
    padding: 12px 16px;
    border-block-end: 1px solid var(--outline);
  }
  .process-head h3 { font-size: 0.9rem; font-weight: 650; }
  .process-table { min-inline-size: 0; overflow-x: auto; }
  .no-proc { padding: 20px 16px; }

  .readouts {
    display: grid;
    background: var(--surface);
    border: 1px solid var(--outline);
    border-radius: var(--radius);
    box-shadow: var(--shadow-card);
    overflow: clip;
  }
  .readout { min-inline-size: 0; padding: 14px 16px; display: flex; flex-direction: column; gap: 6px; }
  .readout + .readout { border-block-start: 1px solid var(--outline); }
  .readout-head { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
  .readout-body { display: grid; gap: 4px; }
  .swap-card { justify-content: space-between; gap: 10px; }
  .swap-body { gap: 8px; }
  @container dash (min-width: 640px) {
    .readouts { grid-template-columns: minmax(0, 0.95fr) minmax(0, 1fr) minmax(0, 1.3fr); }
    .readout + .readout { border-block-start: 0; border-inline-start: 1px solid var(--outline); }
  }

  .plot { position: relative; }
  .plot.hero { block-size: clamp(112px, 17dvh, 162px); margin-inline: var(--pad); margin-block-end: 12px; }
  .plot.mid { flex: 1; min-block-size: 124px; margin-inline: var(--pad); margin-block-end: 12px; }
  .plot.low { block-size: 40px; margin-block-start: auto; }
  .big {
    display: inline-flex; align-items: baseline; gap: 4px;
    margin: 8px var(--pad) 6px;
    color: var(--series-cpu);
    font-size: clamp(2.35rem, 1.65rem + 2.2vw, 3.25rem);
    font-weight: 550; line-height: 1.06; letter-spacing: -0.04em;
  }
  .big .unit { font-size: 0.58em; font-weight: 500; opacity: 0.85; }
  .big.warn { color: var(--warn); }
  .big.danger { color: var(--danger); }
  .metric { font-size: var(--fs-metric-s); font-weight: 500; letter-spacing: -0.02em; line-height: 1.2; }
  .readout-value { font-size: var(--fs-title); font-weight: 600; }
  .of { font-size: var(--fs-body); font-weight: 400; }
  .mem-value { padding-block-start: 14px; }
  .cores { background: color-mix(in oklab, var(--surface-raised) 55%, var(--surface)); border-block-start: 1px solid var(--outline); }
  .cores-title { margin-block-end: 8px; }

  .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(88px, 100%), 1fr)); gap: 12px; border-block-start: 1px solid var(--outline); }
  dd { margin: 0; font-size: var(--fs-body); }
  .load-title { margin-block-start: 4px; }
  .load { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
  .load div { display: flex; flex-direction: column-reverse; }

  .disk-list { display: grid; gap: 8px; }
  .disk-row { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; margin-block-end: 2px; }
  .disk-space { margin-block-start: 2px; overflow-wrap: anywhere; }
  .mount { font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  @media (max-width: 560px) {
    .refresh { inline-size: var(--hit); padding: 0; }
    .refresh span { display: none; }
  }
</style>
