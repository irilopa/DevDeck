# Guía de usuario de DevDeck

Esta guía explica paso a paso cómo usar DevDeck en el día a día, sin entrar en detalles técnicos.

## Primeros pasos

1. Abre **DevDeck** desde el menú de aplicaciones o ejecutando `devdeck`.
   - Solo se abre una ventana a la vez: si intentas abrirlo de nuevo, se traerá al frente la ventana existente.
   - DevDeck recuerda el último tamaño de ventana y la última pestaña que estabas usando.
2. En la barra lateral izquierda tienes las 6 secciones principales: **Dashboard**, **Docker**, **Red**, **Servicios**, **Alertas** y **Ajustes**.
3. En la parte inferior de la barra lateral encontrarás dos accesos rápidos:
   - **Comandos (`Ctrl+K`)**: buscador global para saltar a cualquier pantalla o acción.
   - **Atajos (`?`)**: resumen de teclas rápidas.

## Uso paso a paso por pantalla

### 1. Dashboard (resumen del equipo)

- **Gráficas principales:** consulta de un vistazo el uso de **CPU** (total y por cada núcleo) y de **Memoria** (incluida caché y memoria disponible).
- **Resumen inferior:** revisa el uso de **Swap**, el tiempo que lleva encendido el equipo, la carga media y el espacio libre de cada **Disco**.
- **Accesos rápidos (fijados):** cuando fijas contenedores, proyectos o servicios frecuentes, aparecen arriba para abrir sus registros con un solo clic.
- **Buscar y cerrar procesos:**
  1. Pulsa <kbd>Ctrl</kbd>+<kbd>F</kbd> para situarte en el buscador de la sección **Procesos**.
  2. Escribe el nombre, parte del comando o el número de proceso (PID) aunque no esté en el Top 10.
  3. Si necesitas cerrar un programa bloqueado, pulsa el botón `×` de su fila. DevDeck pide primero un cierre ordenado y solo ofrece forzar el cierre (con confirmación) si el programa no responde.

### 2. Docker (contenedores, recursos y Compose)

- **Contenedores:** muestra cada contenedor con su estado y consumo de CPU y memoria en tiempo real.
  - Usa los botones rápidos para **iniciar, detener, reiniciar, pausar, abrir terminal** o **ver registros**.
  - Si el contenedor tiene puertos publicados en marcha, puedes **abrirlo en el navegador** o **copiar la dirección** directamente desde su fila.
  - Haz clic en el **nombre** del contenedor para abrir su **diagnóstico** (estado, comprobaciones de salud, carpetas conectadas, redes y variables de entorno). Por seguridad, las contraseñas o claves aparecen ocultas y solo se muestran si pulsas para revelarlas.
  - Pulsa el icono de **chincheta** para fijar tus contenedores habituales al principio y en el Dashboard.
  - Activa **Agrupar por Compose** para ver cada proyecto junto, o usa **Limpiar parados** para revisar y borrar contenedores detenidos (sin borrar tus volúmenes).
- **Visor de registros (logs):** disponible para contenedores, proyectos Compose y servicios.
  - Filtra escribiendo texto (o activando **Regex**), **Solo coincidencias**, **Solo errores** o **Solo `stderr`**.
  - En proyectos Compose puedes filtrar por un servicio concreto.
  - Cambia cuántas líneas iniciales cargar (`100`, `500`, `2000`).
  - Si una línea contiene JSON, pulsa `{ }` para verlo ordenado en varias líneas.
  - Usa **Copiar** o **Guardar** para exportarlo limpio, sin códigos de color.
- **Imágenes, Volúmenes y Redes:** consulta qué elementos están en uso, descarga imágenes nuevas viendo su progreso (con opción de cancelar), inspecciona redes y limpia elementos sin usar tras revisar la lista exacta.
- **Compose:** gestiona tus proyectos completos desde un solo sitio: **levantar (`up`)**, **reconstruir (`build`)**, **actualizar imágenes (`pull`)**, **reiniciar**, **detener**, **bajar** (conserva volúmenes), **ver registros**, **abrir la carpeta** del proyecto o **abrir un terminal** en ella.

### 3. Red

- **Tráfico:** observa las IPs de tu equipo y el tráfico de entrada/salida de cada interfaz.
- **Puertos:** descubre qué programa usa cada puerto abierto en tu equipo.
  - Si el puerto pertenece a un contenedor Docker en marcha, verás la insignia **`Docker · <nombre>`** con accesos directos para abrir sus registros, ver su diagnóstico o detenerlo.
  - Si pertenece a un programa local, puedes abrirlo en el navegador, copiar la dirección o pulsar **Liberar puerto**.
