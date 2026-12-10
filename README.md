# DevDeck

Panel de escritorio para gestionar **Docker** y **monitorizar el sistema** (CPU, memoria, disco y red) desde una sola ventana. Escrito en Go con [Wails v2](https://wails.io) y Svelte 5. Pensado para Ubuntu 22.04+ (probado en 26.04); hay también una compilación para Windows (ver más abajo).

## Qué incluye

| Pestaña | Contenido |
|---|---|
| **Dashboard** | CPU total y por núcleo, memoria (con caché), swap, discos, carga, tiempo encendido y top 10 de procesos. Terminar procesos con SIGTERM y, si no responden, SIGKILL con confirmación. |
| **Docker** | Resumen del espacio en disco (como `docker system df`, con lo recuperable y acceso directo a la limpieza). Contenedores (estado, CPU/RAM en vivo, iniciar/parar/reiniciar/eliminar, terminal, registros en directo (búsqueda, filtro de avisos y errores, pausa al desplazarse, copiar y guardar), diagnóstico y enlace a los puertos publicados), imágenes (descarga con progreso, prune), volúmenes, redes y proyectos Compose (también abiertos desde su `compose.yaml`, aunque aún no tengan contenedores). |
| **Red** | Tráfico por interfaz con gráficas, puertos en escucha (con aviso si están expuestos), conexiones activas, ping, DNS, comprobación de puerto TCP e IP pública (opcional). |
| **Servicios** | Servicios de systemd del sistema y del usuario (iniciar/parar/reiniciar/activar en el arranque, con polkit), registro con `journalctl`, variables de entorno de tu shell, como en una terminal nueva (secretos ocultos), y versiones de herramientas de desarrollo. |
| **Alertas** | Historial local de los últimos 100 avisos de CPU, memoria y disco, con hora, valor y umbral. |
| **Ajustes** | Tema, intervalo de actualización, umbrales de alerta (también uno propio por punto de montaje), bandeja del sistema, IP pública. |

Atajos: **Ctrl+K** abre la paleta de comandos (ir a una sección, ver registros o reiniciar un contenedor, reiniciar un servicio…), **Ctrl+F** busca en la pestaña actual, **F5** actualiza, **Ctrl+Q** sale.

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
just medir        # consumo de CPU y memoria en reposo (ver scripts/medir-consumo.sh)
just build-windows
```

La etiqueta `webkit2_41` es necesaria porque Ubuntu 24.04+ solo incluye WebKitGTK 4.1.

## Configuración

El fichero está en `~/.config/devdeck/config.json` (o `$XDG_CONFIG_HOME/devdeck/`); en Windows, en `%AppData%\devdeck`. Se edita desde la pestaña Ajustes. Los proyectos de Compose abiertos con «Abrir proyecto…» se guardan ahí (`compose_files`, como mucho 20); «Quitar de la lista» los olvida sin tocar sus contenedores. Si el fichero está corrupto, DevDeck lo anota en el registro y arranca con los valores por defecto; el fichero se sobrescribe la próxima vez que se guarde algo (por ejemplo, al cerrar la ventana), así que haz una copia si quieres conservarlo.

## Seguridad y privacidad

- **Sin privilegios elevados.** DevDeck nunca usa `sudo` ni se ejecuta como root. Las acciones sobre servicios del sistema las autoriza **polkit** mediante el agente de tu sesión gráfica; la contraseña no pasa por la aplicación.
- **Sin shell.** Todos los comandos externos (`systemctl`, `journalctl`, `docker compose`, `ping`, `notify-send`…) se lanzan con argumentos separados, nunca concatenando texto. Los nombres de servicio, hosts, puertos y acciones se validan antes. La única excepción es la vista de Entorno: arranca tu shell de inicio de sesión (`$SHELL -l -i -c`, solo bash, zsh, fish, sh, dash, ksh o mksh) con un guion fijo que imprime sus variables, con 4 s de límite. Como en una terminal nueva, eso ejecuta tus ficheros de arranque (`~/.bashrc`, `~/.zshrc`…).
- **Acciones destructivas** (eliminar contenedores, imágenes, volúmenes, redes, prune, parar servicios, matar procesos) piden confirmación que nombra exactamente lo afectado. `compose down` nunca borra volúmenes y el prune elimina uno a uno, sin `force`.
- **Sin telemetría.** La única petición de red propia es la consulta de IP pública a `api.ipify.org`, **desactivada por defecto** y solo cuando la pides en la herramienta de Red.

## Alertas y bandeja

Se avisa cuando CPU, memoria o un disco superan su umbral durante 3 lecturas seguidas, con histéresis de 5 puntos y como mucho un aviso cada 5 minutos por métrica. DevDeck muestra un aviso en la app, envía una notificación de escritorio y conserva las últimas 100 alertas en `alerts.json`, junto a `config.json`. El muestreo de alertas solo lee CPU, memoria y disco.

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
- Las goroutines de muestreo solo corren mientras su pestaña está visible y la ventana no está minimizada ni oculta; la excepción son las alertas. Los procesos se leen como mucho cada 3,5 s, y en Linux directamente de `/proc/<pid>/stat`. Las listas de servicios se piden desde la interfaz cada 5 s mientras la pestaña está abierta.
- El historial usa búferes circulares de 120 muestras.
- Todos los textos están centralizados en `frontend/src/lib/i18n.ts` (solo español).
- Las decisiones de diseño visual están en `DESIGN.md`.

## Limitaciones conocidas

- **Consumo en reposo:** con el Dashboard visible y refresco cada 2 s se miden unos 3,1 % de CPU de un núcleo; casi todo es WebKit redibujando la página, el backend en Go gasta en torno a 0,3 %. Con la ventana minimizada u oculta en la bandeja se deja de muestrear y baja a menos de 0,1 % (solo quedan las alertas). La memoria (PSS) ronda los 390 MB, de los que unos 240 MB son del proceso de WebKit. Medido con `just medir` en Ubuntu 24.04 bajo Xvfb, sin aceleración gráfica; en un escritorio real con GPU la cifra de CPU puede variar. La medida anterior (4,6 % y 244 MB) se tomó en otro equipo y no se puede comparar directamente; en este mismo entorno, antes de estos cambios, eran 3,2 % con la ventana visible y 0,9 % minimizada.
- **Posición de la ventana:** Wails no puede leerla ni fijarla en Wayland; solo se recuerda el tamaño.
- Si la shell no arranca en 4 s o falla, la vista de Entorno muestra las variables del proceso DevDeck y lo avisa; en Windows siempre son las del proceso.
- Solo español, tema oscuro por defecto (claro y «del sistema» disponibles).
