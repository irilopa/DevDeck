# Seguridad, empaquetado y CI/CD

Este documento detalla las garantías de seguridad integradas en el código de DevDeck, cómo construir los paquetes distribuibles y cómo operan los workflows de GitHub Actions.

## Modelo de seguridad

| Superficie | Control implementado | Referencia |
| --- | --- | --- |
| **Privilegios** | DevDeck nunca usa `sudo` ni corre como `root`. Las acciones sobre unidades del sistema delegan en **polkit** mediante el agente gráfico del usuario. | [`internal/systemd/systemd.go`](../internal/systemd/systemd.go) |
| **Ejecución de procesos externos** | Todos los comandos (`docker compose`, `systemctl`, `journalctl`, `ping`, `xdg-open`, `taskkill`) reciben argumentos separados mediante `exec.CommandContext`; nunca se construye una cadena de shell con datos del usuario. | [`internal/dockerx/compose.go`](../internal/dockerx/compose.go), [`internal/termx/`](../internal/termx) |
| **Validación de entradas** | IDs de contenedores/imágenes/redes, volúmenes, nombres de proyecto Compose, hosts, puertos y URLs (`http`/`https`) se validan en Go antes de ejecutar ninguna acción. | [`internal/api/docker.go`](../internal/api/docker.go), [`internal/netmon/tools.go`](../internal/netmon/tools.go) |
| **Rutas de proyectos Compose** | `OpenProjectFolder`, `OpenProjectTerminal` y `ComposeAction` obtienen `WorkingDir` y `ConfigFiles` exclusivamente de las etiquetas del daemon Docker, nunca de parámetros del frontend. | [`internal/api/docker_res.go`](../internal/api/docker_res.go) |
| **Secretos en entorno** | Las variables detectadas como credenciales (por nombre o por patrón de valor: tokens, claves PEM, JWT, URLs con contraseña) se omiten al enviar la lista al WebView y solo se entregan bajo demanda (`RevealEnv` / `RevealContainerEnv`). | [`internal/devenv/devenv.go`](../internal/devenv/devenv.go), [`internal/api/docker_dto.go`](../internal/api/docker_dto.go) |
| **Líneas de comando de procesos** | `SanitizeCmdline` oculta valores de flags sensibles (`--password=`, `--token:`, etc.) y credenciales en URLs antes de enviar la `cmdline` al Dashboard. | [`internal/sysmon/source_gopsutil.go`](../internal/sysmon/source_gopsutil.go) |
| **Permisos de ficheros locales** | `config.json`, `devdeck.log` y los registros exportados mediante `SaveText` se escriben con modo `0600`. | [`internal/config/config.go`](../internal/config/config.go), [`platform.go`](../platform.go) |
| **Red y privacidad** | Sin telemetría. La consulta de IP pública (`api.ipify.org`) está desactivada por defecto y requiere activación explícita. | [`internal/netmon/tools.go`](../internal/netmon/tools.go) |

> [!CAUTION]
> Ninguna acción destructiva usa `force` por defecto: eliminar contenedores en marcha los detiene limpiamente primero, `compose down` conserva los volúmenes y las limpiezas (`prune` y contenedores parados) muestran una vista previa exacta antes de borrar uno a uno.

## Empaquetado y compilación

### Linux (`.deb`)

El empaquetado Debian está definido en [`packaging/nfpm.yaml`](../packaging/nfpm.yaml) e instala:
- `/usr/bin/devdeck` (`0755`)
- `/usr/share/applications/devdeck.desktop`
- Iconos en `/usr/share/icons/hicolor/{512x512,scalable}/apps/`
- Licencia en `/usr/share/doc/devdeck/copyright`

```bash
# Requiere Wails v2.17.1 y nFPM
just deb
# Salida: dist/devdeck_<version>_amd64.deb
```

### Windows (`.exe` e instalador NSIS)

```bash
# Compilación cruzada desde Linux (sin CGO)
just build-windows
# Salida: build/bin/devdeck.exe

# Instalador NSIS (en Windows con NSIS instalado)
wails build -platform windows/amd64 -ldflags "-X main.version=1.0.0" -skipbindings -nsis
```

## Pipelines de GitHub Actions

### Integración continua ([`ci.yml`](../.github/workflows/ci.yml))

Se ejecuta en `push` a `main`, en `pull_request` (ignorando cambios exclusivos de documentación raíz) y manualmente mediante `workflow_dispatch`. Incluye `permissions: { contents: read }`, `concurrency` con cancelación en PRs y `timeout-minutes` por job:

| Job | Runner | Validaciones |
| --- | --- | --- |
| **`frontend`** | `ubuntu-24.04` | `bun install --frozen-lockfile`, `svelte-check`, `bun test` y `vite build`. |
| **`linux`** | `ubuntu-24.04` | Dependencias GTK3/WebKitGTK 4.1, compilación frontend (`go:embed`), `gofmt`, `go vet`, `golangci-lint`, `go test -race ./...` y `wails build`. |
| **`windows`** | `windows-latest` | Compilación frontend (`go:embed`), `go vet -tags "desktop,production" ./...`, `go test ./...` y `go build` de `devdeck.exe`. |

### Publicación de versiones ([`release.yml`](../.github/workflows/release.yml))

Se dispara al publicar una etiqueta `v*` (por ejemplo `v1.1.0`):

```mermaid
flowchart LR
  Tag["Tag v*"] --> Deb["Job deb (ubuntu-24.04): tests + wails build + nfpm .deb"]
  Tag --> Win["Job windows (windows-latest): tests + wails build -nsis"]
  Deb --> Pub["Job publish (contents: write): SHA256SUMS.txt + GitHub Release"]
  Win --> Pub
```

- Los tests se ejecutan **antes** de empaquetar (*fail-fast*).
- Solo el job `publish` dispone de `permissions: { contents: write }`; `deb` y `windows` operan con permisos de solo lectura.
- Los artefactos requieren existencia obligatoria (`if-no-files-found: error` y `fail_on_unmatched_files: true`) y se publican acompañados de `SHA256SUMS.txt` generado de forma determinista.
