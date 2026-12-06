import { docker } from './docker.svelte'

export const errText = (e: unknown) => (e instanceof Error ? e.message : String(e))

/**
 * Carga una lista al montar el componente y cada vez que el daemon avisa de un
 * cambio (docker.rev). Debe llamarse durante la inicialización del componente.
 */
export function useResource<T>(fetch: () => Promise<T[]>) {
  let items = $state.raw<T[] | null>(null)
  let error = $state('')
  let seq = 0

  async function load() {
    const mine = ++seq
    try {
      const r = await fetch()
      if (mine === seq) {
        items = r
        error = ''
      }
    } catch (e) {
      if (mine === seq) error = errText(e)
    }
  }
  $effect(() => {
    void docker.rev
    void load()
  })
  return {
    get items() { return items },
    get error() { return error },
    load,
  }
}
