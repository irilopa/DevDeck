# Arquitectura de DevDeck

DevDeck es una aplicación de escritorio nativa construida con **Go `1.26.0`**, **Wails `v2.17.1`** y **Svelte `5`** (SPA con **Vite `8`**, sin SvelteKit). Su arquitectura separa la lógica de dominio de la capa gráfica para poder probar todo el backend con `-race` sin ventana y desarrollar la interfaz en un navegador usando datos simulados.

> [!IMPORTANT]
> Ningún paquete dentro de [`internal/`](../internal) importa `github.com/wailsapp/wails/v2`. El acoplamiento con Wails está confinado a [`main.go`](../main.go) y [`platform.go`](../platform.go), que inyectan implementaciones de `api.Emitter` y `api.Platform`.

## Estructura de carpetas

```text
DevDeck/
├── main.go                       # Arranque de Wails v2, SingleInstanceLock, bandeja y ciclo de vida
├── platform.go                   # Implementación Wails de api.Platform (diálogos, portapapeles, URLs, termx)
├── icon_linux.go / icon_windows.go # Icono embebido de bandeja según SO (build tags)
├── wails.json                    # Configuración Wails v2 (comandos Bun, wailsjsdir y metadatos)
├── justfile                      # Recetas de desarrollo, build, test, lint y empaquetado .deb
├── internal/
│   ├── api/                      # Servicio central (Service) y puente expuesto a JS (Bridge)
│   ├── alerts/                   # Evaluador con histéresis, historial alerts.json y notificaciones nativas
│   ├── config/                   # Lectura/escritura atómica de config.json (0600) y copia .bak
│   ├── devenv/                   # Variables de entorno (detección de secretos) y versiones de herramientas
│   ├── dockerx/                  # LazySDK de Docker, autodescubrimiento, stats Hub y CLI docker compose
│   ├── logging/                  # Registro rotativo devdeck.log (0600) y lectura segura de cola
│   ├── netmon/                   # Monitor de tráfico, sockets y herramientas (ping, DNS, TCP, IP pública)
│   ├── sysmon/                   # Monitor de CPU/RAM/swap/discos/procesos, Ring[120] y SanitizeCmdline
│   ├── systemd/                  # Unidades systemd (system/user) y logs journalctl (solo Linux)
│   ├── termx/                    # Apertura segura de emulador de terminal y carpetas (Unix/Windows)
│   └── tray/                     # Icono StatusNotifierItem y detección de disponibilidad (D-Bus en Linux)
├── frontend/
│   ├── package.json              # Scripts Bun y dependencias (Svelte 5, Vite 8, fuentes locales)
│   ├── vite.config.ts            # Vite con base './' para assets embebidos y puerto fijo 5173
│   ├── tsconfig.json             # Configuración TypeScript (types: ["bun"])
│   └── src/
│       ├── main.ts               # Punto de entrada SPA y fuentes locales
│       ├── app.css               # Tokens CSS nativos con light-dark()
│       ├── App.svelte            # Shell principal, pestañas, atajos globales y eventos base
│       ├── components/           # 32 componentes Svelte 5
│       └── lib/                  # backend.ts, mock.ts, types.ts, i18n.ts, utilidades, tests y *.svelte.ts
├── assets/                       # Iconos fuente (PNG/ICO)
├── build/                        # Recursos de Wails (appicon.png y build/windows/)
├── packaging/                    # nfpm.yaml, devdeck.desktop e iconos para .deb
└── .github/workflows/            # ci.yml y release.yml
```

## Diagrama de arquitectura

```mermaid
flowchart LR
  UI["Frontend Svelte 5 (frontend/src/)"]
  Session["session.ts + backend.ts (Wails / Mock)"]
  Mock["mock.ts (modo navegador)"]
  Runtime["main.go + platform.go (Wails v2)"]
  Bridge["internal/api.Bridge y Service"]
  Domain["Paquetes internal/*"]
  OS["SO / Docker / systemd / /proc"]

  UI --> Session
  Session -- "Sin Wails" --> Mock
  Session -- "window.go.api.Bridge.*" --> Runtime
  Runtime --> Bridge
  Bridge --> Domain
  Domain --> OS
  Bridge -. "Emitter.Emit" .-> Runtime
  Runtime -. "runtime.EventsEmit" .-> UI
```

## Comunicación Go ↔ Svelte (bindings y eventos)

### 1. Invocación de métodos (`Bridge`)

