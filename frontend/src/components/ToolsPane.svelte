<script lang="ts">
  import { lossLevel, validHost, validPort } from '../lib/netutil'
  import { t, type Key } from '../lib/i18n'
  import { net } from '../lib/net.svelte'
  import { backend } from '../lib/session'
  import { toast } from '../lib/toast.svelte'
  import type { DnsResult, DnsType, PingResult, PortCheck } from '../lib/types'

  const msg = (e: unknown) => (e instanceof Error ? e.message : String(e))
  const DNS_TYPES: DnsType[] = ['A', 'AAAA', 'MX', 'NS', 'TXT', 'CNAME']

  // ---- ping ----
  let pHost = $state('')
  let pCount = $state(4)
  let pBusy = $state(false)
  let pErr = $state('')
  let pRes = $state<PingResult | null>(null)
  async function ping(e: SubmitEvent) {
    e.preventDefault()
    pRes = null
    if (!validHost(pHost)) return void (pErr = t('tool.host.invalid'))
    pErr = ''
    pBusy = true
    try {
      pRes = await backend.pingHost(pHost.trim(), pCount)
    } catch (err) {
      pErr = t('tool.error', msg(err))
    } finally {
      pBusy = false
    }
  }

  // ---- DNS ----
  let dHost = $state('')
  let dType = $state<DnsType>('A')
  let dBusy = $state(false)
  let dErr = $state('')
  let dRes = $state<DnsResult | null>(null)
  async function lookup(e: SubmitEvent) {
    e.preventDefault()
    dRes = null
    if (!validHost(dHost)) return void (dErr = t('tool.host.invalid'))
    dErr = ''
    dBusy = true
    try {
      dRes = await backend.lookupDns(dHost.trim(), dType)
    } catch (err) {
      dErr = t('tool.error', msg(err))
    } finally {
      dBusy = false
    }
  }

  // ---- puerto TCP ----
  let tHost = $state('')
  let tPort = $state<number | null>(null)
  let tBusy = $state(false)
  let tErr = $state('')
  let tRes = $state<PortCheck | null>(null)
  async function check(e: SubmitEvent) {
    e.preventDefault()
    tRes = null
    if (!validHost(tHost)) return void (tErr = t('tool.host.invalid'))
    if (tPort === null || !validPort(tPort)) return void (tErr = t('tool.port.invalid'))
    tErr = ''
    tBusy = true
    try {
      tRes = await backend.checkPort(tHost.trim(), tPort)
    } catch (err) {
      tErr = t('tool.error', msg(err))
    } finally {
      tBusy = false
    }
  }

  // ---- IP ----
  let publicOn = $state(false)
  let publicIp = $state('')
  let ipBusy = $state(false)
  let ipErr = $state('')
  $effect(() => {
    void backend.getState().then((s) => (publicOn = s.publicIpEnabled))
  })
  async function togglePublic() {
    publicOn = !publicOn
    publicIp = ''
    ipErr = ''
    try {
      await backend.setPublicIpEnabled(publicOn)
    } catch (e) {
      publicOn = !publicOn
      toast(msg(e))
    }
  }
  async function getPublic() {
    ipBusy = true
    ipErr = ''
    try {
      publicIp = await backend.publicIp()
    } catch (e) {
      ipErr = t('tool.error', msg(e))
    } finally {
      ipBusy = false
    }
  }
  async function copy(v: string) {
    try {
      await backend.copyText(v)
      toast(t('ip.copied', v), 2000, 'info')
    } catch (e) {
      toast(msg(e))
    }
  }
</script>

