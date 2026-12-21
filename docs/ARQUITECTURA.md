# Arquitectura de DevDeck

DevDeck es una aplicación de escritorio nativa construida con **Go**, **Wails v2** y **Svelte 5**. Su diseño separa estrictamente la lógica de dominio del transporte gráfico para poder probar todo el backend con `-race` sin necesidad de ventana y desarrollar la interfaz en un navegador normal con simuladores.

## Vista general por capas

```mermaid
flowchart LR
  UI["Frontend Svelte 5 (frontend/src/)"]
  Contract["backend.ts (Wails / Mock)"]
  Runtime["main.go + platform.go (Wails v2 Runtime)"]
  Bridge["internal/api.Bridge y Service"]
  Domain["Paquetes de dominio (internal/*)"]
  OS["SO / Docker / systemd / /proc"]

  UI --> Contract
  Contract --> Runtime
  Runtime --> Bridge
  Bridge --> Domain
  Domain --> OS
  Bridge -. "Eventos push (Emitter)" .-> Runtime
  Runtime -. "runtime.EventsEmit" .-> UI
```

> [!IMPORTANT]
> Ningún paquete bajo [`internal/`](../internal) importa `github.com/wailsapp/wails/v2`. El único punto de acoplamiento con Wails vive en [`main.go`](../main.go) y [`platform.go`](../platform.go), que inyectan implementaciones de [`api.Emitter`](../internal/api/service.go) y [`api.Platform`](../internal/api/docker.go).

## Mapa de módulos del backend (`internal/`)

| Paquete | Responsabilidad |
| --- | --- |
| [`internal/api`](../internal/api) | Orquesta el ciclo de vida (`Service`), el muestreo por pestaña activa, los eventos push y expone únicamente los métodos seguros en `Bridge`. |
| [`internal/sysmon`](../internal/sysmon) | Métricas del sistema (CPU total y por núcleo, RAM/caché, swap, discos, carga, uptime), historial en búfer circular de 120 muestras, búsqueda de procesos y `cmdline` sanitizada. |
| [`internal/dockerx`](../internal/dockerx) | Wrapper sobre el SDK oficial de Docker (`LazySDK`), autodescubrimiento de sockets/contextos (Docker, Rootless, Desktop, Podman), `Hub` de estadísticas, eventos en tiempo real, diagnóstico de contenedores y CLI de `docker compose`. |
| [`internal/netmon`](../internal/netmon) | Tráfico por interfaz (`rx`/`tx` con historial), puertos en escucha, conexiones TCP, ping multiplataforma, DNS, comprobación TCP (incluyendo errores Winsock2 en Windows) e IP pública opcional. |
| [`internal/systemd`](../internal/systemd) | Gestión de unidades systemd (`system` y `user`) mediante `systemctl` (autorizado por polkit) y streaming de registros con `journalctl`. Solo activo en Linux. |
| [`internal/devenv`](../internal/devenv) | Variables de entorno del proceso con detección heurística de secretos (por nombre y valor), enriquecimiento de `PATH` para sesiones gráficas y consulta paralela de versiones de herramientas. |
| [`internal/alerts`](../internal/alerts) | Evaluador con ventana de 3 lecturas, histéresis de 5 puntos y enfriamiento de 5 minutos, historial rotativo (`alerts.json`, máx. 100 entradas) y notificaciones nativas de escritorio. |
| [`internal/config`](../internal/config) | Persistencia atómica (fichero temporal + `rename`, permisos `0600`) de `config.json`, normalización defensiva, copia `.bak` ante JSON corrupto y listas de elementos fijados. |
| [`internal/logging`](../internal/logging) | Registro rotativo local (máx. 2 × 2 MiB, permisos `0600`) y lectura de cola segura para el informe de diagnóstico. |
| [`internal/termx`](../internal/termx) | Apertura de terminales y carpetas en Linux/macOS (`open_unix.go`) y Windows (`open_windows.go`) pasando siempre argumentos separados, sin invocar un shell con texto concatenado. |
| [`internal/tray`](../internal/tray) | Icono en bandeja del sistema mediante StatusNotifierItem y detección automática de disponibilidad en el escritorio. |

## Estructura del frontend (`frontend/src/`)

