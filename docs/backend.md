# Referencia del Backend (Go)

El backend de DevDeck vive en [`main.go`](../main.go), [`platform.go`](../platform.go) y 11 paquetes bajo [`internal/`](../internal). Ningún paquete dentro de `internal/` importa Wails.

## Capa de integración Wails (paquete `main`)

| Archivo | Componentes clave | Responsabilidad |
| --- | --- | --- |
| [`main.go`](../main.go) | `wailsEmitter`, `run`, `startTray` | Inicializa `logging`, `config`, `sysmon`, `dockerx`, `netmon`, `devenv`, `systemd` (solo Linux), `alerts`, `tray` y `wails.Run` con `SingleInstanceLock` y `Bind: []any{svc.Bridge()}`. |
| [`platform.go`](../platform.go) | `wailsPlatform` | Implementa `api.Platform` usando diálogos nativos (`SaveFileDialog`, escritura `0600`), portapapeles (`ClipboardSetText`), navegador (`BrowserOpenURL`) y [`internal/termx`](../internal/termx). |
| [`icon_linux.go`](../icon_linux.go) / [`icon_windows.go`](../icon_windows.go) | `trayIcon` | Embeben el icono de bandeja según el sistema operativo (`!windows` / `windows`). |

## Paquetes en `internal/`

| Paquete | Responsabilidad |
| --- | --- |
| [`internal/api`](../internal/api) | Orquesta `Service`, los bucles de muestreo por pestaña activa, los eventos push y expone los 54 métodos seguros de `Bridge`. |
| [`internal/alerts`](../internal/alerts) | Evaluador de métricas (ventana, histéresis y enfriamiento), historial persistente `alerts.json` (máx. 100 registros) y notificaciones nativas del sistema (`notify_windows.go` / `notify_other.go`). |
| [`internal/config`](../internal/config) | Persistencia atómica con permisos `0600` de `config.json`, `Holder` concurrente, copia `.bak` ante JSON corrupto y listas de elementos fijados. |
| [`internal/devenv`](../internal/devenv) | Variables de entorno del proceso con detección de secretos (por nombre y patrón de valor), enriquecimiento de `PATH` y lectura paralela de versiones de herramientas. |
| [`internal/dockerx`](../internal/dockerx) | `LazySDK` sobre `docker/docker v28.5.2+incompatible`, autodescubrimiento de contextos/sockets (Docker, Rootless, Desktop, Podman), `Hub` de estadísticas, eventos del *daemon*, diagnóstico y wrapper de `docker compose`. |
| [`internal/logging`](../internal/logging) | Registro rotativo local `devdeck.log` (permisos `0600`) y lectura segura de cola para el informe de diagnóstico. |
| [`internal/netmon`](../internal/netmon) | Monitor de interfaces (`HistoryLen = 120`), sockets en escucha y conexiones activas, `ping` multiplataforma, DNS, comprobación TCP (incluyendo constantes errno Winsock2 en `dial_windows.go`) e IP pública opcional. |
| [`internal/sysmon`](../internal/sysmon) | Métricas de CPU/RAM/caché/swap/discos/carga/uptime, búfer circular `Ring` (`HistoryLen = 120`), `minGap = 500 ms`, `SanitizeCmdline` y control de señales (`proc_unix.go` / `proc_windows.go`). |
| [`internal/systemd`](../internal/systemd) | Unidades `systemd` (`system` y `user`) mediante `systemctl` (autorizado por `polkit`) y registros en vivo con `journalctl`. Solo se habilita en Linux. |
| [`internal/termx`](../internal/termx) | Apertura de comandos y carpetas en emuladores conocidos de Linux (`gnome-terminal`, `konsole`, `xfce4-terminal`, `kitty`, `alacritty`, `foot`, `xterm`, `x-terminal-emulator`, priorizando `$TERMINAL`) o `wt.exe` / `cmd.exe` en Windows. |
| [`internal/tray`](../internal/tray) | Icono en bandeja mediante `fyne.io/systray` y comprobación de `org.kde.StatusNotifierWatcher` vía D-Bus en Linux (`avail_linux.go`). |

## Structs y DTOs principales