<div class="tools">
  <section class="card" aria-labelledby="t-ping">
    <h2 id="t-ping">{t('ping.title')}</h2>
    <form onsubmit={ping}>
      <label class="fld"><span>{t('tool.host')}</span><span class="field"><input type="text" bind:value={pHost} placeholder={t('tool.host.ph')} autocomplete="off" spellcheck="false" aria-invalid={pErr ? 'true' : undefined} /></span></label>
      <label class="fld narrow"><span>{t('ping.count')}</span><span class="field"><input type="number" min="1" max="10" bind:value={pCount} /></span></label>
      <button class="btn" type="submit" disabled={pBusy}>{pBusy ? t('tool.running') : t('tool.run')}</button>
    </form>
    {#if pErr}<p class="err" role="alert">{pErr}</p>{/if}
    {#if pRes}
      {@const lv = lossLevel(pRes.lossPct)}
      <div class="out" role="status">
        <p class="res {lv}">{t('ping.result', pRes.sent, pRes.received, pRes.lossPct)}</p>
        {#if pRes.received > 0}<p class="num">{t('ping.rtt', pRes.minMs, pRes.avgMs, pRes.maxMs)}</p>{:else}<p class="muted">{t('ping.allLost')}</p>{/if}
      </div>
    {/if}
  </section>

  <section class="card" aria-labelledby="t-dns">
    <h2 id="t-dns">{t('dns.title')}</h2>
    <form onsubmit={lookup}>
      <label class="fld"><span>{t('tool.host')}</span><span class="field"><input type="text" bind:value={dHost} placeholder="example.com" autocomplete="off" spellcheck="false" aria-invalid={dErr ? 'true' : undefined} /></span></label>
      <label class="fld narrow"><span>{t('dns.type')}</span><span class="field"><select bind:value={dType}>{#each DNS_TYPES as ty}<option value={ty}>{ty}</option>{/each}</select></span></label>
      <button class="btn" type="submit" disabled={dBusy}>{dBusy ? t('tool.running') : t('tool.run')}</button>
    </form>
    {#if dErr}<p class="err" role="alert">{dErr}</p>{/if}
    {#if dRes}
      <div class="out" role="status">
        {#if dRes.records.length === 0}<p class="muted">{t('dns.none', dRes.type)}</p>
        {:else}
          <p class="res ok">{t('dns.result', dRes.records.length, dRes.type, dRes.elapsedMs.toFixed(1))}</p>
          <ul class="num recs">{#each dRes.records as r}<li>{r}</li>{/each}</ul>
        {/if}
      </div>
    {/if}
  </section>

  <section class="card" aria-labelledby="t-tcp">
    <h2 id="t-tcp">{t('tcp.title')}</h2>
    <form onsubmit={check}>
      <label class="fld"><span>{t('tool.host')}</span><span class="field"><input type="text" bind:value={tHost} placeholder={t('tool.host.ph')} autocomplete="off" spellcheck="false" aria-invalid={tErr ? 'true' : undefined} /></span></label>
      <label class="fld narrow"><span>{t('tcp.port')}</span><span class="field"><input type="number" min="1" max="65535" bind:value={tPort} placeholder="443" /></span></label>
      <button class="btn" type="submit" disabled={tBusy}>{tBusy ? t('tool.running') : t('tool.run')}</button>
    </form>
    {#if tErr}<p class="err" role="alert">{tErr}</p>{/if}
    {#if tRes}
      <div class="out" role="status">
        <p class="res" class:ok={tRes.open} class:danger={!tRes.open}>{t(`tcp.${tRes.reason}` as Key)}</p>
        <p class="muted">{tRes.open ? t('tcp.open.msg', tRes.latencyMs.toFixed(1)) : t(`tcp.${tRes.reason}.msg` as Key)}</p>
      </div>
    {/if}
  </section>

  <section class="card" aria-labelledby="t-ip">
    <h2 id="t-ip">{t('ip.title')}</h2>
    <p class="caption">{t('ip.local')}</p>
    {#if net.snap?.localIps.length}
      <ul class="num recs">
        {#each net.snap.localIps as ip (ip)}<li>{ip} <button class="lnk" type="button" onclick={() => copy(ip)}>{t('ip.copy')}</button></li>{/each}
      </ul>
    {:else}<p class="muted">{t('ip.public.none')}</p>{/if}

    <label class="chk"><input type="checkbox" checked={publicOn} onchange={togglePublic} /><span>{t('ip.public.opt')}</span></label>
    <p class="caption">{t('ip.public.hint')}</p>
    {#if publicOn}
      <div class="row">
        <button class="btn" type="button" disabled={ipBusy} onclick={getPublic}>{ipBusy ? t('tool.running') : t('ip.public.get')}</button>
        {#if publicIp}<span class="num big">{publicIp}</span><button class="lnk" type="button" onclick={() => copy(publicIp)}>{t('ip.copy')}</button>{/if}
      </div>
      {#if ipErr}<p class="err" role="alert">{ipErr}</p>{/if}
    {/if}
  </section>
</div>

<style>
  .tools { display: grid; gap: var(--gap); grid-template-columns: repeat(auto-fill, minmax(min(100%, 420px), 1fr)); align-items: start; }
  .card { display: grid; gap: 12px; padding: 16px; background: var(--surface); border: 1px solid var(--outline); border-radius: var(--radius); }
  h2 { font-size: var(--fs-title); font-weight: 650; }
  form { display: flex; flex-wrap: wrap; gap: 8px; align-items: end; }
  .fld { display: grid; gap: 4px; flex: 1 1 180px; color: var(--text-muted); font-size: var(--fs-caption); }
  .fld.narrow { flex: 0 0 96px; }
  .fld .field { color: var(--text); }
  input[type='number'], select { inline-size: 100%; block-size: 100%; background: none; border: 0; outline: 0; color: var(--text); font: inherit; }
  select option { background: var(--surface); }
  .out { display: grid; gap: 4px; padding: 10px 12px; background: var(--bg); border-radius: var(--radius-s); }
  .res { font-weight: 650; }
  .res.ok { color: var(--ok); } .res.warn { color: var(--warn); } .res.danger { color: var(--danger); }
  .err { color: var(--danger); overflow-wrap: anywhere; }
  .recs { list-style: none; margin: 0; padding: 0; display: grid; gap: 2px; overflow-wrap: anywhere; }
  .chk { display: flex; align-items: center; gap: 10px; min-block-size: var(--hit); cursor: pointer; }
  .chk input { inline-size: 18px; block-size: 18px; }
  .row { display: flex; flex-wrap: wrap; gap: 12px; align-items: center; }
  .big { font-size: 18px; font-weight: 600; }
  .lnk { background: none; border: 0; color: var(--control-accent); cursor: pointer; padding: 6px 8px; min-block-size: 32px; border-radius: var(--radius-s); }
  .lnk:hover { text-decoration: underline; }
</style>
