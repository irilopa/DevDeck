<script lang="ts">
  import { percent } from '../lib/format'
  import { t } from '../lib/i18n'
  import type { AlertRecord } from '../lib/types'
  import Icon from './Icon.svelte'

  let { records, error }: { records: AlertRecord[] | null; error: boolean } = $props()
  const date = new Intl.DateTimeFormat('es', { dateStyle: 'medium', timeStyle: 'short' })
</script>

<header class="page-heading">
  <div>
    <h1>{t('alerts.title')}</h1>
    <p class="muted">{t('alerts.hint')}</p>
  </div>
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
        <dl>
          <div><dt class="caption">{t('alerts.reading')}</dt><dd class="num reading">{percent(item.value, 1)}</dd></div>
          <div><dt class="caption">{t('alerts.threshold')}</dt><dd class="num">{percent(item.threshold)}</dd></div>
        </dl>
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
</style>
