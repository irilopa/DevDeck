<p align="center">
  <img src="assets/icon-64.png" alt="DevDeck" width="64" height="64">
</p>

<h1 align="center">DevDeck</h1>

<p align="center">
  Panel de escritorio para gestionar Docker y monitorizar el sistema desde una sola ventana.
</p>

<p align="center">
  <a href="https://github.com/irilopa/DevDeck/actions/workflows/ci.yml"><img src="https://github.com/irilopa/DevDeck/actions/workflows/ci.yml/badge.svg" alt="Estado de CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="Licencia MIT"></a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go" alt="Go 1.26">
  <img src="https://img.shields.io/badge/Wails-2.17-DF0000" alt="Wails 2.17">
  <img src="https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte" alt="Svelte 5">
</p>

DevDeck reúne supervisión del sistema, operación de Docker, diagnósticos de red y administración de servicios systemd en una aplicación de escritorio nativa. Está construido con Go, [Wails v2](https://wails.io) y Svelte 5.

> [!NOTE]
> Linux es la plataforma principal. Windows cuenta con compilación y pruebas automatizadas, pero todavía requiere validación manual exhaustiva de la interfaz.

## Contenido

- [Qué incluye](#qué-incluye)
- [Plataformas](#plataformas)
- [Instalación](#instalación)
- [Uso](#uso)
- [Configuración y registros](#configuración-y-registros)
- [Seguridad y privacidad](#seguridad-y-privacidad)
- [Decisiones de diseño](#decisiones-de-diseño)
- [Problemas frecuentes](#problemas-frecuentes)
- [Documentación](#documentación)
- [Decisiones de diseño](#decisiones-de-diseño)
- [Limitaciones conocidas](#limitaciones-conocidas)
- [Contribuir](#contribuir)
- [Licencia](#licencia)

## Qué incluye

| Pestaña | Contenido |
| --- | --- |
| **Dashboard** | CPU total y por núcleo, memoria (con caché), swap, discos, carga, tiempo encendido, franja compacta de **accesos rápidos (fijados)**, top 10 de procesos con línea de comando sanitizada y **buscador global de procesos** por nombre, comando o PID (`Ctrl+F`). Terminar procesos con SIGTERM y, si no responden, SIGKILL con confirmación. |
| **Docker** | Contenedores (estado, CPU/RAM en vivo, **puertos clicables** para abrir en el navegador o copiar `localhost:<puerto>`, fijar arriba, agrupación por proyecto Compose, limpieza confirmada de contenedores parados, iniciar/parar/reiniciar/eliminar, terminal, **visor de logs avanzado** con colores ANSI, regex, filtros de errores/`stderr`/servicio, selector de líneas iniciales y expansión de JSON, y diagnóstico extendido con montajes, red, salidas de *healthcheck* y **variables de entorno con secretos protegidos**), imágenes (descarga con progreso, prune), volúmenes, redes y proyectos **Compose** (`up`, `build`, `pull`, `restart`, `stop`, `down`, logs, fijados y abrir carpeta o terminal del proyecto). Autodescubrimiento de contextos Docker, Docker Rootless, Docker Desktop y Podman. |
| **Red** | Tráfico por interfaz con gráficas, puertos en escucha (con aviso si están expuestos, **puertos clicables** y **cruce automático Puerto ↔ Contenedor Docker** con acceso directo a logs, diagnóstico o parada limpia), conexiones activas, ping (Linux y Windows), DNS, comprobación de puerto TCP (compatible con Winsock2 en Windows) e IP pública (opcional). |
| **Servicios** | Servicios de systemd del sistema y del usuario (fijar servicios arriba, búsqueda con `Ctrl+F`, iniciar/parar/reiniciar/activar en el arranque con polkit), registro con `journalctl`, variables de entorno (secretos protegidos bajo demanda) y versiones de herramientas de desarrollo (con `PATH` enriquecido para sesiones gráficas). |
| **Alertas** | Historial local de los últimos 100 avisos de CPU, memoria, disco y caídas inesperadas de contenedores (con opción de borrado y exclusión de puntos de montaje). |
| **Ajustes** | Tema, intervalo de actualización, umbrales de alerta, exclusión de montajes, bandeja del sistema, IP pública e informe de diagnóstico. |

> [!TIP]
> Pulsa <kbd>Ctrl</kbd>+<kbd>K</kbd> en cualquier vista para abrir la **paleta de comandos rápida** y saltar entre pestañas o ejecutar acciones sobre contenedores, proyectos Compose, puertos y servicios sin soltar el teclado.

## Plataformas

| Plataforma | Estado |
| --- | --- |
| **Linux** | Objetivo principal. Probado en Ubuntu; se empaqueta como `.deb`. |
| **Windows 10/11** | Compilación, análisis y suite de pruebas automatizadas en GitHub Actions (`windows-latest`). Requiere WebView2. |

La automatización de CI valida frontend, Linux y Windows en cada cambio. Las funciones de systemd solo están disponibles en Linux.

## Instalación

Los artefactos generados desde etiquetas `v*` se publican en [GitHub Releases](https://github.com/irilopa/DevDeck/releases), con:

- paquete `.deb` para Linux `amd64`;
- instalador NSIS para Windows;
- sumas de verificación SHA-256 (`SHA256SUMS.txt`).

### Paquete .deb (Ubuntu / Debian)

Descargue el paquete correspondiente y ejecute:

```bash
sudo apt install ./devdeck_<version>_amd64.deb
```

Depende de `libgtk-3-0t64` y `libwebkit2gtk-4.1-0`. Recomendados: `libnotify-bin` (avisos de escritorio), `docker.io` y `iputils-ping`.

### Desde el código

Dependencias de compilación en Ubuntu 24.04 o posterior:

```bash
sudo apt install gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
```

Además: Go (versión de [`go.mod`](go.mod)), [Bun](https://bun.sh) (≥ 1.4), [Just](https://just.systems) y Wails (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`).

```bash
just run          # compila y abre la aplicación
just dev          # modo desarrollo con recarga en caliente
just test         # go test -race ./... y bun test
just lint         # gofmt, go vet y svelte-check
just lint-full    # además golangci-lint
just deb          # paquete en dist/ (requiere nfpm)
just build-windows
```

La etiqueta `webkit2_41` es necesaria porque Ubuntu 24.04+ solo incluye WebKitGTK 4.1. Para entornos remotos compatibles, [`.agents/environment.json`](.agents/environment.json) automatiza la instalación de dependencias y la compilación inicial del frontend. Consulte [`CONTRIBUTING.md`](CONTRIBUTING.md) para preparar el entorno de desarrollo y enviar cambios.

## Uso

### Atajos de teclado

| Atajo | Acción |
| --- | --- |
| <kbd>Ctrl</kbd>+<kbd>K</kbd> | Abrir la paleta de comandos rápida |
| <kbd>Ctrl</kbd>+<kbd>1</kbd> – <kbd>Ctrl</kbd>+<kbd>6</kbd> | Cambiar directamente de pestaña |
| <kbd>Ctrl</kbd>+<kbd>F</kbd> | Buscar en la pestaña actual (Dashboard, Docker, Red, Servicios, Entorno y Logs) |
| <kbd>F5</kbd> | Actualizar los datos de la pestaña actual |
| <kbd>?</kbd> o <kbd>Ctrl</kbd>+<kbd>/</kbd> | Mostrar el diálogo de ayuda de atajos |
| <kbd>Ctrl</kbd>+<kbd>Q</kbd> | Cerrar la aplicación (aunque esté activo «minimizar a la bandeja») |

Las acciones destructivas muestran siempre una confirmación que identifica exactamente el recurso afectado.

## Configuración y registros

El fichero de configuración está en `~/.config/devdeck/config.json` (o `$XDG_CONFIG_HOME/devdeck/`); en Windows, en `%AppData%\devdeck`. Se edita desde la pestaña Ajustes y persiste también los elementos fijados (`pinned_containers`, `pinned_compose`, `pinned_services`). Si el fichero está corrupto, DevDeck guarda automáticamente una copia en `config.json.bak`, muestra un aviso y arranca con los valores por defecto.

El registro local rotativo (máx. 2 × 2 MiB, permisos `0600`) se escribe en `~/.local/state/devdeck/devdeck.log` (`$XDG_STATE_HOME/devdeck/devdeck.log`) en Linux y en `%LocalAppData%\devdeck\logs\devdeck.log` en Windows. Desde Ajustes puedes exportar un informe de diagnóstico limpio (sin variables de entorno ni secretos).

## Seguridad y privacidad

- **Sin privilegios elevados.** DevDeck nunca usa `sudo` ni se ejecuta como root. Las acciones sobre servicios del sistema las autoriza **polkit** mediante el agente de tu sesión gráfica; la contraseña no pasa por la aplicación.
- **Sin shell y rutas confiables.** Todos los comandos externos (`systemctl`, `journalctl`, `docker compose`, `ping`, `notify-send`, `xdg-open`…) se lanzan con argumentos separados, nunca concatenando texto. Los nombres de servicio, hosts, puertos, URLs (`http`/`https`) y acciones se validan antes, y las carpetas o terminales de proyectos Compose se resuelven siempre desde las etiquetas del daemon Docker, nunca desde la interfaz.
- **Acciones destructivas confirmadas.** Eliminar contenedores (incluyendo la limpieza de parados), imágenes, volúmenes, redes, prune, parar servicios, matar procesos y borrar alertas piden confirmación nombrando exactamente lo afectado. `compose down` nunca borra volúmenes y la limpieza elimina uno a uno, sin `force`.
- **Secretos protegidos.** Las variables de entorno detectadas como credenciales (por nombre o por valor: URLs con contraseña, tokens de API, claves privadas, JWT) no viajan en claro al WebView —tanto en la pestaña Entorno como en el diagnóstico de contenedores— salvo que pulses expresamente «Mostrar» o «Copiar». Además, las líneas de comando de procesos mostradas en el Dashboard ocultan contraseñas y tokens detectados en flags o URLs.
- **Instancia única.** Si DevDeck ya está abierto o minimizado en la bandeja, volver a abrirlo desde el menú restaura la ventana existente en lugar de lanzar otro proceso.
- **Sin telemetría.** La única petición de red propia es la consulta de IP pública a `api.ipify.org`, **desactivada por defecto** y solo cuando la pides en la herramienta de Red.

Para informar de una vulnerabilidad, siga la [política de seguridad](SECURITY.md). No publique credenciales ni datos sensibles en incidencias públicas.

## Alertas y bandeja

Se avisa cuando CPU, memoria o un disco no excluido superan su umbral durante 3 lecturas seguidas, con histéresis de 5 puntos y como mucho un aviso cada 5 minutos por métrica, y opcionalmente cuando un contenedor termina con error, por falta de memoria (OOM) o pasa a `unhealthy`. DevDeck muestra un aviso en la app, envía una notificación de escritorio y conserva las últimas 100 alertas en `alerts.json`, junto a `config.json`. Cuando la ventana se oculta en la bandeja, todo el muestreo de pestañas se suspende y solo queda activa la vigilancia ligera de alertas.

La bandeja usa StatusNotifierItem. En GNOME necesita la extensión *AppIndicator* (viene activada en Ubuntu). Si tu sesión no tiene bandeja, DevDeck lo detecta, desactiva «minimizar a la bandeja» y cerrar la ventana cierra la aplicación.

## Windows

`just build-windows` genera `build/bin/devdeck.exe` por compilación cruzada desde Linux (sin CGO). En GitHub Actions, el flujo de *release* construye además un instalador NSIS. Requiere WebView2 (incluido en Windows 10/11 actuales).

**Estado: compila y ejecuta la suite automatizada en un entorno Windows real, pero la interfaz todavía no cuenta con una validación manual exhaustiva.** Prueba primero con cuidado. Diferencias respecto a Linux:

- No hay pestaña de servicios de systemd; se mantiene la vista de Entorno y versiones.
- Terminar un proceso usa `taskkill` (el cierre ordenado solo llega a procesos con ventana); «Matar» usa `taskkill /F`.
- Las notificaciones usan un *toast* de Windows mediante PowerShell.
- El terminal de un contenedor se abre en Windows Terminal (`wt.exe`) o en `cmd.exe`.
- Docker se conecta a la tubería nombrada de Docker Desktop. La carga media del sistema puede salir a 0.

## Problemas frecuentes

- **«Permiso denegado» en Docker:** tu usuario no está en el grupo `docker`: `sudo usermod -aG docker $USER` y reinicia la sesión.
- **Docker apagado:** la pestaña lo indica y reintenta sola; puedes forzarlo con F5.
- **Al reiniciar un servicio no aparece la ventana de contraseña:** tu sesión no tiene agente polkit (`polkit-gnome-authentication-agent-1` o el de tu escritorio).
- **No llegan notificaciones:** instala `libnotify-bin`.
- **Pantalla en blanco:** comprueba que está instalado `libwebkit2gtk-4.1-0`.

## Documentación

La documentación detallada vive en [`docs/`](docs/README.md):

| Guía | Contenido |
| --- | --- |
| [`docs/GUIA_USO.md`](docs/GUIA_USO.md) | Flujos diarios: paleta `Ctrl+K`, fijados, puertos clicables, visor de logs y `config.json`. |
| [`docs/ARQUITECTURA.md`](docs/ARQUITECTURA.md) | Arquitectura Go + Wails v2 + Svelte 5, mapa de paquetes, ciclo de muestreo y mocks. |
| [`docs/API_BRIDGE.md`](docs/API_BRIDGE.md) | Contrato completo de `internal/api.Bridge` y catálogo de eventos push. |
| [`docs/SEGURIDAD_Y_DESPLIEGUE.md`](docs/SEGURIDAD_Y_DESPLIEGUE.md) | Modelo de seguridad, empaquetado `.deb`/NSIS y pipelines de GitHub Actions. |
| [`DESIGN.md`](DESIGN.md) | Sistema visual, temas claro/oscuro, tipografía y accesibilidad WCAG AA. |

## Decisiones de diseño

- La lógica (`internal/*`) no importa Wails: la interfaz habla con ella mediante `internal/api` con interfaces sustituibles por simuladores, y la interfaz web funciona en un navegador con datos de prueba (`just dev`, parámetros `?docker=permission`, `?net=empty`, `?tray=no`, `?os=windows`).
- Las goroutines de muestreo solo corren mientras su pestaña está visible; la excepción son las alertas. Las listas de servicios se piden desde la interfaz cada 5 s mientras la pestaña está abierta.
- El historial usa búferes circulares de 120 muestras.
- Todos los textos están centralizados en `frontend/src/lib/i18n.ts` (solo español).
- Las decisiones de diseño visual están en `DESIGN.md`.

## Limitaciones conocidas

- **Consumo en reposo:** antes de separar el muestreo de alertas, se midieron unos 4,6 % de CPU y 244 MB (PSS) con el Dashboard visible y un intervalo de 2 s. El objetivo inicial es <3 % de CPU y <150 MB.
- **Posición de la ventana:** Wails no puede leerla ni fijarla en Wayland; solo se recuerda el tamaño.
- Los umbrales de disco son uno solo para todos los puntos de montaje.
- Las variables de entorno mostradas son las del proceso DevDeck, que pueden diferir de las de tu terminal.
- Solo español, tema oscuro por defecto (claro y «del sistema» disponibles).

## Contribuir

Las contribuciones, informes de errores y propuestas de mejora son bienvenidos:

1. revise las [incidencias existentes](https://github.com/irilopa/DevDeck/issues);
2. consulte la [guía de contribución](CONTRIBUTING.md);
3. ejecute las comprobaciones y pruebas aplicables antes de abrir una solicitud de extracción.

## Licencia

Distribuido bajo la [licencia MIT](LICENSE).