| Ruta | Contenido |
| --- | --- |
| [`frontend/src/App.svelte`](../frontend/src/App.svelte) | Marco principal, gestión de pestañas, atajos globales (`Ctrl+K`, `Ctrl+1–6`, `Ctrl+F`, `F5`, `?`, `Ctrl+Q`) y recepción de eventos base. |
| [`frontend/src/components/`](../frontend/src/components) | Componentes Svelte 5 con runas (`$state`, `$derived`, `$effect`): vistas principales, paneles de recursos, `LogsView.svelte`, `CommandPalette.svelte`, `ShortcutsDialog.svelte` y `ConfirmHost.svelte`. |
| [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts) | Contrato TypeScript con `window.go.api.Bridge` y cambio automático al simulador cuando se abre fuera de Wails. |
| [`frontend/src/lib/mock.ts`](../frontend/src/lib/mock.ts) | Simulador completo para `bun run dev` en navegador (soporta `?docker=permission`, `?docker=no-daemon`, `?docker=empty`, `?net=empty`, `?tray=no`, `?os=windows`, `?alerts=demo`). |
| [`frontend/src/lib/*.svelte.ts`](../frontend/src/lib) | Estado reactivo compartido entre vistas (`docker.svelte.ts`, `net.svelte.ts`, `pins.svelte.ts`, `nav.svelte.ts`, `toast.svelte.ts`, `confirm.svelte.ts`, `resource.svelte.ts`). |
| [`frontend/src/lib/i18n.ts`](../frontend/src/lib/i18n.ts) | Diccionario tipado de textos de la interfaz en español. |

## Ciclo de vida y consumo de recursos

```mermaid
sequenceDiagram
  participant U as Usuario / UI
  participant S as api.Service
  participant M as Monitores (sysmon / docker / net)
  participant A as Vigilancia de alertas

  U->>S: Startup(ctx)
  S->>A: Inicia vigilancia ligera (cada >= 5 s)
  U->>S: SetActiveTab("dashboard")
  S->>M: Arranca dashboardLoop
  U->>S: SetActiveTab("docker")
  S->>M: Cancela dashboardLoop y arranca dockerLoop
  U->>S: Ocultar ventana en bandeja
  S->>M: Cancela muestreo de pestaña activa
  Note over A: Solo las alertas continúan activas
  U->>S: Restaurar ventana
  S->>M: Reanuda el bucle de la pestaña activa
```

Principios clave de rendimiento:
- **Muestreo bajo demanda por pestaña:** solo corre la goroutine de la pestaña visible (`dashboard`, `docker` o `network`). Al cambiar de pestaña o minimizar a la bandeja, el contexto anterior se cancela de inmediato.
- **Muestreo compartido:** `sysmon.Monitor` aplica una separación mínima (`minGap = 500 ms`) para que Dashboard y Alertas reutilicen la misma lectura sin distorsionar los deltas de CPU.
- **Lotes de logs:** `pumpLogs` agrupa las líneas cada `100 ms` o `200 líneas`, evitando saturar el puente JS cuando un contenedor escribe miles de líneas por segundo.
- **Memoria acotada:** historial de métricas en búfer circular de `120` puntos; `LogsView` conserva un máximo de `5000` líneas en memoria y renderiza hasta `1500` simultáneamente usando `$state.raw`.

## Modo desarrollo en navegador (sin Wails)

Al ejecutar `cd frontend && bun run dev`, la interfaz detecta la ausencia de `window.go.api.Bridge` y carga automáticamente [`mock.ts`](../frontend/src/lib/mock.ts). Puedes forzar distintos escenarios mediante parámetros de URL:

| Parámetro | Escenario simulado |
| --- | --- |
| `?docker=permission` | Error de permisos en el socket de Docker. |
| `?docker=no-daemon` | Daemon de Docker detenido o inaccesible. |
| `?docker=empty` | Listas vacías en Docker y Compose. |
| `?net=empty` | Sin puertos en escucha ni conexiones activas. |
| `?tray=no` | Escritorio sin soporte de bandeja del sistema. |
| `?os=windows` | Simula entorno Windows (oculta unidades systemd, mantiene Entorno). |
| `?alerts=demo` / `?alerts=empty` | Pre-carga una alerta de demostración o silencia la alerta inicial. |
