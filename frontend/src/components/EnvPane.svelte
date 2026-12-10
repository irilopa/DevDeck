<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { maskValue } from '../lib/svcutil'
  import { toast } from '../lib/toast.svelte'
  import type { EnvVar, ToolVersion } from '../lib/types'
  import Icon from './Icon.svelte'

  let env = $state.raw<EnvVar[] | null>(null)
  let tools = $state.raw<ToolVersion[] | null>(null)
  let error = $state('')
  let envError = $state('')
  let query = $state('')
  let shown = $state<Record<string, boolean>>({})
  let revealed = $state<Record<string, string>>({})

  const visible = $derived(env?.filter((v) => !query.trim() || v.name.toLowerCase().includes(query.trim().toLowerCase())) ?? [])

  async function loadTools() {
    tools = null
    try { tools = await backend.toolVersions() } catch (e) { error = errText(e); tools = [] }
  }
  onMount(() => {
    backend.listEnv().then((r) => (env = r), (e) => (envError = errText(e)))
    void loadTools()
  })

  async function resolveValue(v: EnvVar): Promise<string> {
    if (!v.secret) return v.value
    if (v.name in revealed) return revealed[v.name]
    const val = await backend.revealEnv(v.name)
    revealed[v.name] = val
    return val
  }

  async function toggleSecret(v: EnvVar) {
    if (shown[v.name]) {
      shown[v.name] = false
      return
    }
    try {
      await resolveValue(v)
      shown[v.name] = true
    } catch (e) {
      toast(errText(e))
    }
  }

  async function copy(v: EnvVar) {
    try {
      const val = await resolveValue(v)
      await backend.copyText(val)
      toast(t('env.copied', v.name), 2500, 'info')
    } catch (e) { toast(errText(e)) }
  }

  function displayValue(v: EnvVar): string {
    if (!v.secret) return v.value
    if (shown[v.name]) return revealed[v.name] ?? ''
    return maskValue(revealed[v.name] || '••••••••••••')
  }
</script>

{#if error}<p class="rerr" role="alert">{t('svc.failed', error)}</p>{/if}
<p class="caption note">{t('env.note')}</p>

<div class="cols">
  <section aria-labelledby="env-tools">
    <div class="sh"><h2 id="env-tools">{t('env.tools')}</h2>
      <button type="button" class="btn" onclick={loadTools}><Icon name="restart" size={16} />{t('env.refresh')}</button>
    </div>
    {#if !tools}
      <p class="muted loading"><span class="spinner" aria-hidden="true"></span> {t('env.loading')}</p>
    {:else}
      <ul class="rlist">
        {#each tools as tv (tv.name)}
          <li class="row" class:missing={!tv.found}>
            <span class="rname">{tv.name}</span>
            {#if tv.found}
              <span class="ver" title={tv.path}>{tv.version}</span>
            {:else}
              <span class="pill">{t('env.notfound')}</span>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </section>

  <section aria-labelledby="env-vars">
    <div class="sh"><h2 id="env-vars">{t('env.vars')}</h2></div>
    <label class="field">
      <Icon name="search" size={16} />
      <input type="search" bind:value={query} placeholder={t('env.search.ph')} aria-label={t('env.search')} />
    </label>
    {#if envError}
      <p class="rerr" role="alert">{t('svc.failed', envError)}</p>
    {:else if !env}
      <p class="muted loading" role="status"><span class="spinner" aria-hidden="true"></span> {t('env.loadingVars')}</p>
    {:else}
      <ul class="rlist vars">
        {#each visible as v (v.name)}
          <li class="row var">
            <span class="rname mono">{v.name}</span>
            <span class="val mono" title={v.secret && !shown[v.name] ? t('env.secret') : displayValue(v)}>{displayValue(v)}</span>
            <span class="acts">
              {#if v.secret}
                <button type="button" class="btn small" aria-pressed={!!shown[v.name]} onclick={() => toggleSecret(v)}>{shown[v.name] ? t('env.hide') : t('env.show')}</button>
              {/if}
              <button type="button" class="icbtn" title={t('env.copy')} aria-label="{t('env.copy')}: {v.name}" onclick={() => copy(v)}><Icon name="copy" size={16} /></button>
            </span>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
</div>

<style>
  .note { margin-block-end: 12px; }
  .cols { display: grid; gap: 24px; grid-template-columns: minmax(0, 1fr); }
  @media (min-width: 1000px) { .cols { grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); align-items: start; } }
  .sh { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-block-end: 8px; min-block-size: 40px; }
  h2 { font-size: var(--fs-title); font-weight: 650; }
  .loading { display: flex; align-items: center; gap: 8px; padding: 16px 0; }
  .row { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 8px 16px; border-block-start: 1px solid var(--outline); min-block-size: 44px; }
  .row:first-child { border-block-start: 0; }
  .row.missing .rname { color: var(--text-muted); font-weight: 450; }
  .ver { color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-inline-size: 0; }
  .field { margin-block-end: 8px; }
  .var { display: grid; grid-template-columns: minmax(120px, 0.4fr) minmax(0, 1fr) auto; }
  .mono { font-family: ui-monospace, 'JetBrains Mono', monospace; font-size: 13px; }
  .val { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text-muted); }
  .acts { display: flex; align-items: center; gap: 4px; }
  .small { min-block-size: 36px; padding-inline: 10px; font-size: var(--fs-caption); }
</style>
