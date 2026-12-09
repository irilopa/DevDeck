<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type Key } from '../lib/i18n'
  import { backend } from '../lib/session'
  import type { Container, ContainerDiagnosis as Diagnosis } from '../lib/types'
  import Icon from './Icon.svelte'

  let { container, onclose, onlogs }: {
    container: Container
    onclose: () => void
    onlogs: () => void
  } = $props()

  let dialog: HTMLDialogElement
  let details = $state<Diagnosis>()
  let error = $state('')
  const titleId = $props.id()
  const healthLabels: Record<string, Key> = {
    healthy: 'diagnosis.health.healthy',
    unhealthy: 'diagnosis.health.unhealthy',
    starting: 'diagnosis.health.starting',
    none: 'diagnosis.health.none',
  }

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
    </dl>
    {#if details.oomKilled}<p class="oom"><Icon name="warn" size={18} />{t('diagnosis.oom')}</p>{/if}
    {#if details.error}<p class="rerr">{details.error}</p>{/if}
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
  dialog { inline-size: min(32rem, calc(100% - 24px)); max-block-size: calc(100% - 24px); padding: 22px; background: var(--surface); color: var(--text); border: 1px solid var(--outline-strong); border-radius: var(--radius); overflow: auto; }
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
  form { display: flex; justify-content: end; flex-wrap: wrap; gap: 8px; margin-block-start: 20px; }
  .logs { border-color: color-mix(in oklab, var(--control-accent) 50%, var(--outline)); }
</style>
