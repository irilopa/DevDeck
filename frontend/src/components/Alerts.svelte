<script lang="ts">
  import { confirmDialog } from '../lib/confirm.svelte'
  import { percent } from '../lib/format'
  import { t } from '../lib/i18n'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { AlertRecord } from '../lib/types'
  import Icon from './Icon.svelte'

  let { records, error, oncleared }: { records: AlertRecord[] | null; error: boolean; oncleared?: () => void } = $props()
  let clearing = $state(false)
  const date = new Intl.DateTimeFormat('es', { dateStyle: 'medium', timeStyle: 'short' })

  async function clearAll() {
    if (!records?.length || clearing) return
    const sure = await confirmDialog({
      title: t('alerts.clear.title'),
      message: t('alerts.clear.msg', records.length),
      confirmLabel: t('alerts.clear'),
      danger: true,
    })
    if (!sure) return
    clearing = true
    try {
      await backend.clearAlertHistory()
      oncleared?.()
      toast(t('alerts.cleared'), 2500, 'info')
    } catch (e) {
      toast(t('alerts.clear.failed', errText(e)))
    } finally {
      clearing = false
    }
  }
</script>

<header class="page-heading">
  <div>
    <h1>{t('alerts.title')}</h1>
    <p class="muted">{t('alerts.hint')}</p>
  </div>
  {#if records?.length}
    <button type="button" class="btn" disabled={clearing} onclick={clearAll}>
      <Icon name="clear" size={16} />{t('alerts.clear')}
    </button>
  {/if}
</header>

{#if error}
  <p class="rerr" role="alert">{t('alerts.error')}</p>
{/if}

{#if records?.length}
  <ol class="records" aria-label={t('alerts.title')}>
    {#each records as item (`${item.at}:${item.key}`)}
      <li class:critical={item.critical}>
        <div class="record-title">
          <span class="marker"><Icon name="alerts" size={18} /></span>
          <div>
            <h2>{item.label}</h2>
            <span class="severity caption">{t(item.critical ? 'alerts.critical' : 'alerts.warning')}</span>
            <time class="caption" datetime={new Date(item.at).toISOString()}>{date.format(item.at)}</time>
          </div>
        </div>
        {#if item.threshold > 0}
          <dl>
            <div><dt class="caption">{t('alerts.reading')}</dt><dd class="num reading">{percent(item.value, 1)}</dd></div>
            <div><dt class="caption">{t('alerts.threshold')}</dt><dd class="num">{percent(item.threshold)}</dd></div>
          </dl>
        {:else if item.detail}
          <p class="caption detail">{item.detail}</p>
        {/if}
      </li>
    {/each}
  </ol>
{:else if records}
  <section class="rempty">
    <span class="marker"><Icon name="alerts" size={22} /></span>
    <h2>{t('alerts.empty')}</h2>
    <p>{t('alerts.empty.hint')}</p>
  </section>
{:else if !error}
  <p class="muted" role="status">{t('alerts.loading')}</p>
{/if}

<style>
  .records { margin: 0; padding: 0; list-style: none; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); }
  li { --severity: var(--warn); display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 24px; padding: 14px var(--pad); }
  li.critical { --severity: var(--danger); }
  li + li { border-block-start: 1px solid var(--outline); }
  h2 { font-size: var(--fs-title); overflow-wrap: anywhere; }
  .record-title { display: flex; align-items: center; gap: 12px; min-inline-size: 0; }
  .marker { flex: none; inline-size: 40px; block-size: 40px; display: grid; place-items: center; border-radius: var(--radius-s); background: color-mix(in oklab, var(--severity, var(--warn)) 13%, var(--surface)); color: var(--severity, var(--warn)); }
  dl { display: flex; flex-wrap: wrap; gap: 12px 24px; }
  .reading, .severity { color: var(--severity); }
  .severity { margin-inline-end: 8px; font-weight: 650; }
  .detail { color: var(--text-muted); max-inline-size: 48ch; }
</style>
