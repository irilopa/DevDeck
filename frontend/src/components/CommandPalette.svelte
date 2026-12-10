<script lang="ts">
  import { tick } from 'svelte'
  import { confirmDialog } from '../lib/confirm.svelte'
  import { docker, type SubTab } from '../lib/docker.svelte'
  import { portHref, primaryAction, publishedPort } from '../lib/dockerutil'
  import { t, type Key } from '../lib/i18n'
  import { net, type NetSub } from '../lib/net.svelte'
  import { matchCommands, type Command } from '../lib/palette'
  import { errText } from '../lib/resource.svelte'
  import { backend } from '../lib/session'
  import { shortName } from '../lib/svcutil'
  import { toast } from '../lib/toast.svelte'
  import type { Container, Scope, ServiceUnit, TabId } from '../lib/types'

  interface Props {
    open: boolean
    servicesEnabled: boolean
    goto: (tab: TabId) => void
    refresh: () => void
  }
  let { open = $bindable(), servicesEnabled, goto, refresh }: Props = $props()

  let dlg: HTMLDialogElement
  let input = $state<HTMLInputElement>()
  let query = $state('')
  let active = $state(0)
  let containers = $state.raw<Container[]>([])
  let units = $state.raw<{ scope: Scope; u: ServiceUnit }[]>([])
  let loading = $state(false)

  const tabs: TabId[] = ['dashboard', 'docker', 'network', 'services', 'alerts', 'settings']
  const dockerSubs: SubTab[] = ['containers', 'images', 'volumes', 'networks', 'compose']
  const netSubs: NetSub[] = ['traffic', 'ports', 'conns', 'tools']

  // Al abrir: foco en la búsqueda y datos frescos de contenedores y servicios.
  $effect(() => {
    if (open && dlg && !dlg.open) {
      query = ''
      active = 0
      dlg.showModal()
      void tick().then(() => input?.focus())
      void load()
    }
  })

  async function load() {
    loading = true
    const jobs: Promise<unknown>[] = [backend.listContainers().then((l) => (containers = l), () => (containers = []))]
    if (servicesEnabled) {
      const scopes: Scope[] = ['system', 'user']
      jobs.push(Promise.all(scopes.map((scope) => backend.listServices(scope).then((l) => l.map((u) => ({ scope, u })), () => []))).then((r) => (units = r.flat())))
    }
    await Promise.all(jobs)
    loading = false
  }

  function close() {
    if (dlg?.open) dlg.close()
  }

  async function run(c: Command | undefined) {
    if (!c) return
    close()
    try {
      await c.run()
    } catch (e) {
      toast(errText(e))
    }
  }

  async function containerAct(c: Container, a: 'start' | 'stop' | 'restart' | 'unpause') {
    try {
      await backend.containerAction(c.id, a)
      toast(t('pal.done', c.name, t(`act.${a}` as Key)), 2500, 'info')
    } catch (e) {
      toast(t('act.failed', t(`act.${a}` as Key), c.name, errText(e)))
    }
  }

  async function restartService(scope: Scope, u: ServiceUnit) {
    const ok = await confirmDialog({
      title: t('svc.confirm.restart.title'),
      message: t('svc.confirm.restart.msg', u.name),
      confirmLabel: t('svc.act.restart'),
      danger: true,
    })
    if (!ok) return
    try {
      await backend.serviceAction(scope, u.name, 'restart')
      toast(t('svc.act.done', t('svc.act.restart'), shortName(u.name)), 2500, 'info')
    } catch (e) {
      const msg = errText(e)
      const label = t('svc.act.restart')
      toast(/autorizaci[oó]n/i.test(msg) ? t('svc.act.auth', label, u.name) : t('svc.act.failed', label, u.name, msg), 9000)
    }
  }

  const commands = $derived.by(() => {
    const out: Command[] = []
    for (const id of tabs) {
      if (id === 'services' && !servicesEnabled) continue
      out.push({ id: `tab:${id}`, group: 'nav', label: t('pal.goto', t(`tab.${id}` as Key)), run: () => goto(id) })
    }
    for (const s of dockerSubs) {
      out.push({ id: `dk:${s}`, group: 'nav', label: t('pal.goto.sub', t('tab.docker'), t(`sub.${s}` as Key)), run: () => { docker.sub = s; goto('docker') } })
    }
    for (const s of netSubs) {
      out.push({ id: `net:${s}`, group: 'nav', label: t('pal.goto.sub', t('tab.network'), t(`net.sub.${s}` as Key)), run: () => { net.sub = s; goto('network') } })
    }
    out.push({ id: 'app:refresh', group: 'app', label: t('pal.refresh'), keywords: 'f5 recargar', run: refresh })
    out.push({ id: 'app:quit', group: 'app', label: t('pal.quit'), keywords: 'cerrar ctrl+q', run: () => backend.quit() })

    for (const c of containers) {
      const hint = c.image
      out.push({
        id: `ctr:${c.id}:logs`, group: 'container', label: t('pal.ctr.logs', c.name), hint, keywords: c.project,
        run: () => { docker.sub = 'containers'; docker.openLogs = c.id; goto('docker') },
      })
      const main = primaryAction(c.state)
      out.push({ id: `ctr:${c.id}:${main}`, group: 'container', label: t('pal.ctr.act', t(`act.${main}` as Key), c.name), hint, keywords: c.project, run: () => containerAct(c, main) })
      if (c.state === 'running') {
        out.push({ id: `ctr:${c.id}:restart`, group: 'container', label: t('pal.ctr.act', t('act.restart'), c.name), hint, keywords: c.project, run: () => containerAct(c, 'restart') })
        for (const label of c.ports) {
          const p = publishedPort(label)
          if (!p) continue
          out.push({
            id: `ctr:${c.id}:open:${label}`, group: 'container', label: t('pal.ctr.open', String(p.port), c.name), hint: portHref(p), keywords: 'puerto navegador url',
            run: () => backend.openPort(p.host, p.port),
          })
        }
      }
    }
    for (const { scope, u } of units) {
      if (u.active !== 'active') continue
      out.push({
        id: `svc:${scope}:${u.name}`, group: 'service', label: t('pal.svc.restart', shortName(u.name)), hint: u.description,
        keywords: `${u.name} ${scope === 'user' ? 'usuario' : 'sistema'}`, run: () => restartService(scope, u),
      })
    }
    return out
  })

  const results = $derived(matchCommands(commands, query))
  $effect(() => {
    void query
    active = 0
  })

  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      if (!results.length) return
      active = (active + (e.key === 'ArrowDown' ? 1 : -1) + results.length) % results.length
      document.getElementById(`pal-${active}`)?.scrollIntoView({ block: 'nearest' })
    } else if (e.key === 'Enter') {
      e.preventDefault()
      void run(results[active])
    }
  }
