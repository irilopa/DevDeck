# Referencia del Frontend (Svelte 5)

El frontend es una **SPA** construida con **Svelte `^5.60.2` (Runes)**, **TypeScript `^5.9`**, **Vite `^8.4.1`** y **Bun**, sin **SvelteKit** ni librerías externas de CSS o componentes. Los estilos emplean variables CSS nativas con `light-dark()` definidas en [`frontend/src/app.css`](../frontend/src/app.css) y las fuentes locales `@fontsource-variable/inter` y `@fontsource-variable/jetbrains-mono`.

## Navegación y rutas (sin SvelteKit)

No existe router por URL. La navegación entre las seis pestañas se gestiona mediante estado reactivo en [`App.svelte`](../frontend/src/App.svelte) y [`nav.svelte.ts`](../frontend/src/lib/nav.svelte.ts):

- Pestañas (`TabId`): `'dashboard'`, `'docker'`, `'network'`, `'services'`, `'alerts'`, `'settings'`.
- Al cambiar de pestaña, `select(id)` llama a `backend.setActiveTab(id)`, mueve el scroll arriba y enfoca el `<h1>` de la vista para accesibilidad por teclado.
- Atajos globales registrados en `<svelte:window onkeydown={onkey}>`:
  - `Ctrl/Cmd + 1–6`: salto directo a cada pestaña.
  - `Ctrl/Cmd + K`: abrir/cerrar `CommandPalette`.
  - `Ctrl/Cmd + F`: dispara el evento DOM `devdeck:find` (escuchado por `Dashboard`, `Services` y vistas con filtro).
  - `F5`: actualiza la pestaña actual (emite `devdeck:refresh` en Servicios o llama a `backend.*Refresh()`).
  - `?` o `Ctrl/Cmd + /`: abre `ShortcutsDialog` si no hay un `<dialog open>`.
  - `Ctrl/Cmd + Q`: llama a `backend.quit()`.
- **Temas:** [`theme.ts`](../frontend/src/lib/theme.ts) aplica `data-theme="dark"` o `data-theme="light"` en `<html>`, o elimina el atributo para `'system'`.

## Estado reactivo (módulos `*.svelte.ts`)

DevDeck no utiliza stores heredados de Svelte 4. Todo el estado compartido usa **Runes (`$state`)** en 7 módulos bajo [`frontend/src/lib/`](../frontend/src/lib):

| Módulo | Estado / exportaciones | Responsabilidad |
| --- | --- | --- |
| [`docker.svelte.ts`](../frontend/src/lib/docker.svelte.ts) | `docker`, `SubTab`, `attachDocker(b)` | Estado de conexión (`status`), contenedores, estadísticas en vivo, subpestaña activa (`containers`/`images`/`volumes`/`networks`/`compose`), descargas `pull`, eventos `compose` y contador de recarga. |
| [`net.svelte.ts`](../frontend/src/lib/net.svelte.ts) | `net`, `NetSub`, `attachNet(b)` | Instantánea de tráfico (`snap`), sockets (`sockets`), errores y subpestaña (`traffic`/`ports`/`conns`/`tools`). |
| [`pins.svelte.ts`](../frontend/src/lib/pins.svelte.ts) | `pins`, `setPins`, `isPinned`, `togglePin` | Recursos fijados (`containers`, `compose`, `services`) sincronizados con `config.json`. |
| [`nav.svelte.ts`](../frontend/src/lib/nav.svelte.ts) | `nav`, `NavIntent`, `registerTabSelector`, `goTab`, `openContainerLogs`, `openContainerDiagnosis`, `openComposeLogs`, `openServiceLogs`, `consumeNavIntent` | Navegación cruzada entre pestañas (p. ej. desde `Red → Puertos` o `CommandPalette` hacia logs/diagnóstico de un contenedor). |
| [`confirm.svelte.ts`](../frontend/src/lib/confirm.svelte.ts) | `confirmState`, `ConfirmRequest`, `confirmDialog` | Cola de diálogos de confirmación basados en `Promise<boolean>` renderizados por `ConfirmHost.svelte`. |
| [`toast.svelte.ts`](../frontend/src/lib/toast.svelte.ts) | `toasts`, `Toast`, `ToastKind`, `toast`, `dismissToast` | Notificaciones temporales con seguimiento de temporizadores (`Map`) y cierre manual inmediato (`dismissToast(id)`). |
| [`resource.svelte.ts`](../frontend/src/lib/resource.svelte.ts) | `useResource<T>(fetch)`, `errText` | Helper genérico de carga/error/recarga para listas de recursos (imágenes, volúmenes, redes, Compose). |

