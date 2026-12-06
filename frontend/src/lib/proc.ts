import { confirmDialog } from './confirm.svelte'
import { t } from './i18n'
import { backend } from './session'
import { toast } from './toast.svelte'

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))
const msg = (e: unknown) => (e instanceof Error ? e.message : String(e))

/**
 * Cierra un proceso con cortesía: confirma, envía SIGTERM, espera 3 s y, solo si
 * sigue vivo, ofrece SIGKILL con otra confirmación. Devuelve true si el proceso terminó.
 * `extra` añade contexto a la primera confirmación (p. ej. el puerto que se libera).
 */
export async function endProcessFlow(name: string, pid: number, extra = ''): Promise<boolean> {
  const ok = await confirmDialog({
    title: t('proc.end.title'),
    message: t('proc.end.msg', name, pid) + (extra ? ' ' + extra : ''),
    confirmLabel: t('proc.end'),
    danger: true,
  })
  if (!ok) return false
  try {
    await backend.terminate(pid)
  } catch (e) {
    toast(t('proc.error', msg(e)))
    return false
  }
  await sleep(3000)
  if (!(await backend.alive(pid))) return true
  const force = await confirmDialog({
    title: t('proc.kill.title'),
    message: t('proc.kill.msg', name, pid),
    confirmLabel: t('proc.kill'),
    danger: true,
  })
  if (!force) return false
  try {
    await backend.kill(pid)
    return true
  } catch (e) {
    toast(t('proc.error', msg(e)))
    return false
  }
}
