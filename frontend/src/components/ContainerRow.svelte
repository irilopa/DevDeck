<script lang="ts">
  import { bytes, level, percent } from '../lib/format'
  import { primaryAction } from '../lib/dockerutil'
  import { t, type Key } from '../lib/i18n'
  import type { Container, ContainerAction, ContainerStat } from '../lib/types'
  import Icon from './Icon.svelte'

  interface Props {
    c: Container
    stat?: ContainerStat
    busy?: ContainerAction
    onaction: (c: Container, a: ContainerAction) => void
    onlogs: (c: Container) => void
    onterminal: (c: Container) => void
    oncopy: (c: Container) => void
  }
  let { c, stat, busy, onaction, onlogs, onterminal, oncopy }: Props = $props()

  const running = $derived(c.state === 'running')
  const paused = $derived(c.state === 'paused')
  const main = $derived(primaryAction(c.state))
  const mainIcon = $derived(main === 'stop' ? 'stop' : 'play')
  const stateLabel = $derived(t(`state.${c.state}` as Key) === `state.${c.state}` ? c.state : t(`state.${c.state}` as Key))
  const ports = $derived(c.ports.slice(0, 2).join(' · '))
  const morePorts = $derived(Math.max(0, c.ports.length - 2))
  const aria = (a: Key) => t('act.aria', t(a), c.name)
</script>

