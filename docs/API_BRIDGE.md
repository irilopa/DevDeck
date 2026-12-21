# Referencia del contrato Bridge y eventos

La comunicación entre la interfaz Svelte y el backend Go pasa exclusivamente por [`internal/api.Bridge`](../internal/api/service.go) (invocable desde JS como `window.go.api.Bridge.*`) y por eventos unidireccionales publicados con `runtime.EventsEmit`.

> [!NOTE]
> El compilador usa `-skipbindings` en `just build`, por lo que los tipos TypeScript en [`frontend/src/lib/types.ts`](../frontend/src/lib/types.ts) y la interfaz `Bound` en [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts) se mantienen en sincronía manual junto con [`frontend/src/lib/mock.ts`](../frontend/src/lib/mock.ts).

## Métodos expuestos en `Bridge`

### Estado global, procesos y fijados

| Método Go (`Bridge`) | Método TS (`Backend`) | Descripción |
| --- | --- | --- |
| `GetState() State` | `getState()` | Devuelve tema, intervalo, última pestaña, versión, soporte systemd, IP pública, elementos fijados (`pins`) y posible aviso de configuración corrupta. |
| `SetActiveTab(id string)` | `setActiveTab(id)` | Cambia la pestaña activa, cancela el muestreo anterior, arranca el de la nueva y guarda `last_tab`. |
| `Refresh()` | `refresh()` | Fuerza una muestra inmediata del Dashboard (`F5`). |
| `Terminate(pid int32) error` | `terminate(pid)` | Solicita cierre ordenado (`SIGTERM` en Unix / `taskkill` en Windows). Rechaza PIDs protegidos (`<= 1` y propio proceso). |
| `Kill(pid int32) error` | `kill(pid)` | Termina forzosamente un proceso (`SIGKILL` / `taskkill /F`). |
| `Alive(pid int32) bool` | `alive(pid)` | Comprueba si un PID sigue activo tras `Terminate`. |
| `SearchProcesses(query string) []ProcDTO` | `searchProcesses(query)` | Filtra los procesos del último muestreo por nombre, `cmdline` sanitizada o PID (hasta 25 resultados ordenados por CPU/RAM). |
| `TogglePin(kind, id string) (PinsDTO, error)` | `togglePin(kind, id)` | Fija o desfija un recurso (`containers`, `compose` o `services`) y lo persiste en `config.json`. |
| `Quit()` | `quit()` | Cierra definitivamente la aplicación incluso con «minimizar a la bandeja» activo. |

### Docker, recursos y Compose

| Método Go (`Bridge`) | Método TS (`Backend`) | Descripción |
| --- | --- | --- |
| `DockerRefresh()` | `dockerRefresh()` | Fuerza recarga inmediata de contenedores y recursos Docker. |
| `ListContainers() ([]ContainerDTO, error)` | `listContainers()` | Lista todos los contenedores bajo demanda (usado en cruce de puertos, paleta `Ctrl+K` y fijados). |
| `DiagnoseContainer(id string) (ContainerDiagnosisDTO, error)` | `diagnoseContainer(id)` | Devuelve estado, salud, últimas salidas de *healthcheck*, comando, redes, montajes y variables de entorno (secretos con valor vacío). |
| `RevealContainerEnv(id, name string) (string, error)` | `revealContainerEnv(id, name)` | Devuelve el valor real de una variable concreta del contenedor solo bajo acción explícita del usuario. |
| `ContainerAction(id, action string) error` | `containerAction(id, action)` | Ejecuta `start`, `stop`, `restart`, `pause`, `unpause` o `remove` (sin `force`). |
| `OpenTerminal(id string) error` | `openTerminal(id)` | Abre `docker exec -it <id>` en el emulador de terminal del sistema. |
| `StartLogs(id string, tail int) (string, error)` | `startLogs(id, tail)` | Inicia un flujo de logs del contenedor (máx. 4 flujos simultáneos, hasta 5000 líneas de `tail`). |
| `StopLogs(stream string)` | `stopLogs(stream)` | Detiene un flujo de logs de Docker, Compose o systemd. |
| `ListImages()` / `ListVolumes()` / `ListNetworks()` | `listImages()` / `listVolumes()` / `listNetworks()` | Enumeran imágenes, volúmenes y redes locales con conteo de uso. |
| `InspectNetwork(id string)` | `inspectNetwork(id)` | Inspecciona puertas de enlace, etiquetas, opciones y contenedores conectados de una red. |
| `RemoveImage` / `RemoveVolume` / `RemoveNetwork` | `removeImage` / `removeVolume` / `removeNetwork` | Eliminan recursos no usados tras validar su identificador. |
| `PullImage(ref string)` / `CancelPull(ref string)` | `pullImage(ref)` / `cancelPull(ref)` | Inicia o cancela la descarga asíncrona de una imagen con eventos de progreso. |
| `PrunePreview(kind)` / `PruneApply(kind, ids)` | `prunePreview(kind)` / `pruneApply(kind, ids)` | Previsualiza y elimina uno a uno los recursos sin uso (`images`, `volumes`, `networks`). |
| `ListCompose() ([]ComposeDTO, error)` | `listCompose()` | Agrupa contenedores por proyecto Compose a partir de sus etiquetas. |
| `ComposeAction(project, action string) error` | `composeAction(project, action)` | Ejecuta de forma asíncrona `up`, `build` (`up -d --build`), `pull`, `start`, `restart`, `stop` o `down` (sin borrar volúmenes). |
| `StartComposeLogs(project string, tail int)` | `startComposeLogs(project, tail)` | Sigue los logs combinados del proyecto Compose (`docker compose logs -f`). |
| `OpenProjectFolder(project string) error` | `openProjectFolder(project)` | Abre el `WorkingDir` del proyecto Compose en el gestor de archivos (ruta obtenida del daemon, nunca del cliente). |
| `OpenProjectTerminal(project string) error` | `openProjectTerminal(project)` | Abre un terminal local en el `WorkingDir` del proyecto Compose. |

