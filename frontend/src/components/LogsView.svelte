<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte'
  import { backend } from '../lib/session'
  import { t, type Key } from '../lib/i18n'
  import { appendLines, highlight, levelsOf, logFileName, matches, MAX_LINES, MAX_RENDER, shortTime, toPlainText, type Level } from '../lib/logs'
  import { toast } from '../lib/toast.svelte'
  import type { LogBatch, LogLine } from '../lib/types'
  import Icon from './Icon.svelte'

  interface Props {
    title: string
    subtitle: string
    /** Nombre usado en la etiqueta accesible y en el fichero guardado. */
    name: string
    open: (tail: number) => Promise<string>
    onclose: () => void
  }
  let { title, subtitle, name, open, onclose }: Props = $props()

  // $state.raw: hasta 5000 objetos de línea no necesitan proxies reactivos.
  let lines = $state.raw<LogLine[]>([])
  let query = $state('')
  let onlyMatches = $state(false)
  let auto = $state(true)
  /** Nivel mínimo que se muestra (0 = todas las líneas). */
  let minLevel = $state<Level>(0)
  /** Líneas recibidas en total y las que había al pausar el seguimiento. */
  let received = $state(0)
  let receivedAtPause = $state(0)
  let ended = $state(false)
  let streamError = $state('')
  let startError = $state('')
  let searchEl: HTMLInputElement
  let bodyEl: HTMLDivElement

  let stream = ''
  // Los primeros lotes pueden llegar antes de que StartLogs devuelva su id.
  let pending: LogBatch[] = []
  let alive = true

  const levels = $derived(minLevel ? levelsOf(lines) : [])
  const visible = $derived.by(() => {
    const q = onlyMatches ? query.trim() : ''
    if (!q && !minLevel) return lines
    return lines.filter((l, i) => (!minLevel || levels[i] >= minLevel) && (!q || matches(l, q)))
  })
  const fresh = $derived(auto ? 0 : received - receivedAtPause)
  const levelOpts: { v: Level; k: Key }[] = [
    { v: 0, k: 'logs.level.all' }, { v: 3, k: 'logs.level.warn' }, { v: 4, k: 'logs.level.error' },
  ]
  const shown = $derived(visible.length > MAX_RENDER ? visible.slice(visible.length - MAX_RENDER) : visible)
  const hits = $derived(query.trim() ? lines.reduce((n, l) => n + (matches(l, query) ? 1 : 0), 0) : 0)

  function apply(b: LogBatch) {
    lines = appendLines(lines, b.lines, MAX_LINES)
    received += b.lines.length
  }

  async function scrollToEnd() {
    await tick()
    if (auto && bodyEl) bodyEl.scrollTop = bodyEl.scrollHeight
  }
  $effect(() => {
    void shown.length
    void scrollToEnd()
  })

  function onscroll() {
    // Subir con la rueda desactiva el seguimiento; volver al final lo reactiva.
    const atBottom = bodyEl.scrollHeight - bodyEl.scrollTop - bodyEl.clientHeight < 24
    setAuto(atBottom)
  }
  function setAuto(on: boolean) {
    if (on === auto) return
    auto = on
    if (on) void scrollToEnd()
    else receivedAtPause = received
  }

  onMount(() => {
    const offLogs = backend.onDockerLogs((b) => {
      if (!stream) pending.push(b)
      else if (b.stream === stream) apply(b)
    })
    const offEnd = backend.onDockerLogsEnd((e) => {
      if (e.stream !== stream) return
      ended = true
      if (e.error) streamError = e.error
    })
    const onfind = () => {
      searchEl?.focus()
      searchEl?.select()
    }
    window.addEventListener('devdeck:find', onfind)

    open(500)
      .then((id) => {
        if (!alive) {
          void backend.stopLogs(id)
          return
        }
        stream = id
        pending.filter((b) => b.stream === id).forEach(apply)
        pending = []
      })
      .catch((e) => (startError = t('logs.open.error', String(e instanceof Error ? e.message : e))))

    return () => {
      offLogs()
      offEnd()
      window.removeEventListener('devdeck:find', onfind)
    }
  })
  onDestroy(() => {
    alive = false
    if (stream) void backend.stopLogs(stream)
  })

  /** Texto seleccionado dentro del registro, si lo hay. */
  function selectedText(): string {
    const sel = window.getSelection()
    if (!sel || sel.isCollapsed || !bodyEl || !sel.rangeCount) return ''
    const r = sel.getRangeAt(0)
    if (!bodyEl.contains(r.commonAncestorContainer)) return ''
    return sel.toString()
  }
  async function copy() {
    try {
      const sel = selectedText()
      if (sel) {
        await backend.copyText(sel)
        toast(t('logs.copied.sel'), 2500, 'info')
        return
      }
      await backend.copyText(toPlainText(visible))
      toast(t('logs.copied', visible.length), 2500, 'info')
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }
  async function save() {
    try {
      const path = await backend.saveText(logFileName(name), toPlainText(lines))
      if (path) toast(t('logs.saved', path), 4000, 'info')
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }
  function onkey(e: KeyboardEvent) {
    if (e.key === 'Escape' && document.activeElement === searchEl && query) {
      query = ''
      e.stopPropagation()
    } else if (e.key === 'Escape' && !document.querySelector('dialog[open]')) {
      onclose()
    }
  }
</script>

<svelte:window onkeydown={onkey} />

<header class="top">
  <button type="button" class="btn back" onclick={onclose} aria-label={t('logs.back')} title={t('logs.back')}><Icon name="back" size={18} /></button>
  <div class="heading">
    <h1>{title}</h1>
    <p class="caption num">{subtitle}</p>
  </div>
  <p class="state caption" class:live={!ended}>
    <span class="dot" aria-hidden="true"></span>{ended ? t('logs.ended') : t('logs.live')} · {t('logs.lines', lines.length)}
  </p>
</header>

<div class="tools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:this={searchEl} bind:value={query} placeholder={t('logs.search.ph')} aria-label={t('logs.search')} />
    {#if query.trim()}<span class="caption num">{hits}</span>{/if}
  </label>
  <button type="button" class="btn" aria-pressed={onlyMatches} onclick={() => (onlyMatches = !onlyMatches)}>{t('logs.only')}</button>
  <label class="field level"><span class="caption">{t('logs.level')}</span>
    <select bind:value={minLevel} aria-label={t('logs.level')}>{#each levelOpts as o (o.v)}<option value={o.v}>{t(o.k)}</option>{/each}</select>
  </label>
  <button type="button" class="btn" aria-pressed={auto} onclick={() => setAuto(!auto)}>{t('logs.auto')}</button>
  <button type="button" class="btn" onclick={copy} title={t('logs.copy.tip')} disabled={!visible.length}><Icon name="copy" size={16} />{t('logs.copy')}</button>
  <button type="button" class="btn" onclick={save} title={t('logs.save.tip')} disabled={!lines.length}><Icon name="save" size={16} />{t('logs.save')}</button>
  <button type="button" class="btn" onclick={() => (lines = [])} disabled={!lines.length}><Icon name="clear" size={16} />{t('logs.clear')}</button>
</div>

{#if startError}<p class="banner err" role="alert">{startError}</p>{/if}
{#if streamError}<p class="banner err" role="alert">{t('logs.error', streamError)}</p>{/if}
{#if minLevel && lines.length && !visible.length}<p class="banner caption">{t('logs.level.none')}</p>{/if}
{#if visible.length > shown.length}<p class="banner caption">{t('logs.shown', shown.length, visible.length)}</p>{/if}

<div class="wrap">
<!-- svelte-ignore a11y_no_noninteractive_tabindex -- región desplazable: el foco permite usar el teclado para recorrerla -->
<div class="body num" bind:this={bodyEl} {onscroll} role="log" aria-label={t('logs.region', name)} aria-live="off" tabindex="0">
  {#each shown as l, i (i)}
    <div class="line" class:err={l.err}>
      <span class="ts">{shortTime(l.ts)}</span>
      <span class="txt">{#each highlight(l.text, query) as seg}{#if seg.hit}<mark>{seg.text}</mark>{:else}{seg.text}{/if}{/each}</span>
    </div>
  {:else}
    <p class="empty">{lines.length && (onlyMatches || minLevel) ? t('logs.nomatch') : t('logs.waiting')}</p>
  {/each}
</div>
{#if fresh > 0}
  <button type="button" class="btn jump" onclick={() => setAuto(true)}><Icon name="down" size={16} />{t('logs.fresh', fresh)}</button>
{/if}
</div>

<style>
  .top { display: flex; align-items: center; gap: 12px; margin-block-end: 12px; }
  .back { padding: 0; inline-size: var(--hit); }
  .heading { flex: 1; min-inline-size: 0; }
  h1 { font-size: 20px; font-weight: 650; letter-spacing: -0.015em; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .state { display: flex; align-items: center; gap: 8px; }
  .dot { inline-size: 7px; block-size: 7px; border-radius: 50%; background: var(--text-muted); }
  .live .dot { background: var(--ok); box-shadow: 0 0 0 3px color-mix(in oklab, var(--ok) 25%, transparent); }

  .tools { display: flex; flex-wrap: wrap; gap: 8px; margin-block-end: 12px; }
  .grow { flex: 1 1 180px; }
  .grow input { inline-size: 0; }
  .level { flex: none; gap: 8px; }
  .level select { background: transparent; color: inherit; border: 0; font: inherit; }
  .wrap { position: relative; }
  .jump { background: var(--surface-raised); border-color: var(--control-accent); position: absolute; inset-block-end: 16px; inset-inline-start: 50%; translate: -50% 0; box-shadow: 0 8px 24px rgb(0 0 0 / 0.35); }

  .banner { margin: 0 0 8px; padding: 8px 12px; border-radius: var(--radius-s); background: var(--surface-raised); }
  .banner.err { color: var(--danger); border: 1px solid var(--danger); background: transparent; }

  .body {
    block-size: calc(100vh - 250px); min-block-size: 280px;
    overflow: auto; overscroll-behavior: contain;
    padding: 8px 0;
    background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius);
    font-size: 12.5px; line-height: 1.55;
  }
  .line { display: flex; gap: 12px; padding: 0 14px; }
  .line:hover { background: color-mix(in oklab, var(--surface-raised) 70%, transparent); }
  .line.err .txt { color: var(--danger); }
  .ts { flex: none; color: var(--text-muted); user-select: none; }
  .txt { white-space: pre-wrap; overflow-wrap: anywhere; min-inline-size: 0; }
  mark { background: color-mix(in oklab, var(--warn) 45%, transparent); color: inherit; border-radius: 2px; padding: 0 1px; }
  .empty { padding: 24px; text-align: center; color: var(--text-muted); font-family: var(--font-ui); }
</style>
