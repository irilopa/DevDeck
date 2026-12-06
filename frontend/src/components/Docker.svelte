<script lang="ts">
  import { onMount } from 'svelte'
  import { docker, type SubTab } from '../lib/docker.svelte'
  import { t, type Key } from '../lib/i18n'
  import { backend } from '../lib/session'
  import type { ComposeProject, Container } from '../lib/types'
  import ComposePane from './ComposePane.svelte'
  import ContainersPane from './ContainersPane.svelte'
  import DockerUnavailable from './DockerUnavailable.svelte'
  import ImagesPane from './ImagesPane.svelte'
  import LogsView from './LogsView.svelte'
  import NetworksPane from './NetworksPane.svelte'
  import VolumesPane from './VolumesPane.svelte'

  interface LogTarget { title: string; subtitle: string; name: string; open: (tail: number) => Promise<string> }

  let logs = $state<LogTarget | null>(null)
  let panel = $state<HTMLElement>()

  const ok = $derived(docker.status?.code === 'ok')
  const running = $derived(docker.containers?.filter((c) => c.state === 'running').length ?? 0)

  const subs: { id: SubTab; label: Key }[] = [
    { id: 'containers', label: 'sub.containers' },
    { id: 'images', label: 'sub.images' },
    { id: 'volumes', label: 'sub.volumes' },
    { id: 'networks', label: 'sub.networks' },
    { id: 'compose', label: 'sub.compose' },
  ]

  function containerLogs(c: Container) {
    logs = { title: t('logs.title', c.name), subtitle: `${c.image} · ${c.shortId}`, name: c.name, open: (tail) => backend.startLogs(c.id, tail) }
  }
  function projectLogs(p: ComposeProject) {
    logs = { title: t('logs.title', p.name), subtitle: t('cmp.logs.title', p.services.join(' · ')), name: p.name, open: (tail) => backend.startComposeLogs(p.name, tail) }
  }

  // Patrón de pestañas WAI-ARIA: flechas mueven el foco y la selección.
  function onkeydown(e: KeyboardEvent) {
    const i = subs.findIndex((s) => s.id === docker.sub)
    let n = -1
    if (e.key === 'ArrowRight') n = (i + 1) % subs.length
    else if (e.key === 'ArrowLeft') n = (i - 1 + subs.length) % subs.length
    else if (e.key === 'Home') n = 0
    else if (e.key === 'End') n = subs.length - 1
    if (n < 0) return
    e.preventDefault()
    docker.sub = subs[n].id
    queueMicrotask(() => document.getElementById('sub-' + subs[n].id)?.focus())
  }

  onMount(() => {
    const onfind = () => {
      if (logs) return // el visor de registros atiende su propia búsqueda
      const el = panel?.querySelector<HTMLInputElement>('input[type=search]')
      el?.focus()
      el?.select()
    }
    window.addEventListener('devdeck:find', onfind)
    return () => window.removeEventListener('devdeck:find', onfind)
  })
</script>

{#if logs}
  <LogsView {...logs} onclose={() => (logs = null)} />
{:else}
  <header class="head">
    <h1>{t('tab.docker')}</h1>
    <p class="caption status">
      {#if ok && docker.containers}<span class="live" aria-hidden="true"></span>{t('docker.count', running, docker.containers.length)}{/if}
    </p>
  </header>

  {#if !docker.status}
    <p class="muted loading">{t('docker.loading')}</p>
  {:else if !ok}
    <DockerUnavailable status={docker.status} />
  {:else}
    <div class="subs" role="tablist" aria-label={t('sub.label')} tabindex="-1" {onkeydown}>
      {#each subs as s (s.id)}
        <button type="button" role="tab" id="sub-{s.id}" aria-selected={docker.sub === s.id} aria-controls="subpanel" tabindex={docker.sub === s.id ? 0 : -1} onclick={() => (docker.sub = s.id)}>{t(s.label)}</button>
      {/each}
    </div>
    <div id="subpanel" role="tabpanel" aria-labelledby="sub-{docker.sub}" bind:this={panel}>
      {#if docker.sub === 'containers'}<ContainersPane onlogs={containerLogs} />
      {:else if docker.sub === 'images'}<ImagesPane />
      {:else if docker.sub === 'volumes'}<VolumesPane />
      {:else if docker.sub === 'networks'}<NetworksPane />
      {:else}<ComposePane onlogs={projectLogs} />{/if}
    </div>
  {/if}
{/if}

<style>
  .head { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; margin-block-end: 12px; }
  h1 { font-size: 20px; font-weight: 650; letter-spacing: -0.015em; }
  .status { display: flex; align-items: center; gap: 8px; }
  .live { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 25%, transparent); }
  .loading { padding: 24px 0; }

  .subs { display: flex; gap: 4px; margin-block-end: var(--gap); border-block-end: 1px solid var(--outline); overflow-x: auto; }
  .subs button {
    min-block-size: var(--hit); padding: 0 16px; background: none; border: 0; border-block-end: 2px solid transparent;
    color: var(--text-muted); font-weight: 500; cursor: pointer; white-space: nowrap;
  }
  .subs button:hover { color: var(--text); }
  .subs button[aria-selected='true'] { color: var(--text); border-block-end-color: var(--series-cpu); font-weight: 600; }
</style>
