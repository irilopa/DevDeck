<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type Key } from '../lib/i18n'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { maskValue } from '../lib/svcutil'
  import { toast } from '../lib/toast.svelte'
  import type { Container, ContainerDiagnosis as Diagnosis, EnvVar } from '../lib/types'
  import Icon from './Icon.svelte'

  let { container, onclose, onlogs }: {
    container: Container
    onclose: () => void
    onlogs: () => void
  } = $props()

  let dialog: HTMLDialogElement
  let details = $state<Diagnosis>()
  let error = $state('')
  let envQuery = $state('')
  let shown = $state<Record<string, boolean>>({})
  let revealed = $state<Record<string, string>>({})
  const titleId = $props.id()
  const healthLabels: Record<string, Key> = {
    healthy: 'diagnosis.health.healthy',
    unhealthy: 'diagnosis.health.unhealthy',
    starting: 'diagnosis.health.starting',
    none: 'diagnosis.health.none',
  }

  const envVisible = $derived(
    (details?.env ?? []).filter((v) => !envQuery.trim() || v.name.toLowerCase().includes(envQuery.trim().toLowerCase())),
  )

  onMount(() => {
    dialog.showModal()
    void backend.diagnoseContainer(container.id).then(
      (result) => { details = result },
      (err: unknown) => { error = t('diagnosis.error', err instanceof Error ? err.message : String(err)) },
    )
  })

  function close() {
    if (dialog.returnValue === 'logs') onlogs()
    onclose()
  }

  function stateLabel(state: string) {
    return t(`state.${state}` as Key) ?? state
  }

  async function resolveEnv(v: EnvVar): Promise<string> {
    if (!v.secret) return v.value
    if (v.name in revealed) return revealed[v.name]
    const val = await backend.revealContainerEnv(container.id, v.name)
    revealed[v.name] = val
    return val
  }

  async function toggleSecret(v: EnvVar) {
    if (shown[v.name]) {
      shown[v.name] = false
      return
    }
    try {
      await resolveEnv(v)
      shown[v.name] = true
    } catch (e) {
      toast(errText(e))
    }
  }

  async function copyEnv(v: EnvVar) {
    try {
      const val = await resolveEnv(v)
      await backend.copyText(val)
      toast(t('env.copied', v.name), 2500, 'info')
    } catch (e) {
      toast(errText(e))
    }
  }

  function displayEnv(v: EnvVar): string {
    if (!v.secret) return v.value
    if (shown[v.name]) return revealed[v.name] ?? ''
    return maskValue(revealed[v.name] || '••••••••••••')
  }

  const fmtDate = new Intl.DateTimeFormat('es', { dateStyle: 'short', timeStyle: 'medium' })
  function fmtTS(ts: string): string {
    if (!ts) return ''
    const d = new Date(ts)
    return Number.isNaN(d.getTime()) ? ts : fmtDate.format(d)
  }
</script>

