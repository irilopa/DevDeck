<script lang="ts">
  import { onMount } from 'svelte'
  import { docker } from '../lib/docker.svelte'
  import { matchPortToContainer } from '../lib/dockerutil'
  import { t } from '../lib/i18n'
  import { openContainerDiagnosis, openContainerLogs } from '../lib/nav.svelte'
  import { net } from '../lib/net.svelte'
  import { canFree, filterPorts, wellKnown } from '../lib/netutil'
  import { endProcessFlow } from '../lib/proc'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { Container, ListenPort } from '../lib/types'
  import Icon from './Icon.svelte'

  let query = $state('')
  let busy = $state<string | null>(null)
  let fallbackContainers = $state.raw<Container[] | null>(null)
  const containers = $derived(docker.containers ?? fallbackContainers)
  const list = $derived(net.sockets ? filterPorts(net.sockets.listening, query) : [])
  const key = (p: ListenPort) => `${p.proto}/${p.port}/${p.pid}`

  onMount(() => {
    if (!docker.containers) {
      void backend.listContainers().then((cs) => (fallbackContainers = cs)).catch(() => {})
    }
  })

  function portUrl(p: ListenPort): string {
    const scheme = p.port === 443 || p.port === 8443 ? 'https' : 'http'
    return `${scheme}://localhost:${p.port}`
  }

  async function openPort(p: ListenPort) {
    try {
      await backend.openUrl(portUrl(p))
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }

  async function copyPort(p: ListenPort) {
    const addr = `localhost:${p.port}`
    try {
      await backend.copyText(addr)
      toast(t('port.copied', addr), 2000, 'info')
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }

  async function stopContainer(c: Container, p: ListenPort) {
    busy = key(p)
    try {
      await backend.containerAction(c.id, 'stop')
      toast(t('port.docker.stop', c.name), 2500, 'info')
      void backend.networkRefresh()
      void backend.listContainers().then((cs) => (fallbackContainers = cs)).catch(() => {})
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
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
    <ul class="rlist" style:--cols="138px minmax(0,1fr) 156px minmax(0,1.6fr) auto" aria-label={t('net.sub.ports')}>
      {#each list as p (key(p))}
        {@const ctr = matchPortToContainer(p, containers)}
        {@const isTcp = p.proto.toLowerCase() === 'tcp'}
        <li class="rrow">
          <div class="port-cell">
            <div class="port-top">
              {#if isTcp}
                <button type="button" class="port-open num" title={t('port.open', portUrl(p))} aria-label={t('port.open', portUrl(p))} onclick={() => openPort(p)}>
                  {p.port}<span class="proto">/{p.proto}</span><Icon name="external" size={13} />
                </button>
              {:else}
                <p class="num port">{p.port}<span class="proto">/{p.proto}</span></p>
              {/if}
              <button type="button" class="mini-copy" title={t('port.copy', `localhost:${p.port}`)} aria-label={t('port.copy', `localhost:${p.port}`)} onclick={() => copyPort(p)}>
                <Icon name="copy" size={13} />
              </button>
            </div>
            <p class="caption">{wellKnown(p.port)}</p>
          </div>
          <span class="caption num rsub" title={p.addrs.join('\n')}>{p.addrs.join(', ')}</span>
          <span><span class="pill" class:warn={p.exposed} title={p.exposed ? t('port.exposed.tip') : t('port.local.tip')}>{p.exposed ? t('port.exposed') : t('port.local')}</span></span>
          <div class="rsub proc-cell">
            {#if ctr}
              <div class="docker-hit">
                <button type="button" class="docker-link" title={t('port.docker.inspect', ctr.name)} onclick={() => openContainerDiagnosis(ctr)}>
                  <Icon name="docker" size={14} /><span>{t('port.docker', ctr.name)}</span>
                </button>
                {#if ctr.project}<span class="pill">{ctr.project}</span>{/if}
              </div>
              {#if p.pid > 0}<p class="caption num">{p.process || 'docker'} · PID {p.pid}</p>{/if}
            {:else if p.pid > 0}
              <p class="rname">{p.process || '–'}</p>
              <p class="caption num">PID {p.pid}</p>
            {:else}
              <p class="muted" title={t('port.free.unknown')}>{t('port.unknown')}</p>
            {/if}
          </div>
          <div class="ractions">
            {#if ctr}
              <button type="button" class="icbtn" title={t('port.docker.logs', ctr.name)} aria-label={t('port.docker.logs', ctr.name)} onclick={() => openContainerLogs(ctr)}>
                <Icon name="logs" size={16} />
              </button>
              <button type="button" class="icbtn danger" disabled={busy === key(p)} title={t('port.docker.stop', ctr.name)} aria-label={t('port.docker.stop', ctr.name)} onclick={() => stopContainer(ctr, p)}>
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
  .port-cell { min-inline-size: 0; }
  .port-top { display: flex; align-items: center; gap: 4px; }
  .port { font-size: 16px; font-weight: 600; }
  .port-open {
    display: inline-flex; align-items: center; gap: 4px;
    padding: 2px 6px; margin-inline-start: -6px; min-block-size: 30px;
    background: none; border: 0; border-radius: var(--radius-s);
    color: var(--control-accent); font-size: 15px; font-weight: 600; cursor: pointer;
  }
  .port-open:hover { background: var(--accent-soft); }
  .mini-copy {
    display: inline-flex; align-items: center; justify-content: center;
    inline-size: 26px; block-size: 26px;
    background: none; border: 0; border-radius: var(--radius-s);
    color: var(--text-muted); cursor: pointer;
  }
  .mini-copy:hover { background: var(--surface-raised); color: var(--text); }
  .proto { color: var(--text-muted); font-weight: 400; }
  .proc-cell { display: grid; gap: 2px; }
  .docker-hit { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }
  .docker-link {
    display: inline-flex; align-items: center; gap: 5px;
    padding: 2px 6px; margin-inline-start: -6px; min-block-size: 28px;
    background: none; border: 0; border-radius: var(--radius-s);
    color: var(--control-accent); font: inherit; font-weight: 600; cursor: pointer;
  }
  .docker-link:hover { background: var(--accent-soft); }
</style>
