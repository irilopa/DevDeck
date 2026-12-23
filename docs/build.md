# Compilación, empaquetado y CI/CD

Este documento recoge cómo compilar y empaquetar DevDeck usando [`wails.json`](../wails.json), [`justfile`](../justfile), [`packaging/nfpm.yaml`](../packaging/nfpm.yaml) y los workflows de GitHub Actions.

## Configuración de build

### `wails.json`

[`wails.json`](../wails.json) usa el esquema `config.v2.json`, delega la instalación/compilación/watcher del frontend en **Bun** y guarda los recursos generados de runtime en `./frontend/src/lib` (`wailsjsdir`). Los metadatos del producto se declaran en `info` (`productName: "DevDeck"`, `productVersion: "1.0.0"`).

### `justfile` y etiquetas de compilación

- `version := "1.0.0"` se inyecta en tiempo de enlace con `-ldflags "-X main.version={{version}}"`.
- `tags := "webkit2_41"` se aplica en Linux para enlazar contra `webkit2gtk-4.1` (Ubuntu 24.04+).
- Todas las recetas de compilación pasan `-skipbindings` porque el contrato TypeScript se mantiene sincronizado en [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts) y [`frontend/src/lib/types.ts`](../frontend/src/lib/types.ts).

### Compilación condicional por plataforma

| Ficheros | Etiqueta / uso |
| --- | --- |
| `icon_linux.go` / `icon_windows.go` | Embeben el icono de bandeja para `!windows` y `windows`. |
| `internal/sysmon/proc_unix.go` / `proc_windows.go` | Envío de señales y comprobación de procesos. |
| `internal/netmon/dial_unix.go` / `dial_windows.go` | Clasificación de errores TCP (incluyendo errno Winsock2 en Windows). |
| `internal/termx/open_unix.go` / `open_windows.go` | Apertura de emulador de terminal y gestor de archivos. |
| `internal/tray/avail_linux.go` / `avail_other.go` | Comprobación D-Bus (`StatusNotifierWatcher`) solo en Linux. |
| `internal/alerts/notify_windows.go` / `notify_other.go` | Notificaciones nativas del sistema operativo. |

## Linux (`amd64`)

### Binario de producción

```bash
just build
# Equivale a: wails build -tags webkit2_41 -ldflags "-X main.version=1.0.0" -skipbindings
# Salida: build/bin/devdeck
```

### Paquete `.deb` (Ubuntu / Debian)

Requiere [nFPM](https://nfpm.goreleaser.com) instalado (`go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest`).

```bash
just deb
# Salida: dist/devdeck_1.0.0_amd64.deb
```

Contenido definido en [`packaging/nfpm.yaml`](../packaging/nfpm.yaml):

| Origen | Destino | Permisos |
| --- | --- | --- |
| `build/bin/devdeck` | `/usr/bin/devdeck` | `0755` |
| `packaging/devdeck.desktop` | `/usr/share/applications/devdeck.desktop` | `0644` |
| `packaging/devdeck-512.png` | `/usr/share/icons/hicolor/512x512/apps/devdeck.png` | `0644` |
| `packaging/devdeck.svg` | `/usr/share/icons/hicolor/scalable/apps/devdeck.svg` | `0644` |
| `LICENSE` | `/usr/share/doc/devdeck/copyright` | `0644` |

Dependencias del paquete `.deb`:
- **`depends`:** `libgtk-3-0t64 | libgtk-3-0`, `libwebkit2gtk-4.1-0`.
- **`recommends`:** `libnotify-bin`, `docker.io | docker-ce`, `iputils-ping`.

## Windows (`amd64`)

### Compilación cruzada desde Linux (sin CGO)

```bash
just build-windows
# Equivale a: wails build -platform windows/amd64 -ldflags "-X main.version=1.0.0" -skipbindings -o devdeck.exe
# Salida: build/bin/devdeck.exe
```

### Instalador NSIS (en Windows)

Requiere [NSIS](https://nsis.sourceforge.io) instalado (en CI se instala con `choco install nsis -y --no-progress`):

```powershell
wails build -platform windows/amd64 -ldflags "-X main.version=1.0.0" -skipbindings -nsis
```

Los recursos de Windows residen en `build/windows/` (`icon.ico`, `info.json` y `wails.exe.manifest`). En ejecución requiere **Microsoft Edge WebView2 Runtime**.

> [!NOTE]
> `[PENDIENTE]` — La compilación, `go vet`, pruebas Go y empaquetado NSIS se ejecutan en GitHub Actions (`windows-latest`), pero falta realizar una validación visual manual completa en un equipo Windows real con WebView2.

## macOS

> [!WARNING]
> `[PENDIENTE]` — Actualmente el repositorio **no contiene** configuración, carpeta `build/darwin/`, recetas en [`justfile`](../justfile) ni jobs de GitHub Actions para compilar o empaquetar DevDeck en macOS (`.app` / `.dmg`). El soporte macOS queda pendiente de definir e implementar.

## Pipelines de GitHub Actions

### Integración continua ([`.github/workflows/ci.yml`](../.github/workflows/ci.yml))

Se ejecuta en `push` a `main`, en `pull_request` (ignorando cambios exclusivos en `README.md`, `CONTRIBUTING.md`, `DESIGN.md`, `SECURITY.md` y `LICENSE`) y manualmente con `workflow_dispatch`. Usa `permissions: { contents: read }`, `concurrency` con cancelación en PRs y `timeout-minutes` por job.

| Job | Runner | Pasos principales |
| --- | --- | --- |
| **`frontend`** | `ubuntu-24.04` | `bun install --frozen-lockfile`, `bun run check`, `bun test`, `bun run build`. |
| **`linux`** | `ubuntu-24.04` | Dependencias GTK3/WebKitGTK 4.1, build frontend (`go:embed`), `gofmt -l .`, `go vet -tags "desktop,production,webkit2_41" ./...`, `golangci-lint`, `go test -race ./...` y `wails build -tags webkit2_41 -skipbindings`. |
| **`windows`** | `windows-latest` | Build frontend (`go:embed`), `go vet -tags "desktop,production" ./...`, `go test ./...` y `go build -tags "desktop,production" -o devdeck.exe .`. |

### Publicación de versiones ([`.github/workflows/release.yml`](../.github/workflows/release.yml))

Se dispara al subir una etiqueta que coincida con `v*` (p. ej. `v1.1.0`):

```mermaid
flowchart LR
  Tag["Tag v*"] --> Deb["Job deb (ubuntu-24.04): tests + wails build + nfpm .deb"]
  Tag --> Win["Job windows (windows-latest): tests + wails build -nsis"]
  Deb --> Pub["Job publish (contents: write): SHA256SUMS.txt + GitHub Release"]
  Win --> Pub
```

- Los tests corren antes de empaquetar (*fail-fast*).
- Solo el job `publish` tiene `permissions: { contents: write }`; `deb` y `windows` operan en solo lectura.
- La subida exige artefactos existentes (`if-no-files-found: error` y `fail_on_unmatched_files: true`) e incluye `SHA256SUMS.txt`.
