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
  <thead>
    <tr>
      <th scope="col" class="pid">{t('col.pid')}</th>
      <th scope="col" class="name">{t('col.process')}</th>
      <th scope="col" class="val" class:wide={metric === 'both'}>
        {metric === 'ram' ? t('col.ram') : metric === 'both' ? t('col.cpuRam') : t('col.cpu')}
      </th>
      <th scope="col" class="act"><span class="sr-only">{t('col.action')}</span></th>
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
  thead tr {
    background: color-mix(in oklab, var(--surface-raised) 55%, var(--surface));
    border-block-end: 1px solid var(--outline);
  }
  th {
    padding: 8px 6px;
    font-size: 11px; font-weight: 600;
    text-transform: uppercase; letter-spacing: 0.04em;
    color: var(--text-muted); text-align: start;
  }
  tbody tr { transition: background 100ms var(--ease); }
  tbody tr + tr td { border-block-start: 1px solid var(--outline); }
  tbody tr:hover { background: color-mix(in oklab, var(--surface-raised) 55%, transparent); }
  td { padding: 4px 6px; block-size: var(--hit); vertical-align: middle; }
  th:first-child, td:first-child { padding-inline-start: 14px; }
  th:last-child, td:last-child { padding-inline-end: 10px; }
  .pid { inline-size: 72px; color: var(--text-muted); font-size: var(--fs-caption); }
  .name { overflow: hidden; }
  .pname, .cmd { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pname { font-weight: 500; }
  .cmd { font-size: 11px; color: var(--text-muted); }
  .val { inline-size: 90px; text-align: end; font-size: var(--fs-caption); }
  .val.wide { inline-size: 158px; }
  th.val { text-align: end; }
  .act { inline-size: 52px; text-align: end; }
  .end {
    display: inline-flex; align-items: center; justify-content: center;
    inline-size: var(--hit); block-size: var(--hit);
    background: none; border: 0; border-radius: var(--radius-s);
    color: var(--text-muted); cursor: pointer;
    transition: background 120ms var(--ease), color 120ms var(--ease);
  }
  .end:hover { background: color-mix(in oklab, var(--danger) 15%, transparent); color: var(--danger); }
  .empty { text-align: center; padding: 20px 14px; }
</style>
