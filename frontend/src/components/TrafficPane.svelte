<script lang="ts">
  import { bytes } from '../lib/format'
  import { t } from '../lib/i18n'
  import { net } from '../lib/net.svelte'
  import { niceMax, rate } from '../lib/netutil'
  import Chart from './Chart.svelte'

  let showVirtual = $state(false)
  const snap = $derived(net.snap)
  const shown = $derived(snap?.ifaces.filter((i) => (showVirtual || !i.virtual) && !(i.loopback && !showVirtual)) ?? [])
  const cap = $derived(snap?.historyLen ?? 120)
  const secs = $derived((snap?.intervalSec ?? 2) * cap)
</script>

<div class="rtools">
  <button class="btn" type="button" aria-pressed={showVirtual} onclick={() => (showVirtual = !showVirtual)}>{t('net.show.virtual')}</button>
</div>

{#if !snap}
  <p class="muted">{net.error ? t('net.failed', net.error) : t('net.loading')}</p>
{:else if shown.length === 0}
  <p class="muted">{t('net.noiface')}</p>
{:else}
  <div class="rwrap"><div class="cards">
    {#each shown as i (i.name)}
      {@const scale = Math.max(niceMax(i.rxHist), niceMax(i.txHist))}
      <section class="card" class:off={!i.up} aria-labelledby="if-{i.name}">
        <header>
          <h2 id="if-{i.name}" class="num">{i.name}</h2>
          <span class="pill" class:ok={i.up && !i.loopback}>{i.loopback ? t('net.iface.loopback') : i.virtual ? t('net.iface.virtual') : i.up ? t('net.iface.up') : t('net.iface.down')}</span>
        </header>
        <p class="caption num addrs">{i.addrs.length ? i.addrs.join(' · ') : '–'}</p>
        <div class="lanes">
          <div class="lane" style:--c="var(--series-rx)">
            <p class="cap"><span class="lbl">↓ {t('net.down')}</span><span class="num val">{rate(i.rxRate)}</span></p>
            <div class="plot"><Chart data={i.rxHist} capacity={cap} color="var(--series-rx)" label={t('net.chart.rx', i.name, secs, rate(scale))} max={scale} axis={rate} dot={false} /></div>
          </div>
          <div class="lane" style:--c="var(--series-tx)">
            <p class="cap"><span class="lbl">↑ {t('net.up')}</span><span class="num val">{rate(i.txRate)}</span></p>
            <div class="plot"><Chart data={i.txHist} capacity={cap} color="var(--series-tx)" label={t('net.chart.tx', i.name, secs, rate(scale))} max={scale} axis={rate} dot={false} /></div>
          </div>
        </div>
        <p class="caption tot">{t('net.total')}: ↓ {bytes(i.rxBytes)} · ↑ {bytes(i.txBytes)}</p>
      </section>
    {/each}
  </div></div>
{/if}

<style>
  .cards { display: grid; gap: var(--gap); grid-template-columns: repeat(auto-fill, minmax(min(100%, 380px), 1fr)); }
  .card { display: grid; gap: 8px; padding: 16px; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); }
  .card.off { opacity: 0.6; }
  header { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
  h2 { font-size: var(--fs-title); font-weight: 650; }
  .addrs { overflow-wrap: anywhere; }
  .lanes { display: grid; gap: 12px; }
  .cap { display: flex; justify-content: space-between; align-items: baseline; }
  .lbl { color: var(--c); font-weight: 600; font-size: var(--fs-caption); }
  .val { font-size: 18px; }
  .plot { block-size: 64px; }
  .tot { color: var(--text-muted); }
</style>
