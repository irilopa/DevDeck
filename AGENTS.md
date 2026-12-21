# Repository Guidelines

## Project Structure & Module Organization

DevDeck is a Wails v2 desktop app for Docker management and system monitoring. `main.go` wires the desktop runtime to the bridge in `internal/api/`. Go packages under `internal/` own feature logic, including `dockerx/`, `sysmon/`, `netmon/`, and `systemd/`. Svelte 5 components live in `frontend/src/components/`. Shared TypeScript, browser mocks, and frontend tests live in `frontend/src/lib/`. App icons live in `assets/`, Wails build resources in `build/`, and Debian packaging in `packaging/`. See `DESIGN.md` for UI conventions.

## Build, Test, and Development Commands

Use the Go version in `go.mod`, Bun, Just, and Wails v2.17.1. On Ubuntu 24.04+, install `gcc`, `pkg-config`, `libgtk-3-dev`, and `libwebkit2gtk-4.1-dev`.

- `just dev` starts Wails with hot reload. `just run` builds and launches the production app.
- `just build` writes `build/bin/devdeck`. `just build-windows` cross-builds `build/bin/devdeck.exe`.
- `just test` runs Go tests with the race detector, then Bun tests.
- `just lint` lists Go formatting issues and runs `go vet` and `svelte-check`. `just lint-full` also runs `golangci-lint`.

## Coding Style & Naming Conventions

Format Go with `gofmt` and keep Wails imports out of `internal/`. Use two-space indentation in Svelte and TypeScript, PascalCase component filenames such as `ContainerRow.svelte`, and camelCase for TypeScript functions and variables. Add Spanish UI strings to `frontend/src/lib/i18n.ts`. When changing the Go bridge, update the frontend contract and mocks alongside it.

## Testing Guidelines

Place Go `TestXxx` functions in colocated `*_test.go` files and Bun tests in colocated `*.test.ts` files. On a clean checkout, run `cd frontend && bun install --frozen-lockfile && bun run build` before Go tests so Wails can embed the frontend. With a local Docker daemon, opt in to integration tests using `DEVDECK_DOCKER_TESTS=1 go test -race ./internal/dockerx -run TestIntegration`.

## Commit & Pull Request Guidelines

- Escribe todos los mensajes de commit siguiendo el estándar de Git (**Conventional Commits**) en español: `<tipo>(<alcance opcional>): <descripción breve en imperativo>` (asunto ≤ 72 caracteres, sin punto final). Tipos habituales: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`, `perf`, `style`.
  - Ejemplos: `feat(docker): añade puertos clicables en contenedores`, `fix(netmon): corrige clasificación Winsock2 en Windows`, `docs(agents): añade reglas para agentes de IA`.
  - Si se necesita más detalle, separa el cuerpo con una línea en blanco explicando el *qué* y el *por qué*.
- En los pull requests, resume el cambio de comportamiento y las comprobaciones ejecutadas, enlaza la incidencia relacionada cuando exista y adjunta capturas para cambios visuales.

## Documentation Standards (GitHub)

- Toda la documentación del repositorio (`README.md`, `CONTRIBUTING.md`, `DESIGN.md`, `SECURITY.md`, plantillas en `.github/` y comentarios de PR) debe escribirse en español siguiendo el estándar de **GitHub Flavored Markdown (GFM)**.
- Usa encabezados jerárquicos claros, tablas para comparativas o comandos, bloques de código cercados con su lenguaje, enlaces relativos a ficheros del repositorio y alertas de GitHub (`> [!NOTE]`, `> [!TIP]`, `> [!IMPORTANT]`, `> [!WARNING]`, `> [!CAUTION]`) cuando corresponda.
- Mantén la documentación sincronizada cuando cambien comandos, atajos, arquitectura o requisitos.

## Prohibited Destructive Changes

> [!CAUTION]
> Los agentes de IA tienen **estrictamente prohibido** realizar cambios destructivos sin autorización explícita y previa del usuario.

- Prohibido reescribir o destruir historial o estado de Git (`git push --force`, `git push --force-with-lease`, `git reset --hard`, `git checkout --`, `git clean -fd`, borrar ramas o etiquetas remotas).
- Prohibido eliminar archivos, directorios, pruebas, configuraciones o datos persistentes de forma destructiva, así como ejecutar comandos destructivos sobre el sistema o sobre Docker (`rm -rf`, `docker system prune`, borrado forzado de contenedores/volúmenes).
- Prohibido introducir cambios que rompan compatibilidad (API, configuración del usuario o contratos existentes) o descartar trabajo del usuario sin pedir confirmación explícita antes.