<li class="row" class:off={!running && !paused} aria-busy={busy ? 'true' : undefined}>
  <div class="id">
    <span class="dot {c.state}" role="img" aria-label={stateLabel} title={stateLabel}></span>
    <div class="names">
      <p class="name">
        {c.name}
        {#if c.project}<span class="chip" title="Docker Compose">{c.project}</span>{/if}
      </p>
      <p class="sub caption"><span class="num img" title={c.image}>{c.image}</span><span aria-hidden="true"> · </span><span class="status">{c.status}</span></p>
    </div>
  </div>

  <p class="ports num caption" title={c.ports.join('\n')}>
    {#if c.ports.length}{ports}{#if morePorts} <span class="more">+{morePorts}</span>{/if}{:else}<span class="muted">–</span>{/if}
  </p>

  <div class="metric" aria-label={t('docker.cpu')}>
    {#if running && stat}
      <span class="num val">{stat.cpu.toFixed(1)} %</span>
      <span class="bar"><span class="fill {level(Math.min(stat.cpu, 100))}" style:inline-size="{Math.min(stat.cpu, 100)}%"></span></span>
    {:else}<span class="muted num">–</span>{/if}
  </div>

  <div class="metric" aria-label={t('docker.ram')}>
    {#if running && stat}
      <span class="num val">{bytes(stat.memUsed)}</span>
      <span class="bar" title="{percent(stat.memPercent, 1)} de {bytes(stat.memLimit)}"><span class="fill {level(stat.memPercent)}" style:inline-size="{Math.min(stat.memPercent, 100)}%"></span></span>
    {:else}<span class="muted num">–</span>{/if}
  </div>

  <div class="actions">
    <button type="button" class="ic" disabled={!!busy} aria-label={aria(`act.${main}` as Key)} title={t(`act.${main}` as Key)} onclick={() => onaction(c, main)}>
      {#if busy === main}<span class="spin" aria-hidden="true"></span>{:else}<Icon name={mainIcon} size={18} />{/if}
    </button>
    {#if running || paused}
      <button type="button" class="ic" disabled={!!busy} aria-label={aria('act.restart')} title={t('act.restart')} onclick={() => onaction(c, 'restart')}>
        {#if busy === 'restart'}<span class="spin" aria-hidden="true"></span>{:else}<Icon name="restart" size={18} />{/if}
      </button>
    {/if}
    {#if running}
      <button type="button" class="ic" disabled={!!busy} aria-label={aria('act.pause')} title={t('act.pause')} onclick={() => onaction(c, 'pause')}>
        {#if busy === 'pause'}<span class="spin" aria-hidden="true"></span>{:else}<Icon name="pause" size={18} />{/if}
      </button>
      <button type="button" class="ic" aria-label={aria('act.terminal')} title={t('act.terminal')} onclick={() => onterminal(c)}><Icon name="terminal" size={18} /></button>
    {/if}
    <button type="button" class="ic" aria-label={aria('act.logs')} title={t('act.logs')} onclick={() => onlogs(c)}><Icon name="logs" size={18} /></button>
    <button type="button" class="ic" aria-label={aria('act.copyid')} title={t('act.copyid')} onclick={() => oncopy(c)}><Icon name="copy" size={18} /></button>
    <button type="button" class="ic danger" disabled={!!busy} aria-label={aria('act.remove')} title={t('act.remove')} onclick={() => onaction(c, 'remove')}>
      {#if busy === 'remove'}<span class="spin" aria-hidden="true"></span>{:else}<Icon name="trash" size={18} />{/if}
    </button>
  </div>
</li>

<style>
  .row {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 8px 16px; align-items: center;
    padding: 6px 12px 6px 16px;
    border-block-start: 1px solid var(--outline);
  }
  .row:first-child { border-block-start: 0; }
  .row:hover { background: color-mix(in oklab, var(--surface-raised) 55%, transparent); }
  .row[aria-busy='true'] { opacity: 0.75; }

  .id { display: flex; align-items: center; gap: 12px; min-inline-size: 0; }
  .names { min-inline-size: 0; }
  .name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .off .name { color: var(--text-muted); }
  .sub { display: flex; gap: 6px; min-inline-size: 0; white-space: nowrap; }
  .img { overflow: hidden; text-overflow: ellipsis; flex: 0 1 auto; }
  .status { flex: none; }
  .chip { margin-inline-start: 8px; padding: 1px 8px; font-size: var(--fs-caption); font-weight: 500; color: var(--text-muted); background: var(--surface-raised); border: 1px solid var(--outline); border-radius: 999px; vertical-align: 1px; }

  .dot { flex: none; inline-size: 10px; block-size: 10px; border-radius: 50%; background: var(--text-muted); }
  .dot.running { background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 22%, transparent); }
  .dot.paused { background: var(--warn); }
  .dot.exited, .dot.dead { background: var(--danger); }
  .dot.restarting { background: var(--warn); }

  .ports { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .more { color: var(--series-cpu); }
  .metric { display: grid; gap: 4px; min-inline-size: 0; }
  .val { font-size: var(--fs-body); }
  .bar { block-size: 4px; border-radius: 2px; background: var(--surface-raised); overflow: hidden; }
  .fill { display: block; block-size: 100%; border-radius: 2px; }
  .fill.ok { background: var(--series-cpu); }
  .fill.warn { background: var(--warn); }
  .fill.danger { background: var(--danger); }

  .actions { display: flex; flex-wrap: wrap; justify-content: flex-end; }
  .ic {
    display: inline-grid; place-items: center;
    inline-size: var(--hit); block-size: var(--hit);
    background: none; border: 0; border-radius: var(--radius-s);
    color: var(--text-muted); cursor: pointer;
    transition: background 120ms var(--ease), color 120ms var(--ease);
  }
  .ic:hover:not(:disabled) { background: var(--surface-raised); color: var(--text); }
  .ic.danger:hover:not(:disabled) { background: color-mix(in oklab, var(--danger) 16%, transparent); color: var(--danger); }
  .ic:disabled { cursor: default; opacity: 0.55; }
  .spin { inline-size: 16px; block-size: 16px; border: 2px solid var(--outline-strong); border-top-color: var(--series-cpu); border-radius: 50%; animation: spin 700ms linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }

  /* Con espacio: nombre | puertos | CPU | RAM | acciones en una sola línea. */
  @container docker (min-width: 940px) {
    .row { grid-template-columns: minmax(0, 2.4fr) minmax(0, 1.3fr) 84px 108px 264px; }
    .actions { flex-wrap: nowrap; }
  }
  @container docker (min-width: 640px) and (max-width: 939px) {
    .row { grid-template-columns: minmax(0, 1fr) 84px 108px; }
    .ports { grid-column: 1; grid-row: 2; }
    .actions { grid-column: 1 / -1; justify-content: flex-start; }
  }
  @container docker (max-width: 639px) {
    .metric { grid-template-columns: auto 1fr; align-items: center; gap: 12px; }
    .actions { justify-content: flex-start; }
  }
</style>
