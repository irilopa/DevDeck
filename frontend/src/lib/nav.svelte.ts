import { docker, type SubTab as DockerSub } from './docker.svelte'
import { net, type NetSub } from './net.svelte'
import type { ComposeProject, Container, Scope, ServiceUnit, TabId } from './types'

export type NavIntent =
  | { kind: 'container-logs'; container: Container }
  | { kind: 'container-diagnosis'; container: Container }
  | { kind: 'compose-logs'; project: ComposeProject }
  | { kind: 'service-logs'; scope: Scope; unit: ServiceUnit }

type TabHandler = (id: TabId) => void | Promise<void>
let selectTabHandler: TabHandler | null = null

export const nav = $state<{ intent: NavIntent | null; seq: number }>({ intent: null, seq: 0 })

export function registerTabSelector(fn: TabHandler) {
  selectTabHandler = fn
}

export function goTab(id: TabId, sub?: DockerSub | NetSub) {
  if (id === 'docker' && sub) docker.sub = sub as DockerSub
  if (id === 'network' && sub) net.sub = sub as NetSub
  void selectTabHandler?.(id)
}

export function openContainerLogs(container: Container) {
  docker.sub = 'containers'
  nav.intent = { kind: 'container-logs', container }
  nav.seq++
  void selectTabHandler?.('docker')
}

export function openContainerDiagnosis(container: Container) {
  docker.sub = 'containers'
  nav.intent = { kind: 'container-diagnosis', container }
  nav.seq++
  void selectTabHandler?.('docker')
}

export function openComposeLogs(project: ComposeProject) {
  docker.sub = 'compose'
  nav.intent = { kind: 'compose-logs', project }
  nav.seq++
  void selectTabHandler?.('docker')
}

export function openServiceLogs(scope: Scope, unit: ServiceUnit) {
  nav.intent = { kind: 'service-logs', scope, unit }
  nav.seq++
  void selectTabHandler?.('services')
}

export function consumeNavIntent(): NavIntent | null {
  const cur = nav.intent
  nav.intent = null
  return cur
}
