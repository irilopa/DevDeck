<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type Key } from '../lib/i18n'
  import { net, type NetSub } from '../lib/net.svelte'
  import { clock } from '../lib/format'
  import ConnsPane from './ConnsPane.svelte'
  import PortsPane from './PortsPane.svelte'
  import ToolsPane from './ToolsPane.svelte'
  import TrafficPane from './TrafficPane.svelte'

  let panel = $state<HTMLElement>()
  const subs: { id: NetSub; label: Key }[] = [
    { id: 'traffic', label: 'net.sub.traffic' },
    { id: 'ports', label: 'net.sub.ports' },
    { id: 'conns', label: 'net.sub.conns' },
    { id: 'tools', label: 'net.sub.tools' },
  ]

  // Patrón de pestañas WAI-ARIA: flechas mueven el foco y la selección.
  function onkeydown(e: KeyboardEvent) {
    const i = subs.findIndex((s) => s.id === net.sub)
    let n = -1
    if (e.key === 'ArrowRight') n = (i + 1) % subs.length
    else if (e.key === 'ArrowLeft') n = (i - 1 + subs.length) % subs.length
    else if (e.key === 'Home') n = 0
    else if (e.key === 'End') n = subs.length - 1
    if (n < 0) return
    e.preventDefault()
    net.sub = subs[n].id
    queueMicrotask(() => document.getElementById('nsub-' + subs[n].id)?.focus())
  }

  onMount(() => {
    const onfind = () => {
      const el = panel?.querySelector<HTMLInputElement>('input[type=search]')
      el?.focus()
      el?.select()
    }
    window.addEventListener('devdeck:find', onfind)
    return () => window.removeEventListener('devdeck:find', onfind)
  })
</script>

<header class="head">
  <h1>{t('tab.network')}</h1>
  <p class="caption status" class:warn={net.snap?.warning} class:fail={net.error && !net.snap}>
    {#if !net.snap && net.error}{t('net.failed', net.error)}
    {:else if net.snap?.warning}{net.snap.warning}
    {:else if net.snap}<span class="live" aria-hidden="true"></span>{t('net.updated', clock(net.snap.at), net.snap.intervalSec)}{#if net.snap.localIps.length} · {t('net.local', net.snap.localIps[0])}{/if}{/if}
  </p>
</header>

<div class="subs" role="tablist" aria-label={t('net.sub.label')} tabindex="-1" {onkeydown}>
  {#each subs as s (s.id)}
    <button type="button" role="tab" id="nsub-{s.id}" aria-selected={net.sub === s.id} aria-controls="npanel" tabindex={net.sub === s.id ? 0 : -1} onclick={() => (net.sub = s.id)}>{t(s.label)}</button>
  {/each}
</div>
<div id="npanel" role="tabpanel" aria-labelledby="nsub-{net.sub}" bind:this={panel}>
  {#if net.sub === 'traffic'}<TrafficPane />
  {:else if net.sub === 'ports'}<PortsPane />
  {:else if net.sub === 'conns'}<ConnsPane />
  {:else}<ToolsPane />{/if}
</div>

<style>
  .head { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; margin-block-end: 12px; }
  h1 { font-size: 20px; font-weight: 650; letter-spacing: -0.015em; }
  .status { display: flex; align-items: center; gap: 8px; }
  .status.warn { color: var(--warn); } .status.fail { color: var(--danger); }
  .live { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 25%, transparent); }
  .subs { display: flex; gap: 4px; margin-block-end: var(--gap); border-block-end: 1px solid var(--outline); overflow-x: auto; }
  .subs button { min-block-size: var(--hit); padding: 0 16px; background: none; border: 0; border-block-end: 2px solid transparent; color: var(--text-muted); font-weight: 500; cursor: pointer; white-space: nowrap; }
  .subs button:hover { color: var(--text); }
  .subs button[aria-selected='true'] { color: var(--text); border-block-end-color: var(--series-cpu); font-weight: 600; }
</style>