<dialog bind:this={dialog} aria-labelledby={titleId} onclose={close}>
  <header>
    <h1 id={titleId}>{t('diagnosis.title', container.name)}</h1>
    <p class="muted">{container.image} <span class="num caption">{container.shortId}</span></p>
  </header>

  {#if details}
    <dl>
      <div><dt class="caption">{t('diagnosis.status')}</dt><dd>{stateLabel(details.state)}</dd></div>
      <div>
        <dt class="caption">{t('diagnosis.health')}</dt>
        <dd class:healthy={details.health === 'healthy'} class:unhealthy={details.health === 'unhealthy'}>
          {healthLabels[details.health || 'none'] ? t(healthLabels[details.health || 'none']) : details.health}
        </dd>
      </div>
      <div><dt class="caption">{t('diagnosis.restarts')}</dt><dd class="num">{details.restartCount}</dd></div>
      <div>
        <dt class="caption">{t('diagnosis.exit')}</dt>
        <dd class:num={details.exitCode != null}>{details.exitCode ?? t('diagnosis.exit.none')}</dd>
      </div>
      {#if details.startedAt}
        <div><dt class="caption">{t('diagnosis.started')}</dt><dd class="num">{fmtTS(details.startedAt)}</dd></div>
      {/if}
      {#if details.finishedAt}
        <div><dt class="caption">{t('diagnosis.finished')}</dt><dd class="num">{fmtTS(details.finishedAt)}</dd></div>
      {/if}
    </dl>
    {#if details.oomKilled}<p class="oom"><Icon name="warn" size={18} />{t('diagnosis.oom')}</p>{/if}
    {#if details.error}<p class="rerr">{details.error}</p>{/if}
    {#if details.command}
      <div class="extra">
        <p class="caption">{t('diagnosis.command')}</p>
        <code class="num cmd">{details.command}</code>
      </div>
    {/if}
    {#if details.networks?.length}
      <div class="extra">
        <p class="caption">{t('diagnosis.networks')}</p>
        <ul class="meta num">
          {#each details.networks as n (n.network)}
            <li><strong>{n.network}</strong>{n.ipv4 ? ` · ${n.ipv4}` : ''}{n.ipv6 ? ` · ${n.ipv6}` : ''}</li>
          {/each}
        </ul>
      </div>
    {/if}
    {#if details.mounts?.length}
      <div class="extra">
        <p class="caption">{t('diagnosis.mounts')}</p>
        <ul class="meta num">
          {#each details.mounts as m (m.destination)}
            <li>{m.source} → {m.destination} ({m.rw ? 'rw' : 'ro'})</li>
          {/each}
        </ul>
      </div>
    {/if}
    {#if details.env?.length}
      <div class="extra">
        <div class="env-head">
          <p class="caption">{t('diagnosis.env')} ({details.env.length})</p>
          {#if details.env.length > 4}
            <input class="env-filter" type="search" bind:value={envQuery} placeholder={t('diagnosis.env.search')} aria-label={t('diagnosis.env.search')} />
          {/if}
        </div>
        <ul class="env-list num">
          {#each envVisible as v (v.name)}
            <li class="env-row">
              <span class="env-name">{v.name}</span>
              <span class="env-val" title={v.secret && !shown[v.name] ? t('env.secret') : displayEnv(v)}>{displayEnv(v)}</span>
              <span class="env-acts">
                {#if v.secret}
                  <button type="button" class="btn mini" aria-pressed={!!shown[v.name]} onclick={() => toggleSecret(v)}>{shown[v.name] ? t('env.hide') : t('env.show')}</button>
                {/if}
                <button type="button" class="icbtn mini-ic" title={t('env.copy')} aria-label="{t('env.copy')}: {v.name}" onclick={() => copyEnv(v)}>
                  <Icon name="copy" size={14} />
                </button>
              </span>
            </li>
          {:else}
            <li class="muted">{t('res.nomatch')}</li>
          {/each}
        </ul>
      </div>
    {/if}
    {#if details.healthLog?.length}
      <div class="extra">
        <p class="caption">{t('diagnosis.healthlog')}</p>
        <ul class="hlogs num">
          {#each details.healthLog as h, idx (idx)}
            <li class:bad={h.exitCode !== 0}><span>[{h.exitCode}]</span> {h.output || '–'}</li>
          {/each}
        </ul>
      </div>
    {/if}
  {:else if error}
    <p class="rerr" role="alert">{error}</p>
  {:else}
    <p class="muted" role="status">{t('diagnosis.loading')}</p>
  {/if}

  <form method="dialog">
    <button class="btn" type="submit" value="close">{t('close')}</button>
    <button class="btn logs" type="submit" value="logs"><Icon name="logs" size={16} />{t('act.logs')}</button>
  </form>
</dialog>

<style>
  dialog { inline-size: min(40rem, calc(100% - 24px)); max-block-size: calc(100% - 24px); padding: 22px; background: var(--surface); color: var(--text); border: 1px solid var(--outline-strong); border-radius: var(--radius); overflow: auto; }
  dialog:modal { overscroll-behavior: contain; }
  dialog::backdrop { background: rgb(5 10 16 / 0.72); overflow: hidden; overscroll-behavior: contain; }
  header { margin-block-end: 16px; }
  h1 { font-size: 1.25rem; overflow-wrap: anywhere; }
  header p { margin-block-start: 4px; overflow-wrap: anywhere; }
  dl { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1px; border: 1px solid var(--outline); border-radius: var(--radius-s); overflow: hidden; background: var(--outline); }
  dl div { background: var(--surface-raised); padding: 12px; }
  dd { margin-block-start: 4px; font-weight: 600; overflow-wrap: anywhere; }
  .healthy { color: var(--ok); }
  .unhealthy { color: var(--danger); }
  .oom { display: flex; align-items: center; gap: 8px; color: var(--warn); margin-block-start: 12px; }
  p.rerr { margin-block-start: 12px; overflow-wrap: anywhere; }
  .extra { display: grid; gap: 6px; margin-block-start: 12px; }
  .cmd { display: block; padding: 8px 10px; background: var(--surface-raised); border: 1px solid var(--outline); border-radius: var(--radius-s); font-size: var(--fs-caption); overflow-wrap: anywhere; }
  .meta, .hlogs { display: grid; gap: 4px; padding: 8px 10px; background: var(--surface-raised); border: 1px solid var(--outline); border-radius: var(--radius-s); font-size: var(--fs-caption); overflow-wrap: anywhere; }
  .hlogs li.bad span { color: var(--danger); font-weight: 650; }
  .env-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
  .env-filter { padding: 4px 8px; font-size: var(--fs-caption); background: var(--bg); color: var(--text); border: 1px solid var(--outline-input); border-radius: var(--radius-s); inline-size: 170px; }
  .env-list { display: grid; max-block-size: 210px; overflow: auto; background: var(--surface-raised); border: 1px solid var(--outline); border-radius: var(--radius-s); font-size: var(--fs-caption); }
  .env-row { display: grid; grid-template-columns: minmax(110px, 0.42fr) minmax(0, 1fr) auto; align-items: center; gap: 8px; padding: 5px 10px; border-block-start: 1px solid var(--outline); }
  .env-row:first-child { border-block-start: 0; }
  .env-name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .env-val { color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .env-acts { display: flex; align-items: center; gap: 4px; }
  .mini { min-block-size: 28px; padding: 0 8px; font-size: 11px; }
  .mini-ic { min-block-size: 28px; inline-size: 28px; }
  form { display: flex; justify-content: end; flex-wrap: wrap; gap: 8px; margin-block-start: 20px; }
  .logs { border-color: color-mix(in oklab, var(--control-accent) 50%, var(--outline)); }
</style>
