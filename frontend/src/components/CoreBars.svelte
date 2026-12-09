<script lang="ts">
  import { level } from '../lib/format'
  import { t } from '../lib/i18n'

  let { cores }: { cores: number[] } = $props()
  const desc = $derived(t('dash.cores.label', cores.map((c) => `${Math.round(c)} %`).join(', ')))
</script>

<div class="cores" role="img" aria-label={desc} style:--n={Math.max(cores.length, 1)}>
  {#each cores as c, i (i)}
    <div class="core" title="{i}: {Math.round(c)} %">
      <div class="fill {level(c)}" style:block-size="{Math.max(c, 2)}%"></div>
    </div>
  {/each}
</div>

<style>
  .cores {
    display: grid;
    grid-template-columns: repeat(var(--n), minmax(0, 1fr));
    gap: min(4px, calc(40cqw / var(--n)));
    block-size: 56px;
  }
  .core {
    display: flex; align-items: flex-end;
    background: var(--surface-raised);
    border-radius: 3px; overflow: hidden;
  }
  .fill { inline-size: 100%; border-radius: 3px; }
  .ok { background: color-mix(in oklab, var(--series-cpu) 80%, transparent); }
  .warn { background: var(--warn); }
  .danger { background: var(--danger); }
</style>