Los DTOs de [`internal/api`](../internal/api) fijan el contrato JSON con [`frontend/src/lib/types.ts`](../frontend/src/lib/types.ts). La función auxiliar `nonNil[T](s []T) []T` en [`internal/api/dto.go`](../internal/api/dto.go#L85-L90) garantiza que los *slices* vacíos se serialicen como `[]` y nunca como `null`.

### Sistema, sesión y fijados (`dto.go`, `settings.go`)

- **`State`:** `theme`, `refreshSeconds`, `lastTab`, `version`, `servicesEnabled`, `publicIpEnabled`, `pins` (`PinsDTO`), `configWarning` (`omitempty`).
- **`PinsDTO`:** `containers`, `compose`, `services` (`[]string`).
- **`SnapshotDTO`:** `at` (epoch ms), `cpuTotal`, `cpuCores`, `mem` (`MemDTO`: `total`, `used`, `available`, `cached`, `usedPercent`), `swap` (`SwapDTO`: `total`, `used`, `usedPercent`), `disks` (`[]DiskDTO`: `device`, `mount`, `fsType`, `total`, `used`, `usedPercent`), `load` (`[3]float64`), `uptimeSec`, `topCpu`/`topMem` (`[]ProcDTO`: `pid`, `name`, `cmdline`, `cpu`, `rss`, `memPercent`), `history` (`HistoryDTO`: `cpu`, `mem`, `swap`), `historyLen`, `intervalSec`, `warning`.
- **`SettingsDTO`:** campos editables (`theme`, `refreshSeconds`, `cpu`, `ram`, `disk`, `minimizeToTray`, `notifications`, `containerAlerts`, `ignoredMounts`, `publicIpEnabled`) y campos de solo lectura (`trayAvailable`, `configPath`, `logPath`, `version`).

### Docker y Compose (`docker_dto.go`, `docker_res.go`)

- **`ContainerDTO`:** `id`, `shortId`, `name`, `image`, `state`, `status`, `ports`, `project`, `created`.
- **`ContainerDiagnosisDTO`:** `state`, `health`, `exitCode` (`*int`), `restartCount`, `oomKilled`, `error`, `startedAt`, `finishedAt`, `command`, `healthLog` (`[]HealthCheckLogDTO`), `mounts` (`[]MountSummaryDTO`), `networks` (`[]NetIPSummaryDTO`), `env` (`[]EnvVarDTO`, con valor `""` para secretos).
- **`StatDTO`:** `cpu`, `memUsed`, `memLimit`, `memPercent`, `netRx`, `netTx`.
- **`DockerStatusDTO`:** `code` (`ok` | `no-daemon` | `permission` | `unknown`), `detail`, `host`.
- **`LogLineDTO` / `LogBatchDTO` / `LogEndDTO`:** `ts`, `err`, `text`; lotes `{ stream, lines }`; cierre `{ stream, error? }`.
- **`ImageDTO`:** `id`, `shortId`, `tags`, `size`, `created`, `inUse`.
- **`VolumeDTO`:** `name`, `driver`, `mountpoint`, `created`, `project`, `size` (`-1` si desconocido), `inUse`.
- **`NetworkDTO` / `NetworkDetailDTO`:** `id`, `shortId`, `name`, `driver`, `scope`, `internal`, `subnets`, `project`, `containers`, `builtin`; detalle añade `gateways`, `created`, `labels`, `options`, `endpoints` (`[]EndpointDTO`).
- **`PullDTO`:** `ref`, `status`, `percent`, `done`, `error?`.
- **`PrunePreviewDTO` / `PruneResultDTO`:** `kind`, `items` (`[]PrunableDTO`), `bytes`, `exact`; resultado `removed`, `freed`, `failed` (`[]PruneFailDTO`).
- **`ComposeDTO` / `ComposeEventDTO`:** `name`, `workingDir`, `files`, `services`, `running`, `total`, `busy`; evento `project`, `action`, `state` (`running` | `ok` | `error`), `output?`, `error?`.

### Red, Servicios, Entorno y Alertas (`net.go`, `services.go`, `alerts.go`)

- **`NetSnapshotDTO` / `IfaceDTO`:** `at`, `ifaces` (`name`, `up`, `loopback`, `virtual`, `mac`, `mtu`, `addrs`, `rxBytes`, `txBytes`, `rxRate`, `txRate`, `rxHist`, `txHist`), `localIps`, `historyLen`, `intervalSec`, `warning?`.
- **`SocketsDTO`:** `listening` (`[]ListenPortDTO`: `proto`, `port`, `addrs`, `pid`, `process`, `exposed`), `conns` (`[]ConnDTO`: `proto`, `local`, `remote`, `state`, `pid`, `process`), `truncated`.
- **`PingDTO` / `DNSDTO` / `PortCheckDTO`:** estadísticas de ping (`sent`, `received`, `lossPct`, `minMs`, `avgMs`, `maxMs`, `output`), respuesta DNS (`type`, `records`, `elapsedMs`) y comprobación TCP (`open`, `reason`, `latencyMs`, `detail`).
- **`UnitDTO` / `EnvVarDTO` / `ToolDTO`:** unidades systemd (`name`, `description`, `load`, `active`, `sub`, `enabled`), variables (`name`, `value`, `secret`) y herramientas (`name`, `version`, `path`, `found`).
- **`AlertDTO` / `AlertRecordDTO`:** `key`, `label`, `value`, `threshold`, `title`, `body`, `critical`; historial embebe `alerts.Record` más `critical`.

## Métodos expuestos en `internal/api.Bridge` (54)

> [!NOTE]
> El frontend invoca estos métodos a través de `window.go.api.Bridge.<Método>(...)` y el wrapper [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts). Como se compila con `-skipbindings`, cualquier cambio requiere actualizar también `types.ts`, `backend.ts` y `mock.ts`.

### Estado global, procesos y fijados (9) — `service.go`, `pins.go`

| Método | Parámetros | Retorno | Errores posibles |
| --- | --- | --- | --- |
| `GetState` | — | `State` | — |
| `SetActiveTab` | `id string` | — | — |
| `Refresh` | — | — | — |
| `Quit` | — | — | — |
| `Terminate` | `pid int32` | `error` | `sysmon.ErrProtected` (`pid <= 1` o propio proceso), `ErrPermission`, `ErrNotFound` |
| `Kill` | `pid int32` | `error` | `sysmon.ErrProtected`, `ErrPermission`, `ErrNotFound` |
| `Alive` | `pid int32` | `bool` | — |
| `SearchProcesses` | `query string` | `[]ProcDTO` | — |
| `TogglePin` | `kind, id string` | `(PinsDTO, error)` | Identificador no válido, tipo no válido (`containers`/`compose`/`services`), fallo al guardar `config.json` |

### Docker: contenedores, logs y utilidades de plataforma (11) — `docker.go`

| Método | Parámetros | Retorno | Errores posibles |
| --- | --- | --- | --- |
| `DockerRefresh` | — | — | — |
| `ListContainers` | — | `([]ContainerDTO, error)` | `errDockerOff` o error del *daemon* |
| `DiagnoseContainer` | `id string` | `(ContainerDiagnosisDTO, error)` | `errDockerOff`, ID no válido, cliente sin diagnósticos, error del *daemon* |
| `RevealContainerEnv` | `id, name string` | `(string, error)` | `errDockerOff`, ID no válido, nombre de variable vacío, cliente sin diagnósticos, variable no encontrada |
| `ContainerAction` | `id, action string` | `error` | `errDockerOff`, acción no permitida (`start`, `stop`, `restart`, `pause`, `unpause`, `remove`), ID no válido, error del *daemon* |
| `OpenTerminal` | `id string` | `error` | `errDockerOff`, ID no válido, `termx.ErrNoTerminal` |
| `StartLogs` | `id string, tail int` | `(string, error)` | `errDockerOff`, ID no válido, límite `maxLogStreams = 4` alcanzado |
| `StopLogs` | `stream string` | — | — |
| `CopyText` | `text string` | `error` | `errDockerOff` o contexto de ventana no listo |
| `SaveText` | `suggestedName, content string` | `(string, error)` | `errDockerOff`, contexto no listo, error de diálogo o escritura (`0600`) |
| `OpenURL` | `rawURL string` | `error` | `errDockerOff`, URL no válida o esquema distinto de `http`/`https` |

### Docker: recursos y Compose (16) — `docker_res.go`

| Método | Parámetros | Retorno | Errores posibles |
| --- | --- | --- | --- |
| `ListImages` | — | `([]ImageDTO, error)` | `errDockerOff`, `errNoRes`, error del *daemon* |
| `ListVolumes` | — | `([]VolumeDTO, error)` | `errDockerOff`, `errNoRes`, error del *daemon* |
| `ListNetworks` | — | `([]NetworkDTO, error)` | `errDockerOff`, `errNoRes`, error del *daemon* |
| `InspectNetwork` | `id string` | `(NetworkDetailDTO, error)` | `errDockerOff`, `errNoRes`, ID de red no válido |
| `RemoveImage` | `id string` | `error` | `errDockerOff`, `errNoRes`, ID de imagen no válido, error del *daemon* |
| `RemoveVolume` | `name string` | `error` | `errDockerOff`, `errNoRes`, nombre de volumen no válido, volumen en uso |
| `RemoveNetwork` | `id string` | `error` | `errDockerOff`, `errNoRes`, ID de red no válido |
| `PullImage` | `ref string` | `error` | `errDockerOff`, `errNoRes`, referencia no válida, descarga ya en curso |
| `CancelPull` | `ref string` | — | — (emite `docker:pull` con `"descarga cancelada"`) |
| `PrunePreview` | `kind string` | `(PrunePreviewDTO, error)` | `errDockerOff`, `errNoRes`, tipo de limpieza desconocido (`images`, `volumes`, `networks`) |
| `PruneApply` | `kind string, ids []string` | `(PruneResultDTO, error)` | `errDockerOff`, `errNoRes`, tipo desconocido (los fallos individuales vuelven en `failed`) |
| `ListCompose` | — | `([]ComposeDTO, error)` | `errDockerOff`, error del *daemon* |
| `ComposeAction` | `project, action string` | `error` | `errDockerOff`, Compose no disponible, nombre no válido, proyecto inexistente, acción no permitida, operación ya en curso |
| `StartComposeLogs` | `project string, tail int` | `(string, error)` | `errDockerOff`, Compose no disponible, proyecto inexistente, límite de flujos (`maxLogStreams = 4`) |
| `OpenProjectFolder` | `project string` | `error` | `errDockerOff`, Compose no disponible, proyecto inexistente o sin `workingDir` |
| `OpenProjectTerminal` | `project string` | `error` | `errDockerOff`, Compose no disponible, proyecto inexistente o sin `workingDir`, `termx.ErrNoTerminal` |

### Red (7) — `net.go`

| Método | Parámetros | Retorno | Errores posibles |
| --- | --- | --- | --- |
| `NetworkRefresh` | — | — | — |
| `SetNetworkSub` | `sub string` | — | — |
| `PingHost` | `host string, count int` | `(PingDTO, error)` | `errNetOff`, host no válido, `count` fuera de `1–10`, `ping` no encontrado (`iputils-ping`), error de ejecución |
| `LookupDNS` | `host, rtype string` | `(DNSDTO, error)` | `errNetOff`, nombre no válido, tipo de registro no admitido, error de consulta DNS |
| `CheckPort` | `host string, port int` | `(PortCheckDTO, error)` | `errNetOff`, host no válido, puerto fuera de `1–65535` |
| `PublicIP` | — | `(string, error)` | `errNetOff`, consulta desactivada por el usuario, error HTTP o respuesta inesperada |
| `SetPublicIPEnabled` | `on bool` | — | — |

### Servicios y entorno (6) — `services.go`

| Método | Parámetros | Retorno | Errores posibles |
| --- | --- | --- | --- |
| `ListServices` | `scope string` | `([]UnitDTO, error)` | `errSvcOff` (p. ej. Windows), ámbito no válido (`system`/`user`), fallo de `systemctl` |
| `ServiceAction` | `scope, unit, action string` | `error` | `errSvcOff`, ámbito/acción/unidad no válidos, `systemd.ErrAuth` (`autorización denegada`), fallo de `systemctl` |
| `StartServiceLogs` | `scope, unit string, tail int` | `(string, error)` | `errSvcOff`, ámbito/unidad no válidos, `journalctl` no encontrado, límite de flujos |
| `ListEnv` | — | `([]EnvVarDTO, error)` | Vista de entorno no disponible |
| `RevealEnv` | `name string` | `(string, error)` | Vista no disponible, nombre vacío, variable no encontrada |
| `ToolVersions` | — | `([]ToolDTO, error)` | Vista no disponible |

### Alertas y ajustes (5) — `alerts.go`, `settings.go`

| Método | Parámetros | Retorno | Errores posibles |
| --- | --- | --- | --- |
| `AlertHistory` | — | `[]AlertRecordDTO` | — |
| `ClearAlertHistory` | — | `error` | Error al vaciar/persistir `alerts.json` |
| `GetSettings` | — | `SettingsDTO` | — |
| `SaveSettings` | `in SettingsDTO` | `(SettingsDTO, error)` | Tema no válido, intervalo fuera de `[MinRefresh, MaxRefresh]`, umbral fuera de `1–100`, fallo al guardar `config.json` |
| `ExportDiagnostics` | — | `(string, error)` | `errDockerOff` o error de diálogo/escritura (`SaveText`) |

## Eventos push (Go → Frontend)

| Constante Go | Nombre del evento | Payload DTO | Cuándo se emite |
| --- | --- | --- | --- |
| `EventSnapshot` | `snapshot` | `SnapshotDTO` | Cada `refresh_seconds` mientras Dashboard está visible. |
| `EventSnapshotError` | `snapshot:error` | `string` | Si falla el muestreo del sistema sin datos previos. |
| `EventDockerStatus` | `docker:status` | `DockerStatusDTO` | Al conectar, perder conexión o reintentar el *daemon*. |
| `EventDockerContainers` | `docker:containers` | `ContainerDTO[]` | Al abrir Docker, ante eventos del *daemon* o tras `DockerRefresh`. |
| `EventDockerStats` | `docker:stats` | `Record<string, StatDTO>` | Cada `1 s` para contenedores en marcha con Docker visible. |
| `EventDockerChanged` | `docker:changed` | `null` | Cuando el *daemon* cambia y conviene recargar listas secundarias. |
| `EventDockerPull` | `docker:pull` | `PullDTO` | Progreso agrupado de descarga o cancelación de imágenes. |
| `EventDockerCompose` | `docker:compose` | `ComposeEventDTO` | Inicio (`running`), éxito (`ok`) o fallo (`error`) de acciones Compose. |
| `EventDockerLogs` | `docker:logs` | `LogBatchDTO` | Lotes de líneas de log (Docker, Compose o `systemd`). |
| `EventDockerLogsEnd` | `docker:logs:end` | `LogEndDTO` | Fin de un flujo de logs (con `error` opcional). |
| `EventNetSnapshot` | `net:snapshot` | `NetSnapshotDTO` | Cada `refresh_seconds` mientras Red está visible. |
| `EventNetSockets` | `net:sockets` | `SocketsDTO` | Periódicamente en las subpestañas Puertos y Conexiones. |
| `EventNetError` | `net:error` | `string` | Error al muestrear interfaces o sockets de red. |
| `EventAlert` | `alert` | `AlertDTO` | Al dispararse una alerta de métrica o caída de contenedor. |

## Lista de comprobación al cambiar el contrato

1. Añadir o editar el método en [`internal/api`](../internal/api) validando todas las entradas en Go.
2. Actualizar los DTOs asegurando *slices* no nulos con `nonNil(...)`.
3. Reflejar los cambios en [`frontend/src/lib/types.ts`](../frontend/src/lib/types.ts).
4. Sincronizar `Bound`, `Backend`, `wailsBackend` y `mockBackend` en [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts) y el simulador en [`frontend/src/lib/mock.ts`](../frontend/src/lib/mock.ts).
5. Añadir pruebas en `internal/api/*_test.go` y `frontend/src/lib/*.test.ts`, y verificar con `just lint-full && just test`.
