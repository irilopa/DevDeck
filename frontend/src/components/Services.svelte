<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type Key } from '../lib/i18n'
  import { consumeNavIntent, nav } from '../lib/nav.svelte'
  import { backend } from '../lib/session'
  import { shortName } from '../lib/svcutil'
  import type { Scope, ServiceUnit } from '../lib/types'
  import EnvPane from './EnvPane.svelte'
  import LogsView from './LogsView.svelte'
  import ServicesPane from './ServicesPane.svelte'

  type Sub = 'units' | 'env'
  let sub = $state<Sub>('units')
  let hasUnits = $state(true)
  let panel = $state<HTMLElement>()
  let logs = $state<{ title: string; subtitle: string; name: string; open: (tail: number) => Promise<string> } | null>(null)
  const subs = $derived<{ id: Sub; label: Key }[]>(hasUnits ? [{ id: 'units', label: 'svc.sub.units' }, { id: 'env', label: 'svc.sub.env' }] : [{ id: 'env', label: 'svc.sub.env' }])

  function openLogs(scope: Scope, u: ServiceUnit) {
    logs = { title: t('svc.logs.title', shortName(u.name)), subtitle: t('svc.logs.sub', u.name), name: shortName(u.name), open: (tail) => backend.startServiceLogs(scope, u.name, tail) }
  }

  $effect(() => {
    void nav.seq
    const intent = nav.intent
    if (intent?.kind === 'service-logs') {
      consumeNavIntent()
      openLogs(intent.scope, intent.unit)
    }
  })

  onMount(() => {
    void backend.getState().then((st) => {
      hasUnits = st.servicesEnabled
      if (!hasUnits) sub = 'env'
    })
    const onfind = () => {
      if (logs) return
      const el = panel?.querySelector<HTMLInputElement>('input[type=search]')
      el?.focus()
      el?.select()
    }
    window.addEventListener('devdeck:find', onfind)
    return () => window.removeEventListener('devdeck:find', onfind)
  })

  function onkeydown(e: KeyboardEvent) {
    const i = subs.findIndex((s) => s.id === sub)
    let n = -1
    if (e.key === 'ArrowRight') n = (i + 1) % subs.length
    else if (e.key === 'ArrowLeft') n = (i - 1 + subs.length) % subs.length
    else if (e.key === 'Home') n = 0
    else if (e.key === 'End') n = subs.length - 1
    if (n < 0) return
    e.preventDefault()
    sub = subs[n].id
    queueMicrotask(() => document.getElementById('ssub-' + subs[n].id)?.focus())
  }
</script>

{#if logs}
  <LogsView {...logs} onclose={() => (logs = null)} />
{:else}
  <header class="page-heading"><h1>{t('tab.services')}</h1></header>
  {#if !hasUnits}<p class="caption note">{t('svc.linuxonly')}</p>{/if}
  <div class="subtabs" role="tablist" aria-label={t('svc.sub.label')} tabindex="-1" {onkeydown}>
    {#each subs as s (s.id)}
      <button type="button" role="tab" id="ssub-{s.id}" aria-selected={sub === s.id} aria-controls="spanel" tabindex={sub === s.id ? 0 : -1} onclick={() => (sub = s.id)}>{t(s.label)}</button>
    {/each}
  </div>
  <div id="spanel" role="tabpanel" aria-labelledby="ssub-{sub}" bind:this={panel}>
    {#if sub === 'units'}<ServicesPane onlogs={openLogs} />{:else}<EnvPane />{/if}
  </div>
{/if}

<style>
  .note { margin-block-end: 12px; }
</style>