## Capa de servicios y utilidades (`frontend/src/lib/`)

| Archivo | Propósito |
| --- | --- |
| [`session.ts`](../frontend/src/lib/session.ts) | Exporta la instancia única `backend = createBackend()`. |
| [`backend.ts`](../frontend/src/lib/backend.ts) | Contrato `Bound` (54 métodos), adaptador Wails (`window.go.api.Bridge` / `window.runtime`) y conmutación automática al mock fuera de Wails. |
| [`mock.ts`](../frontend/src/lib/mock.ts) | Simulador completo para desarrollo en navegador (ver parámetros `?docker=...`, `?net=...`, `?os=...` en [`docs/arquitectura.md`](arquitectura.md#2-selección-automática-de-entorno-wails-vs-navegador)). |
| [`types.ts`](../frontend/src/lib/types.ts) | Interfaces TypeScript equivalentes a los DTOs Go. |
| [`i18n.ts`](../frontend/src/lib/i18n.ts) | Diccionario centralizado en español (`t(key, ...args)`). |
| [`theme.ts`](../frontend/src/lib/theme.ts) | Aplica el tema claro, oscuro o del sistema sobre `document.documentElement`. |
| [`logs.ts`](../frontend/src/lib/logs.ts) | `MAX_LINES = 5000`, `MAX_RENDER = 1500`, parser ANSI (`parseAnsi`/`toPlainText`), `compileRegex`, `highlight`, `isErrorLike`, `extractService`, `tryFormatJson` y `logFileName`. |
| [`dockerutil.ts`](../frontend/src/lib/dockerutil.ts) | Ordenación/filtrado de contenedores, `primaryAction`, `parsePublishedPort`, agrupación Compose y validadores. |
| [`netutil.ts`](../frontend/src/lib/netutil.ts) | `niceMax`, `rate`, `wellKnown`, `filterPorts`/`filterConns`, `validHost`, `validPort`, `lossLevel`, `canFree`. |
| [`svcutil.ts`](../frontend/src/lib/svcutil.ts) | Ordenación/filtrado de unidades `systemd`, `shortName`, `maskValue` y utilidades de salud. |
| [`chart.ts`](../frontend/src/lib/chart.ts) | Geometría SVG sin librerías (`seriesPoints`, `linePath`, `areaPath`). |
| [`format.ts`](../frontend/src/lib/format.ts) | Formateo de bytes (`bytes`), `uptime`, `percent` y nivel semántico (`level`: `ok` / `warn` / `danger`). |
| [`proc.ts`](../frontend/src/lib/proc.ts) | Flujo compartido `endProcessFlow` (`SIGTERM` → espera → confirmación de `SIGKILL`). |
| [`prune.ts`](../frontend/src/lib/prune.ts) | Flujo de previsualización y confirmación para limpieza de imágenes, volúmenes y redes. |

## Catálogo de componentes Svelte (33 archivos)

### Raíz y layout

| Componente | Props (`$props`) | Función |
| --- | --- | --- |
| [`App.svelte`](../frontend/src/App.svelte) | — | Marco principal (`.shell`), selección de pestañas, suscripciones a eventos, atajos globales, modales y `Toasts`. |
| [`Sidebar.svelte`](../frontend/src/components/Sidebar.svelte) | `active`, `onselect`, `onpalette`, `onshortcuts` | Barra lateral de navegación (`204px` en escritorio, rail compacto en estrecho) con accesos a `Comandos` (`Ctrl+K`) y `Atajos` (`?`). |
| [`Placeholder.svelte`](../frontend/src/components/Placeholder.svelte) | `tab: TabId` | Marcador genérico para pestañas sin vista. |

### Dashboard

| Componente | Props (`$props`) | Función |
| --- | --- | --- |
| [`Dashboard.svelte`](../frontend/src/components/Dashboard.svelte) | `snap: Snapshot \| null`, `error?: string` | Tarjetas de CPU, Memoria, franja unificada `Swap \| Sistema \| Discos`, accesos fijados, buscador global de procesos y tablas Top 10. |
| [`Chart.svelte`](../frontend/src/components/Chart.svelte) | `data`, `capacity`, `color`, `label`, `max?`, `grid?`, `dot?`, `axis?`, `emphasis?`, `timeLabels?` | Gráfico SVG de líneas y área con eje Y opcional y etiquetas temporales alineadas al trazado. |
| [`CoreBars.svelte`](../frontend/src/components/CoreBars.svelte) | `cores: number[]` | Barras verticales de carga por núcleo con índices `0..N-1` cuando hay ≤ 16 núcleos. |
| [`Meter.svelte`](../frontend/src/components/Meter.svelte) | `value: number`, `label: string` | Barra horizontal de progreso con color semántico. |
| [`ProcessTable.svelte`](../frontend/src/components/ProcessTable.svelte) | `caption`, `rows: Proc[]`, `metric: 'cpu' \| 'ram' \| 'both'`, `onend` | Tabla accesible con cabecera visible (`PID`, `PROCESO`, `CPU`/`RAM`/`CPU · RAM`), `cmdline` truncada y acción terminar. |

### Docker

| Componente | Props (`$props`) | Función |
| --- | --- | --- |
| [`Docker.svelte`](../frontend/src/components/Docker.svelte) | — | Cabecera con subpestañas (Contenedores, Imágenes, Volúmenes, Redes, Compose), `DockerUnavailable`, modales de logs y diagnóstico. |
| [`DockerUnavailable.svelte`](../frontend/src/components/DockerUnavailable.svelte) | `status: DockerStatus` | Guía contextual cuando Docker está detenido o sin permisos. |
| [`ContainersPane.svelte`](../frontend/src/components/ContainersPane.svelte) | `onlogs`, `oninspect` | Filtros, búsqueda, agrupación por Compose, limpieza confirmada de detenidos y listado de filas. |
| [`ContainerRow.svelte`](../frontend/src/components/ContainerRow.svelte) | `c`, `stat?`, `busy?`, `onaction`, `onlogs`, `oninspect`, `onterminal`, `oncopy` | Fila de contenedor con consumo en vivo, puertos clicables/copiables, fijar y menú de acciones. |
| [`ContainerDiagnosis.svelte`](../frontend/src/components/ContainerDiagnosis.svelte) | `container`, `onclose`, `onlogs` | Diálogo `<dialog>` con estado, salidas de *healthcheck*, comando, redes, montajes y variables de entorno (secretos protegidos). |
| [`ImagesPane.svelte`](../frontend/src/components/ImagesPane.svelte) | — | Lista de imágenes, descarga `pull` con barra de progreso/cancelación y `prune`. |
| [`VolumesPane.svelte`](../frontend/src/components/VolumesPane.svelte) | — | Lista de volúmenes, borrado individual y `prune`. |
| [`NetworksPane.svelte`](../frontend/src/components/NetworksPane.svelte) | — | Lista de redes, inspección detallada en diálogo, borrado y `prune`. |
| [`ComposePane.svelte`](../frontend/src/components/ComposePane.svelte) | `onlogs: (p: ComposeProject) => void` | Proyectos Compose con fijado, `up`, `build`, `pull`, `restart`, `stop`, `down`, logs, abrir carpeta y terminal. |

### Red

| Componente | Props (`$props`) | Función |
| --- | --- | --- |
| [`NetworkTab.svelte`](../frontend/src/components/NetworkTab.svelte) | — | Contenedor con subpestañas (Tráfico, Puertos, Conexiones, Herramientas). |
| [`TrafficPane.svelte`](../frontend/src/components/TrafficPane.svelte) | — | IPs locales y gráficas `rx`/`tx` por interfaz. |
| [`PortsPane.svelte`](../frontend/src/components/PortsPane.svelte) | — | Puertos en escucha, aviso de exposición, cruce **Puerto ↔ Contenedor Docker** y acción liberar puerto. |
| [`ConnsPane.svelte`](../frontend/src/components/ConnsPane.svelte) | — | Tabla filtrable de conexiones activas. |
| [`ToolsPane.svelte`](../frontend/src/components/ToolsPane.svelte) | — | Herramientas Ping, consulta DNS, comprobación TCP y consulta opcional de IP pública. |

### Servicios, Alertas y Ajustes

| Componente | Props (`$props`) | Función |
| --- | --- | --- |
| [`Services.svelte`](../frontend/src/components/Services.svelte) | — | Gestiona subpestañas Servicios (solo si `servicesEnabled`), Entorno y modal de logs `journalctl`. |
| [`ServicesPane.svelte`](../frontend/src/components/ServicesPane.svelte) | `onlogs: (scope: Scope, u: ServiceUnit) => void` | Listado de unidades `system`/`user`, fijado, búsqueda y acciones `polkit`. |
| [`EnvPane.svelte`](../frontend/src/components/EnvPane.svelte) | — | Variables de entorno con secretos ocultos bajo demanda y versiones de herramientas. |
| [`Alerts.svelte`](../frontend/src/components/Alerts.svelte) | `records: AlertRecord[] \| null`, `error: boolean`, `oncleared?` | Historial persistente de alertas con borrado confirmado. |
| [`Settings.svelte`](../frontend/src/components/Settings.svelte) | — | Formulario de preferencias (tema, refresco, umbrales, montajes excluidos, bandeja, IP pública) y exportación de diagnóstico. |

### Transversales y diálogos

| Componente | Props (`$props`) | Función |
| --- | --- | --- |
| [`LogsView.svelte`](../frontend/src/components/LogsView.svelte) | `title`, `subtitle`, `name`, `services?`, `open`, `onclose` | Visor de logs compartido (ANSI, regex, solo errores/`stderr`/servicio, `tail`, JSON expandible, copiar/guardar sin ANSI). |
| [`CommandPalette.svelte`](../frontend/src/components/CommandPalette.svelte) | `servicesEnabled`, `onrefresh`, `onclose` | Paleta `Ctrl+K` con búsqueda multicriterio sobre pestañas, contenedores, Compose, puertos y servicios. |
| [`ShortcutsDialog.svelte`](../frontend/src/components/ShortcutsDialog.svelte) | `onclose` | Diálogo modal de atajos de teclado (`?` / `Ctrl+/`). |
| [`ConfirmHost.svelte`](../frontend/src/components/ConfirmHost.svelte) | — | Renderiza el diálogo de confirmación activo de `confirm.svelte.ts`. |
| [`Toasts.svelte`](../frontend/src/components/Toasts.svelte) | — | Lista fija inferior derecha con `pointer-events: none` en contenedor y botón de cierre manual `×` (`aria-label="Cerrar aviso"`). |
| [`Icon.svelte`](../frontend/src/components/Icon.svelte) | `name: string`, `size?: number` | Iconos SVG propios (`24×24`, `stroke-width="1.7"`). |
