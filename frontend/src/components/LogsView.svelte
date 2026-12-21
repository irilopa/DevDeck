<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte'
  import { backend } from '../lib/session'
  import { t } from '../lib/i18n'
  import {
    appendLines, compileRegex, extractService, highlight, isErrorLike, logFileName, matches,
    MAX_LINES, MAX_RENDER, parseAnsi, shortTime, toPlainText, tryFormatJson,
  } from '../lib/logs'
  import { toast } from '../lib/toast.svelte'
  import type { LogBatch, LogLine } from '../lib/types'
  import Icon from './Icon.svelte'

  interface Props {
    title: string
    subtitle: string
    /** Nombre usado en la etiqueta accesible y en el fichero guardado. */
    name: string
    services?: string[]
    open: (tail: number) => Promise<string>
    onclose: () => void
  }
  let { title, subtitle, name, services = [], open, onclose }: Props = $props()

  // $state.raw: hasta 5000 objetos de línea no necesitan proxies reactivos.
  let lines = $state.raw<LogLine[]>([])
  let query = $state('')
  let useRegex = $state(false)
  let onlyMatches = $state(false)
  let onlyStderr = $state(false)
  let onlyErrors = $state(false)
  let selectedService = $state('')
  let tail = $state(500)
  let expandedJson = $state<Record<number, boolean>>({})
  let auto = $state(true)
  let ended = $state(false)
  let streamError = $state('')
  let startError = $state('')
  let searchEl: HTMLInputElement
  let bodyEl: HTMLDivElement

  let stream = ''
  // Los primeros lotes pueden llegar antes de que StartLogs devuelva su id.
  let pending: LogBatch[] = []
  let alive = true
  let openSeq = 0

  const regexError = $derived(useRegex && query.trim() ? compileRegex(query).error : '')

  const detectedServices = $derived.by(() => {
    const set = new Set<string>(services)
    for (const l of lines) {
      const s = extractService(l.text)
      if (s) set.add(s)
    }
    return [...set].sort()
  })

  const showServiceFilter = $derived(services.length > 0 || detectedServices.length > 1)

  const filtered = $derived.by(() => {
    const q = query.trim()
    return lines.filter((l) => {
      if (onlyStderr && !l.err) return false
      if (onlyErrors && !isErrorLike(l)) return false
      if (selectedService && extractService(l.text) !== selectedService) return false
      if (onlyMatches && q && !regexError && !matches(l, q, useRegex)) return false
      return true
    })
  })
  const shown = $derived(filtered.length > MAX_RENDER ? filtered.slice(filtered.length - MAX_RENDER) : filtered)
  const hits = $derived(query.trim() && !regexError ? filtered.reduce((n, l) => n + (matches(l, query, useRegex) ? 1 : 0), 0) : 0)

  function apply(b: LogBatch) {
    lines = appendLines(lines, b.lines, MAX_LINES)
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
    auto = atBottom
  }

  function startStream(count: number) {
    const seq = ++openSeq
    if (stream) {
      const prev = stream
      stream = ''
      void backend.stopLogs(prev)
    }
    lines = []
    pending = []
    expandedJson = {}
    ended = false
    streamError = ''
    startError = ''

    open(count)
      .then((id) => {
        if (!alive || seq !== openSeq) {
          void backend.stopLogs(id)
          return
        }
        stream = id
        pending.filter((b) => b.stream === id).forEach(apply)
        pending = []
      })
      .catch((e) => {
        if (seq === openSeq) startError = t('logs.open.error', String(e instanceof Error ? e.message : e))
      })
  }

  function onTailChange(e: Event) {
    const next = Number.parseInt((e.currentTarget as HTMLSelectElement).value, 10)
    if (!Number.isNaN(next) && next !== tail) {
      tail = next
      startStream(tail)
    }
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
    startStream(tail)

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

  async function copy() {
    try {
      await backend.copyText(toPlainText(filtered))
      toast(t('logs.copied', filtered.length), 2500, 'info')
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }
  async function save() {
    try {
      const path = await backend.saveText(logFileName(name), toPlainText(filtered))
      if (path) toast(t('logs.saved', path), 4000, 'info')
    } catch (e) {
      toast(String(e instanceof Error ? e.message : e))
    }
  }
  function toggleJson(idx: number) {
    expandedJson[idx] = !expandedJson[idx]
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
    <span class="dot" aria-hidden="true"></span>{ended ? t('logs.ended') : t('logs.live')} · {t('logs.lines', filtered.length)}
  </p>
</header>

<div class="tools">
  <label class="field grow">
    <Icon name="search" size={16} />
    <input type="search" bind:this={searchEl} bind:value={query} placeholder={t('logs.search.ph')} aria-label={t('logs.search')} aria-invalid={regexError ? 'true' : undefined} />
    {#if query.trim() && !regexError}<span class="caption num">{hits}</span>{/if}
  </label>
  <button type="button" class="btn" aria-pressed={useRegex} onclick={() => (useRegex = !useRegex)}>{t('logs.regex')}</button>
  <button type="button" class="btn" aria-pressed={onlyMatches} onclick={() => (onlyMatches = !onlyMatches)}>{t('logs.only')}</button>
  <button type="button" class="btn" aria-pressed={onlyErrors} onclick={() => (onlyErrors = !onlyErrors)}>{t('logs.errors')}</button>
  <button type="button" class="btn" aria-pressed={onlyStderr} onclick={() => (onlyStderr = !onlyStderr)}>{t('logs.stderr')}</button>
  {#if showServiceFilter}
    <select class="sel" bind:value={selectedService} aria-label={t('logs.service.filter')}>
      <option value="">{t('logs.service.all')}</option>
      {#each detectedServices as svc (svc)}
        <option value={svc}>{svc}</option>
      {/each}
    </select>
  {/if}
  <select class="sel num" value={String(tail)} onchange={onTailChange} aria-label={t('logs.tail')} title={t('logs.tail')}>
    <option value="100">100</option>
    <option value="500">500</option>
    <option value="2000">2000</option>
  </select>
  <button type="button" class="btn" aria-pressed={auto} onclick={() => { auto = !auto; if (auto) void scrollToEnd() }}>{t('logs.auto')}</button>
  <button type="button" class="btn" onclick={copy} title={t('logs.copy.tip')} disabled={!filtered.length}><Icon name="copy" size={16} />{t('logs.copy')}</button>
  <button type="button" class="btn" onclick={save} title={t('logs.save.tip')} disabled={!filtered.length}><Icon name="save" size={16} />{t('logs.save')}</button>
  <button type="button" class="btn" onclick={() => { lines = []; expandedJson = {} }} disabled={!lines.length}><Icon name="clear" size={16} />{t('logs.clear')}</button>
</div>

{#if regexError}<p class="banner err" role="alert">{t('logs.regex.invalid')}: {regexError}</p>{/if}
{#if startError}<p class="banner err" role="alert">{startError}</p>{/if}
{#if streamError}<p class="banner err" role="alert">{t('logs.error', streamError)}</p>{/if}
{#if filtered.length > shown.length}<p class="banner caption">{t('logs.shown', shown.length, filtered.length)}</p>{/if}

<!-- svelte-ignore a11y_no_noninteractive_tabindex -- región desplazable: el foco permite usar el teclado para recorrerla -->
<div class="body num" bind:this={bodyEl} {onscroll} role="log" aria-label={t('logs.region', name)} aria-live="off" tabindex="0">
  {#each shown as l, i (i)}
    {@const formattedJson = tryFormatJson(l.text)}
    <div class="line" class:err={l.err}>
      <span class="ts">{shortTime(l.ts)}</span>
      <div class="content">
        <div class="line-main">
          <span class="txt">
            {#each parseAnsi(l.text) as run}
              <span class="ansi {run.tone ? 'tone-' + run.tone : ''}" class:bold={run.bold} class:dim={run.dim}>
                {#each highlight(run.text, regexError ? '' : query, useRegex) as seg}{#if seg.hit}<mark>{seg.text}</mark>{:else}{seg.text}{/if}{/each}
              </span>
            {/each}
          </span>
          {#if formattedJson}
            <button type="button" class="json-btn" aria-expanded={!!expandedJson[i]} title={expandedJson[i] ? t('logs.json.collapse') : t('logs.json.expand')} onclick={() => toggleJson(i)}>
              {expandedJson[i] ? '▾ JSON' : '{ }'}
            </button>
          {/if}
        </div>
        {#if formattedJson && expandedJson[i]}
          <pre class="json-box">{formattedJson}</pre>
        {/if}
      </div>
    </div>
  {:else}
    <p class="empty">{lines.length ? t('logs.nomatch') : t('logs.waiting')}</p>
  {/each}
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
  .grow { flex: 1 1 200px; }
  .sel { min-block-size: var(--hit); padding: 0 10px; background: var(--surface); color: var(--text); border: 1px solid var(--outline-input); border-radius: var(--radius-s); font: inherit; font-size: var(--fs-caption); }

  .banner { margin: 0 0 8px; padding: 8px 12px; border-radius: var(--radius-s); background: var(--surface-raised); }
  .banner.err { color: var(--danger); border: 1px solid var(--danger); background: transparent; }

  .body {
    block-size: calc(100vh - 270px); min-block-size: 280px;
    overflow: auto; overscroll-behavior: contain;
    padding: 8px 0;
    background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius);
    font-size: 12.5px; line-height: 1.55;
  }
  .line { display: flex; gap: 12px; padding: 1px 14px; }
  .line:hover { background: color-mix(in oklab, var(--surface-raised) 70%, transparent); }
  .line.err .txt { color: var(--danger); }
  .ts { flex: none; color: var(--text-muted); user-select: none; }
  .content { flex: 1; min-inline-size: 0; }
  .line-main { display: flex; align-items: flex-start; gap: 8px; }
  .txt { flex: 1; white-space: pre-wrap; overflow-wrap: anywhere; min-inline-size: 0; }

  .ansi.bold { font-weight: 700; }
  .ansi.dim { opacity: 0.72; }
  .ansi.tone-ok { color: var(--ok); }
  .ansi.tone-warn { color: var(--warn); }
  .ansi.tone-danger { color: var(--danger); }
  .ansi.tone-info { color: var(--series-cpu); }
  .ansi.tone-accent { color: var(--series-mem); }
  .ansi.tone-muted { color: var(--text-muted); }

  .json-btn {
    flex: none; padding: 1px 6px; min-block-size: 22px;
    background: var(--surface-raised); color: var(--control-accent);
    border: 1px solid var(--outline); border-radius: var(--radius-s);
    font: inherit; font-size: 11px; cursor: pointer;
  }
  .json-btn:hover { background: var(--accent-soft); }
  .json-box {
    margin: 4px 0 6px; padding: 8px 10px;
    background: var(--bg); border: 1px solid var(--outline); border-radius: var(--radius-s);
    font-size: 12px; line-height: 1.45; overflow: auto; white-space: pre;
  }
  mark { background: color-mix(in oklab, var(--warn) 45%, transparent); color: inherit; border-radius: 2px; padding: 0 1px; }
  .empty { padding: 24px; text-align: center; color: var(--text-muted); font-family: var(--font-ui); }
</style>
