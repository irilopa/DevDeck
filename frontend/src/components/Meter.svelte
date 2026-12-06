<script lang="ts">
  import { level } from '../lib/format'

  let { value, label }: { value: number; label: string } = $props()
  const v = $derived(Math.min(Math.max(value, 0), 100))
</script>

<div class="meter" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={Math.round(v)} aria-label={label}>
  <div class="fill {level(v)}" style:inline-size="{v}%"></div>
</div>

<style>
  .meter { block-size: 6px; border-radius: 3px; background: var(--surface-raised); overflow: hidden; }
  .fill { block-size: 100%; border-radius: 3px; }
  .ok { background: var(--ok); }
  .warn { background: var(--warn); }
  .danger { background: var(--danger); }
</style>
