<script lang="ts">
  import { confirmDialog } from '../lib/confirm.svelte'
  import { docker } from '../lib/docker.svelte'
  import { filterProjects, projectState } from '../lib/dockerutil'
  import { t, type Key } from '../lib/i18n'
  import { errText, useResource } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { ComposeActionName, ComposeProject } from '../lib/types'
  import Icon from './Icon.svelte'

  let { onlogs }: { onlogs: (p: ComposeProject) => void } = $props()

  const res = useResource(() => backend.listCompose())
  let query = $state('')
  const visible = $derived(res.items ? filterProjects(res.items, query) : [])

  const last = (p: ComposeProject) => docker.compose[p.name]
  const running = (p: ComposeProject) => p.busy || last(p)?.state === 'running'

  async function act(p: ComposeProject, a: ComposeActionName) {
    if (a === 'down' || a === 'stop') {
      const ok = await confirmDialog({
        title: t(`cmp.${a}.title` as Key),
        message: t(`cmp.${a}.msg` as Key, p.name, p.total),
        confirmLabel: t(`cmp.${a}` as Key),
        danger: true,
        items: p.services,
      })
      if (!ok) return
    }
    try {
      await backend.composeAction(p.name, a)
      await res.load()
    } catch (e) {
      toast(t('cmp.failed', p.name, a, errText(e)))
    }
  }
</script>

<div class="rtools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('docker.search.ph')} aria-label={t('res.search')} />
  </label>
</div>

{#if res.error}<p class="rerr" role="alert">{t('res.error', res.error)}</p>{/if}
{#if !res.items}
  <p class="muted">{t('res.loading')}</p>
{:else if res.items.length === 0}
  <section class="rempty"><h2>{t('cmp.empty.title')}</h2><p>{t('cmp.empty.hint')}</p></section>
{:else}
  <div class="rwrap">
    <ul class="rlist" aria-label={t('sub.compose')}>
      {#each visible as p (p.name)}
        {@const st = projectState(p)}
        {@const ev = last(p)}
        <li class="item">
          <div class="rrow" style:--cols="minmax(0,2fr) 150px auto">
            <div class="rsub">
              <p class="rname">{p.name} <span class="pill" class:ok={st === 'running'} class:warn={st === 'partial'}>{t(`cmp.state.${st}` as Key)}</span></p>
              <p class="caption rsub num" title={p.files.join('\n')}>{t('cmp.dir')}: {p.workingDir || '–'}</p>
              <p class="caption rsub">{p.services.join(' · ')}</p>
            </div>
            <span class="caption">
              {#if running(p)}<span class="spinner" aria-hidden="true"></span> {t('cmp.busy', ev?.action ?? '')}{:else}{t('cmp.running', p.running, p.total)}{/if}
            </span>
            <div class="ractions">
              <button type="button" class="icbtn" disabled={running(p)} aria-label={t('act.aria', t('cmp.up'), p.name)} title={t('cmp.up')} onclick={() => act(p, 'up')}><Icon name="play" size={18} /></button>
              <button type="button" class="icbtn" disabled={running(p) || st === 'stopped'} aria-label={t('act.aria', t('cmp.restart'), p.name)} title={t('cmp.restart')} onclick={() => act(p, 'restart')}><Icon name="restart" size={18} /></button>
              <button type="button" class="icbtn" disabled={running(p) || st === 'stopped'} aria-label={t('act.aria', t('cmp.stop'), p.name)} title={t('cmp.stop')} onclick={() => act(p, 'stop')}><Icon name="stop" size={18} /></button>
              <button type="button" class="icbtn" aria-label={t('act.aria', t('cmp.logs'), p.name)} title={t('cmp.logs')} onclick={() => onlogs(p)}><Icon name="logs" size={18} /></button>
              <button type="button" class="icbtn danger" disabled={running(p) || p.total === 0} aria-label={t('act.aria', t('cmp.down'), p.name)} title={t('cmp.down')} onclick={() => act(p, 'down')}><Icon name="trash" size={18} /></button>
            </div>
          </div>
          {#if ev?.state === 'error'}
            <div class="out">
              <p class="err" role="alert">{ev.error}</p>
              {#if ev.output}
                <details><summary>{t('cmp.output')}</summary><pre class="num">{ev.output}</pre></details>
              {/if}
              <button type="button" class="btn" onclick={() => delete docker.compose[p.name]}>{t('img.dismiss')}</button>
            </div>
          {/if}
        </li>
      {:else}
        <li class="rrow muted">{t('res.nomatch')}</li>
      {/each}
    </ul>
  </div>
{/if}

<style>
  .item { border-block-start: 1px solid var(--outline); }
  .item:first-child { border-block-start: 0; }
  .item .rrow { border-block-start: 0; }
  .out { display: grid; gap: 8px; justify-items: start; padding: 0 16px 14px; }
  .err { color: var(--danger); overflow-wrap: anywhere; }
  pre { margin: 8px 0 0; padding: 10px 12px; max-inline-size: 100%; overflow: auto; background: var(--bg); border-radius: var(--radius-s); font-size: var(--fs-caption); white-space: pre-wrap; }
  summary { cursor: pointer; color: var(--text-muted); }
</style>