### Plataforma, Red, Servicios, Entorno, Alertas y Ajustes

| Método Go (`Bridge`) | Método TS (`Backend`) | Descripción |
| --- | --- | --- |
| `OpenURL(rawURL string) error` | `openUrl(url)` | Abre una URL validada (`http` o `https`) en el navegador predeterminado. |
| `CopyText(text string) error` | `copyText(text)` | Copia texto al portapapeles nativo. |
| `SaveText(suggestedName, content string)` | `saveText(name, content)` | Abre el diálogo nativo de guardado y escribe con permisos `0600`. |
| `NetworkRefresh()` / `SetNetworkSub(sub)` | `networkRefresh()` / `setNetworkSub(sub)` | Refresca la pestaña Red y activa/pausa el muestreo de sockets según subpestaña (`ports`, `conns`). |
| `PingHost(host, count)` / `LookupDNS(host, rtype)` / `CheckPort(host, port)` | `pingHost` / `lookupDns` / `checkPort` | Ejecutan las herramientas de diagnóstico de red con validación previa de host/puerto. |
| `PublicIP()` / `SetPublicIPEnabled(on)` | `publicIp()` / `setPublicIpEnabled(on)` | Consulta opcional de IP pública (`api.ipify.org`, desactivada por defecto). |
| `ListServices(scope)` / `ServiceAction(scope, unit, action)` / `StartServiceLogs(scope, unit, tail)` | `listServices` / `serviceAction` / `startServiceLogs` | Gestión y logs (`journalctl`) de servicios systemd (`system` o `user`, solo Linux). |
| `ListEnv()` / `RevealEnv(name)` / `ToolVersions()` | `listEnv()` / `revealEnv(name)` / `toolVersions()` | Variables de entorno del proceso (secretos protegidos) y versiones de herramientas de desarrollo. |
| `AlertHistory()` / `ClearAlertHistory()` | `alertHistory()` / `clearAlertHistory()` | Consulta o limpia el historial local de las últimas 100 alertas (`alerts.json`). |
| `GetSettings()` / `SaveSettings(s)` / `ExportDiagnostics()` | `getSettings()` / `saveSettings(s)` / `exportDiagnostics()` | Lectura/guardado validado de ajustes y exportación del informe técnico sin secretos. |

## Eventos push (Go → Frontend)

| Evento | Payload DTO | Frecuencia / Disparo |
| --- | --- | --- |
| `snapshot` | `SnapshotDTO` | Cada `refresh_seconds` mientras Dashboard está visible. |
| `snapshot:error` | `string` | Si falla por completo el muestreo del sistema sin datos previos. |
| `docker:status` | `DockerStatusDTO` | Al conectar, perder conexión o reintentar el daemon Docker. |
| `docker:containers` | `ContainerDTO[]` | Al abrir Docker, recibir eventos del daemon o pulsar `F5`. |
| `docker:stats` | `Record<string, StatDTO>` | Cada 1 s para contenedores en marcha mientras Docker está visible. |
| `docker:changed` | `null` | Cuando el daemon emite un cambio que requiere recargar listas secundarias. |
| `docker:pull` | `PullDTO` | Progreso de descarga de imágenes (agrupado cada 100 ms). |
| `docker:compose` | `ComposeEventDTO` | Inicio (`running`), éxito (`ok`) o fallo (`error`) de acciones Compose. |
| `docker:logs` | `LogBatchDTO` | Lotes de líneas de logs (Docker, Compose o systemd; cada 100 ms o 200 líneas). |
| `docker:logs:end` | `LogEndDTO` | Cierre del flujo de logs (con error opcional si terminó de forma anómala). |
| `net:snapshot` | `NetSnapshotDTO` | Cada `refresh_seconds` mientras Red está visible. |
| `net:sockets` | `SocketsDTO` | Cada 3 s en las subpestañas Puertos y Conexiones. |
| `net:error` | `string` | Error al muestrear interfaces de red. |
| `alert` | `AlertDTO` | Cuando una métrica supera umbral o un contenedor cae inesperadamente. |

## Lista de comprobación al modificar el contrato

Cuando añadas o modifiques un método en [`internal/api`](../internal/api):

1. Define el método y su validación de entrada en `Bridge` (nunca confíes en datos procedentes del WebView).
2. Añade o actualiza el DTO correspondiente (`dto.go`, `docker_dto.go`, etc.) asegurando slices no-nulos con `nonNil(...)`.
3. Actualiza [`frontend/src/lib/types.ts`](../frontend/src/lib/types.ts).
4. Actualiza `Bound`, `Backend`, `wailsBackend` y `mockBackend` en [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts), junto con [`frontend/src/lib/mock.ts`](../frontend/src/lib/mock.ts).
5. Añade pruebas unitarias en `internal/api/*_test.go` y `frontend/src/lib/*.test.ts`, y valida con `just lint-full` y `just test`.
