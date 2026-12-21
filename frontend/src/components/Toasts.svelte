<script lang="ts">
  import { dismissToast, toasts } from '../lib/toast.svelte'
  import { t } from '../lib/i18n'
</script>

<div class="toasts" role="status" aria-live="polite">
  {#each toasts as item (item.id)}
    <div class="toast {item.kind}">
      <div class="body">
        {#if item.kind === 'critical' || item.kind === 'warning'}
          <strong>{t(item.kind === 'critical' ? 'alerts.critical' : 'alerts.warning')}</strong>
        {/if}
        <p>{item.text}</p>
      </div>
      <button
        type="button"
        class="dismiss"
        aria-label={t('toast.dismiss')}
        title={t('close')}
        onclick={() => dismissToast(item.id)}
      >
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
          <path d="M6 6l12 12M18 6L6 18" />
        </svg>
      </button>
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    inset-block-end: 16px;
    inset-inline-end: 16px;
    display: grid;
    gap: 8px;
    z-index: 10;
    max-inline-size: min(420px, calc(100vw - 32px));
    pointer-events: none;
  }
  .toast {
    pointer-events: auto;
    display: flex;
    align-items: flex-start;
    gap: 10px;
    padding: 10px 10px 10px 14px;
    background: var(--surface);
    border: 1px solid var(--danger);
    border-radius: var(--radius-s);
    box-shadow: var(--shadow-pop);
  }
  .toast.info { border-color: var(--outline-strong); }
  .toast.warning { border-color: var(--warn); }
  .body { flex: 1; min-inline-size: 0; padding-block: 2px; overflow-wrap: anywhere; }
  .toast strong { display: block; color: var(--danger); margin-block-end: 2px; }
  .toast.warning strong { color: var(--warn); }
  .dismiss {
    flex: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    inline-size: 28px;
    block-size: 28px;
    margin-block-start: -2px;
    background: none;
    border: 0;
    border-radius: var(--radius-s);
    color: var(--text-muted);
    cursor: pointer;
    transition: background 120ms var(--ease), color 120ms var(--ease);
  }
  .dismiss:hover { background: var(--surface-raised); color: var(--text); }
</style>
