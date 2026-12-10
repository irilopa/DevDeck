<script lang="ts">
  import { onMount, tick } from 'svelte'
  import Alerts from './components/Alerts.svelte'
  import CommandPalette from './components/CommandPalette.svelte'
  import ConfirmHost from './components/ConfirmHost.svelte'
  import Dashboard from './components/Dashboard.svelte'
  import Docker from './components/Docker.svelte'
  import NetworkTab from './components/NetworkTab.svelte'
  import Services from './components/Services.svelte'
  import Settings from './components/Settings.svelte'
  import Sidebar from './components/Sidebar.svelte'
  import Toasts from './components/Toasts.svelte'
  import { attachDocker } from './lib/docker.svelte'
  import { attachNet } from './lib/net.svelte'
  import { toast } from './lib/toast.svelte'
  import { applyTheme } from './lib/theme'
  import { backend } from './lib/session'
  import { t, type Key } from './lib/i18n'
  import type { AlertRecord, Snapshot, TabId } from './lib/types'

  let tab = $state<TabId>('dashboard')
  let snap = $state<Snapshot | null>(null)
  let snapError = $state('')
  let alertRecords = $state<AlertRecord[] | null>(null)
  let alertError = $state(false)
  let alertRequest = 0
  let main: HTMLElement
  let palette = $state(false)
  let servicesEnabled = $state(false)

  async function select(id: TabId) {
    if (id === tab) return
    tab = id
    void backend.setActiveTab(id)
    if (id === 'alerts') void refreshAlerts()
    await tick()
    main.scrollTop = 0
    const heading = main.querySelector<HTMLElement>('h1')
    heading?.setAttribute('tabindex', '-1')
    heading?.focus({ preventScroll: true })
  }

  async function refreshAlerts() {
    const request = ++alertRequest
    try {
      const records = await backend.alertHistory()
      if (request === alertRequest) {
        alertRecords = records
        alertError = false
      }
    } catch {
      if (request === alertRequest) alertError = true
    }
  }

  function refreshTab() {
    if (tab === 'services') window.dispatchEvent(new Event('devdeck:refresh'))
    else if (tab === 'alerts') void refreshAlerts()
    else void (tab === 'docker' ? backend.dockerRefresh() : tab === 'network' ? backend.networkRefresh() : backend.refresh())
  }

  function onkey(e: KeyboardEvent) {
    if (e.key === 'F5') {
      e.preventDefault() // sin esto el webview recargaría toda la página
      refreshTab()
    } else if (e.ctrlKey && e.key.toLowerCase() === 'k') {
      e.preventDefault()
      palette = true
    } else if (e.ctrlKey && e.key.toLowerCase() === 'f') {
      e.preventDefault()
      window.dispatchEvent(new Event('devdeck:find')) // lo atiende la pestaña que tenga búsqueda
    } else if (e.ctrlKey && e.key.toLowerCase() === 'q') {
      e.preventDefault()
      backend.quit()
    }
  }

  onMount(() => {
    const off1 = backend.onSnapshot((s) => {
      snap = s
      snapError = ''
    })
    const off2 = backend.onSnapshotError((m) => (snapError = m))
    const off3 = attachDocker(backend)
    const off4 = attachNet(backend)
    const off5 = backend.onAlert((a) => {
      toast(`${a.title}. ${a.body}`, 12000, a.critical ? 'critical' : 'warning')
      if (tab === 'alerts') void refreshAlerts()
    })
    // WebKit marca la página como oculta al minimizar o mandar la ventana a la
    // bandeja; mientras tanto no tiene sentido muestrear ni redibujar.
    const onvisibility = () => void backend.setVisible(!document.hidden)
    document.addEventListener('visibilitychange', onvisibility)
    void backend.getState().then((st) => {
      applyTheme(st.theme)
      servicesEnabled = st.servicesEnabled
      tab = (st.lastTab as TabId) || 'dashboard'
      void backend.setActiveTab(tab)
      if (tab === 'alerts') void refreshAlerts()
    })
    return () => {
      off1()
      off2()
      off3()
      off4()
      off5()
      document.removeEventListener('visibilitychange', onvisibility)
    }
  })
</script>

<svelte:window onkeydown={onkey} />
<svelte:head><title>{t('app')} · {t(`tab.${tab}` as Key)}</title></svelte:head>

<div class="shell">
  <Sidebar active={tab} onselect={select} />
  <main bind:this={main}>
    <div class="page">
      {#if tab === 'dashboard'}
        <Dashboard {snap} error={snapError} />
      {:else if tab === 'docker'}
        <Docker />
      {:else if tab === 'network'}
        <NetworkTab />
      {:else if tab === 'services'}
        <Services />
      {:else if tab === 'alerts'}
        <Alerts records={alertRecords} error={alertError} />
      {:else}
        <Settings />
      {/if}
    </div>
  </main>
</div>
<CommandPalette bind:open={palette} {servicesEnabled} goto={(id) => void select(id)} refresh={refreshTab} />
<ConfirmHost />
<Toasts />

<style>
  .shell { display: flex; block-size: 100%; }
  main { flex: 1; min-inline-size: 0; min-block-size: 0; overflow: auto; overscroll-behavior: contain; }
  .page { max-inline-size: 1400px; margin-inline: auto; padding: clamp(16px, 2.5vw, 36px) clamp(14px, 2.5vw, 36px) 40px; }
  :global(h1[tabindex='-1']:focus:not(:focus-visible)) { outline: none; }
  @media (max-width: 560px) { .shell { flex-direction: column; } }
</style>
