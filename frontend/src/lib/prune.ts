import { bytes } from './format'
import { confirmDialog } from './confirm.svelte'
import { t, type Key } from './i18n'
import { backend } from './session'
import { toast } from './toast.svelte'
import type { PruneKind } from './types'

const msg = (e: unknown) => (e instanceof Error ? e.message : String(e))

/**
 * Limpieza en dos pasos: primero se pregunta al backend qué sobraría (y cuánto
 * espacio libera), se muestra exactamente eso, y solo se borra lo confirmado.
 */
export async function pruneFlow(kind: PruneKind): Promise<void> {
  try {
    const pv = await backend.prunePreview(kind)
    if (pv.items.length === 0) {
      toast(t('prune.nothing'), 3000, 'info')
      return
    }
    const size = pv.exact ? bytes(pv.bytes) : t('prune.msg.approx', bytes(pv.bytes))
    const ok = await confirmDialog({
      title: t(`prune.${kind}.title` as Key),
      message: t('prune.msg', pv.items.length, t(`prune.${kind}.what` as Key), size),
      confirmLabel: t('prune.confirm', pv.items.length),
      danger: true,
      items: pv.items.map((i) => (i.size >= 0 ? `${i.label} · ${bytes(i.size)}` : i.label)),
    })
    if (!ok) return
    const res = await backend.pruneApply(kind, pv.items.map((i) => i.id))
    toast(t('prune.done', res.removed, bytes(res.freed)), 4000, 'info')
    for (const f of res.failed) toast(t('prune.failed', f.label, f.error))
  } catch (e) {
    toast(msg(e))
  }
}
