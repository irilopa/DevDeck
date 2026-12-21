<script lang="ts">
  import { bytes } from '../lib/format'
  import { t } from '../lib/i18n'
  import type { Proc } from '../lib/types'

  interface Props {
    caption: string
    rows: Proc[]
    metric: 'cpu' | 'ram' | 'both'
    onend: (p: Proc) => void
  }
  let { caption, rows, metric, onend }: Props = $props()
  const value = (p: Proc) =>
    metric === 'cpu' ? `${p.cpu.toFixed(1)} %`
    : metric === 'ram' ? bytes(p.rss)
    : `${p.cpu.toFixed(1)} % · ${bytes(p.rss)}`
</script>

<table>
  <caption class="sr-only">{caption}</caption>
  <thead class="sr-only">
    <tr>
      <th scope="col">{t('col.pid')}</th><th scope="col">{t('col.process')}</th>
      <th scope="col">{metric === 'ram' ? t('col.ram') : t('col.cpu')}</th><th scope="col">{t('col.action')}</th>
    </tr>
  </thead>
  <tbody>
    {#each rows as p (p.pid)}
      {@const showCmd = Boolean(p.cmdline && p.cmdline !== p.name)}
      <tr>
        <td class="num pid">{p.pid}</td>
        <td class="name" title={p.cmdline || p.name}>
          <span class="pname">{p.name}</span>
          {#if showCmd}<span class="cmd num caption">{p.cmdline}</span>{/if}
        </td>
        <td class="num val" class:wide={metric === 'both'}>{value(p)}</td>
        <td class="act">
          <button type="button" class="end" aria-label={t('proc.end.aria', p.name, p.pid)} title={t('proc.end')} onclick={() => onend(p)}>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
          </button>
        </td>
      </tr>
    {:else}
      <tr><td colspan="4" class="empty muted">{t('dash.top.empty')}</td></tr>
    {/each}
  </tbody>
</table>

<style>
  table { inline-size: 100%; border-collapse: collapse; table-layout: fixed; }
  tr + tr td { border-block-start: 1px solid var(--outline); }
  td { padding: 4px; block-size: var(--hit); vertical-align: middle; }
  .pid { inline-size: 64px; color: var(--text-muted); font-size: var(--fs-caption); }
  .name { overflow: hidden; }
  .pname, .cmd { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .cmd { font-size: 11px; color: var(--text-muted); }
  .val { inline-size: 88px; text-align: end; font-size: var(--fs-caption); }
  .val.wide { inline-size: 152px; }
  .act { inline-size: 44px; text-align: end; }
  .end {
    display: inline-flex; align-items: center; justify-content: center;
    inline-size: var(--hit); block-size: var(--hit);
    background: none; border: 0; border-radius: var(--radius-s);
    color: var(--text-muted); cursor: pointer;
  }
  .end:hover { background: color-mix(in oklab, var(--danger) 15%, transparent); color: var(--danger); }
  .empty { text-align: center; padding: 16px; }
</style>
