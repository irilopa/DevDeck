export interface ConfirmRequest {
  title: string
  message: string
  confirmLabel: string
  danger?: boolean
  /** Elementos que se verán en una lista desplazable, para que quede claro qué se elimina. */
  items?: string[]
}

// Estado compartido con <ConfirmHost/>. Solo hay un diálogo a la vez; una
// segunda petición espera a que se resuelva la primera.
export const confirmState = $state<{ req: ConfirmRequest | null; resolve: ((ok: boolean) => void) | null }>({
  req: null,
  resolve: null,
})

let chain: Promise<unknown> = Promise.resolve()

export function confirmDialog(req: ConfirmRequest): Promise<boolean> {
  const run = () =>
    new Promise<boolean>((resolve) => {
      confirmState.req = req
      confirmState.resolve = resolve
    })
  const p = chain.then(run)
  chain = p.catch(() => {})
  return p
}
