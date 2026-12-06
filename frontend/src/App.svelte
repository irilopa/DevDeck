<script lang="ts">
  import { onMount } from 'svelte'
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
  import type { Snapshot, TabId, ThemeSetting } from './lib/types'

  let tab = $state<TabId>('dashboard')
  let snap = $state<Snapshot | null>(null)
  let snapError = $state('')
  let main: HTMLElement

  async function select(id: TabId) {
    if (id === tab) return
    const swap = () => {
      tab = id
      void backend.setActiveTab(id)
    }
    // El fundido es solo un extra: sin soporte o con movimiento reducido, cambio directo.
    const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches
    if (!document.startViewTransition || reduce) {
      swap()
    } else {
      main.style.viewTransitionName = 'main'
      const vt = document.startViewTransition(async () => {
        swap()
        await Promise.resolve()
      })
      await vt.finished.catch(() => {})
      main.style.viewTransitionName = ''
    }
    // Tras el cambio, el lector de pantalla y el teclado parten del nuevo título.
    main.querySelector<HTMLElement>('h1')?.setAttribute('tabindex', '-1')
    main.querySelector<HTMLElement>('h1')?.focus({ preventScroll: true })
  }

  function onkey(e: KeyboardEvent) {
    if (e.key === 'F5') {
      e.preventDefault() // sin esto el webview recargaría toda la página
      if (tab === 'services') window.dispatchEvent(new Event('devdeck:refresh'))
      else void (tab === 'docker' ? backend.dockerRefresh() : tab === 'network' ? backend.networkRefresh() : backend.refresh())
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
    const off5 = backend.onAlert((a) => toast(`${a.title}. ${a.body}`, 12000, 'error'))
    void backend.getState().then((st) => {
      applyTheme(st.theme)
      tab = (st.lastTab as TabId) || 'dashboard'
      void backend.setActiveTab(tab)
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
      {:else}
        <Settings />
      {/if}
    </div>
  </main>
</div>
<ConfirmHost />
<Toasts />

<style>
  .shell { display: flex; block-size: 100%; }
  main { flex: 1; min-inline-size: 0; overflow-y: auto; overscroll-behavior: contain; }
  .page { max-inline-size: 1320px; margin-inline: auto; padding: 24px 28px 40px; }
  :global(h1:focus) { outline: none; }
  @media (max-width: 880px) { .page { padding: 16px; } }
</style>
