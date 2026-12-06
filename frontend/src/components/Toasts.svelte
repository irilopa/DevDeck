<script lang="ts">
  import { toasts } from '../lib/toast.svelte'
</script>

<div class="toasts" role="status" aria-live="polite">
  {#each toasts as toast (toast.id)}
    <p class="toast" class:info={toast.kind === 'info'}>{toast.text}</p>
  {/each}
</div>

<style>
  .toasts { position: fixed; inset-block-end: 16px; inset-inline-end: 16px; display: grid; gap: 8px; z-index: 10; max-inline-size: min(420px, calc(100vw - 32px)); }
  .toast {
    padding: 12px 16px;
    background: var(--surface-raised); border: 1px solid var(--danger); border-radius: var(--radius-s);
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.35);
  }
  .toast.info { border-color: var(--outline-strong); }
</style>
