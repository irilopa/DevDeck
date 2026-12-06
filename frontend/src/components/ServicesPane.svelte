<script lang="ts">
  import { onMount } from 'svelte'
  import { confirmDialog } from '../lib/confirm.svelte'
  import { t, type Key } from '../lib/i18n'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { canStart, canStop, canToggleEnable, filterUnits, health, shortName, sortUnits, type SvcFilter } from '../lib/svcutil'
  import { toast } from '../lib/toast.svelte'
  import type { Scope, ServiceActionName, ServiceUnit } from '../lib/types'
  import Icon from './Icon.svelte'

  let { onlogs }: { onlogs: (scope: Scope, u: ServiceUnit) => void } = $props()

  let scope = $state<Scope>('system')
  let query = $state('')
  let filter = $state<SvcFilter>('all')
  let units = $state.raw<ServiceUnit[] | null>(null)
  let error = $state('')
  let busy = $state<Record<string, ServiceActionName>>({})
  let seq = 0

  const sorted = $derived(units ? sortUnits(units) : null)
  const visible = $derived(sorted ? filterUnits(sorted, query, filter) : [])
  const active = $derived(units?.filter((u) => ['running', 'exited', 'transition'].includes(health(u))).length ?? 0)
  const failed = $derived(units?.filter((u) => health(u) === 'failed').length ?? 0)

  async function load() {
    const mine = ++seq
    const sc = scope
    try {
      const r = await backend.listServices(sc)
      if (mine === seq) { units = r; error = '' }
    } catch (e) {
      if (mine === seq) error = errText(e)
    }
  }

  function setScope(s: Scope) {
    if (s === scope) return
    scope = s
    units = null
    void load()
  }

  // Sin bucle en Go: la lista se pide solo mientras este panel está en pantalla.
  onMount(() => {
    void load()
    const id = setInterval(() => { if (!document.hidden) void load() }, 5000)
    const onf5 = () => void load()
    window.addEventListener('devdeck:refresh', onf5)
    return () => { clearInterval(id); window.removeEventListener('devdeck:refresh', onf5) }
  })

  async function act(u: ServiceUnit, a: ServiceActionName) {
    const name = shortName(u.name)
    const confirmKey = (['stop', 'restart', 'disable'] as const).includes(a as 'stop') ? a : null
    if (confirmKey) {
      const sure = await confirmDialog({
        title: t(`svc.confirm.${confirmKey}.title` as Key),
        message: t(`svc.confirm.${confirmKey}.msg` as Key, u.name),
        confirmLabel: t(`svc.act.${a}` as Key),
        danger: confirmKey === 'stop',
      })
      if (!sure) return
    }
    busy[u.name] = a
    try {
      await backend.serviceAction(scope, u.name, a)
      toast(t('svc.act.done', t(`svc.act.${a}` as Key), name), 2500, 'info')
    } catch (e) {
      const msg = errText(e)
      const label = t(`svc.act.${a}` as Key).toLowerCase()
      toast(/autorizaci[oó]n/i.test(msg) ? t('svc.act.auth', label, u.name) : t('svc.act.failed', label, u.name, msg), 9000)
    } finally {
      delete busy[u.name]
      void load()
    }
  }

  const filters: { id: SvcFilter; label: Key }[] = [
    { id: 'all', label: 'svc.filter.all' }, { id: 'active', label: 'svc.filter.active' },
    { id: 'failed', label: 'svc.filter.failed' }, { id: 'inactive', label: 'svc.filter.inactive' },
  ]
  const scopes: { id: Scope; label: Key }[] = [{ id: 'system', label: 'svc.scope.system' }, { id: 'user', label: 'svc.scope.user' }]
</script>

