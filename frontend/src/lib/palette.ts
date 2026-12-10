// Lógica de la paleta de comandos (Ctrl+K), sin dependencias de Svelte para
// poder probarla con bun test.

export type CommandGroup = 'nav' | 'container' | 'service' | 'app'

export interface Command {
  id: string
  group: CommandGroup
  label: string
  /** Texto secundario: imagen del contenedor, descripción del servicio… */
  hint?: string
  /** Palabras extra por las que también se encuentra (sin mostrarse). */
  keywords?: string
  run: () => void | Promise<void>
}

/** Minúsculas y sin tildes: «Imágenes» se encuentra escribiendo «imagenes». */
export const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

const groupRank: Record<CommandGroup, number> = { nav: 0, app: 1, container: 2, service: 3 }

/**
 * Filtra y ordena: cada palabra escrita debe aparecer en la etiqueta, la pista
 * o las palabras clave. Primero lo que empieza igual que la búsqueda, luego lo
 * que tiene una palabra que empieza así y al final el resto.
 */
export function matchCommands(cmds: readonly Command[], query: string, limit = 60): Command[] {
  const q = fold(query.trim())
  const tokens = q.split(/\s+/).filter(Boolean)
  // Sin búsqueda se respeta el orden de la lista (el de la barra lateral),
  // agrupado por tipo.
  if (!tokens.length) return [...cmds].sort((a, b) => groupRank[a.group] - groupRank[b.group]).slice(0, limit)
  const scored: { c: Command; score: number }[] = []
  for (const c of cmds) {
    const label = fold(c.label)
    const hay = `${label} ${fold(c.hint ?? '')} ${fold(c.keywords ?? '')}`
    if (!tokens.every((tk) => hay.includes(tk))) continue
    let score = 2
    if (label.startsWith(q)) score = 0
    else if (label.split(/[\s·:/._-]+/).some((w) => w.startsWith(tokens[0]))) score = 1
    scored.push({ c, score })
  }
  scored.sort((a, b) => a.score - b.score || groupRank[a.c.group] - groupRank[b.c.group] || a.c.label.localeCompare(b.c.label))
  return scored.slice(0, limit).map((s) => s.c)
}
