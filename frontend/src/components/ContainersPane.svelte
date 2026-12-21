<script lang="ts">
  import { confirmDialog } from '../lib/confirm.svelte'
  import { docker } from '../lib/docker.svelte'
  import { filterContainers, groupByProject, sortContainers, type StateFilter } from '../lib/dockerutil'
  import { t, type Key } from '../lib/i18n'
  import { pins } from '../lib/pins.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { Container, ContainerAction } from '../lib/types'
  import ContainerRow from './ContainerRow.svelte'
  import Icon from './Icon.svelte'

  let { onlogs, oninspect }: { onlogs: (c: Container) => void; oninspect: (c: Container) => void } = $props()

  let query = $state('')
  let filter = $state<StateFilter>('all')
  let grouped = $state(false)
  let pruning = $state(false)
  let busy = $state<Record<string, ContainerAction>>({})

  const sorted = $derived(docker.containers ? sortContainers(docker.containers, pins.containers) : null)
  const visible = $derived(sorted ? filterContainers(sorted, query, filter) : [])
  const groups = $derived(grouped ? groupByProject(visible) : [])
  const stoppedList = $derived(sorted ? sorted.filter((c) => c.state !== 'running' && c.state !== 'paused') : [])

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

  async function pruneStopped() {
    if (!stoppedList.length) {
      toast(t('docker.prune.stopped.none'), 2500, 'info')
      return
    }
    const targets = [...stoppedList]
    const sure = await confirmDialog({
      title: t('docker.prune.stopped.title'),
      message: t('docker.prune.stopped.msg', targets.length),
      confirmLabel: t('docker.prune.stopped'),
      danger: true,
      items: targets.map((c) => `${c.name} (${c.image})`),
    })
    if (!sure) return
    pruning = true
    let removed = 0
    for (const c of targets) {
      try {
        await backend.containerAction(c.id, 'remove')
        removed++
      } catch (e) {
        toast(t('act.failed', t('act.remove'), c.name, String(e instanceof Error ? e.message : e)))
      }
    }
    pruning = false
    if (removed > 0) toast(t('docker.prune.stopped.done', removed), 3000, 'info')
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

<div class="tools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('docker.search.ph')} aria-label={t('docker.search')} />
  </label>
  <fieldset class="segmented">
    <legend class="sr-only">{t('docker.filter')}</legend>
    {#each filters as f (f.id)}
      <label>
        <input type="radio" name="dk-filter" value={f.id} bind:group={filter} />
        <span>{t(f.label)}</span>
      </label>
    {/each}
  </fieldset>
  <button type="button" class="btn" aria-pressed={grouped} onclick={() => (grouped = !grouped)} title={t('docker.group.project')}>
    <Icon name="layers" size={16} />{t('docker.group.project')}
  </button>
  {#if stoppedList.length > 0}
    <button type="button" class="btn danger-outline" disabled={pruning} onclick={pruneStopped}>
      {#if pruning}<span class="spinner" aria-hidden="true"></span>{:else}<Icon name="trash" size={16} />{/if}
      {t('docker.prune.stopped')} ({stoppedList.length})
    </button>
  {/if}
  <button type="button" class="btn" onclick={() => backend.dockerRefresh()} title="F5"><Icon name="restart" size={16} />{t('docker.refresh')}</button>
</div>

{#if !sorted}
  <p class="muted loading">{t('docker.loading')}</p>
{:else if sorted.length === 0}
  <section class="empty">
    <h2>{t('docker.empty.title')}</h2>
    <p>{t('docker.empty.hint')}</p>
  </section>
{:else}
  <div class="wrap">
    {#if visible.length}
      <div class="columns caption" aria-hidden="true">
        <span>{t('sub.containers')}</span><span>{t('docker.ports')}</span><span>{t('docker.cpu')}</span><span>{t('docker.ram')}</span><span>{t('col.action')}</span>
      </div>
    {/if}
    {#if grouped}
      <div class="groups">
        {#each groups as g (g.project || '__standalone')}
          <section class="group">
            <h2 class="group-title caption">
              <span>{g.project || t('docker.group.standalone')}</span>
              <span class="num">{g.items.length}</span>
            </h2>
            <ul class="list" aria-label={g.project || t('docker.group.standalone')}>
              {#each g.items as c (c.id)}
                <ContainerRow {c} stat={docker.stats[c.id]} busy={busy[c.id]} onaction={act} {onlogs} {oninspect} onterminal={terminal} oncopy={copyId} />
              {/each}
            </ul>
          </section>
        {:else}
          <ul class="list"><li class="nomatch muted">{t('docker.nomatch')}</li></ul>
        {/each}
      </div>
    {:else}
      <ul class="list" aria-label={t('tab.docker')}>
        {#each visible as c (c.id)}
          <ContainerRow {c} stat={docker.stats[c.id]} busy={busy[c.id]} onaction={act} {onlogs} {oninspect} onterminal={terminal} oncopy={copyId} />
        {:else}
          <li class="nomatch muted">{t('docker.nomatch')}</li>
        {/each}
      </ul>
    {/if}
  </div>
{/if}

<style>
  .loading { padding: 24px 0; }

  .tools { display: flex; flex-wrap: wrap; gap: 8px; margin-block-end: var(--gap); }
  .grow { flex: 1 1 220px; }
  .danger-outline { color: var(--danger); border-color: color-mix(in oklab, var(--danger) 40%, var(--outline)); }

  .wrap { container-type: inline-size; container-name: docker; --container-cols: minmax(0, 2fr) minmax(0, 1fr) 64px 78px 318px; }
  .groups { display: grid; gap: 14px; }
  .group { display: grid; gap: 6px; }
  .group-title { display: flex; justify-content: space-between; align-items: center; padding-inline: 4px; font-weight: 650; text-transform: uppercase; letter-spacing: 0.04em; }
  .list { background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); overflow: clip; }
  .nomatch { padding: 24px; text-align: center; }
  .columns { display: none; }
  @container docker (min-width: 760px) {
    .columns { display: grid; grid-template-columns: var(--container-cols); gap: 12px; padding: 0 13px 8px; }
    .columns span:last-child { text-align: end; }
  }

  .empty { display: grid; gap: 5px; padding: var(--pad); color: var(--text-muted); background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); }
  .empty h2 { font-size: var(--fs-title); font-weight: 650; color: var(--text); }
</style>
