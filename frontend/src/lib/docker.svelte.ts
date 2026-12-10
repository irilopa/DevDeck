import type { Backend } from './backend'
import { t } from './i18n'
import { toast } from './toast.svelte'
import type { ComposeEvent, Container, ContainerStat, DockerStatus, PullProgress } from './types'

export type SubTab = 'containers' | 'images' | 'volumes' | 'networks' | 'compose'

// Estado de Docker compartido por toda la interfaz. Vive fuera de los
// componentes para que sobreviva al cambio de pestaña: al volver, la lista
// aparece al instante y el backend la refresca en segundo plano.
export const docker = $state<{
  status: DockerStatus | null
  containers: Container[] | null
  stats: Record<string, ContainerStat>
  sub: SubTab
  /** Sube cada vez que el daemon avisa de un cambio: las listas visibles se recargan. */
  rev: number
  pulls: Record<string, PullProgress>
  compose: Record<string, ComposeEvent>
  /** Nombres de los contenedores favoritos (se muestran arriba). */
  favorites: string[]
  /** Contenedor cuyos registros hay que abrir al llegar a la pestaña (lo pide la paleta). */
  openLogs: string | null
}>({ status: null, containers: null, stats: {}, sub: 'containers', rev: 0, pulls: {}, compose: {}, favorites: [], openLogs: null })

/** Marca o desmarca un favorito. Se aplica al momento y se corrige con la respuesta del backend. */
export async function toggleFavorite(b: Backend, name: string) {
  const on = !docker.favorites.includes(name)
  docker.favorites = on ? [...docker.favorites, name] : docker.favorites.filter((n) => n !== name)
  try {
    docker.favorites = await b.setFavorite(name, on)
  } catch (e) {
    docker.favorites = await b.favorites().catch(() => docker.favorites)
    toast(t('fav.failed', String(e instanceof Error ? e.message : e)))
  }
}

export function attachDocker(b: Backend): () => void {
  void b.favorites().then((f) => (docker.favorites = f), () => {})
  const offs = [
    b.onDockerStatus((s) => (docker.status = s)),
    b.onDockerContainers((c) => (docker.containers = c)),
    b.onDockerStats((s) => (docker.stats = s)),
    b.onDockerChanged(() => docker.rev++),
    b.onDockerPull((p) => {
      docker.pulls[p.ref] = p
      if (p.done && !p.error) {
        toast(t('img.pull.ok', p.ref), 3000, 'info')
        delete docker.pulls[p.ref]
      }
    }),
    b.onDockerCompose((e) => {
      docker.compose[e.project] = e
      if (e.state === 'ok') toast(t('cmp.ok', e.project, e.action), 3000, 'info')
      else if (e.state === 'error') toast(t('cmp.failed', e.project, e.action, e.error ?? ''))
      docker.rev++
    }),
  ]
  return () => offs.forEach((off) => off())
}
