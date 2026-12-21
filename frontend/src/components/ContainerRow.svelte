<script lang="ts">
  import { bytes, level, percent } from '../lib/format'
  import { parsePublishedPort, primaryAction } from '../lib/dockerutil'
  import { t, type Key } from '../lib/i18n'
  import { isPinned, togglePin } from '../lib/pins.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { Container, ContainerAction, ContainerStat } from '../lib/types'
  import Icon from './Icon.svelte'

  interface Props {
    c: Container
    stat?: ContainerStat
    busy?: ContainerAction
    onaction: (c: Container, a: ContainerAction) => void
    onlogs: (c: Container) => void
    oninspect: (c: Container) => void
    onterminal: (c: Container) => void
    oncopy: (c: Container) => void
  }
  let { c, stat, busy, onaction, onlogs, oninspect, onterminal, oncopy }: Props = $props()

  const running = $derived(c.state === 'running')
  const paused = $derived(c.state === 'paused')
  const pinned = $derived(isPinned('containers', c.name))
  const main = $derived(primaryAction(c.state))
  const mainIcon = $derived(main === 'stop' ? 'stop' : 'play')
  const stateLabel = $derived(t(`state.${c.state}` as Key) ?? c.state)
  const portItems = $derived(c.ports.slice(0, 2).map((raw) => ({ raw, parsed: parsePublishedPort(raw) })))
  const morePorts = $derived(Math.max(0, c.ports.length - 2))
  const aria = (a: Key) => t('act.aria', t(a), c.name)
  const moreId = $props.id()
  let moreOpen = $state(false)
  let moreButton: HTMLButtonElement

  function closeMore() {
    moreOpen = false
    moreButton.focus()
  }

  function runSecondary(action: () => void) {
    closeMore()
    action()
  }

  function closeOnEscape(e: KeyboardEvent) {
    if (e.key === 'Escape' && moreOpen) {
      e.stopPropagation()
      closeMore()
    }
  }

  async function openPort(url: string) {
    try {
      await backend.openUrl(url)
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }

  async function copyAddr(address: string) {
    try {
      await backend.copyText(address)
      toast(t('port.copied', address), 2000, 'info')
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }
</script>

<li class="row" class:off={!running && !paused} class:pinned aria-busy={busy ? 'true' : undefined}>
  <div class="id">
    <span class="dot {c.state}" role="img" aria-label={stateLabel} title={stateLabel}></span>
    <div class="names">
      <div class="name-line">
        <button class="name" type="button" aria-haspopup="dialog" aria-label={t('diagnosis.title', c.name)} title={t('docker.diagnose')} onclick={() => oninspect(c)}>
          <span>{c.name}</span><Icon name="diagnose" size={15} />
        </button>
        {#if c.project}<span class="chip" title="Docker Compose">{c.project}</span>{/if}
      </div>
      <p class="sub caption"><span class="num img" title={c.image}>{c.image}</span><span aria-hidden="true"> · </span><span class="status">{c.status}</span></p>
    </div>
  </div>

  <div class="ports num caption" title={c.ports.join('\n')}>
    {#if portItems.length}
      {#each portItems as item (item.raw)}
        {#if running && item.parsed?.url}
          <span class="port-chip">
            <button type="button" class="port-link" title={t('port.open', item.parsed.url)} aria-label={t('port.open', item.parsed.url)} onclick={() => openPort(item.parsed!.url!)}>
              {item.parsed.hostPort}<Icon name="external" size={12} />
            </button>
            <button type="button" class="port-copy" title={t('port.copy', item.parsed.address)} aria-label={t('port.copy', item.parsed.address)} onclick={() => copyAddr(item.parsed!.address)}>
              <Icon name="copy" size={12} />
            </button>
          </span>
        {:else if item.parsed}
          <button type="button" class="port-plain" title={t('port.copy', item.parsed.address)} onclick={() => copyAddr(item.parsed!.address)}>
            {item.raw}
          </button>
        {:else}
          <span class="port-text">{item.raw}</span>
        {/if}
      {/each}
      {#if morePorts}<span class="more">+{morePorts}</span>{/if}
    {:else}
      <span class="muted">–</span>
    {/if}
  </div>

  <div class="metric cpu" aria-label={t('docker.cpu')}>
    <span class="caption metric-label" aria-hidden="true">{t('docker.cpu')}</span>
    {#if running && stat}
      <span class="num val">{stat.cpu.toFixed(1)} %</span>
      <span class="bar"><span class="fill {level(Math.min(stat.cpu, 100))}" style:inline-size="{Math.min(stat.cpu, 100)}%"></span></span>
    {:else}<span class="muted num">–</span>{/if}
  </div>

  <div class="metric ram" aria-label={t('docker.ram')}>
    <span class="caption metric-label" aria-hidden="true">{t('docker.ram')}</span>
    {#if running && stat}
      <span class="num val">{bytes(stat.memUsed)}</span>
      <span class="bar" title="{percent(stat.memPercent, 1)} de {bytes(stat.memLimit)}"><span class="fill {level(stat.memPercent)}" style:inline-size="{Math.min(stat.memPercent, 100)}%"></span></span>
    {:else}<span class="muted num">–</span>{/if}
  </div>

  <div class="actions">
    <button type="button" class="icbtn pin-btn" class:active={pinned} aria-pressed={pinned} aria-label={pinned ? t('pin.remove') : t('pin.add')} title={pinned ? t('pin.remove') : t('pin.add')} onclick={() => togglePin('containers', c.name)}>
      <Icon name="pin" size={16} />
    </button>
    <button type="button" class="btn primary-action" disabled={!!busy} aria-label={aria(`act.${main}` as Key)} onclick={() => onaction(c, main)}>
      {#if busy === main}<span class="spinner" aria-hidden="true"></span>{:else}<Icon name={mainIcon} size={16} />{/if}
      {t(`act.${main}` as Key)}
    </button>
    <button type="button" class="btn" aria-label={aria('act.logs')} onclick={() => onlogs(c)}>
      <Icon name="logs" size={16} />{t('docker.logs.short')}
    </button>
    <button bind:this={moreButton} type="button" class="btn more-button" aria-label={aria('act.more')} title={t('act.more')} aria-expanded={moreOpen} aria-controls={moreId} onclick={() => (moreOpen = !moreOpen)} onkeydown={closeOnEscape}>
      <Icon name="more" size={18} />
    </button>
  </div>
  <div class="secondary" id={moreId} hidden={!moreOpen}>
    {#if running || paused}
      <button type="button" class="btn" disabled={!!busy} onkeydown={closeOnEscape} onclick={() => runSecondary(() => onaction(c, 'restart'))}>{t('act.restart')}</button>
    {/if}
    {#if running}
      <button type="button" class="btn" disabled={!!busy} onkeydown={closeOnEscape} onclick={() => runSecondary(() => onaction(c, 'pause'))}>{t('act.pause')}</button>
      <button type="button" class="btn" onkeydown={closeOnEscape} onclick={() => runSecondary(() => onterminal(c))}>{t('act.terminal')}</button>
    {/if}
    <button type="button" class="btn" onkeydown={closeOnEscape} onclick={() => runSecondary(() => oncopy(c))}>{t('act.copyid')}</button>
    <button type="button" class="btn remove" disabled={!!busy} onkeydown={closeOnEscape} onclick={() => runSecondary(() => onaction(c, 'remove'))}>
      {#if busy === 'remove'}<span class="spinner" aria-hidden="true"></span>{:else}<Icon name="trash" size={16} />{/if}
      {t('act.remove')}
    </button>
  </div>
</li>

<style>
  .row {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px 12px; align-items: center;
    padding: 8px 12px;
    border-block-start: 1px solid var(--outline);
  }
  .row:first-child { border-block-start: 0; }
  .row.pinned { background: color-mix(in oklab, var(--accent-soft) 30%, transparent); }
  .id, .ports, .actions, .secondary { grid-column: 1 / -1; }
  .row:hover { background: color-mix(in oklab, var(--surface-raised) 55%, transparent); }
  .row[aria-busy='true'] { opacity: 0.75; }

  .id { display: flex; align-items: center; gap: 12px; min-inline-size: 0; }
  .names { min-inline-size: 0; }
  .name-line { display: flex; align-items: center; gap: 6px; min-inline-size: 0; }
  .name { display: inline-flex; align-items: center; gap: 6px; min-inline-size: 0; min-block-size: var(--hit); padding: 0 4px; margin-inline-start: -4px; background: none; border: 0; border-radius: var(--radius-s); font-weight: 650; cursor: pointer; }
  .name span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .name :global(svg) { flex: none; color: var(--control-accent); }
  .name:hover { color: var(--control-accent); }
  .off .name { color: var(--text-muted); }
  .sub { display: flex; gap: 6px; min-inline-size: 0; white-space: nowrap; }
  .img { overflow: hidden; text-overflow: ellipsis; flex: 0 1 auto; }
  .status { flex: none; }
  .chip { flex: 0 1 auto; max-inline-size: 35%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; padding: 1px 8px; font-size: var(--fs-caption); font-weight: 500; color: var(--text-muted); background: var(--surface-raised); border: 1px solid var(--outline); border-radius: 999px; }

  .dot { flex: none; inline-size: 10px; block-size: 10px; border-radius: 50%; background: var(--text-muted); }
  .dot.running { background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 22%, transparent); }
  .dot.paused { background: var(--warn); }
  .dot.exited, .dot.dead { background: var(--danger); }
  .dot.restarting { background: var(--warn); }

  .ports { display: flex; flex-wrap: wrap; align-items: center; gap: 4px; min-inline-size: 0; }
  .port-chip { display: inline-flex; align-items: center; background: var(--surface-raised); border: 1px solid var(--outline); border-radius: var(--radius-s); overflow: hidden; }
  .port-link, .port-copy, .port-plain {
    display: inline-flex; align-items: center; gap: 4px;
    min-block-size: 28px; padding: 0 6px;
    background: none; border: 0; color: var(--control-accent);
    font: inherit; cursor: pointer;
  }
  .port-copy { border-inline-start: 1px solid var(--outline); color: var(--text-muted); padding: 0 5px; }
  .port-link:hover, .port-copy:hover, .port-plain:hover { background: var(--accent-soft); color: var(--text); }
  .port-plain { border: 1px solid var(--outline); border-radius: var(--radius-s); color: var(--text-muted); }
  .port-text { color: var(--text-muted); }
  .more { color: var(--control-accent); }

  .metric { display: grid; gap: 4px; min-inline-size: 0; }
  .val { font-size: var(--fs-body); }
  .bar { block-size: 4px; border-radius: 2px; background: var(--surface-raised); overflow: hidden; }
  .fill { display: block; block-size: 100%; border-radius: 2px; }
  .cpu .fill.ok { background: var(--series-cpu); }
  .ram .fill.ok { background: var(--series-mem); }
  .fill.warn { background: var(--warn); }
  .fill.danger { background: var(--danger); }

  .actions { display: flex; flex-wrap: wrap; gap: 4px; align-items: center; }
  .actions .btn { padding-inline: 8px; white-space: nowrap; }
  .actions .primary-action { background: var(--accent-soft); }
  .actions .more-button { inline-size: var(--hit); }
  .pin-btn { color: var(--text-muted); }
  .pin-btn.active { color: var(--control-accent); border-color: color-mix(in oklab, var(--control-accent) 45%, var(--outline)); background: var(--accent-soft); }
  .secondary:not([hidden]) { display: flex; flex-wrap: wrap; gap: 6px; padding-block-start: 8px; border-block-start: 1px solid var(--outline); }
  .secondary .remove { margin-inline-start: auto; color: var(--danger); border-color: color-mix(in oklab, var(--danger) 45%, var(--outline)); }

  @container docker (min-width: 760px) {
    .row { grid-template-columns: var(--container-cols); }
    .id, .ports, .actions { grid-column: auto; }
    .metric-label { display: none; }
    .actions { justify-content: flex-end; }
  }
</style>
