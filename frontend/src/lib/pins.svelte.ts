import { backend } from './session'
import { toast } from './toast.svelte'
import type { PinKind, Pins } from './types'

export const pins = $state<Pins>({ containers: [], compose: [], services: [] })

export function setPins(next: Pins | undefined) {
  pins.containers = next?.containers ? [...next.containers] : []
  pins.compose = next?.compose ? [...next.compose] : []
  pins.services = next?.services ? [...next.services] : []
}

export function isPinned(kind: PinKind, id: string): boolean {
  return pins[kind].includes(id)
}

export async function togglePin(kind: PinKind, id: string): Promise<void> {
  try {
    const next = await backend.togglePin(kind, id)
    setPins(next)
  } catch (e) {
    toast(String(e instanceof Error ? e.message : e))
  }
}