</script>

<dialog bind:this={dlg} class="palette" aria-label={t('pal.title')} onclose={() => (open = false)}
  onclick={(e) => { if (e.target === dlg) close() }}>
  <div class="box">
    <input bind:this={input} bind:value={query} {onkeydown} type="text" role="combobox" aria-expanded="true" aria-controls="pal-list" aria-autocomplete="list"
      aria-activedescendant={results.length ? `pal-${active}` : undefined} placeholder={t('pal.ph')} aria-label={t('pal.ph')} autocomplete="off" spellcheck="false" />
    <ul id="pal-list" role="listbox" aria-label={t('pal.title')}>
      {#each results as c, i (c.id)}
        {#if i === 0 || results[i - 1].group !== c.group}
          <li role="presentation" class="group caption">{t(`pal.group.${c.group}` as Key)}</li>
        {/if}
        <li id="pal-{i}" role="option" aria-selected={i === active} class:active={i === active}
          onpointermove={() => (active = i)} onclick={() => run(c)} onkeydown={() => {}}>
          <span class="label">{c.label}</span>
          {#if c.hint}<span class="hint caption">{c.hint}</span>{/if}
        </li>
      {:else}
        <li role="presentation" class="empty muted">{loading ? t('pal.loading') : t('pal.empty', query)}</li>
      {/each}
    </ul>
    <p class="foot caption" aria-hidden="true">{t('pal.hint')}{#if loading} · {t('pal.loading')}{/if}</p>
  </div>
</dialog>

<style>
  .palette {
    inline-size: min(640px, calc(100vw - 32px));
    margin-block-start: 12vh; padding: 0;
    background: var(--surface-raised); color: var(--text);
    border: 1px solid var(--outline-strong); border-radius: var(--radius);
    box-shadow: 0 24px 64px rgb(0 0 0 / 0.45);
  }
  .palette::backdrop { background: rgb(4 6 10 / 0.5); }
  .box { display: grid; }
  input {
    inline-size: 100%; padding: 16px 18px; font: inherit; font-size: 16px;
    color: var(--text); background: transparent; border: 0; border-block-end: 1px solid var(--outline); outline: none;
  }
  ul { max-block-size: min(420px, 55vh); overflow: auto; margin: 0; padding: 6px; list-style: none; }
  .group { padding: 10px 12px 4px; color: var(--text-muted); }
  [role='option'] {
    display: flex; align-items: baseline; justify-content: space-between; gap: 16px;
    padding: 9px 12px; border-radius: var(--radius-s); cursor: pointer;
  }
  [role='option'].active { background: var(--accent-soft); }
  .label { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hint { flex: none; max-inline-size: 45%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text-muted); }
  .empty { padding: 16px 12px; }
  .foot { margin: 0; padding: 8px 18px; border-block-start: 1px solid var(--outline); color: var(--text-muted); }
</style>
