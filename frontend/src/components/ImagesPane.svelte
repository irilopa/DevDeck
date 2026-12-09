<script lang="ts">
  import { confirmDialog } from '../lib/confirm.svelte'
  import { docker } from '../lib/docker.svelte'
  import { age, filterImages, imageName, validRef } from '../lib/dockerutil'
  import { bytes } from '../lib/format'
  import { t } from '../lib/i18n'
  import { pruneFlow } from '../lib/prune'
  import { errText, useResource } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { DockerImage } from '../lib/types'
  import Icon from './Icon.svelte'

  const res = useResource(() => backend.listImages())
  let query = $state('')
  let ref = $state('')
  let refError = $state('')
  let busy = $state<Record<string, boolean>>({})

  const visible = $derived(res.items ? filterImages(res.items, query) : [])
  const pulls = $derived(Object.values(docker.pulls))

  async function pull(e: SubmitEvent) {
    e.preventDefault()
    const r = ref.trim()
    if (!validRef(r)) {
      refError = t('img.pull.invalid')
      return
    }
    refError = ''
    try {
      await backend.pullImage(r)
      ref = ''
    } catch (err) {
      refError = errText(err)
    }
  }

  async function remove(i: DockerImage) {
    const name = imageName(i)
    const ok = await confirmDialog({
      title: t('img.remove.title'),
      message: t('img.remove.msg', name, i.shortId, bytes(i.size)),
      confirmLabel: t('act.remove'),
      danger: true,
      items: i.tags.length > 1 ? i.tags : undefined,
    })
    if (!ok) return
    busy[i.id] = true
    try {
      await backend.removeImage(i.id)
      toast(t('res.removed', name), 2500, 'info')
      await res.load()
    } catch (e) {
      toast(t('res.removefail', name, errText(e)))
    } finally {
      delete busy[i.id]
    }
  }
</script>

<div class="rtools">
  <form class="pullform" onsubmit={pull} aria-label={t('img.pull.label')}>
    <label class="field grow">
      <Icon name="save" size={16} />
      <input type="text" bind:value={ref} placeholder={t('img.pull.ph')} aria-label={t('img.pull.label')} aria-invalid={refError ? 'true' : undefined} aria-describedby={refError ? 'pull-err' : undefined} autocomplete="off" spellcheck="false" />
    </label>
    <button class="btn" type="submit" disabled={!ref.trim()}>{t('img.pull')}</button>
  </form>
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('docker.search.ph')} aria-label={t('res.search')} />
  </label>
  <button class="btn" type="button" onclick={() => pruneFlow('images')}><Icon name="clear" size={16} />{t('res.prune')}</button>
</div>
{#if refError}<p id="pull-err" class="rerr" role="alert">{refError}</p>{/if}

{#each pulls as p (p.ref)}
  <div class="pull" role="group" aria-label={p.ref}>
    <div class="pinfo">
      <span class="num pname">{p.ref}</span>
      {#if p.error}
        <span class="perr" role="alert">{t('img.pull.failed', p.ref, p.error)}</span>
      {:else}
        <span class="caption pstatus">{p.status}</span>
      {/if}
    </div>
    {#if !p.error}
      <div class="bar" role="progressbar" aria-label={p.ref} aria-valuemin="0" aria-valuemax="100" aria-valuenow={Math.round(p.percent)}>
        <span style:inline-size="{p.percent}%"></span>
      </div>
      <span class="num pct">{Math.round(p.percent)} %</span>
      <button class="btn" type="button" onclick={() => backend.cancelPull(p.ref)} aria-label={t('img.pull.cancel', p.ref)}>{t('cancel')}</button>
    {:else}
      <button class="btn" type="button" onclick={() => delete docker.pulls[p.ref]}>{t('img.dismiss')}</button>
    {/if}
  </div>
{/each}

{#if res.error}<p class="rerr" role="alert">{t('res.error', res.error)}</p>{/if}
{#if !res.items}
  <p class="muted">{t('res.loading')}</p>
{:else if res.items.length === 0}
  <section class="rempty"><h2>{t('img.empty.title')}</h2><p>{t('img.empty.hint')}</p></section>
{:else}
  <div class="rwrap">
    <ul class="rlist" style:--cols="minmax(0,2.2fr) 120px 90px 110px 130px 56px" aria-label={t('sub.images')}>
      {#each visible as i (i.id)}
        <li class="rrow">
          <div class="rsub">
            <p class="rname num" class:none={!i.tags.length}>{imageName(i)}{#if i.tags.length > 1}<span class="pill more" title={i.tags.join('\n')}>+{i.tags.length - 1}</span>{/if}</p>
          </div>
          <span class="caption num">{i.shortId}</span>
          <span class="num" aria-label={t('img.size')}>{bytes(i.size)}</span>
          <span class="caption" aria-label={t('img.created')}>{age(i.created)}</span>
          <span>{#if i.inUse > 0}<span class="pill ok">{t('res.inuse', i.inUse)}</span>{:else}<span class="pill">{t('res.unused')}</span>{/if}</span>
          <div class="ractions">
            <button type="button" class="icbtn danger" disabled={i.inUse > 0 || busy[i.id]} aria-label={t('act.aria', t('act.remove'), imageName(i))} title={i.inUse > 0 ? t('res.cant.inuse') : t('act.remove')} onclick={() => remove(i)}>
              {#if busy[i.id]}<span class="spinner"></span>{:else}<Icon name="trash" size={18} />{/if}
            </button>
          </div>
        </li>
      {:else}
        <li class="rrow muted">{t('res.nomatch')}</li>
      {/each}
    </ul>
  </div>
{/if}

<style>
  .pullform { display: flex; gap: 8px; flex: 2 1 320px; }
  .more { margin-inline-start: 8px; }
  .none { color: var(--text-muted); }
  .pull { display: grid; grid-template-columns: minmax(0, 1fr) minmax(120px, 2fr) 48px auto; align-items: center; gap: 12px; padding: 8px 12px; margin-block-end: 8px; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius-s); }
  .pinfo { display: grid; min-inline-size: 0; }
  .pname { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pstatus { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .perr { grid-column: 1 / 3; color: var(--danger); overflow-wrap: anywhere; }
  .bar { block-size: 6px; border-radius: 3px; background: var(--surface-raised); overflow: hidden; }
  .bar span { display: block; block-size: 100%; background: var(--control-accent); }
  .pct { text-align: end; }
</style>
