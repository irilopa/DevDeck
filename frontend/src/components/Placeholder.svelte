<script lang="ts">
  import { t, type Key } from '../lib/i18n'
  import type { TabId } from '../lib/types'
  import Icon from './Icon.svelte'

  let { tab }: { tab: TabId } = $props()
</script>

<section class="empty">
  <div class="mark"><Icon name={tab} size={28} /></div>
  <h1>{t(`tab.${tab}` as Key)}</h1>
  <p>{t('soon.body')}</p>
  <p class="caption">{t('soon.hint')}</p>
</section>

<style>
  .empty { display: grid; justify-items: center; align-content: center; gap: 8px; min-block-size: 60vh; text-align: center; color: var(--text-muted); }
  .mark { display: grid; place-items: center; inline-size: 64px; block-size: 64px; border: 1px dashed var(--outline-strong); border-radius: var(--radius); margin-block-end: 8px; color: var(--series-cpu); }
  h1 { font-size: var(--fs-title); color: var(--text); font-weight: 650; }
</style>
