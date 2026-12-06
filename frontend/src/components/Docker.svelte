<script lang="ts">
  import { onMount } from 'svelte'
  import { confirmDialog } from '../lib/confirm.svelte'
  import { docker } from '../lib/docker.svelte'
  import { filterContainers, sortContainers, type StateFilter } from '../lib/dockerutil'
  import { t, type Key } from '../lib/i18n'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { Container, ContainerAction } from '../lib/types'
  import ContainerRow from './ContainerRow.svelte'
  import DockerUnavailable from './DockerUnavailable.svelte'
  import Icon from './Icon.svelte'
  import LogsView from './LogsView.svelte'

  let query = $state('')
  let filter = $state<StateFilter>('all')
  let busy = $state<Record<string, ContainerAction>>({})
  let logsFor = $state<Container | null>(null)
  let searchEl = $state<HTMLInputElement>()

  const ok = $derived(docker.status?.code === 'ok')
  const sorted = $derived(docker.containers ? sortContainers(docker.containers) : null)
  const visible = $derived(sorted ? filterContainers(sorted, query, filter) : [])
  const runningCount = $derived(sorted?.filter((c) => c.state === 'running').length ?? 0)

  onMount(() => {
    const onfind = () => {
      searchEl?.focus()
      searchEl?.select()
    }
    window.addEventListener('devdeck:find', onfind)
    return () => window.removeEventListener('devdeck:find', onfind)
  })

  async function act(c: Container, a: ContainerAction) {
    if (a === 'remove') {
      const sure = await confirmDialog({
        title: t('act.remove.title'),
        message: t('act.remove.msg', c.name, c.image, c.shortId) + (c.state === 'running' ? ' ' + t('act.remove.running') : ''),
        confirmLabel: t('act.remove'),
        danger: true,
      })
      if (!sure) return
    }
    busy[c.id] = a
    try {
      // Eliminar un contenedor en marcha exige pararlo antes: el daemon no lo hace sin «force».
      if (a === 'remove' && c.state === 'running') await backend.containerAction(c.id, 'stop')
      await backend.containerAction(c.id, a)
    } catch (e) {
      toast(t('act.failed', t(`act.${a}` as Key), c.name, String(e instanceof Error ? e.message : e)))
    } finally {
      delete busy[c.id]
    }
  }

  async function terminal(c: Container) {
    try {
      await backend.openTerminal(c.id)
    } catch (e) {
      toast(t('toast.term.error', String(e instanceof Error ? e.message : e)))
    }
  }
  async function copyId(c: Container) {
    try {
      await backend.copyText(c.id)
      toast(t('toast.copied.id', c.shortId), 2500, 'info')
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }

  const filters: { id: StateFilter; label: Key }[] = [
    { id: 'all', label: 'docker.filter.all' },
    { id: 'running', label: 'docker.filter.running' },
    { id: 'stopped', label: 'docker.filter.stopped' },
  ]
</script>

{#if logsFor}
  <LogsView container={logsFor} onclose={() => (logsFor = null)} />
{:else}
  <header class="head">
    <h1>{t('tab.docker')}</h1>
    <p class="caption status">
      {#if ok && sorted}<span class="live" aria-hidden="true"></span>{t('docker.count', runningCount, sorted.length)}{/if}
    </p>
  </header>

  {#if !docker.status}
    <p class="muted loading">{t('docker.loading')}</p>
  {:else if !ok}
    <DockerUnavailable status={docker.status} />
  {:else}
    <div class="tools">
      <label class="field grow">
        <Icon name="search" size={16} />
        <input type="search" bind:this={searchEl} bind:value={query} placeholder={t('docker.search.ph')} aria-label={t('docker.search')} />
      </label>
      <fieldset class="seg">
        <legend class="sr-only">{t('docker.filter')}</legend>
        {#each filters as f (f.id)}
          <label class:on={filter === f.id}>
            <input type="radio" name="dk-filter" value={f.id} bind:group={filter} />
            <span>{t(f.label)}</span>
          </label>
        {/each}
      </fieldset>
      <button type="button" class="btn" onclick={() => backend.dockerRefresh()} title="F5"><Icon name="restart" size={16} />{t('docker.refresh')}</button>
    </div>

    {#if !sorted}
      <p class="muted loading">{t('docker.loading')}</p>
    {:else if sorted.length === 0}
      <section class="empty">
        <div class="mark"><Icon name="box" size={28} /></div>
        <h2>{t('docker.empty.title')}</h2>
        <p>{t('docker.empty.hint')}</p>
      </section>
    {:else}
      <div class="wrap">
        <ul class="list" aria-label={t('tab.docker')}>
          {#each visible as c (c.id)}
            <ContainerRow {c} stat={docker.stats[c.id]} busy={busy[c.id]} onaction={act} onlogs={(x) => (logsFor = x)} onterminal={terminal} oncopy={copyId} />
          {:else}
            <li class="nomatch muted">{t('docker.nomatch')}</li>
          {/each}
        </ul>
      </div>
    {/if}
  {/if}
{/if}

<style>
  .head { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; margin-block-end: var(--gap); }
  h1 { font-size: 20px; font-weight: 650; letter-spacing: -0.015em; }
  .status { display: flex; align-items: center; gap: 8px; }
  .live { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 25%, transparent); }
  .loading { padding: 24px 0; }

  .tools { display: flex; flex-wrap: wrap; gap: 8px; margin-block-end: var(--gap); }
  .grow { flex: 1 1 240px; }

  .seg { display: inline-flex; margin: 0; padding: 3px; gap: 2px; border: 1px solid var(--outline-strong); border-radius: var(--radius-s); background: var(--surface); }
  .seg label { position: relative; display: grid; place-items: center; min-block-size: 38px; padding: 0 14px; border-radius: 6px; color: var(--text-muted); cursor: pointer; white-space: nowrap; }
  .seg label.on { background: var(--surface-raised); color: var(--text); font-weight: 550; }
  .seg input { position: absolute; inset: 0; opacity: 0; cursor: pointer; margin: 0; }
  .seg label:has(input:focus-visible) { outline: 2px solid var(--focus); outline-offset: 1px; }

  .wrap { container-type: inline-size; container-name: docker; }
  .list { background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); overflow: clip; }
  .nomatch { padding: 24px; text-align: center; }

  .empty { display: grid; justify-items: center; gap: 8px; padding: 56px 16px; text-align: center; color: var(--text-muted); border: 1px dashed var(--outline-strong); border-radius: var(--radius); }
  .mark { display: grid; place-items: center; inline-size: 64px; block-size: 64px; border: 1px dashed var(--outline-strong); border-radius: var(--radius); color: var(--series-cpu); margin-block-end: 8px; }
  .empty h2 { font-size: var(--fs-title); font-weight: 650; color: var(--text); }
</style>
