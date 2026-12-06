<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type Key } from '../lib/i18n'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { applyTheme } from '../lib/theme'
  import { toast } from '../lib/toast.svelte'
  import type { Settings, ThemeSetting } from '../lib/types'

  let saved = $state<Settings | null>(null)
  let form = $state<Settings | null>(null)
  let saving = $state(false)

  const dirty = $derived(!!saved && !!form && JSON.stringify(saved) !== JSON.stringify(form))
  const themes: ThemeSetting[] = ['system', 'dark', 'light']

  onMount(() => {
    void backend.getSettings().then((s) => { saved = s; form = { ...s } })
  })

  async function save(e: Event) {
    e.preventDefault()
    if (!form || saving) return
    saving = true
    try {
      const r = await backend.saveSettings(form)
      saved = r
      form = { ...r }
      applyTheme(r.theme)
      toast(t('set.saved'), 2500, 'info')
    } catch (err) {
      toast(t('set.save.failed', errText(err)))
    } finally {
      saving = false
    }
  }
  const reset = () => { if (saved) form = { ...saved }; if (saved) applyTheme(saved.theme) }
  // Vista previa del tema al elegirlo, sin guardar.
  $effect(() => { if (form) applyTheme(form.theme) })
</script>

<header class="head"><h1>{t('set.title')}</h1></header>

{#if form}
  <form onsubmit={save} class="form">
    <fieldset>
      <legend>{t('set.appearance')}</legend>
      <div class="row">
        <span class="lbl" id="lbl-theme">{t('set.theme')}</span>
        <div class="seg" role="radiogroup" aria-labelledby="lbl-theme">
          {#each themes as th (th)}
            <label class:on={form.theme === th}>
              <input type="radio" name="theme" value={th} bind:group={form.theme} />
              <span>{t(`set.theme.${th}` as Key)}</span>
            </label>
          {/each}
        </div>
      </div>
      <div class="row">
        <label class="lbl" for="refresh">{t('set.refresh')}<small>{t('set.refresh.hint')}</small></label>
        <div class="range"><input id="refresh" type="range" min="1" max="10" step="1" bind:value={form.refreshSeconds} /><output for="refresh">{t('set.refresh.unit', form.refreshSeconds)}</output></div>
      </div>
    </fieldset>

    <fieldset>
      <legend>{t('set.alerts')}</legend>
      <div class="row">
        <label class="lbl" for="notif">{t('set.notifications')}<small>{t('set.notifications.hint')}</small></label>
        <input id="notif" type="checkbox" class="switch" bind:checked={form.notifications} />
      </div>
      {#each [['cpu', 'set.thr.cpu'], ['ram', 'set.thr.ram'], ['disk', 'set.thr.disk']] as const as [k, label] (k)}
        <div class="row">
          <label class="lbl" for="thr-{k}">{t(label)}</label>
          <div class="range"><input id="thr-{k}" type="range" min="1" max="100" step="1" bind:value={form[k]} disabled={!form.notifications} /><output for="thr-{k}">{t('set.thr.unit', form[k])}</output></div>
        </div>
      {/each}
    </fieldset>

    <fieldset>
      <legend>{t('set.window')}</legend>
      <div class="row">
        <label class="lbl" for="tray">{t('set.tray')}<small>{form.trayAvailable ? t('set.tray.hint') : t('set.tray.unavailable')}</small></label>
        <input id="tray" type="checkbox" class="switch" bind:checked={form.minimizeToTray} disabled={!form.trayAvailable} />
      </div>
    </fieldset>

    <fieldset>
      <legend>{t('set.privacy')}</legend>
      <div class="row">
        <label class="lbl" for="pip">{t('set.publicip')}<small>{t('set.publicip.hint')}</small></label>
        <input id="pip" type="checkbox" class="switch" bind:checked={form.publicIpEnabled} />
      </div>
    </fieldset>

    <p class="caption path">{t('set.config', form.configPath)}</p>
    <div class="actions">
      <button type="button" class="btn" disabled={!dirty || saving} onclick={reset}>{t('set.reset')}</button>
      <button type="submit" class="btn primary" disabled={!dirty || saving}>{t('set.save')}</button>
    </div>
  </form>
{/if}

<style>
  .head { margin-block-end: 16px; }
  h1 { font-size: 20px; font-weight: 650; letter-spacing: -0.015em; }
  .form { display: grid; gap: 16px; max-inline-size: 760px; }
  fieldset { margin: 0; padding: 4px 16px 8px; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); }
  legend { padding: 0 6px; font-weight: 650; }
  .row { display: flex; align-items: center; justify-content: space-between; gap: 24px; padding: 10px 0; border-block-start: 1px solid var(--outline); min-block-size: var(--hit); }
  .row:first-of-type { border-block-start: 0; }
  .lbl { display: grid; gap: 2px; }
  .lbl small { color: var(--text-muted); font-size: var(--fs-caption); max-inline-size: 46ch; }
  .range { display: flex; align-items: center; gap: 12px; }
  .range input { inline-size: 180px; accent-color: var(--series-cpu); min-block-size: var(--hit); }
  output { min-inline-size: 4ch; text-align: end; font-variant-numeric: tabular-nums; }
  .switch { inline-size: 22px; block-size: 22px; accent-color: var(--series-cpu); flex: none; }
  .seg { display: inline-flex; padding: 3px; gap: 2px; border: 1px solid var(--outline-strong); border-radius: var(--radius-s); background: var(--surface); }
  .seg label { position: relative; display: grid; place-items: center; min-block-size: 38px; padding: 0 14px; border-radius: 6px; color: var(--text-muted); cursor: pointer; white-space: nowrap; }
  .seg label.on { background: var(--surface-raised); color: var(--text); font-weight: 550; }
  .seg input { position: absolute; inset: 0; opacity: 0; cursor: pointer; margin: 0; }
  .seg label:has(input:focus-visible), .switch:focus-visible, .range input:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }
  .path { color: var(--text-muted); }
  .actions { display: flex; justify-content: flex-end; gap: 8px; }
  .primary { background: color-mix(in oklab, var(--series-cpu) 22%, var(--surface)); border-color: var(--series-cpu); }
</style>
