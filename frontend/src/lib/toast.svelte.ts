export type ToastKind = 'error' | 'info' | 'warning' | 'critical'
export interface Toast { id: number; text: string; kind: ToastKind }

export const toasts = $state<Toast[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let next = 1

export function dismissToast(id: number) {
  const timer = timers.get(id)
  if (timer !== undefined) {
    clearTimeout(timer)
    timers.delete(id)
  }
  const i = toasts.findIndex((t) => t.id === id)
  if (i >= 0) toasts.splice(i, 1)
}

export function toast(text: string, ms = 6000, kind: ToastKind = 'error') {
  const id = next++
  toasts.push({ id, text, kind })
  timers.set(id, setTimeout(() => dismissToast(id), ms))
}
