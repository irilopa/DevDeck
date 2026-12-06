import type { Backend } from './backend'
import type { NetSnapshot, NetSockets } from './types'

export type NetSub = 'traffic' | 'ports' | 'conns' | 'tools'

// Estado de la pestaña Red. Vive fuera de los componentes para conservar la
// última lectura al cambiar de pestaña.
export const net = $state<{ snap: NetSnapshot | null; sockets: NetSockets | null; error: string; sub: NetSub }>({
  snap: null, sockets: null, error: '', sub: 'traffic',
})

export function attachNet(b: Backend): () => void {
  const offs = [
    b.onNetSnapshot((s) => { net.snap = s; net.error = '' }),
    b.onNetSockets((s) => { net.sockets = s }),
    b.onNetError((m) => (net.error = m)),
  ]
  return () => offs.forEach((off) => off())
}
