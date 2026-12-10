<script lang="ts">
  import { onMount } from 'svelte'
  import { docker } from '../lib/docker.svelte'
  import { bytes } from '../lib/format'
  import { t, type Key } from '../lib/i18n'
  import { pruneFlow } from '../lib/prune'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import type { DiskItem, DockerDiskUsage, PruneKind } from '../lib/types'
  import Icon from './Icon.svelte'

  // `docker system df` hace medir los volúmenes al daemon: se pide al abrir la
  // pestaña, tras una limpieza y, como mucho, cada 30 s cuando algo cambia.
  const MIN_GAP = 30_000

  let usage = $state<DockerDiskUsage | null>(null)
  let error = $state('')
  let loading = $state(false)
  let open = $state(false)
  let at = 0

  async function load(force = false) {
    if (loading || (!force && Date.now() - at < MIN_GAP)) return
    loading = true
    at = Date.now()
    try {
      usage = await backend.dockerDiskUsage()
      error = ''
    } catch (e) {
      error = errText(e)
    } finally {
      loading = false
    }
  }

  onMount(() => void load(true))
  let seenRev = docker.rev
  $effect(() => {
    if (docker.rev !== seenRev) {
      seenRev = docker.rev
      void load()
    }
  })

  async function prune(kind: PruneKind) {
    await pruneFlow(kind)
    void load(true)
  }

  type Row = { id: keyof DockerDiskUsage; label: Key; active: Key; prune?: PruneKind; hint?: Key }
  const rows: Row[] = [
    { id: 'images', label: 'disk.images', active: 'disk.active.used', prune: 'images' },
    { id: 'containers', label: 'disk.containers', active: 'disk.active.running', hint: 'disk.hint.containers' },
    { id: 'volumes', label: 'disk.volumes', active: 'disk.active.used', prune: 'volumes' },
    { id: 'buildCache', label: 'disk.cache', active: 'disk.active.used', hint: 'disk.hint.cache' },
  ]
  const total = $derived(usage ? rows.reduce((n, r) => n + usage![r.id].size, 0) : 0)
  const reclaim = $derived(usage ? rows.reduce((n, r) => n + usage![r.id].reclaimable, 0) : 0)
  const pct = (i: DiskItem) => (i.size > 0 ? Math.round((i.reclaimable / i.size) * 100) : 0)
</script>

<section class="disk" aria-labelledby="disk-title">
  <div class="sum">
    <Icon name="box" size={16} />
    <h2 id="disk-title" class="title">{t('disk.title')}</h2>
    <p class="caption num">
      {#if usage}{t('disk.summary', bytes(total), bytes(reclaim))}
      {:else if error}<span class="err">{t('disk.error', error)}</span>
      {:else}{t('disk.loading')}{/if}
    </p>
    <span class="spacer"></span>
    <button type="button" class="btn small" aria-label={t('disk.refresh')} title={t('disk.refresh')} disabled={loading} onclick={() => load(true)}>
      <Icon name="restart" size={14} />
    </button>
    <button type="button" class="btn small" aria-expanded={open} aria-controls="disk-detail" disabled={!usage} onclick={() => (open = !open)}>
      {open ? t('disk.less') : t('disk.more')}
    </button>
  </div>
  {#if open && usage}
    <table id="disk-detail" class="num">
      <thead class="caption"><tr><th scope="col">{t('disk.col.kind')}</th><th scope="col">{t('disk.col.count')}</th><th scope="col">{t('disk.col.size')}</th><th scope="col">{t('disk.col.reclaim')}</th><th><span class="sr">{t('disk.col.action')}</span></th></tr></thead>
      <tbody>
        {#each rows as r (r.id)}
          {@const it = usage[r.id]}
          <tr>
            <th scope="row">{t(r.label)}</th>
            <td>{it.total} <span class="muted">· {t(r.active, it.active)}</span></td>
            <td>{bytes(it.size)}</td>
            <td>{bytes(it.reclaimable)} {#if it.reclaimable > 0}<span class="muted">({pct(it)} %)</span>{/if}</td>
            <td class="act">
              {#if r.prune}<button type="button" class="btn small" disabled={it.reclaimable <= 0} onclick={() => prune(r.prune!)}><Icon name="clear" size={14} />{t('res.prune')}</button>
              {:else if r.hint}<span class="caption muted">{t(r.hint)}</span>{/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</section>

<style>
  .disk { margin-block-end: 16px; padding: 10px 14px; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); }
  .sum { display: flex; align-items: center; gap: 10px; color: var(--text-muted); }
  .title { font-size: 14px; font-weight: 600; color: var(--text); }
  .sum p { margin: 0; }
  .spacer { flex: 1; }
  .err { color: var(--danger); }
  table { inline-size: 100%; margin-block-start: 10px; border-collapse: collapse; font-size: 13px; }
  th, td { padding: 6px 8px; text-align: start; border-block-start: 1px solid var(--outline); }
  thead th { border: 0; font-weight: 500; color: var(--text-muted); font-family: var(--font-ui); }
  tbody th { font-weight: 550; font-family: var(--font-ui); }
  .act { text-align: end; }
  .small { min-block-size: 32px; padding-inline: 10px; font-size: var(--fs-caption); white-space: nowrap; }
  .sum .small:first-of-type { inline-size: 32px; padding: 0; justify-content: center; }
  .sr { position: absolute; inline-size: 1px; block-size: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
