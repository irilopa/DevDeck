<script lang="ts">
  import { t } from '../lib/i18n'
  import { net } from '../lib/net.svelte'
  import { filterConns } from '../lib/netutil'
  import Icon from './Icon.svelte'

  let query = $state('')
  let only = $state(true)
  const list = $derived(net.sockets ? filterConns(net.sockets.conns, query, only) : [])
</script>

<div class="rtools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:value={query} placeholder={t('port.search.ph')} aria-label={t('conn.search')} />
  </label>
  <button class="btn" type="button" aria-pressed={only} onclick={() => (only = !only)}>{t('conn.only')}</button>
  {#if net.sockets}<p class="caption count">{t('conn.count', list.length)}</p>{/if}
</div>

{#if !net.sockets}
  <p class="muted">{t('net.loading')}</p>
{:else if net.sockets.conns.length === 0}
  <section class="rempty"><h2>{t('conn.empty')}</h2></section>
{:else}
  {#if net.sockets.truncated}<p class="caption note">{t('conn.truncated', net.sockets.conns.length)}</p>{/if}
  <div class="rwrap">
    <ul class="rlist" style:--cols="minmax(0,1fr) minmax(0,1.3fr) minmax(0,1.3fr) 120px" aria-label={t('net.sub.conns')}>
      {#each list as c, i (i)}
        <li class="rrow">
          <div class="rsub"><p class="rname">{c.process || '–'}</p>{#if c.pid > 0}<p class="caption num">PID {c.pid}</p>{/if}</div>
          <span class="num rsub" title={c.local} aria-label={t('conn.col.local')}>{c.local}</span>
          <span class="num rsub" title={c.remote} aria-label={t('conn.col.remote')}>{c.remote}</span>
          <span><span class="pill" class:ok={c.state === 'ESTABLISHED'} aria-label={t('conn.col.state')}>{c.state}</span></span>
        </li>
      {:else}
        <li class="rrow muted">{t('res.nomatch')}</li>
      {/each}
    </ul>
  </div>
{/if}

<style>
  .count { align-self: center; }
  .note { margin-block-end: 8px; }
</style>