<div class="rtools">
  <fieldset class="seg">
    <legend class="sr-only">{t('svc.scope.label')}</legend>
    {#each scopes as s (s.id)}
      <label class:on={scope === s.id}>
        <input type="radio" name="svc-scope" value={s.id} checked={scope === s.id} onchange={() => setScope(s.id)} />
        <span>{t(s.label)}</span>
      </label>
    {/each}
  </fieldset>
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('svc.search.ph')} aria-label={t('svc.search')} />
  </label>
  <fieldset class="seg">
    <legend class="sr-only">{t('svc.filter')}</legend>
    {#each filters as f (f.id)}
      <label class:on={filter === f.id}>
        <input type="radio" name="svc-filter" value={f.id} bind:group={filter} />
        <span>{t(f.label)}</span>
      </label>
    {/each}
  </fieldset>
  <button type="button" class="btn" onclick={load} title="F5"><Icon name="restart" size={16} />{t('svc.refresh')}</button>
</div>

{#if error}<p class="rerr" role="alert">{t('svc.failed', error)}</p>{/if}

{#if !sorted}
  {#if !error}<p class="muted loading"><span class="spinner" aria-hidden="true"></span> {t('svc.loading')}</p>{/if}
{:else if sorted.length === 0}
  <section class="rempty"><h2>{t('svc.empty.title')}</h2><p>{t('svc.empty.hint')}</p></section>
{:else}
  <p class="caption count" aria-live="polite">{t('svc.count', sorted.length, active, failed)}</p>
  <div class="rwrap">
    <ul class="rlist" style="--cols: minmax(0,1fr) 120px 160px 340px" aria-label={t('tab.services')}>
      {#each visible as u (u.name)}
        {@const h = health(u)}
        {@const b = busy[u.name]}
        <li class="rrow">
          <div class="id">
            <div class="rname" title={u.name}>{shortName(u.name)}</div>
            <div class="rsub caption" title={u.description}>{u.description}</div>
          </div>
          <span class="pill st-{h}">{t(`svc.state.${h}` as Key)}{#if u.active !== 'failed' && u.sub && h !== 'running' && h !== 'inactive' && h !== 'transition' && u.sub !== 'exited'} · {u.sub}{/if}</span>
          <span class="caption boot">{u.enabled ? t(`svc.enabled.${u.enabled}` as Key) : ''}</span>
          <div class="ractions">
            {#if b}<span class="spinner" role="status" aria-label={t(`svc.act.${b}` as Key)}></span>{/if}
            <button type="button" class="icbtn" disabled={!!b || !canStart(u)} title={t('svc.act.start')} aria-label="{t('svc.act.start')} {shortName(u.name)}" onclick={() => act(u, 'start')}><Icon name="play" size={18} /></button>
            <button type="button" class="icbtn" disabled={!!b || !canStop(u)} title={t('svc.act.stop')} aria-label="{t('svc.act.stop')} {shortName(u.name)}" onclick={() => act(u, 'stop')}><Icon name="stop" size={18} /></button>
            <button type="button" class="icbtn" disabled={!!b || !canStop(u)} title={t('svc.act.restart')} aria-label="{t('svc.act.restart')} {shortName(u.name)}" onclick={() => act(u, 'restart')}><Icon name="restart" size={18} /></button>
            <button type="button" class="btn small" disabled={!!b || !canToggleEnable(u)} onclick={() => act(u, u.enabled === 'enabled' ? 'disable' : 'enable')}>
              {u.enabled === 'enabled' ? t('svc.act.disable') : t('svc.act.enable')}
            </button>
            <button type="button" class="icbtn" title={t('svc.act.logs')} aria-label="{t('svc.act.logs')} {shortName(u.name)}" onclick={() => onlogs(scope, u)}><Icon name="logs" size={18} /></button>
          </div>
        </li>
      {:else}
        <li class="rrow muted nomatch">{t('svc.nomatch')}</li>
      {/each}
    </ul>
  </div>
{/if}

<style>
  .loading { display: flex; align-items: center; gap: 8px; padding: 24px 0; }
  .count { margin-block-end: 8px; }
  .nomatch { text-align: center; padding: 24px; }
  .id { min-inline-size: 0; }
  .boot { color: var(--text-muted); }
  .small { min-block-size: 36px; padding-inline: 10px; font-size: var(--fs-caption); white-space: nowrap; }
  .ractions { flex-wrap: nowrap; }
  .st-running { color: var(--ok); border-color: color-mix(in oklab, var(--ok) 45%, var(--outline)); }
  .st-failed { color: var(--danger); border-color: var(--danger); }
  .st-transition { color: var(--warn); border-color: color-mix(in oklab, var(--warn) 45%, var(--outline)); }
  .seg { display: inline-flex; margin: 0; padding: 3px; gap: 2px; border: 1px solid var(--outline-strong); border-radius: var(--radius-s); background: var(--surface); }
  .seg label { position: relative; display: grid; place-items: center; min-block-size: 38px; padding: 0 14px; border-radius: 6px; color: var(--text-muted); cursor: pointer; white-space: nowrap; }
  .seg label.on { background: var(--surface-raised); color: var(--text); font-weight: 550; }
  .seg input { position: absolute; inset: 0; opacity: 0; cursor: pointer; margin: 0; }
  .seg label:has(input:focus-visible) { outline: 2px solid var(--focus); outline-offset: 1px; }
</style>
