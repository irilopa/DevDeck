# DevDeck

Panel de escritorio para gestionar **Docker** y **monitorizar el sistema** (CPU, memoria, disco y red) desde una sola ventana. Escrito en Go con [Wails v2](https://wails.io) y Svelte 5. Pensado para Ubuntu 22.04+ (probado en 26.04); hay también una compilación para Windows (ver más abajo).

## Qué incluye

| Pestaña | Contenido |
|---|---|
| **Dashboard** | CPU total y por núcleo, memoria (con caché), swap, discos, carga, tiempo encendido y top 10 de procesos. Terminar procesos con SIGTERM y, si no responden, SIGKILL con confirmación. |
| **Docker** | Contenedores (estado, CPU/RAM en vivo, iniciar/parar/reiniciar/eliminar, terminal, registros en directo y diagnóstico extendido con montajes, red y salidas de *healthcheck*), imágenes (descarga con progreso, prune), volúmenes, redes y proyectos Compose. Autodescubrimiento de contextos Docker, Docker Rootless, Docker Desktop y Podman. |
| **Red** | Tráfico por interfaz con gráficas, puertos en escucha (con aviso si están expuestos), conexiones activas, ping (Linux y Windows), DNS, comprobación de puerto TCP e IP pública (opcional). |
| **Servicios** | Servicios de systemd del sistema y del usuario (iniciar/parar/reiniciar/activar en el arranque, con polkit), registro con `journalctl`, variables de entorno (secretos protegidos bajo demanda) y versiones de herramientas de desarrollo (con `PATH` enriquecido para sesiones gráficas). |
| **Alertas** | Historial local de los últimos 100 avisos de CPU, memoria, disco y caídas inesperadas de contenedores (con opción de borrado y exclusión de puntos de montaje). |
| **Ajustes** | Tema, intervalo de actualización, umbrales de alerta, exclusión de montajes, bandeja del sistema, IP pública e informe de diagnóstico. |

Atajos: **Ctrl+F** busca en la pestaña actual, **F5** actualiza, **Ctrl+Q** sale.

## Instalación

### Paquete .deb (Ubuntu / Debian)

```bash
sudo apt install ./devdeck_1.0.0_amd64.deb
```

Depende de `libgtk-3-0t64` y `libwebkit2gtk-4.1-0`. Recomendados: `libnotify-bin` (avisos de escritorio), `docker.io` y `iputils-ping`.

### Desde el código

Dependencias de compilación en Ubuntu 24.04 o posterior:

```bash
sudo apt install gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
```

Además: Go (versión de `go.mod`), [bun](https://bun.sh), [just](https://github.com/casey/just) y Wails (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`).

```bash
just run          # compila y abre la aplicación
just dev          # modo desarrollo con recarga en caliente
just test         # go test -race ./... y bun test
just lint         # gofmt, go vet y svelte-check
just lint-full    # además golangci-lint
just deb          # paquete en dist/ (requiere nfpm)
just build-windows
```

La etiqueta `webkit2_41` es necesaria porque Ubuntu 24.04+ solo incluye WebKitGTK 4.1.

## Configuración y registros

El fichero de configuración está en `~/.config/devdeck/config.json` (o `$XDG_CONFIG_HOME/devdeck/`); en Windows, en `%AppData%\devdeck`. Se edita desde la pestaña Ajustes. Si el fichero está corrupto, DevDeck guarda automáticamente una copia en `config.json.bak`, muestra un aviso y arranca con los valores por defecto.

El registro local rotativo (máx. 2 × 2 MiB, permisos `0600`) se escribe en `~/.local/state/devdeck/devdeck.log` (`$XDG_STATE_HOME/devdeck/devdeck.log`) en Linux y en `%LocalAppData%\devdeck\logs\devdeck.log` en Windows. Desde Ajustes puedes exportar un informe de diagnóstico limpio (sin variables de entorno ni secretos).

## Seguridad y privacidad

- **Sin privilegios elevados.** DevDeck nunca usa `sudo` ni se ejecuta como root. Las acciones sobre servicios del sistema las autoriza **polkit** mediante el agente de tu sesión gráfica; la contraseña no pasa por la aplicación.
- **Sin shell.** Todos los comandos externos (`systemctl`, `journalctl`, `docker compose`, `ping`, `notify-send`…) se lanzan con argumentos separados, nunca concatenando texto. Los nombres de servicio, hosts, puertos y acciones se validan antes.
- **Acciones destructivas** (eliminar contenedores, imágenes, volúmenes, redes, prune, parar servicios, matar procesos, borrar alertas) piden confirmación que nombra exactamente lo afectado. `compose down` nunca borra volúmenes y el prune elimina uno a uno, sin `force`.
- **Secretos protegidos.** Las variables de entorno detectadas como credenciales (por nombre o por valor: URLs con contraseña, tokens de API, claves privadas, JWT) no viajan en claro al WebView salvo que pulses expresamente «Mostrar» o «Copiar».
- **Instancia única.** Si DevDeck ya está abierto o minimizado en la bandeja, volver a abrirlo desde el menú restaura la ventana existente en lugar de lanzar otro proceso.
- **Sin telemetría.** La única petición de red propia es la consulta de IP pública a `api.ipify.org`, **desactivada por defecto** y solo cuando la pides en la herramienta de Red.

## Alertas y bandeja

Se avisa cuando CPU, memoria o un disco no excluido superan su umbral durante 3 lecturas seguidas, con histéresis de 5 puntos y como mucho un aviso cada 5 minutos por métrica, y opcionalmente cuando un contenedor termina con error, por falta de memoria (OOM) o pasa a `unhealthy`. DevDeck muestra un aviso en la app, envía una notificación de escritorio y conserva las últimas 100 alertas en `alerts.json`, junto a `config.json`. Cuando la ventana se oculta en la bandeja, todo el muestreo de pestañas se suspende y solo queda activa la vigilancia ligera de alertas.

La bandeja usa StatusNotifierItem. En GNOME necesita la extensión *AppIndicator* (viene activada en Ubuntu). Si tu sesión no tiene bandeja, DevDeck lo detecta, desactiva «minimizar a la bandeja» y cerrar la ventana cierra la aplicación.

## Windows

`just build-windows` genera `build/bin/devdeck.exe` por compilación cruzada desde Linux (sin CGO). En GitHub Actions, el flujo de *release* construye además un instalador NSIS. Requiere WebView2 (incluido en Windows 10/11 actuales).

**Estado: compila y pasa `go vet` y el linter para Windows, pero no se ha ejecutado en una máquina Windows real.** Prueba primero con cuidado. Diferencias respecto a Linux:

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
