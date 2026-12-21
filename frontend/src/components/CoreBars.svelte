<script lang="ts">
  import { level } from '../lib/format'
  import { t } from '../lib/i18n'

  let { cores }: { cores: number[] } = $props()
  const desc = $derived(t('dash.cores.label', cores.map((c) => `${Math.round(c)} %`).join(', ')))
  const showIndex = $derived(cores.length <= 16)
</script>

<div class="cores" role="img" aria-label={desc} style:--n={Math.max(cores.length, 1)}>
  {#each cores as c, i (i)}
    <div class="core-col" title="{i}: {Math.round(c)} %">
      <div class="core">
        <div class="fill {level(c)}" style:block-size="{Math.min(Math.max(c, 0), 100)}%"></div>
      </div>
      {#if showIndex}<span class="idx num" aria-hidden="true">{i}</span>{/if}
    </div>
  {/each}
</div>

<style>
  .cores {
    display: grid;
    grid-template-columns: repeat(var(--n), minmax(0, 1fr));
    gap: min(6px, calc(48cqw / var(--n)));
  }
  .core-col {
    display: grid;
    gap: 4px;
    justify-items: stretch;
  }
  .core {
    display: flex; align-items: flex-end;
    block-size: 52px;
    background: var(--surface-raised);
    border: 1px solid color-mix(in oklab, var(--outline) 80%, transparent);
    border-radius: 4px; overflow: hidden;
    transition: border-color 120ms var(--ease);
  }
  .core-col:hover .core { border-color: var(--outline-input); }
  .fill {
    inline-size: 100%;
    min-block-size: 3px;
    border-radius: 2px;
    transition: block-size 180ms var(--ease);
  }
  .ok { background: color-mix(in oklab, var(--series-cpu) 85%, transparent); }
  .warn { background: var(--warn); }
  .danger { background: var(--danger); }
  .idx {
    text-align: center;
    font-size: 10px;
    line-height: 1;
    color: var(--text-muted);
  }
</style>