- **Conexiones:** lista filtrable de conexiones activas.
- **Herramientas:** prueba conectividad con **Ping**, consulta registros **DNS**, comprueba si un **puerto TCP** responde y, si lo activas explícitamente, consulta tu **IP pública**.

### 4. Servicios y Entorno

- **Servicios (solo en Linux):** consulta los servicios del sistema y del usuario, fíjalos arriba, búscalos con <kbd>Ctrl</kbd>+<kbd>F</kbd>, consulta sus registros y actívalos/detenlos/reinícialos. Si un servicio del sistema requiere permiso, aparecerá la ventana habitual de contraseña de tu escritorio.
- **Entorno:** revisa las variables de entorno (los valores sensibles permanecen ocultos hasta que decidas verlos) y comprueba las versiones de las herramientas de desarrollo detectadas en tu equipo.

### 5. Alertas

- Cuando CPU, memoria o disco superan de forma sostenida el umbral configurado, o un contenedor se detiene inesperadamente, DevDeck muestra una notificación y la guarda en el historial (hasta las **100** más recientes).
- Puedes **cerrar cualquier aviso en pantalla al instante** pulsando la `×` en la esquina superior derecha del aviso.
- Usa **Limpiar historial** (con confirmación) si quieres empezar de cero.

### 6. Ajustes

- Elige el **tema** (**Oscuro**, **Claro** o **Sistema**).
- Ajusta la **frecuencia de actualización** y los **umbrales de alerta** para CPU, memoria y disco.
- Indica **puntos de montaje excluidos** (rutas separadas por comas, por ejemplo `/mnt/backup, /media/datos`) si no quieres recibir alertas por un disco secundario.
- Activa o desactiva **Minimizar a la bandeja al cerrar** (si tu escritorio dispone de bandeja), las **notificaciones**, las **alertas de contenedores** y la **consulta de IP pública**.
- Pulsa **Exportar diagnóstico** para guardar un informe técnico seguro (sin contraseñas ni variables privadas) si necesitas compartirlo al reportar un problema.

## Atajos de teclado y paleta de comandos

| Atajo | Acción |
| --- | --- |
| <kbd>Ctrl</kbd>+<kbd>K</kbd> | Abrir o cerrar la paleta de comandos (ejemplos: `logs postgres`, `terminal api`, `puerto 3000`, `carpeta app`, `reiniciar nginx`). |
| <kbd>Ctrl</kbd>+<kbd>1</kbd> – <kbd>Ctrl</kbd>+<kbd>6</kbd> | Saltar directamente a Dashboard, Docker, Red, Servicios, Alertas o Ajustes. |
| <kbd>Ctrl</kbd>+<kbd>F</kbd> | Buscar en la pestaña actual. |
| <kbd>F5</kbd> | Actualizar los datos de la pestaña actual. |
| <kbd>?</kbd> o <kbd>Ctrl</kbd>+<kbd>/</kbd> | Abrir la ventana de atajos de teclado. |
| <kbd>Ctrl</kbd>+<kbd>Q</kbd> | Cerrar DevDeck por completo (aunque esté activo «minimizar a la bandeja»). |

## Privacidad y archivos de usuario

DevDeck **no envía telemetría**. La consulta de IP pública está desactivada por defecto y solo contacta con `api.ipify.org` si la activas.

| Archivo | Linux | Windows |
| --- | --- | --- |
| Configuración | `~/.config/devdeck/config.json` | `%AppData%\devdeck\config.json` |
| Historial de alertas | `~/.config/devdeck/alerts.json` | `%AppData%\devdeck\alerts.json` |
| Registro técnico | `~/.local/state/devdeck/devdeck.log` | Junto a la carpeta de datos de la app |

Ejemplo real de `config.json`:

```json
{
  "version": 1,
  "theme": "dark",
  "refresh_seconds": 2,
  "thresholds": { "cpu": 90, "ram": 90, "disk": 90 },
  "window": { "width": 1200, "height": 760 },
  "last_tab": "dashboard",
  "minimize_to_tray": true,
  "public_ip_enabled": false,
  "notifications": true,
  "container_alerts": true,
  "ignored_mounts": "/boot/efi, /mnt/backup",
  "pinned_containers": ["app-web-1", "app-db-1"],
  "pinned_compose": ["app"],
  "pinned_services": ["docker.service", "postgresql.service"]
}
```

> [!TIP]
> Si editas `config.json` a mano y cometes un error de formato, DevDeck crea automáticamente una copia de seguridad en `config.json.bak`, muestra un aviso y arranca con los valores por defecto.
