<p align="center">
  <img src="assets/icon-64.png" alt="DevDeck" width="64" height="64">
</p>

<h1 align="center">DevDeck</h1>

<p align="center">
  Panel de escritorio nativo para gestionar Docker y monitorizar el sistema desde una sola ventana.
</p>

<p align="center">
  <a href="https://github.com/irilopa/DevDeck/actions/workflows/ci.yml"><img src="https://github.com/irilopa/DevDeck/actions/workflows/ci.yml/badge.svg" alt="Estado de CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="Licencia MIT"></a>
  <img src="https://img.shields.io/badge/Go-1.26.0-00ADD8?logo=go" alt="Go 1.26.0">
  <img src="https://img.shields.io/badge/Wails-v2.17.1-DF0000" alt="Wails v2.17.1">
  <img src="https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte" alt="Svelte 5">
</p>

DevDeck reúne supervisión del sistema, operación de Docker y Docker Compose, diagnósticos de red, administración de servicios `systemd` (Linux) y alertas locales en una única aplicación de escritorio con instancia única (`SingleInstanceLock`) y bandeja del sistema opcional.

> [!NOTE]
> Linux es la plataforma principal. Windows 10/11 cuenta con compilación, `go vet`, pruebas unitarias y generación de instalador NSIS en GitHub Actions, pero requiere validación visual manual en WebView2. macOS no está configurado actualmente (`[PENDIENTE]`).

## Funcionalidades

| Área | Qué incluye |
| --- | --- |
| **Dashboard** | CPU total, historial y uso por núcleo; memoria (con caché), swap, discos, carga media y tiempo encendido; franja de accesos rápidos fijados; top 10 de procesos por CPU y RAM con línea de comandos sanitizada; buscador global de procesos (`Ctrl+F`) y cierre controlado (`SIGTERM` → `SIGKILL` con confirmación). |
| **Docker** | Autodescubrimiento de *daemon* (contextos Docker, Docker Rootless, Docker Desktop y Podman); contenedores con CPU/RAM en vivo, puertos clicables o copiables, fijados, agrupación por proyecto Compose, limpieza confirmada de parados, terminal externo, diagnóstico extendido (salud, montajes, redes y variables con secretos ocultos bajo demanda) y visor de logs avanzado (ANSI, regex, filtros de errores/`stderr`/servicio, selector de líneas y expansión de JSON); imágenes (`pull` con progreso/cancelación y `prune`), volúmenes, redes (inspección) y proyectos Compose (`up`, `build`, `pull`, `restart`, `stop`, `down`, logs, abrir carpeta o terminal). |
| **Red** | Tráfico por interfaz con gráficas; puertos en escucha con aviso de exposición externa y cruce automático **Puerto ↔ Contenedor Docker**; conexiones activas; herramientas `ping`, DNS, comprobación de puerto TCP (con clasificación de errores Winsock2 en Windows) y consulta opcional de IP pública (`api.ipify.org`, desactivada por defecto). |
| **Servicios** | Unidades `systemd` de sistema y usuario (solo Linux) con autorización vía `polkit`, fijados, búsqueda (`Ctrl+F`) y logs con `journalctl`; variables de entorno de sesión con secretos ocultos bajo demanda; detección de versiones de herramientas de desarrollo. |
| **Alertas** | Motor en segundo plano con notificaciones nativas del sistema, cierre manual en avisos *toast* (`×`) e historial persistente en `alerts.json` (últimas 100 alertas de CPU, memoria, disco y caídas inesperadas de contenedores). |
| **Ajustes** | Tema (claro, oscuro o sistema), intervalo de refresco, umbrales de alerta, exclusión de puntos de montaje, minimizar a la bandeja, control de consulta de IP pública y exportación de informe de diagnóstico sin secretos. |
| **Productividad** | Paleta de comandos (`Ctrl+K`), salto rápido entre pestañas (`Ctrl+1`–`Ctrl+6`), actualización manual (`F5`), búsqueda contextual (`Ctrl+F`) y diálogo de atajos (`?` o `Ctrl+/`). |

## Stack tecnológico

| Capa | Tecnología | Versión en repositorio |
| --- | --- | --- |
| Lenguaje backend | Go (`github.com/ivan/devdeck`) | `1.26.0` |
| Framework escritorio | Wails v2 | `v2.17.1` |
| UI frontend | Svelte (Runes, SPA sin SvelteKit) | `^5.60.2` |
| Bundler | Vite + `@sveltejs/vite-plugin-svelte` | `^8.4.1` / `^7.3.3` |
| Runtime y pruebas JS | Bun + TypeScript + `svelte-check` | `bun.lock` / `^5.9` / `^4.7.9` |
| Estilos y fuentes | CSS nativo con `light-dark()`, `@fontsource-variable/inter` y `@fontsource-variable/jetbrains-mono` | `^5.3.1` |
| SDK Docker | `github.com/docker/docker` | `v28.5.2+incompatible` |
| Métricas del sistema | `github.com/shirou/gopsutil/v4` | `v4.26.11` |
| D-Bus / Bandeja | `github.com/godbus/dbus/v5` / `fyne.io/systray` | `v5.2.2` / `v1.12.2` |

