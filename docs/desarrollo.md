# Guía de desarrollo

Este documento describe cómo preparar el entorno local, ejecutar DevDeck en modo desarrollo, lanzar las pruebas y seguir las convenciones del repositorio. Para el proceso de envío de PRs, consulta [`CONTRIBUTING.md`](../CONTRIBUTING.md).

## Requisitos del entorno

| Herramienta | Requisito en el repositorio | Notas |
| --- | --- | --- |
| **Go** | `1.26.0` ([`go.mod`](../go.mod)) | Módulo `github.com/ivan/devdeck`. |
| **Bun** | Compatible con `bun.lock` v2 | El [`justfile`](../justfile#L6) prioriza `$HOME/.bun/bin`. |
| **Just** | Task runner para recetas de [`justfile`](../justfile) | Ejecuta `just` sin argumentos para listar tareas. |
| **Wails CLI** | `v2.17.1` | `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1` |
| **golangci-lint** | Opcional (usado por `just lint-full`) | Configurado en [`.golangci.yml`](../.golangci.yml) (v2). |
| **Dependencias Linux** | `gcc`, `pkg-config`, `libgtk-3-dev`, `libwebkit2gtk-4.1-dev` | Requeridas en Ubuntu 24.04+ para CGO y WebKitGTK 4.1. |

Instalación en Ubuntu 24.04+:

```bash
sudo apt install gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
```

## Preparación inicial (copia limpia)

El binario Go embebe el frontend con `//go:embed all:frontend/dist` ([`main.go`](../main.go#L35)). En una copia recién clonada, instala y compila el frontend **antes** de ejecutar pruebas Go o `wails build`:

```bash
git clone https://github.com/irilopa/DevDeck.git
cd DevDeck
cd frontend && bun install --frozen-lockfile && bun run build && cd ..
```

## Modos de desarrollo

### 1. Aplicación de escritorio nativa (Wails)

```bash
just dev
```

Ejecuta `wails dev -tags webkit2_41`, arranca el servidor Vite interno y abre la ventana nativa con recarga en caliente conectada al backend Go real.

### 2. Solo frontend en navegador (con mocks)

```bash
cd frontend
bun run dev
```

Sirve la SPA en `http://localhost:5173` (`strictPort: true` en [`frontend/vite.config.ts`](../frontend/vite.config.ts)). Al no existir `window.go.api.Bridge`, carga automáticamente [`frontend/src/lib/mock.ts`](../frontend/src/lib/mock.ts). Puedes simular estados concretos con parámetros de URL (`?docker=permission`, `?docker=no-daemon`, `?docker=empty`, `?net=empty`, `?tray=no`, `?os=windows`, `?alerts=demo`, `?alerts=empty`).

## Pruebas

```bash
just test
```

Ejecuta en secuencia:

1. `go test -race ./...` — pruebas unitarias de los 11 paquetes en `internal/` con detector de carreras.
2. `cd frontend && bun test` — 7 archivos de prueba colocados junto al código:
   - `src/lib/format.test.ts`
   - `src/lib/netutil.test.ts`
   - `src/lib/logs.test.ts`
   - `src/lib/devux.test.ts`
   - `src/lib/docker.test.ts`
   - `src/lib/chart.test.ts`
   - `src/lib/svcutil.test.ts`

### Pruebas de integración con Docker real (opt-in)

Con un *daemon* Docker local en ejecución:

```bash
DEVDECK_DOCKER_TESTS=1 go test -race ./internal/dockerx -run TestIntegration
```

## Linting y comprobación de tipos

| Comando | Qué ejecuta |
| --- | --- |
| `just lint` | `gofmt -l .`, `go vet -tags "desktop,production,webkit2_41" ./...` y `cd frontend && bun run check` (`svelte-check --tsconfig ./tsconfig.json`). |
| `just lint-full` | Todo lo anterior más `golangci-lint run ./...` (habilita `errorlint`, `bodyclose`, `unconvert`, `gocritic` y formato `gofmt` según [`.golangci.yml`](../.golangci.yml)). |

## Convenciones de código y commits

- **Go:** formatear con `gofmt`, no importar Wails dentro de `internal/`, pruebas `TestXxx` en `*_test.go` junto al paquete y validación explícita de entradas en `internal/api`.
- **Svelte 5 y TypeScript:** indentación de 2 espacios, uso nativo de Runes (`$state`, `$derived`, `$effect`, `$props`), componentes en PascalCase (`ContainerRow.svelte`), funciones/variables en camelCase y textos visibles siempre en [`frontend/src/lib/i18n.ts`](../frontend/src/lib/i18n.ts).
- **Estilos:** CSS nativo con variables y `light-dark()`; no introducir frameworks externos (Tailwind, Bootstrap, etc.). Ver [`DESIGN.md`](../DESIGN.md).
- **Contrato Wails:** al modificar [`internal/api.Bridge`](../internal/api/service.go), actualizar `types.ts`, `backend.ts` y `mock.ts` en el mismo cambio (ver [`docs/backend.md`](backend.md#lista-de-comprobación-al-cambiar-el-contrato)).
- **No importar `*.svelte.ts` desde `bun test`:** Bun no compila runas de Svelte directamente; extrae la lógica pura a módulos `.ts` para probarla.
- **Commits:** Conventional Commits en español (`<tipo>(<alcance opcional>): <descripción breve en imperativo>`, asunto ≤ 72 caracteres, sin punto final). Ver reglas completas en [`AGENTS.md`](../AGENTS.md).
