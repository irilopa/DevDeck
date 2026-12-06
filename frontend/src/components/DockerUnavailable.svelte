<script lang="ts">
  import { backend } from '../lib/session'
  import { t } from '../lib/i18n'
  import { toast } from '../lib/toast.svelte'
  import type { DockerStatus } from '../lib/types'
  import Icon from './Icon.svelte'

  let { status }: { status: DockerStatus } = $props()

  const fix = $derived(
    status.code === 'permission' ? 'sudo usermod -aG docker $USER'
    : status.code === 'no-daemon' ? 'sudo systemctl start docker'
    : '',
  )
  const title = $derived(status.code === 'permission' ? t('dk.permission.title') : status.code === 'no-daemon' ? t('dk.nodaemon.title') : t('dk.unknown.title'))

  async function copy() {
    try {
      await backend.copyText(fix)
      toast(t('dk.copied'), 3000, 'info')
    } catch {
      /* sin portapapeles: el comando sigue visible para copiarlo a mano */
    }
  }
</script>

<section class="panel" role="alert" aria-labelledby="dk-title">
  <div class="icon"><Icon name="warn" size={26} /></div>
  <div class="body">
    <h2 id="dk-title">{title}</h2>

    {#if status.code === 'permission'}
      <p>{t('dk.permission.body')}</p>
    {:else if status.code === 'no-daemon'}
      <p>{t('dk.nodaemon.body', status.host)}</p>
    {:else}
      <p>{t('dk.unknown.body')}</p>
    {/if}

    {#if fix}
      <div class="cmd">
        <code class="num">{fix}</code>
        <button type="button" class="btn" onclick={copy}><Icon name="copy" size={16} />{t('dk.copy')}</button>
      </div>
    {/if}
    {#if status.code === 'permission'}<p class="muted">{t('dk.permission.after')}</p>{/if}
    {#if status.code === 'no-daemon'}<p class="muted">{t('dk.nodaemon.hint')}</p>{/if}
    {#if status.code === 'unknown' || status.detail}
      <pre class="detail num">{status.detail}</pre>
    {/if}
    <p class="caption retry"><span class="dot" aria-hidden="true"></span>{t('dk.retrying')}</p>
  </div>
</section>

<style>
  .panel { display: flex; gap: 16px; padding: 24px; background: var(--surface); border: 1px solid color-mix(in oklab, var(--warn) 45%, var(--outline)); border-radius: var(--radius); max-inline-size: 720px; }
  .icon { flex: none; display: grid; place-items: center; inline-size: 48px; block-size: 48px; border-radius: var(--radius-s); background: color-mix(in oklab, var(--warn) 16%, transparent); color: var(--warn); }
  .body { display: grid; gap: 12px; min-inline-size: 0; }
  h2 { font-size: var(--fs-title); font-weight: 650; }
  p { color: var(--text-muted); }
  .cmd { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
  code { padding: 10px 14px; background: var(--bg); border: 1px solid var(--outline); border-radius: var(--radius-s); font-size: var(--fs-body); user-select: all; }
  .detail { margin: 0; padding: 10px 12px; background: var(--bg); border-radius: var(--radius-s); color: var(--text-muted); font-size: var(--fs-caption); white-space: pre-wrap; overflow-wrap: anywhere; }
  .retry { display: flex; align-items: center; gap: 8px; }
  .dot { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--warn); }
</style>
