<script lang="ts">
  import { t, type Key } from '../lib/i18n'
  import type { TabId } from '../lib/types'
  import Icon from './Icon.svelte'

  let { active, onselect }: { active: TabId; onselect: (id: TabId) => void } = $props()
  const tabs: TabId[] = ['dashboard', 'docker', 'network', 'services', 'settings']
</script>

<aside class="side">
  <div class="brand">
    <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true">
      <rect x="1" y="1" width="26" height="26" rx="7" fill="none" stroke="var(--series-cpu)" stroke-width="1.6" />
      <path d="M6 18l4-5 3 3 4-7 5 6" fill="none" stroke="var(--series-cpu)" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
    </svg>
    <span class="name">{t('app')}</span>
  </div>
  <nav aria-label={t('nav')}>
    <ul>
      {#each tabs as id (id)}
        <li>
          <button type="button" class="item" aria-current={active === id ? 'page' : undefined} onclick={() => onselect(id)}>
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
    padding: 16px 12px;
    background: var(--surface);
    border-inline-end: 1px solid var(--outline);
    inline-size: 216px;
  }
  .brand { display: flex; align-items: center; gap: 10px; padding: 4px 10px; }
  .name { font-size: var(--fs-title); font-weight: 650; letter-spacing: -0.01em; }
  ul { display: grid; gap: 4px; }
  .item {
    display: flex; align-items: center; gap: 12px;
    inline-size: 100%; min-block-size: var(--hit);
    padding: 0 12px;
    background: none; border: 0; border-radius: var(--radius-s);
    color: var(--text-muted); cursor: pointer; text-align: start;
    position: relative;
    transition: background 120ms var(--ease), color 120ms var(--ease);
  }
  .item:hover { background: var(--surface-raised); color: var(--text); }
  .item[aria-current='page'] { background: var(--surface-raised); color: var(--text); }
  .item[aria-current='page']::before {
    content: ''; position: absolute; inset-block: 10px; inset-inline-start: -12px;
    inline-size: 3px; border-radius: 0 3px 3px 0; background: var(--series-cpu);
  }
  .item[aria-current='page'] :global(svg) { color: var(--series-cpu); }

  @media (max-width: 880px) {
    .side { inline-size: 68px; align-items: center; }
    .name, .label { display: none; }
    .item { justify-content: center; padding: 0; inline-size: var(--hit); }
    .item[aria-current='page']::before { inset-inline-start: -12px; }
  }
</style>
