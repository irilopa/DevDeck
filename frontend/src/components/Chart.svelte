<script lang="ts">
  import { areaPath, linePath, seriesPoints } from '../lib/chart'

  interface Props {
    data: number[]
    capacity: number
    color: string // variable CSS, p. ej. 'var(--series-cpu)'
    label: string // descripción textual para lectores de pantalla
    max?: number
    grid?: boolean
    dot?: boolean
  }
  let { data, capacity, color, label, max = 100, grid = true, dot = true }: Props = $props()

  const gid = $props.id()
  let w = $state(0)
  let h = $state(0)

  const pts = $derived(seriesPoints(data, capacity, w, h, max, 3, dot ? 8 : 0))
  const line = $derived(linePath(pts))
  const area = $derived(areaPath(pts, h))
  const head = $derived(pts.at(-1))
</script>

<div class="chart" bind:clientWidth={w} bind:clientHeight={h} role="img" aria-label={label} style:--c={color}>
  {#if w > 0 && h > 0}
    <svg width={w} height={h} viewBox="0 0 {w} {h}" aria-hidden="true">
      <defs>
        <linearGradient id="g-{gid}" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="var(--c)" stop-opacity="0.34" />
          <stop offset="1" stop-color="var(--c)" stop-opacity="0" />
        </linearGradient>
      </defs>
      {#if grid}
        {#each [0.25, 0.5, 0.75] as g (g)}
          <line x1="0" x2={w} y1={h * g} y2={h * g} class="grid" />
        {/each}
      {/if}
      {#if area}<path d={area} fill="url(#g-{gid})" />{/if}
      {#if line}<path d={line} class="line" />{/if}
      {#if dot && head}
        <circle cx={head.x} cy={head.y} r="9" class="halo" />
        <circle cx={head.x} cy={head.y} r="3.5" class="dot" />
      {/if}
    </svg>
  {/if}
</div>

<style>
  .chart { inline-size: 100%; block-size: 100%; min-block-size: 48px; position: relative; }
  svg { display: block; overflow: visible; }
  .grid { stroke: var(--outline); stroke-width: 1; stroke-dasharray: 2 5; }
  .line { fill: none; stroke: var(--c); stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
  .dot { fill: var(--c); }
  .halo { fill: var(--c); opacity: 0.22; transform-box: fill-box; transform-origin: center; }
  @keyframes pulse { 50% { transform: scale(1.6); opacity: 0.06; } }
</style>
