<script lang="ts">
  import { t } from '../lib/i18n'
  import { net } from '../lib/net.svelte'
  import { onMount } from 'svelte'
  import { confirmDialog } from '../lib/confirm.svelte'
  import { canFree, containerForPort, filterPorts, wellKnown } from '../lib/netutil'
  import { endProcessFlow } from '../lib/proc'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { Container, ListenPort } from '../lib/types'
  import Icon from './Icon.svelte'

  let query = $state('')
  let busy = $state<string | null>(null)
  const list = $derived(net.sockets ? filterPorts(net.sockets.listening, query) : [])
  const key = (p: ListenPort) => `${p.proto}/${p.port}/${p.pid}`

  // Contenedores para saber qué puertos publica Docker. Sin Docker, la lista queda vacía.
  let containers = $state.raw<Container[]>([])
  const loadContainers = () => backend.listContainers().then((l) => (containers = l), () => (containers = []))
  onMount(() => { void loadContainers() })
  // Se recarga cuando cambia el conjunto de puertos (p. ej. tras levantar un contenedor).
  let lastPorts = ''
  $effect(() => {
    const sig = net.sockets?.listening.map((p) => p.port).join(',') ?? ''
    if (sig !== lastPorts) {
      lastPorts = sig
      void loadContainers()
    }
  })
  const owner = (p: ListenPort) => containerForPort(p, containers)

  async function stopContainer(p: ListenPort, c: Container) {
    const ok = await confirmDialog({
      title: t('port.ctr.title'),
      message: t('port.ctr.msg', c.name, p.port),
      confirmLabel: t('act.stop'),
      danger: true,
    })
    if (!ok) return
    busy = key(p)
    try {
      await backend.containerAction(c.id, 'stop')
      void backend.networkRefresh()
      void loadContainers()
    } catch (e) {
      toast(t('act.failed', t('act.stop'), c.name, String(e instanceof Error ? e.message : e)))
    } finally {
      busy = null
    }
  }

  async function free(p: ListenPort) {
    busy = key(p)
    try {
      const done = await endProcessFlow(p.process || String(p.pid), p.pid, t('port.free.note', p.port, p.proto))
      if (done) void backend.networkRefresh()
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    } finally {
      busy = null
    }
  }
</script>

<div class="rtools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('port.search.ph')} aria-label={t('port.search')} />
  </label>
  {#if net.sockets}<p class="caption count">{t('port.count', net.sockets.listening.length)}</p>{/if}
</div>

{#if !net.sockets}
  <p class="muted">{t('net.loading')}</p>
{:else if net.sockets.listening.length === 0}
  <section class="rempty"><h2>{t('port.empty')}</h2></section>
{:else}
  <div class="rwrap">
    <ul class="rlist" style:--cols="110px minmax(0,1.2fr) 170px minmax(0,1.4fr) 56px" aria-label={t('net.sub.ports')}>
      {#each list as p (key(p))}
        {@const ctr = owner(p)}
        <li class="rrow">
          <div>
            <p class="num port">{p.port}<span class="proto">/{p.proto}</span></p>
            <p class="caption">{wellKnown(p.port)}</p>
          </div>
          <span class="caption num rsub" title={p.addrs.join('\n')}>{p.addrs.join(', ')}</span>
          <span><span class="pill" class:warn={p.exposed} title={p.exposed ? t('port.exposed.tip') : t('port.local.tip')}>{p.exposed ? t('port.exposed') : t('port.local')}</span></span>
          <div class="rsub">
            {#if ctr}<p class="rname"><Icon name="docker" size={15} /> {ctr.name}</p><p class="caption">{t('port.ctr.via', ctr.image)}</p>
            {:else if p.pid > 0}<p class="rname">{p.process || '–'}</p><p class="caption num">PID {p.pid}</p>
            {:else}<p class="muted" title={t('port.free.unknown')}>{t('port.unknown')}</p>{/if}
          </div>
          <div class="ractions">
            {#if ctr}
              <button type="button" class="icbtn danger" disabled={busy === key(p)} aria-label={t('port.ctr.aria', p.port, ctr.name)} title={t('port.ctr.stop')} onclick={() => stopContainer(p, ctr)}>
                {#if busy === key(p)}<span class="spinner"></span>{:else}<Icon name="stop" size={18} />{/if}
              </button>
            {:else}
              <button type="button" class="icbtn danger" disabled={!canFree(p) || busy === key(p)} aria-label={t('port.free.aria', p.port, p.proto, p.process || p.pid)} title={canFree(p) ? t('port.free') : t('port.free.unknown')} onclick={() => free(p)}>
                {#if busy === key(p)}<span class="spinner"></span>{:else}<Icon name="stop" size={18} />{/if}
              </button>
            {/if}
          </div>
        </li>
      {:else}
        <li class="rrow muted">{t('res.nomatch')}</li>
      {/each}
    </ul>
  </div>
{/if}

<style>
  .count { align-self: center; }
  .port { font-size: 16px; font-weight: 600; }
  .proto { color: var(--text-muted); font-weight: 400; }
  .rname :global(svg) { vertical-align: -2px; color: var(--text-muted); }
</style>
