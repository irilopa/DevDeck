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
  import ShortcutsDialog from './components/ShortcutsDialog.svelte'
  import Sidebar from './components/Sidebar.svelte'
  import Toasts from './components/Toasts.svelte'
  import { attachDocker } from './lib/docker.svelte'
  import { registerTabSelector } from './lib/nav.svelte'
  import { attachNet } from './lib/net.svelte'
  import { setPins } from './lib/pins.svelte'
  import { toast } from './lib/toast.svelte'
  import { applyTheme } from './lib/theme'
  import { backend } from './lib/session'
  import { t, type Key } from './lib/i18n'
  import type { AlertRecord, Snapshot, TabId } from './lib/types'

  const TAB_ORDER: TabId[] = ['dashboard', 'docker', 'network', 'services', 'alerts', 'settings']

  let tab = $state<TabId>('dashboard')
  let snap = $state<Snapshot | null>(null)
  let snapError = $state('')
  let alertRecords = $state<AlertRecord[] | null>(null)
  let alertError = $state(false)
  let alertRequest = 0
  let servicesEnabled = $state(true)
  let paletteOpen = $state(false)
  let shortcutsOpen = $state(false)
  let main: HTMLElement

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

  registerTabSelector(select)

  function refreshCurrentTab() {
    if (tab === 'services') window.dispatchEvent(new Event('devdeck:refresh'))
    else if (tab === 'alerts') void refreshAlerts()
    else void (tab === 'docker' ? backend.dockerRefresh() : tab === 'network' ? backend.networkRefresh() : backend.refresh())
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

  function isEditable(el: Element | null): boolean {
    if (!el) return false
    const tag = el.tagName
    return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || (el as HTMLElement).isContentEditable
  }

  function onkey(e: KeyboardEvent) {
    const mod = e.ctrlKey || e.metaKey
    if (e.key === 'F5') {
      e.preventDefault() // sin esto el webview recargaría toda la página
      refreshCurrentTab()
    } else if (mod && e.key.toLowerCase() === 'k') {
      e.preventDefault()
      shortcutsOpen = false
      paletteOpen = !paletteOpen
    } else if (mod && e.key.toLowerCase() === 'f') {
      e.preventDefault()
      window.dispatchEvent(new Event('devdeck:find')) // lo atiende la pestaña que tenga búsqueda
    } else if (mod && e.key.toLowerCase() === 'q') {
      e.preventDefault()
      backend.quit()
    } else if (mod && !e.shiftKey && !e.altKey && e.key >= '1' && e.key <= '6') {
      const target = TAB_ORDER[Number(e.key) - 1]
      if (target) {
        e.preventDefault()
        void select(target)
      }
    } else if ((e.key === '?' && !mod && !isEditable(document.activeElement)) || (mod && e.key === '/')) {
      if (!document.querySelector('dialog[open]')) {
        e.preventDefault()
        shortcutsOpen = true
      }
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
    void backend.getState().then((st) => {
      applyTheme(st.theme)
      servicesEnabled = st.servicesEnabled
      setPins(st.pins)
      tab = (st.lastTab as TabId) || 'dashboard'
      void backend.setActiveTab(tab)
      if (tab === 'alerts') void refreshAlerts()
      if (st.configWarning) toast(t('cfg.corrupt.warn'), 10000, 'warning')
    })
    return () => {
      off1()
      off2()
      off3()
      off4()
      off5()
    }
  })
</script>

<svelte:window onkeydown={onkey} />
<svelte:head><title>{t('app')} · {t(`tab.${tab}` as Key)}</title></svelte:head>

<div class="shell">
  <Sidebar active={tab} onselect={select} onpalette={() => (paletteOpen = true)} onshortcuts={() => (shortcutsOpen = true)} />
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
        <Alerts records={alertRecords} error={alertError} oncleared={() => (alertRecords = [])} />
      {:else}
        <Settings />
      {/if}
    </div>
  </main>
</div>
{#if paletteOpen}
  <CommandPalette {servicesEnabled} onrefresh={refreshCurrentTab} onclose={() => (paletteOpen = false)} />
{/if}
{#if shortcutsOpen}
  <ShortcutsDialog onclose={() => (shortcutsOpen = false)} />
{/if}
<ConfirmHost />
<Toasts />

<style>
  .shell { display: flex; block-size: 100%; }
  main { flex: 1; min-inline-size: 0; min-block-size: 0; overflow: auto; overscroll-behavior: contain; }
  .page { max-inline-size: 1400px; margin-inline: auto; padding: clamp(16px, 2.5vw, 36px) clamp(14px, 2.5vw, 36px) 40px; }
  :global(h1[tabindex='-1']:focus:not(:focus-visible)) { outline: none; }
  @media (max-width: 560px) { .shell { flex-direction: column; } }
</style>
