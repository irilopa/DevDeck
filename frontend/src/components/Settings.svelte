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
  let loadError = $state('')

  const dirty = $derived(!!saved && !!form && JSON.stringify(saved) !== JSON.stringify(form))
  const themes: ThemeSetting[] = ['system', 'dark', 'light']

  async function load() {
    loadError = ''
    try {
      saved = await backend.getSettings()
      form = clone(saved)
    } catch (err) {
      loadError = t('set.load.failed', errText(err))
    }
  }

  onMount(() => { void load() })

  async function save(e: Event) {
    e.preventDefault()
    if (!form || saving) return
    saving = true
    try {
      const r = await backend.saveSettings(form)
      saved = r
      form = clone(r)
      applyTheme(r.theme)
      toast(t('set.saved'), 2500, 'info')
    } catch (err) {
      toast(t('set.save.failed', errText(err)))
    } finally {
      saving = false
    }
  }
  const reset = () => { if (saved) form = clone(saved); if (saved) applyTheme(saved.theme) }
  // Copia profunda: diskMounts es un objeto y no debe compartirse con `saved`.
  const clone = (s: Settings): Settings => ({ ...s, diskMounts: { ...s.diskMounts }, mounts: [...s.mounts] })

  function setOwn(mount: string, own: boolean) {
    if (!form) return
    if (own) form.diskMounts[mount] = form.disk
    else delete form.diskMounts[mount]
  }
  // Vista previa del tema al elegirlo, sin guardar.
  $effect(() => { if (form) applyTheme(form.theme) })
</script>

<header class="page-heading"><h1>{t('set.title')}</h1></header>

{#if form}
  <form onsubmit={save} class="form">
    <fieldset>
      <legend>{t('set.appearance')}</legend>
      <div class="row">
        <span class="lbl" id="lbl-theme">{t('set.theme')}</span>
        <div class="segmented themes" role="radiogroup" aria-labelledby="lbl-theme">
          {#each themes as th (th)}
            <label>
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
      {#if form.mounts.length}
        <div class="row mounts">
          <div class="lbl">{t('set.thr.mounts')}<small>{t('set.thr.mounts.hint')}</small></div>
          <ul>
            {#each form.mounts as m (m)}
              {@const own = m in form.diskMounts}
              <li>
                <label class="mount"><input type="checkbox" class="switch" title={t('set.thr.mount.own')} checked={own} disabled={!form.notifications} onchange={(e) => setOwn(m, e.currentTarget.checked)} /><span class="num">{m}</span></label>
                {#if own}
                  <div class="range"><input type="range" min="1" max="100" step="1" aria-label={`${t('set.thr.disk')} ${m}`} bind:value={form.diskMounts[m]} disabled={!form.notifications} /><output>{t('set.thr.unit', form.diskMounts[m])}</output></div>
                {:else}
                  <span class="caption muted">{t('set.thr.mount.global', form.disk)}</span>
                {/if}
              </li>
            {/each}
          </ul>
        </div>
      {/if}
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
{:else if loadError}
  <p class="rerr" role="alert">{loadError}</p>
  <button type="button" class="btn" onclick={load}>{t('set.retry')}</button>
{:else}
  <p class="muted" role="status">{t('set.loading')}</p>
{/if}

<style>
  .form { display: grid; gap: 16px; max-inline-size: 760px; }
  fieldset { min-inline-size: 0; margin: 0; padding: 4px 16px 8px; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); }
  legend { padding: 0 6px; font-weight: 650; }
  .row { display: flex; align-items: center; justify-content: space-between; gap: 24px; padding: 10px 0; border-block-start: 1px solid var(--outline); min-block-size: var(--hit); }
  .row:first-of-type { border-block-start: 0; }
  .lbl { display: grid; gap: 2px; }
  .lbl small { color: var(--text-muted); font-size: var(--fs-caption); max-inline-size: 46ch; }
  .range { display: flex; align-items: center; gap: 12px; }
  .range input { inline-size: 180px; accent-color: var(--control-accent); min-block-size: var(--hit); }
  output { min-inline-size: 4ch; text-align: end; font-variant-numeric: tabular-nums; }
  .mounts { flex-direction: column; align-items: stretch; gap: 8px; }
  .mounts ul { display: grid; gap: 4px; margin: 0; padding: 0; list-style: none; }
  .mounts li { display: flex; align-items: center; justify-content: space-between; gap: 16px; min-block-size: var(--hit); }
  .mount { display: flex; align-items: center; gap: 10px; min-inline-size: 0; overflow-wrap: anywhere; }
  .switch { inline-size: 22px; block-size: 22px; accent-color: var(--control-accent); flex: none; }
  .path { color: var(--text-muted); overflow-wrap: anywhere; }
  .actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 8px; }
  .primary { background: color-mix(in oklab, var(--control-accent) 22%, var(--surface)); border-color: var(--control-accent); }
  @media (max-width: 560px) {
    fieldset { padding-inline: 12px; }
    .row { gap: 10px; }
    .row:not(:has(.switch)) { flex-direction: column; align-items: stretch; }
    .themes { align-self: start; }
    .range input { flex: 1; inline-size: auto; min-inline-size: 0; }
  }
</style>
