<script lang="ts">
  import { t, type Key } from '../lib/i18n'
  import type { TabId } from '../lib/types'
  import Icon from './Icon.svelte'

  let { active, onselect }: { active: TabId; onselect: (id: TabId) => void } = $props()
  const tabs: TabId[] = ['dashboard', 'docker', 'network', 'services', 'alerts', 'settings']
</script>

<aside class="side">
  <div class="brand">
    <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true">
      <rect x="1" y="1" width="26" height="26" rx="7" fill="none" stroke="var(--control-accent)" stroke-width="1.6" />
      <path d="M6 18l4-5 3 3 4-7 5 6" fill="none" stroke="var(--control-accent)" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
    </svg>
    <span class="name">{t('app')}</span>
    <span class="current-label caption" aria-hidden="true">{t(`tab.${active}` as Key)}</span>
  </div>
  <nav aria-label={t('nav')}>
    <ul>
      {#each tabs as id (id)}
        <li>
          <button type="button" class="item" aria-current={active === id ? 'page' : undefined} aria-label={t(`tab.${id}` as Key)} title={t(`tab.${id}` as Key)} onclick={() => onselect(id)}>
            <Icon name={id} />
            <span class="label">{t(`tab.${id}` as Key)}</span>
          </button>
        </li>
      {/each}
    </ul>
  </nav>
</aside>

<style>
  .side {
    display: flex; flex-direction: column; gap: 20px;
    padding: 22px 12px;
    background: var(--rail);
    border-inline-end: 1px solid var(--outline);
    inline-size: 188px;
    flex: none;
  }
  .brand { display: flex; align-items: center; gap: 10px; padding: 4px 10px 17px; border-block-end: 1px solid var(--outline); }
  .name { font-size: 17px; font-weight: 720; letter-spacing: -0.035em; }
  .current-label { display: none; }
  ul { display: grid; gap: 4px; }
  .item {
    display: flex; align-items: center; gap: 12px;
    inline-size: 100%; min-block-size: var(--hit);
    padding: 0 12px;
    background: none; border: 1px solid transparent; border-radius: var(--radius-s);
    color: var(--text-muted); cursor: pointer; text-align: start;
    position: relative;
    transition: background 120ms var(--ease), color 120ms var(--ease);
  }
  .item:hover { background: var(--surface-raised); color: var(--text); }
  .item[aria-current='page'] { background: var(--accent-soft); border-color: color-mix(in oklab, var(--control-accent) 22%, transparent); color: var(--text); font-weight: 600; }
  .item[aria-current='page']::before {
    content: ''; position: absolute; inset-block: 10px; inset-inline-start: -13px;
    inline-size: 3px; border-radius: 0 3px 3px 0; background: var(--control-accent);
  }
  .item[aria-current='page'] :global(svg) { color: var(--control-accent); }

  @media (max-width: 820px) {
    .side { inline-size: 76px; padding-inline: 8px; align-items: center; }
    .name { display: none; }
    .item { display: grid; justify-items: center; justify-content: center; align-content: center; gap: 2px; padding: 2px; inline-size: 54px; }
    .label { font-size: 9px; line-height: 1.15; }
  }
  @media (max-width: 560px) {
    .side { inline-size: 100%; gap: 4px; padding: 6px 12px; border-inline-end: 0; border-block-end: 1px solid var(--outline); }
    .brand { border: 0; padding: 2px 6px; align-self: start; }
    .brand svg { inline-size: 23px; block-size: 23px; }
    .name { display: inline; }
    nav { inline-size: 100%; }
    ul { display: grid; grid-template-columns: repeat(6, minmax(44px, 1fr)); gap: 0; padding: 2px; overflow-x: auto; }
    .item { inline-size: 100%; }
    .item[aria-current='page']::before { display: none; }
  }
  @media (max-width: 360px) {
    .label { display: none; }
    .current-label { display: inline; border-inline-start: 1px solid var(--outline-strong); padding-inline-start: 10px; }
  }
</style>
