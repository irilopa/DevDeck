<script lang="ts">
  import { t, type Key } from '../lib/i18n'
  import type { TabId } from '../lib/types'
  import Icon from './Icon.svelte'

  let { active, onselect, onpalette, onshortcuts }: {
    active: TabId
    onselect: (id: TabId) => void
    onpalette: () => void
    onshortcuts: () => void
  } = $props()
  const tabs: TabId[] = ['dashboard', 'docker', 'network', 'services', 'alerts', 'settings']
</script>

<aside class="side">
  <div class="brand">
    <svg width="28" height="28" viewBox="0 0 64 64" aria-hidden="true">
      <defs>
        <linearGradient id="brand-pulse" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0%" stop-color="var(--series-cpu)" />
          <stop offset="100%" stop-color="var(--ok)" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="15" fill="var(--surface)" stroke="var(--outline-strong)" stroke-width="2.4" />
      <path d="M32 13L48 22L32 31L16 22Z" fill="var(--surface-raised)" stroke="var(--outline-input)" stroke-width="2" stroke-linejoin="round" />
      <path d="M16 30L32 39L48 30" fill="none" stroke="var(--outline-input)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
      <path d="M16 38L32 47L48 38" fill="none" stroke="var(--outline-strong)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
      <path d="M8 34H15L19 30.5L22.5 43.5L26 22.5L29.5 37L32 39.5L35.5 37L39 23.5L42.5 42.5L46 31L49.5 34H56" fill="none" stroke="url(#brand-pulse)" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round" />
    </svg>
    <span class="name">{t('app')}</span>
    <span class="current-label caption" aria-hidden="true">{t(`tab.${active}` as Key)}</span>
  </div>
  <nav aria-label={t('nav')}>
    <ul>
      {#each tabs as id, idx (id)}
        <li>
          <button type="button" class="item" aria-current={active === id ? 'page' : undefined} aria-label={t(`tab.${id}` as Key)} title={`${t(`tab.${id}` as Key)} (Ctrl+${idx + 1})`} onclick={() => onselect(id)}>
            <Icon name={id} />
            <span class="label">{t(`tab.${id}` as Key)}</span>
          </button>
        </li>
      {/each}
    </ul>
  </nav>
  <div class="foot">
    <button type="button" class="item util" aria-label={t('cmd.open')} title={t('cmd.open')} onclick={onpalette}>
      <Icon name="command" size={18} />
      <span class="label">{t('cmd.short')}</span>
      <kbd class="kbd">Ctrl+K</kbd>
    </button>
    <button type="button" class="item util" aria-label={t('keys.open')} title={t('keys.open')} onclick={onshortcuts}>
      <Icon name="keyboard" size={18} />
      <span class="label">{t('keys.short')}</span>
      <kbd class="kbd">?</kbd>
    </button>
  </div>
</aside>

<style>
  .side {
    display: flex; flex-direction: column; gap: 20px;
    padding: 22px 12px;
    background: var(--rail);
    border-inline-end: 1px solid var(--outline);
    inline-size: 204px;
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

  .foot { margin-block-start: auto; display: grid; gap: 4px; padding-block-start: 12px; border-block-start: 1px solid var(--outline); }
  .util { font-size: var(--fs-caption); gap: 8px; padding-inline: 10px; }
  .util .label { flex: 1; min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .kbd {
    flex: none;
    padding: 2px 6px; font-family: var(--font-num); font-size: 10.5px; line-height: 1.2;
    color: var(--text-muted);
    background: var(--surface); border: 1px solid var(--outline-strong); border-radius: 5px;
    box-shadow: inset 0 -1px 0 var(--outline);
  }

  @media (max-width: 820px) {
    .side { inline-size: 76px; padding-inline: 8px; align-items: center; }
    .name, .kbd { display: none; }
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
    .foot { display: none; }
  }
  @media (max-width: 360px) {
    .label { display: none; }
    .current-label { display: inline; border-inline-start: 1px solid var(--outline-strong); padding-inline-start: 10px; }
  }
</style>
