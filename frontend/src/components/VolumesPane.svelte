<script lang="ts">
  import { confirmDialog } from '../lib/confirm.svelte'
  import { filterVolumes, sizeOrDash } from '../lib/dockerutil'
  import { bytes } from '../lib/format'
  import { t } from '../lib/i18n'
  import { pruneFlow } from '../lib/prune'
  import { errText, useResource } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { DockerVolume } from '../lib/types'
  import Icon from './Icon.svelte'

  const res = useResource(() => backend.listVolumes())
  let query = $state('')
  let busy = $state<Record<string, boolean>>({})
  const visible = $derived(res.items ? filterVolumes(res.items, query) : [])

  async function remove(v: DockerVolume) {
    const ok = await confirmDialog({
      title: t('vol.remove.title'),
      message: t('vol.remove.msg', v.name, sizeOrDash(v.size, bytes)),
      confirmLabel: t('act.remove'),
      danger: true,
    })
    if (!ok) return
    busy[v.name] = true
    try {
      await backend.removeVolume(v.name)
      toast(t('res.removed', v.name), 2500, 'info')
      await res.load()
    } catch (e) {
      toast(t('res.removefail', v.name, errText(e)))
    } finally {
      delete busy[v.name]
    }
  }
</script>

<div class="rtools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('docker.search.ph')} aria-label={t('res.search')} />
  </label>
  <button class="btn" type="button" onclick={() => pruneFlow('volumes')}><Icon name="clear" size={16} />{t('res.prune')}</button>
</div>

{#if res.error}<p class="rerr" role="alert">{t('res.error', res.error)}</p>{/if}
{#if !res.items}
  <p class="muted">{t('res.loading')}</p>
{:else if res.items.length === 0}
  <section class="rempty"><h2>{t('vol.empty.title')}</h2><p>{t('vol.empty.hint')}</p></section>
{:else}
  <div class="rwrap">
    <ul class="rlist" style:--cols="minmax(0,2.4fr) 80px 100px 140px 56px" aria-label={t('sub.volumes')}>
      {#each visible as v (v.name)}
        <li class="rrow">
          <div class="rsub">
            <p class="rname num" title={v.name}>{v.name}{#if v.project}<span class="pill more">{v.project}</span>{/if}</p>
            <p class="caption num rsub" title="{t('vol.mount')}: {v.mountpoint}">{v.mountpoint}</p>
          </div>
          <span class="caption">{v.driver}</span>
          <span class="num">{sizeOrDash(v.size, bytes)}</span>
          <span>{#if v.inUse > 0}<span class="pill ok">{t('res.inuse', v.inUse)}</span>{:else if v.inUse === 0}<span class="pill warn">{t('res.unused')}</span>{/if}</span>
          <div class="ractions">
            <button type="button" class="icbtn danger" disabled={v.inUse !== 0 || busy[v.name]} aria-label={t('act.aria', t('act.remove'), v.name)} title={v.inUse !== 0 ? t('res.cant.inuse') : t('act.remove')} onclick={() => remove(v)}>
              {#if busy[v.name]}<span class="spinner"></span>{:else}<Icon name="trash" size={18} />{/if}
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
  .more { margin-inline-start: 8px; }
</style>
