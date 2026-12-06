<script lang="ts">
  import { confirmDialog } from '../lib/confirm.svelte'
  import { filterNetworks } from '../lib/dockerutil'
  import { t } from '../lib/i18n'
  import { pruneFlow } from '../lib/prune'
  import { errText, useResource } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { DockerNetwork, NetworkDetail } from '../lib/types'
  import Icon from './Icon.svelte'

  const res = useResource(() => backend.listNetworks())
  let query = $state('')
  let busy = $state<Record<string, boolean>>({})
  let open = $state<string | null>(null)
  let detail = $state<NetworkDetail | null>(null)
  let detailError = $state('')
  const visible = $derived(res.items ? filterNetworks(res.items, query) : [])

  async function toggle(n: DockerNetwork) {
    if (open === n.id) {
      open = null
      return
    }
    open = n.id
    detail = null
    detailError = ''
    try {
      const d = await backend.inspectNetwork(n.id)
      if (open === n.id) detail = d
    } catch (e) {
      if (open === n.id) detailError = errText(e)
    }
  }

  async function remove(n: DockerNetwork) {
    const ok = await confirmDialog({
      title: t('net.remove.title'),
      message: t('net.remove.msg', n.name, n.shortId),
      confirmLabel: t('act.remove'),
      danger: true,
    })
    if (!ok) return
    busy[n.id] = true
    try {
      await backend.removeNetwork(n.id)
      toast(t('res.removed', n.name), 2500, 'info')
      if (open === n.id) open = null
      await res.load()
    } catch (e) {
      toast(t('res.removefail', n.name, errText(e)))
    } finally {
      delete busy[n.id]
    }
  }
  const why = (n: DockerNetwork) => (n.builtin ? t('net.cant.builtin') : n.containers > 0 ? t('res.cant.inuse') : t('act.remove'))
</script>

<div class="rtools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('docker.search.ph')} aria-label={t('res.search')} />
  </label>
  <button class="btn" type="button" onclick={() => pruneFlow('networks')}><Icon name="clear" size={16} />{t('res.prune')}</button>
</div>

{#if res.error}<p class="rerr" role="alert">{t('res.error', res.error)}</p>{/if}
{#if !res.items}
  <p class="muted">{t('res.loading')}</p>
{:else if res.items.length === 0}
  <section class="rempty"><h2>{t('net.empty.title')}</h2><p>{t('net.empty.hint')}</p></section>
{:else}
  <div class="rwrap">
    <ul class="rlist" style:--cols="minmax(0,2fr) 90px minmax(0,1.3fr) 110px 100px" aria-label={t('sub.networks')}>
      {#each visible as n (n.id)}
        <li class="item">
          <div class="rrow">
            <div class="rsub">
              <p class="rname">{n.name}
                {#if n.builtin}<span class="pill more">{t('net.builtin')}</span>{/if}
                {#if n.internal}<span class="pill more">{t('net.internal')}</span>{/if}
                {#if n.project}<span class="pill more">{n.project}</span>{/if}
              </p>
              <p class="caption num">{n.shortId}</p>
            </div>
            <span class="caption">{n.driver} · {n.scope}</span>
            <span class="caption num rsub">{n.subnets.join(', ') || '–'}</span>
            <span class="caption">{t('net.containers', n.containers)}</span>
            <div class="ractions">
              <button type="button" class="icbtn" aria-expanded={open === n.id} aria-label="{open === n.id ? t('net.hide') : t('net.details')}: {n.name}" title={open === n.id ? t('net.hide') : t('net.details')} onclick={() => toggle(n)}>
                <Icon name="search" size={18} />
              </button>
              <button type="button" class="icbtn danger" disabled={n.builtin || n.containers > 0 || busy[n.id]} aria-label={t('act.aria', t('act.remove'), n.name)} title={why(n)} onclick={() => remove(n)}>
                {#if busy[n.id]}<span class="spinner"></span>{:else}<Icon name="trash" size={18} />{/if}
              </button>
            </div>
          </div>
          {#if open === n.id}
            <div class="detail">
              {#if detailError}<p class="rerr" role="alert">{detailError}</p>
              {:else if !detail}<p class="muted">{t('res.loading')}</p>
              {:else}
                <dl class="num">
                  <dt>{t('net.subnet')}</dt><dd>{detail.subnets.join(', ') || '–'}</dd>
                  <dt>{t('net.gateway')}</dt><dd>{detail.gateways.join(', ') || '–'}</dd>
                  <dt>{t('net.created')}</dt><dd>{detail.created}</dd>
                  {#each Object.entries(detail.labels) as [k, v] (k)}<dt>{k}</dt><dd>{v}</dd>{/each}
                </dl>
                <h3>{t('net.endpoints')}</h3>
                {#if detail.endpoints.length === 0}
                  <p class="muted">{t('net.none')}</p>
                {:else}
                  <ul class="eps num">
                    {#each detail.endpoints as e (e.name + e.mac)}<li><span>{e.name}</span><span>{e.ipv4}</span><span class="muted">{e.mac}</span></li>{/each}
                  </ul>
                {/if}
              {/if}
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
  .more { margin-inline-start: 6px; }
  .detail { padding: 4px 16px 16px; background: color-mix(in oklab, var(--bg) 50%, var(--surface)); }
  dl { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px; margin: 8px 0 12px; font-size: var(--fs-caption); }
  dt { color: var(--text-muted); }
  dd { margin: 0; overflow-wrap: anywhere; }
  h3 { font-size: var(--fs-caption); font-weight: 600; color: var(--text-muted); text-transform: uppercase; letter-spacing: 0.06em; margin-block-end: 4px; }
  .eps { list-style: none; margin: 0; padding: 0; font-size: var(--fs-caption); }
  .eps li { display: grid; grid-template-columns: minmax(0, 1.4fr) 1fr 1fr; gap: 12px; padding: 3px 0; }
</style>
