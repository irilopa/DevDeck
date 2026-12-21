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
    axis?: (value: number) => string
    emphasis?: boolean
    timeLabels?: [string, string]
  }
  let { data, capacity, color, label, max = 100, grid = true, dot = true, axis, emphasis = false, timeLabels }: Props = $props()

  const gid = $props.id()
  let w = $state(0)
  let h = $state(0)

  const pts = $derived(seriesPoints(data, capacity, w, h, max, 3, dot ? 8 : 0))
  const line = $derived(linePath(pts))
  const area = $derived(emphasis ? areaPath(pts, h) : '')
  const head = $derived(pts.at(-1))
</script>

<div class="chart" role="img" aria-label={label} style:--c={color}>
  {#if axis}
    <div class="axis caption num" class:with-time={!!timeLabels} aria-hidden="true">
      {#each [max, max / 2, 0] as value}
        <span>{axis(value)}</span>
      {/each}
    </div>
  {/if}
  <div class="plot-col">
    <div class="plot" bind:clientWidth={w} bind:clientHeight={h}>
      {#if w > 0 && h > 0}
        <svg width={w} height={h} viewBox="0 0 {w} {h}" aria-hidden="true">
          {#if area}
            <defs>
              <linearGradient id="g-{gid}" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0" stop-color="var(--c)" stop-opacity="0.17" />
                <stop offset="1" stop-color="var(--c)" stop-opacity="0" />
              </linearGradient>
            </defs>
          {/if}
          {#if grid}
            {#each (axis ? [0, 0.5, 1] : [0.25, 0.5, 0.75]) as g (g)}
              <line x1="0" x2={w} y1={3 + (h - 6) * g} y2={3 + (h - 6) * g} class="grid" />
            {/each}
          {/if}
          {#if area}<path d={area} fill="url(#g-{gid})" />{/if}
          {#if line}<path d={line} class="line" />{/if}
          {#if dot && head}
            {#if emphasis}<circle cx={head.x} cy={head.y} r="7" class="halo" />{/if}
            <circle cx={head.x} cy={head.y} r="3.5" class="dot" />
          {/if}
        </svg>
      {/if}
    </div>
    {#if timeLabels}
      <div class="time-row caption num" aria-hidden="true">
        <span>{timeLabels[0]}</span><span>{timeLabels[1]}</span>
      </div>
    {/if}
  </div>
</div>

<style>
  .chart { display: flex; gap: 8px; align-items: stretch; inline-size: 100%; block-size: 100%; min-block-size: 32px; }
  .plot-col { flex: 1; min-inline-size: 0; display: flex; flex-direction: column; gap: 6px; }
  .plot { flex: 1; min-block-size: 0; position: relative; }
  .axis { display: flex; flex-direction: column; justify-content: space-between; align-items: end; line-height: 1; white-space: nowrap; }
  .axis.with-time { padding-block-end: 20px; }
  .time-row { display: flex; justify-content: space-between; align-items: center; line-height: 1; min-block-size: 14px; }
  svg { display: block; overflow: visible; }
  .grid { stroke: var(--outline); stroke-width: 1; stroke-dasharray: 2 5; }
  .line { fill: none; stroke: var(--c); stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
  .dot { fill: var(--c); }
  .halo { fill: var(--c); opacity: 0.18; }
</style>
