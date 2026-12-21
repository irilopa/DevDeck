<script lang="ts">
  import { onMount } from 'svelte'
  import { confirmDialog } from '../lib/confirm.svelte'
  import { docker } from '../lib/docker.svelte'
  import { parsePublishedPort } from '../lib/dockerutil'
  import { t, type Key } from '../lib/i18n'
  import { goTab, openComposeLogs, openContainerDiagnosis, openContainerLogs, openServiceLogs } from '../lib/nav.svelte'
  import { net } from '../lib/net.svelte'
  import { canFree } from '../lib/netutil'
  import { endProcessFlow } from '../lib/proc'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { shortName } from '../lib/svcutil'
  import { toast } from '../lib/toast.svelte'
  import type { ComposeProject, Container, ServiceUnit, TabId } from '../lib/types'
  import Icon from './Icon.svelte'

  interface Props {
    servicesEnabled: boolean
    onrefresh: () => void
    onclose: () => void
  }
  let { servicesEnabled, onrefresh, onclose }: Props = $props()

  interface CmdItem {
    id: string
    category: string
    title: string
    subtitle: string
    icon: string
    keywords: string
    run: () => void | Promise<void>
  }

  let dialog: HTMLDialogElement
  let inputEl: HTMLInputElement
  let query = $state('')
  let activeIndex = $state(0)
  const titleId = $props.id()

  let containers = $state.raw<Container[]>(docker.containers ?? [])
  let composeProjects = $state.raw<ComposeProject[]>([])
  let serviceUnits = $state.raw<ServiceUnit[]>([])

  onMount(() => {
    dialog.showModal()
    inputEl?.focus()
    if (!docker.containers) {
      void backend.listContainers().then((cs) => (containers = cs)).catch(() => {})
    }
    void backend.listCompose().then((ps) => (composeProjects = ps)).catch(() => {})
    if (servicesEnabled) {
      void backend.listServices('system').then((us) => (serviceUnits = us)).catch(() => {})
    }
  })

  const allItems = $derived.by<CmdItem[]>(() => {
    const out: CmdItem[] = []
    const tabs: TabId[] = ['dashboard', 'docker', 'network', 'services', 'alerts', 'settings']
    for (const id of tabs) {
      const label = t(`tab.${id}` as Key)
      out.push({
        id: `nav:${id}`,
        category: t('cmd.cat.nav'),
        title: t('cmd.act.go', label),
        subtitle: label,
        icon: id,
        keywords: `ir pestaña tab ${id} ${label}`,
        run: () => goTab(id),
      })
    }
    out.push({
      id: 'nav:refresh',
      category: t('cmd.cat.nav'),
      title: t('cmd.act.refresh'),
      subtitle: 'F5',
      icon: 'restart',
      keywords: 'actualizar refrescar reload f5',
      run: () => onrefresh(),
    })

    for (const c of containers) {
      const running = c.state === 'running'
      out.push({
        id: `ctr:logs:${c.id}`,
        category: t('cmd.cat.container'),
        title: t('cmd.act.logs', c.name),
        subtitle: `${c.image} · ${c.status}`,
        icon: 'logs',
        keywords: `logs registros docker contenedor ${c.name} ${c.image} ${c.project}`,
        run: () => openContainerLogs(c),
      })
      out.push({
        id: `ctr:diag:${c.id}`,
        category: t('cmd.cat.container'),
        title: t('cmd.act.diag', c.name),
        subtitle: c.image,
        icon: 'diagnose',
        keywords: `diagnostico inspeccionar env variables ${c.name} ${c.image}`,
        run: () => openContainerDiagnosis(c),
      })
      if (running) {
        out.push({
          id: `ctr:term:${c.id}`,
          category: t('cmd.cat.container'),
          title: t('cmd.act.term', c.name),
          subtitle: 'docker exec -it',
          icon: 'terminal',
          keywords: `terminal shell bash exec ${c.name}`,
          run: () => backend.openTerminal(c.id).catch((e) => toast(errText(e))),
        })
        out.push({
          id: `ctr:restart:${c.id}`,
          category: t('cmd.cat.container'),
          title: t('cmd.act.restart', c.name),
          subtitle: c.image,
          icon: 'restart',
          keywords: `reiniciar restart docker ${c.name}`,
          run: () => backend.containerAction(c.id, 'restart').catch((e) => toast(errText(e))),
        })
        out.push({
          id: `ctr:stop:${c.id}`,
          category: t('cmd.cat.container'),
          title: t('cmd.act.stop', c.name),
          subtitle: c.image,
          icon: 'stop',
          keywords: `detener parar stop docker ${c.name}`,
          run: () => backend.containerAction(c.id, 'stop').catch((e) => toast(errText(e))),
        })
        for (const raw of c.ports) {
          const parsed = parsePublishedPort(raw)
          if (parsed?.url) {
            const url = parsed.url
            out.push({
              id: `ctr:port:${c.id}:${parsed.hostPort}`,
              category: t('cmd.cat.port'),
              title: t('cmd.act.openPort', url),
              subtitle: c.name,
              icon: 'external',
              keywords: `abrir navegador http puerto port ${parsed.hostPort} ${c.name}`,
              run: () => backend.openUrl(url).catch((e) => toast(errText(e))),
            })
          }
        }
      } else {
        out.push({
          id: `ctr:start:${c.id}`,
          category: t('cmd.cat.container'),
          title: t('cmd.act.start', c.name),
          subtitle: c.image,
          icon: 'play',
          keywords: `iniciar arrancar start docker ${c.name}`,
          run: () => backend.containerAction(c.id, 'start').catch((e) => toast(errText(e))),
        })
      }
    }

    for (const p of composeProjects) {
      out.push({
        id: `cmp:logs:${p.name}`,
        category: t('cmd.cat.compose'),
        title: t('cmd.act.logs', p.name),
        subtitle: p.services.join(' · '),
        icon: 'logs',
        keywords: `compose logs registros proyecto ${p.name} ${p.services.join(' ')}`,
        run: () => openComposeLogs(p),
      })
      out.push({
        id: `cmp:up:${p.name}`,
        category: t('cmd.cat.compose'),
        title: `${t('cmp.up')} · ${p.name}`,
        subtitle: p.workingDir || p.services.join(' · '),
        icon: 'play',
        keywords: `compose up levantar iniciar ${p.name}`,
        run: () => backend.composeAction(p.name, 'up').catch((e) => toast(errText(e))),
      })
      if (p.workingDir) {
        out.push({
          id: `cmp:folder:${p.name}`,
          category: t('cmd.cat.compose'),
          title: t('cmd.act.folder', p.name),
          subtitle: p.workingDir,
          icon: 'folder',
          keywords: `carpeta directorio abrir compose ${p.name} ${p.workingDir}`,
          run: () => backend.openProjectFolder(p.name).catch((e) => toast(errText(e))),
        })
      }
    }

    for (const p of net.sockets?.listening ?? []) {
      if (p.proto.toLowerCase() === 'tcp') {
        const scheme = p.port === 443 || p.port === 8443 ? 'https' : 'http'
        const url = `${scheme}://localhost:${p.port}`
        out.push({
          id: `port:open:${p.port}:${p.pid}`,
          category: t('cmd.cat.port'),
          title: t('cmd.act.openPort', url),
          subtitle: p.process ? `${p.process} (PID ${p.pid})` : `${p.port}/${p.proto}`,
          icon: 'external',
          keywords: `abrir puerto port localhost ${p.port} ${p.process}`,
          run: () => backend.openUrl(url).catch((e) => toast(errText(e))),
        })
      }
      if (canFree(p)) {
        out.push({
          id: `port:free:${p.proto}:${p.port}:${p.pid}`,
          category: t('cmd.cat.port'),
          title: t('cmd.act.freePort', `${p.port}/${p.proto}`),
          subtitle: `${p.process || 'PID'} (${p.pid})`,
          icon: 'stop',
          keywords: `liberar matar cerrar puerto port kill ${p.port} ${p.process}`,
          run: async () => {
            const done = await endProcessFlow(p.process || String(p.pid), p.pid, t('port.free.note', p.port, p.proto))
            if (done) void backend.networkRefresh()
          },
        })
      }
    }

    for (const u of serviceUnits) {
      const name = shortName(u.name)
      out.push({
        id: `svc:logs:${u.name}`,
        category: t('cmd.cat.service'),
        title: t('cmd.act.logs', name),
        subtitle: u.description || u.name,
        icon: 'logs',
        keywords: `servicio systemd journalctl logs ${u.name} ${name} ${u.description}`,
        run: () => openServiceLogs('system', u),
      })
      if (u.active === 'active') {
        out.push({
          id: `svc:restart:${u.name}`,
          category: t('cmd.cat.service'),
          title: t('cmd.act.restart', name),
          subtitle: u.name,
          icon: 'restart',
          keywords: `servicio systemd reiniciar restart ${u.name} ${name}`,
          run: async () => {
            const ok = await confirmDialog({
              title: t('svc.confirm.restart.title'),
              message: t('svc.confirm.restart.msg', u.name),
              confirmLabel: t('svc.act.restart'),
            })
            if (!ok) return
            try {
              await backend.serviceAction('system', u.name, 'restart')
              toast(t('svc.act.done', t('svc.act.restart'), name), 2500, 'info')
            } catch (e) {
              toast(errText(e))
            }
          },
        })
      }
    }

    return out
  })

  const filtered = $derived.by(() => {
    const terms = query.trim().toLowerCase().split(/\s+/).filter(Boolean)
    if (!terms.length) return allItems.slice(0, 30)
    return allItems
      .filter((item) => {
        const hay = `${item.title} ${item.subtitle} ${item.category} ${item.keywords}`.toLowerCase()
        return terms.every((term) => hay.includes(term))
      })
      .slice(0, 40)
  })

  $effect(() => {
    void query
    activeIndex = 0
  })

  function runItem(item: CmdItem) {
    dialog.close()
    onclose()
    void item.run()
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      if (filtered.length) activeIndex = (activeIndex + 1) % filtered.length
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      if (filtered.length) activeIndex = (activeIndex - 1 + filtered.length) % filtered.length
    } else if (e.key === 'Enter' && filtered[activeIndex]) {
      e.preventDefault()
      runItem(filtered[activeIndex])
    }
  }
