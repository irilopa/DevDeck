import type { Backend } from './backend'
import type { Container, ContainerStat, DockerStatus } from './types'

// Estado de Docker compartido por toda la interfaz. Vive fuera de los
// componentes para que sobreviva al cambio de pestaña: al volver, la lista
// aparece al instante y el backend la refresca en segundo plano.
export const docker = $state<{
  status: DockerStatus | null
  containers: Container[] | null
  stats: Record<string, ContainerStat>
}>({ status: null, containers: null, stats: {} })

export function attachDocker(b: Backend): () => void {
  const offs = [
    b.onDockerStatus((s) => (docker.status = s)),
    b.onDockerContainers((c) => (docker.containers = c)),
    b.onDockerStats((s) => (docker.stats = s)),
  ]
  return () => offs.forEach((off) => off())
}
