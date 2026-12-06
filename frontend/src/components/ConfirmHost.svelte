<script lang="ts">
  import { confirmState } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'

  let dlg: HTMLDialogElement
  $effect(() => {
    if (confirmState.req && dlg && !dlg.open) dlg.showModal()
  })

  function onclose() {
    // Esc o gesto de cierre no establecen returnValue; '' significa "descartado".
    const ok = dlg.returnValue === 'ok'
    dlg.returnValue = ''
    const resolve = confirmState.resolve
    confirmState.req = null
    confirmState.resolve = null
    resolve?.(ok)
  }
</script>

<dialog bind:this={dlg} aria-labelledby="cd-title" aria-describedby="cd-msg" {onclose}>
  {#if confirmState.req}
    <form method="dialog">
      <h1 id="cd-title">{confirmState.req.title}</h1>
      <p id="cd-msg">{confirmState.req.message}</p>
      {#if confirmState.req.items?.length}
        <ul class="items num" aria-label={confirmState.req.title}>
          {#each confirmState.req.items as it}<li>{it}</li>{/each}
        </ul>
      {/if}
      <div class="actions">
        <!-- La acción segura lleva el foco inicial (guía de diálogos nativos). -->
        <!-- svelte-ignore a11y_autofocus -->
        <button value="cancel" class="btn" autofocus>{t('cancel')}</button>
        <button value="ok" class="btn" class:danger={confirmState.req.danger}>{confirmState.req.confirmLabel}</button>
      </div>
    </form>
  {/if}
</dialog>

<style>
  dialog {
    inline-size: min(440px, calc(100vw - 32px));
    padding: 24px;
    background: var(--surface-raised); color: var(--text);
    border: 1px solid var(--outline-strong); border-radius: var(--radius);
    box-shadow: 0 24px 64px rgb(0 0 0 / 0.45);
  }
  dialog:modal { overscroll-behavior: contain; }
  dialog::backdrop { background: rgb(4 6 10 / 0.6); overflow: hidden; overscroll-behavior: contain; }
  h1 { font-size: var(--fs-title); font-weight: 650; margin-block-end: 8px; }
  p { color: var(--text-muted); margin-block-end: 16px; }
  .items { max-block-size: 180px; overflow: auto; margin: 0 0 24px; padding: 8px 12px; list-style: none; background: var(--bg); border: 1px solid var(--outline); border-radius: var(--radius-s); font-size: var(--fs-caption); }
  .items li { padding: 2px 0; overflow-wrap: anywhere; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; }
  .btn {
    min-block-size: var(--hit); padding: 0 18px;
    background: var(--surface); border: 1px solid var(--outline-strong); border-radius: var(--radius-s);
    cursor: pointer; font-weight: 550;
  }
  .btn:hover { background: color-mix(in oklab, var(--surface) 80%, var(--text) 8%); }
  .btn.danger { background: var(--danger); border-color: transparent; color: var(--on-danger); }
  .btn.danger:hover { filter: brightness(1.08); background: var(--danger); }
</style>
