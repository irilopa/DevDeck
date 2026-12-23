# Problemas frecuentes y soluciones

Esta guía reúne incidencias reales deducidas del código y la configuración de DevDeck, junto con su causa y cómo resolverlas.

| Síntoma | Causa | Solución |
| --- | --- | --- |
| **Docker aparece detenido (`no-daemon`)** | No hay ningún *daemon* accesible en `DOCKER_HOST`, contexto activo, socket estándar, Docker Rootless, Docker Desktop ni Podman. | Inicia el servicio (`sudo systemctl start docker` en Linux o abre Docker Desktop) y pulsa actualizar (`F5`). Comprueba `docker context ls`. |
| **Error de permisos en Docker (`permission`)** | El usuario actual no puede leer/escribir el socket de Docker. | En Linux, añade tu usuario al grupo `docker` (`sudo usermod -aG docker $USER`) y vuelve a iniciar sesión. |
| **Compilación en Linux falla buscando `webkit2gtk-4.0`** | Ubuntu 24.04+ solo distribuye `webkit2gtk-4.1`. | Instala `gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev` y compila usando `just build` / `just dev` (o pasa `-tags webkit2_41` a `wails`). |
| **`go test` falla en una copia limpia por `frontend/dist`** | [`main.go`](../main.go#L35) embebe `frontend/dist` con `//go:embed all:frontend/dist`. | Ejecuta antes `cd frontend && bun install --frozen-lockfile && bun run build`. |
| **Bun falla al leer `frontend/bun.lock`** | El repositorio usa `bun.lock` v2; versiones antiguas de Bun no pueden leerlo. | Actualiza Bun (el [`justfile`](../justfile#L6) prioriza `$HOME/.bun/bin`). |
| **Cerrar la ventana cierra DevDeck en vez de minimizarlo** | `tray.Available()` devolvió `false` porque no existe `org.kde.StatusNotifierWatcher` en D-Bus (p. ej. GNOME sin extensión AppIndicator), o la opción está desactivada en Ajustes. | Activa la extensión AppIndicator en GNOME y comprueba **Ajustes → Minimizar a la bandeja al cerrar**. |
| **No aparecen servicios `systemd` en la pestaña Servicios** | `systemd` solo se habilita cuando `runtime.GOOS == "linux"` ([`main.go`](../main.go#L108)). | En Windows es el comportamiento esperado: solo se muestra la subpestaña **Entorno**. |
| **`autorización denegada` al operar un servicio del sistema** | `systemctl` en ámbito `system` requiere autorización mediante **polkit** y se canceló o no hay agente gráfico activo. | Asegúrate de tener un agente `polkit` activo en tu sesión de escritorio y acepta el diálogo de contraseña al repetir la acción. |
| **No se encuentra `journalctl` al abrir registros de un servicio** | El binario `journalctl` no está en el `PATH`. | Instala `systemd` o verifica que `journalctl` esté accesible en el `PATH` del entorno gráfico. |
| **Error al abrir un terminal desde Docker o Compose** | `termx.ErrNoTerminal`: no se encontró ninguno de los emuladores soportados en Linux (`gnome-terminal`, `konsole`, `xfce4-terminal`, `kitty`, `alacritty`, `foot`, `xterm`, `x-terminal-emulator`). | Instala uno de esos emuladores o define la variable `TERMINAL` apuntando al binario compatible. En Windows usa `wt.exe` o `cmd.exe`. |
| **No se puede abrir carpeta o terminal de un proyecto Compose** | El contenedor no expone la etiqueta `workingDir` del proyecto (`el proyecto "..." no indica directorio de trabajo`). | Levanta el proyecto con Docker Compose desde su directorio local para que el *daemon* registre `workingDir`. |
| **Aviso amarillo al abrir indicando configuración inválida** | `config.json` contenía JSON corrupto o mal formado. | DevDeck ya creó `config.json.bak` y arrancó con valores por defecto. Revisa el `.bak` si quieres recuperar alguna preferencia (como fijados o exclusiones). |
| **«la consulta de IP pública está desactivada»** | Por privacidad, la consulta a `api.ipify.org` viene desactivada por defecto. | Actívala en **Ajustes → Consultar mi IP pública** o desde la casilla en **Red → Herramientas**. |
| **«no se encontró el comando `ping`» en Linux** | Falta el paquete `iputils-ping`. | Instálalo con `sudo apt install iputils-ping` (es dependencia recomendada del `.deb`). |
| **«demasiados registros abiertos a la vez (máximo 4)»** | Límite `maxLogStreams = 4` en [`internal/api/docker.go`](../internal/api/docker.go#L26) para evitar saturar el *daemon* y el puente JS. | Cierra alguno de los visores de logs abiertos antes de abrir uno nuevo. |
| **La aplicación no abre en Windows** | Falta Microsoft Edge WebView2 Runtime requerido por Wails v2 en Windows. | Instala el runtime oficial de WebView2 de Microsoft. |

## Recopilar información para un informe

Si el problema persiste:

1. Ve a **Ajustes → Exportar diagnóstico** para generar un informe técnico local sin variables de entorno privadas ni secretos.
2. Si necesitas revisar el registro interno directamente, consulta `devdeck.log` (ruta visible en **Ajustes**, en Linux habitualmente `~/.local/state/devdeck/devdeck.log`).
3. Antes de compartir cualquier registro o captura, asegúrate de no incluir tokens ni direcciones privadas sensibles.
