<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type Key } from '../lib/i18n'

  let { onclose }: { onclose: () => void } = $props()
  let dialog: HTMLDialogElement
  const titleId = $props.id()

  const rows: { keys: string; label: Key }[] = [
    { keys: 'Ctrl + K', label: 'keys.palette' },
    { keys: 'Ctrl + 1–6', label: 'keys.tabs' },
    { keys: 'Ctrl + F', label: 'keys.find' },
    { keys: 'F5', label: 'keys.refresh' },
    { keys: '?', label: 'keys.help' },
    { keys: 'Ctrl + Q', label: 'keys.quit' },
  ]

  onMount(() => {
    dialog.showModal()
  })
</script>

<dialog bind:this={dialog} aria-labelledby={titleId} onclose={onclose}>
  <h1 id={titleId}>{t('keys.title')}</h1>
  <ul>
    {#each rows as r (r.keys)}
      <li>
        <span>{t(r.label)}</span>
        <kbd class="num">{r.keys}</kbd>
      </li>
    {/each}
  </ul>
  <form method="dialog">
    <button type="submit" class="btn">{t('close')}</button>
  </form>
</dialog>

<style>
  dialog {
    inline-size: min(26rem, calc(100% - 24px));
    padding: 20px;
    background: var(--surface); color: var(--text);
    border: 1px solid var(--outline-strong); border-radius: var(--radius);
  }
  dialog::backdrop { background: rgb(5 10 16 / 0.72); }
  h1 { font-size: 1.15rem; margin-block-end: 14px; }
  ul { display: grid; gap: 8px; }
  li { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 6px 0; border-block-start: 1px solid var(--outline); }
  li:first-child { border-block-start: 0; }
  kbd {
    padding: 3px 8px; font-size: var(--fs-caption);
    background: var(--surface-raised); border: 1px solid var(--outline-strong); border-radius: var(--radius-s);
  }
  form { display: flex; justify-content: end; margin-block-start: 16px; }
</style>