## Requisitos

### Para ejecutar

- **Linux (objetivo principal):** Ubuntu 24.04+ o Debian equivalente con `libgtk-3-0t64` (o `libgtk-3-0`) y `libwebkit2gtk-4.1-0`. Recomendados: `libnotify-bin`, `docker.io` o `docker-ce` e `iputils-ping`.
- **Windows 10/11:** Microsoft Edge WebView2 Runtime. Las funciones de `systemd` no están disponibles en Windows.
- **macOS:** `[PENDIENTE]` — el repositorio no incluye actualmente configuración, iconos ni flujo de empaquetado para macOS.

### Para compilar desde código

- Go `1.26.0` (según [`go.mod`](go.mod))
- [Bun](https://bun.sh) (compatible con el `bun.lock` v2 del repositorio)
- [Just](https://github.com/casey/just)
- Wails CLI `v2.17.1` (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`)
- En Linux (Ubuntu 24.04+): `gcc`, `pkg-config`, `libgtk-3-dev` y `libwebkit2gtk-4.1-dev`

## Instalación

### Desde GitHub Releases

En cada etiqueta `v*`, el workflow [`.github/workflows/release.yml`](.github/workflows/release.yml) publica en [GitHub Releases](https://github.com/irilopa/DevDeck/releases):

- Paquete `.deb` para Linux `amd64`.
- Instalador NSIS para Windows `amd64`.
- Archivo de verificación `SHA256SUMS.txt`.

En Ubuntu / Debian:

```bash
sudo apt install ./devdeck_<version>_amd64.deb
```

### Desde el código fuente

```bash
git clone https://github.com/irilopa/DevDeck.git
cd DevDeck
cd frontend && bun install --frozen-lockfile && bun run build && cd ..
just build
```

El binario se genera en `build/bin/devdeck`. Consulta [`docs/build.md`](docs/build.md) para compilar `.deb` o Windows.

## Ejecución

| Modo | Comando | Descripción |
| --- | --- | --- |
| Producción local | `just run` | Compila y ejecuta `./build/bin/devdeck`. |
| Desarrollo Wails | `just dev` | Abre la ventana nativa con recarga en caliente (`wails dev -tags webkit2_41`). |
| Solo frontend (navegador) | `cd frontend && bun run dev` | Sirve la interfaz en `http://localhost:5173` con el simulador [`mock.ts`](frontend/src/lib/mock.ts). |
| Pruebas | `just test` | Ejecuta `go test -race ./...` y `bun test`. |
| Comprobaciones | `just lint` / `just lint-full` | Ejecuta `gofmt`, `go vet`, `svelte-check` y (con `lint-full`) `golangci-lint`. |

## Capturas de pantalla

> [!NOTE]
> `[PENDIENTE]` — Actualmente no hay capturas almacenadas en el repositorio. Se prevé añadirlas en `docs/assets/`:
> - `[PENDIENTE]` Vista **Dashboard** (tema oscuro y tema claro) → `docs/assets/dashboard.png`
> - `[PENDIENTE]` Vista **Docker → Contenedores** y **visor de logs** → `docs/assets/docker-logs.png`
> - `[PENDIENTE]` Vista **Red → Puertos** con cruce Docker → `docs/assets/red-puertos.png`
> - `[PENDIENTE]` **Paleta de comandos (`Ctrl+K`)** → `docs/assets/paleta.png`

## Documentación

| Documento | Contenido |
| --- | --- |
| [`docs/README.md`](docs/README.md) | Índice central de la documentación. |
| [`docs/usuario.md`](docs/usuario.md) | Guía de uso paso a paso sin tecnicismos, atajos y archivos de usuario. |
| [`docs/arquitectura.md`](docs/arquitectura.md) | Estructura de carpetas, comunicación Go ↔ Svelte, flujo de datos, diagramas Mermaid y seguridad. |
| [`docs/backend.md`](docs/backend.md) | Paquetes de `internal/`, structs/DTOs, los 54 métodos de `Bridge`, errores y los 14 eventos push. |
| [`docs/frontend.md`](docs/frontend.md) | Componentes Svelte 5 con props, módulos reactivos (`*.svelte.ts`), utilidades y navegación. |
| [`docs/desarrollo.md`](docs/desarrollo.md) | Entorno local, modos dev, pruebas, linting y convenciones. |
| [`docs/build.md`](docs/build.md) | Compilación y empaquetado para Linux, Windows y estado `[PENDIENTE]` de macOS; pipelines CI/CD. |
| [`docs/problemas.md`](docs/problemas.md) | Errores frecuentes y soluciones verificadas en el código. |
| [`DESIGN.md`](DESIGN.md) | Sistema visual, tokens de color, tipografía y accesibilidad. |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Flujo de contribuciones y Pull Requests. |
| [`AGENTS.md`](AGENTS.md) | Reglas para agentes de IA y estándares de commits/documentación. |
| [`SECURITY.md`](SECURITY.md) | Política de divulgación de vulnerabilidades. |

## Licencia

Distribuido bajo licencia [MIT](LICENSE).