</script>

<dialog bind:this={dialog} aria-labelledby={titleId} onclose={onclose} {onkeydown}>
  <h1 id={titleId} class="sr-only">{t('cmd.title')}</h1>
  <div class="bar">
    <Icon name="search" size={18} />
    <input bind:this={inputEl} type="search" bind:value={query} placeholder={t('cmd.search.ph')} aria-label={t('cmd.title')} autocomplete="off" spellcheck="false" />
  </div>
  <ul class="results" role="listbox" aria-label={t('cmd.title')}>
    {#each filtered as item, idx (item.id)}
      <li role="option" aria-selected={idx === activeIndex}>
        <button type="button" class="opt" class:active={idx === activeIndex} onmouseenter={() => (activeIndex = idx)} onclick={() => runItem(item)}>
          <span class="ico"><Icon name={item.icon} size={16} /></span>
          <span class="meta">
            <span class="title">{item.title}</span>
            <span class="sub caption">{item.subtitle}</span>
          </span>
          <span class="cat caption">{item.category}</span>
        </button>
      </li>
    {:else}
      <li class="empty muted">{t('cmd.empty')}</li>
    {/each}
  </ul>
  <p class="foot caption">{t('cmd.hint')}</p>
</dialog>

<style>
  dialog {
    inline-size: min(38rem, calc(100% - 24px));
    max-block-size: min(32rem, calc(100% - 32px));
    padding: 0;
    background: var(--surface); color: var(--text);
    border: 1px solid var(--outline-strong); border-radius: var(--radius);
    overflow: hidden;
  }
  dialog[open] { display: flex; flex-direction: column; }
  dialog::backdrop { background: rgb(5 10 16 / 0.72); }
  .bar {
    display: flex; align-items: center; gap: 10px;
    padding: 12px 16px;
    border-block-end: 1px solid var(--outline);
    color: var(--text-muted);
  }
  input {
    flex: 1; background: none; border: 0; outline: 0;
    color: var(--text); font: inherit; font-size: 15px;
  }
  .results {
    flex: 1; overflow: auto; overscroll-behavior: contain;
    padding: 6px;
  }
  .opt {
    display: flex; align-items: center; gap: 10px;
    inline-size: 100%; min-block-size: 44px; padding: 6px 10px;
    background: none; border: 1px solid transparent; border-radius: var(--radius-s);
    color: var(--text); text-align: start; cursor: pointer;
  }
  .opt.active { background: var(--accent-soft); border-color: color-mix(in oklab, var(--control-accent) 35%, transparent); }
  .ico { flex: none; color: var(--control-accent); display: inline-flex; }
  .meta { flex: 1; min-inline-size: 0; display: grid; }
  .title, .sub { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .title { font-weight: 550; }
  .cat { flex: none; padding: 2px 7px; background: var(--surface-raised); border: 1px solid var(--outline); border-radius: 999px; }
  .empty { padding: 24px; text-align: center; }
  .foot { padding: 8px 14px; border-block-start: 1px solid var(--outline); background: var(--rail); }
</style>