- [`main.go`](../main.go#L145) expone únicamente la instancia `svc.Bridge()` mediante `Bind: []any{svc.Bridge()}`.
- Las compilaciones en [`justfile`](../justfile#L17) y CI usan `-skipbindings`, por lo que el contrato TypeScript se mantiene sincronizado manualmente en:
  - [`frontend/src/lib/types.ts`](../frontend/src/lib/types.ts) (interfaces DTO).
  - [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts) (interfaz `Bound` que refleja los 54 métodos de `Bridge`, implementación Wails y adaptador de mocks).
  - [`frontend/src/lib/mock.ts`](../frontend/src/lib/mock.ts) (simulador completo para navegador).
- La instancia única de acceso en toda la UI se exporta desde [`frontend/src/lib/session.ts`](../frontend/src/lib/session.ts).

### 2. Selección automática de entorno (Wails vs navegador)

Al arrancar, [`backend.ts`](../frontend/src/lib/backend.ts) comprueba si existen `window.go.api.Bridge` y `window.runtime`. Si no están presentes (por ejemplo al ejecutar `cd frontend && bun run dev`), activa automáticamente [`mock.ts`](../frontend/src/lib/mock.ts).

El simulador admite parámetros de URL para probar estados límite:

| Parámetro | Escenario simulado |
| --- | --- |
| `?docker=permission` | Error de permisos sobre el socket de Docker. |
| `?docker=no-daemon` | Daemon de Docker detenido o inaccesible. |
| `?docker=empty` | Listas vacías en Docker y Compose. |
| `?net=empty` | Sin puertos en escucha ni conexiones activas. |
| `?tray=no` | Escritorio sin bandeja del sistema. |
| `?os=windows` | Simula Windows (oculta unidades `systemd`, conserva Entorno). |
| `?alerts=demo` / `?alerts=empty` | Precarga una alerta de ejemplo o deja el historial sin alerta inicial. |

### 3. Eventos push (Go → Svelte)

`wailsEmitter` en [`main.go`](../main.go#L42-L60) guarda el `context.Context` recibido en `OnStartup` protegido por `sync.RWMutex` y reenvía los eventos mediante `runtime.EventsEmit`. Los 14 eventos definidos en [`internal/api`](../internal/api) se detallan en [`docs/backend.md`](backend.md#eventos-push-go--frontend).

## Flujo de datos y ciclo de muestreo

```mermaid
sequenceDiagram
  participant U as Usuario / UI
  participant S as api.Service
  participant M as Monitores (sysmon / docker / net)
  participant A as Vigilancia de alertas

  U->>S: Startup(ctx)
  S->>A: Arranca vigilancia ligera (intervalo >= 5 s)
  U->>S: SetActiveTab("dashboard")
  S->>M: Inicia muestreo del Dashboard
  U->>S: SetActiveTab("docker")
  S->>M: Cancela Dashboard e inicia Docker (contenedores + stats 1 s)
  U->>S: Cerrar ventana (con bandeja activa)
  S->>M: SetWindowVisible(false) suspende la pestaña activa
  Note over A: Solo las alertas continúan ejecutándose
  U->>S: Mostrar ventana desde bandeja / 2.ª instancia
  S->>M: Reanuda el muestreo de la pestaña activa
```

Decisiones clave de rendimiento verificadas en el código:

- **Muestreo exclusivo de la pestaña visible:** cambiar de pestaña u ocultar la ventana en la bandeja cancela el contexto del bucle anterior.
- **Separación mínima de lectura:** [`sysmon.Monitor`](../internal/sysmon/monitor.go#L20) define `minGap = 500 ms` para que Dashboard y Alertas compartan la misma muestra sin distorsionar deltas de CPU.
- **Historial acotado:** tanto `sysmon.HistoryLen` como `netmon.HistoryLen` conservan `120` muestras en un búfer circular (`Ring`).
- **Logs en lotes y memoria acotada:** el backend agrupa líneas de log antes de emitir `docker:logs` y permite hasta `maxLogStreams = 4` flujos simultáneos; en el frontend, [`logs.ts`](../frontend/src/lib/logs.ts#L4-L6) fija `MAX_LINES = 5000` en memoria y `MAX_RENDER = 1500` renderizadas usando `$state.raw` en [`LogsView.svelte`](../frontend/src/components/LogsView.svelte#L25).

## Seguridad arquitectónica

| Superficie | Control aplicado | Referencia |
| --- | --- | --- |
| **Privilegios** | DevDeck nunca usa `sudo` ni se ejecuta como `root`. Las acciones `systemd` de sistema delegan en **polkit**. | [`internal/systemd/systemd.go`](../internal/systemd/systemd.go) |
| **Procesos externos** | Los comandos (`docker compose`, `systemctl`, `journalctl`, `ping`, `xdg-open`, terminales) se invocan con argumentos separados mediante `exec.CommandContext`, sin construir cadenas de shell con entrada del usuario. | [`internal/dockerx/compose.go`](../internal/dockerx/compose.go), [`internal/termx/`](../internal/termx) |
| **Validación en Go** | IDs, nombres de volúmenes/proyectos, hosts, puertos y URLs (`http`/`https`) se validan en el backend antes de ejecutar operaciones. | [`internal/api/docker.go`](../internal/api/docker.go), [`internal/netmon/tools.go`](../internal/netmon/tools.go) |
| **Rutas Compose** | `OpenProjectFolder`, `OpenProjectTerminal` y `ComposeAction` leen `WorkingDir` y `ConfigFiles` desde las etiquetas del *daemon* Docker, nunca desde el frontend. | [`internal/api/docker_res.go`](../internal/api/docker_res.go) |
| **Secretos de entorno** | Las variables clasificadas como sensibles se entregan con valor vacío y solo se revelan bajo demanda (`RevealEnv` / `RevealContainerEnv`). | [`internal/devenv/devenv.go`](../internal/devenv/devenv.go), [`internal/api/docker_dto.go`](../internal/api/docker_dto.go) |
| **Líneas de comando** | `SanitizeCmdline` oculta valores de flags sensibles y credenciales en URLs antes de enviar `cmdline` al Dashboard. | [`internal/sysmon/source_gopsutil.go`](../internal/sysmon/source_gopsutil.go) |
| **Permisos de ficheros** | `config.json`, `devdeck.log` y los logs exportados con `SaveText` se escriben con modo `0600`. | [`internal/config/config.go`](../internal/config/config.go), [`platform.go`](../platform.go) |
| **Red y privacidad** | Sin telemetría. La consulta de IP pública (`api.ipify.org`) está desactivada por defecto. | [`internal/netmon/tools.go`](../internal/netmon/tools.go) |
| **Acciones destructivas** | No se usa `force` por defecto: eliminar contenedores en marcha los detiene primero, `compose down` conserva volúmenes y `prune` ofrece vista previa previa confirmación. | [`internal/api/docker.go`](../internal/api/docker.go), [`internal/api/docker_res.go`](../internal/api/docker_res.go) |
