# Guía de uso diario para desarrolladores

Esta guía recoge los flujos prácticos pensados para agilizar el trabajo diario con DevDeck desde el teclado y sin depender de múltiples terminales abiertas.

## 1. Navegación ultrarrápida y paleta de comandos

- Pulsa <kbd>Ctrl</kbd>+<kbd>K</kbd> para abrir la **paleta de comandos**. Puedes combinar varias palabras clave (por ejemplo `logs postgres`, `terminal api`, `puerto 3000`, `carpeta app`, `reiniciar nginx`) y ejecutar con <kbd>Enter</kbd>.
- Usa <kbd>Ctrl</kbd>+<kbd>1</kbd> a <kbd>Ctrl</kbd>+<kbd>6</kbd> para saltar directamente a cada pestaña (`Dashboard`, `Docker`, `Red`, `Servicios`, `Alertas`, `Ajustes`).
- Pulsa <kbd>Ctrl</kbd>+<kbd>F</kbd> para enfocar el buscador de la vista actual (incluyendo el buscador global de procesos del Dashboard, Servicios, Entorno y Logs).
- Pulsa <kbd>?</kbd> o <kbd>Ctrl</kbd>+<kbd>/</kbd> en cualquier momento para ver el recordatorio de atajos.

## 2. Fijar recursos frecuentes (Pin)

En proyectos con muchos contenedores o decenas de unidades systemd puedes fijar con el icono de chincheta los recursos que tocas a diario:

- **Contenedores** en `Docker → Contenedores`.
- **Proyectos Compose** en `Docker → Compose`.
- **Servicios systemd** en `Servicios → Servicios`.

Los elementos fijados:
1. Se guardan en `config.json` (`pinned_containers`, `pinned_compose`, `pinned_services`).
2. Aparecen siempre al principio de su lista.
3. Generan una franja compacta de **Accesos rápidos (fijados)** en el Dashboard con indicador de estado y acceso en un clic a sus logs.

## 3. Depuración de contenedores y Docker Compose

### Puertos clicables y diagnóstico completo
- En `Docker → Contenedores`, cada puerto TCP publicado en marcha incluye un botón para **abrir `http(s)://localhost:<puerto>` en el navegador** y otro para **copiar `localhost:<puerto>`**.
- Haz clic en el nombre de cualquier contenedor para abrir su **diagnóstico**: código de salida, reinicios, marca OOM, comando de arranque, redes/IPs, montajes, últimas salidas del *healthcheck* y **variables de entorno** (con buscador y secretos ocultos bajo demanda).

### Agrupación y limpieza segura
- Activa **Agrupar por Compose** para ver juntos los servicios de cada stack y al final los contenedores independientes.
- Usa **Limpiar parados** para eliminar contenedores detenidos (`exited`, `created`, `dead`): antes de borrar nada, DevDeck muestra la lista exacta de contenedores afectados y los elimina uno a uno sin `force` y conservando volúmenes.

### Acciones cotidianas en Compose
Desde `Docker → Compose` puedes ejecutar sobre cualquier proyecto detectado:
- **Levantar (`up -d`)**, **Reconstruir (`up -d --build`)**, **Actualizar imágenes (`pull`)**, **Reiniciar**, **Detener**, **Ver registros** y **Bajar (`down`, sin borrar volúmenes)**.
- **Abrir carpeta** en tu gestor de archivos o **Abrir terminal en la carpeta** del proyecto usando el `workingDir` registrado por Docker.

## 4. Visor de logs avanzado

El visor compartido por contenedores, Compose y `journalctl` incluye herramientas de filtrado en tiempo real:

| Control | Uso recomendado |
| --- | --- |
| **Búsqueda + `Regex`** | Filtra o resalta coincidencias exactas o por expresión regular (ej. `status=[45]\d\d`). |
| **Solo coincidencias** | Oculta las líneas que no coinciden con la búsqueda actual. |
| **Solo errores** | Muestra únicamente `stderr` o líneas con `ERROR`, `WARN`, `FATAL`, `PANIC` o `EXCEPTION`. |
| **Solo `stderr`** | Aísla el flujo de error estándar del contenedor o servicio. |
| **Selector de servicio** | En logs de Compose, filtra por un servicio concreto (`[web-1]`, `[db-1]`, etc.). |
| **Líneas iniciales (`100` / `500` / `2000`)** | Reabre el flujo con más o menos contexto histórico. |
| **Botón `{ }` en líneas JSON** | Despliega objetos/arrays JSON estructurados en formato legible con sangría. |

> [!TIP]
> Al copiar o guardar un log, DevDeck limpia automáticamente los códigos de escape ANSI y escribe el archivo con permisos `0600`.

## 5. Puertos en conflicto y procesos del sistema

### Identificar quién ocupa un puerto
1. Abre `Red → Puertos` (o pulsa <kbd>Ctrl</kbd>+<kbd>3</kbd>).
2. Si el puerto pertenece a un contenedor Docker en marcha, DevDeck muestra la insignia **`Docker · <contenedor>`** en lugar de limitarse a `docker-proxy`, con accesos directos a sus **logs**, **diagnóstico** o **parada limpia**.
3. Si pertenece a un proceso local, puedes abrir `localhost:<puerto>`, copiar la dirección o pulsar **Liberar puerto** (envía `SIGTERM` y solo ofrece `SIGKILL` con confirmación si el proceso no responde).

### Encontrar un proceso «zombi» fuera del Top 10
En el Dashboard, pulsa <kbd>Ctrl</kbd>+<kbd>F</kbd> para usar el **buscador global de procesos**: busca por nombre, PID o fragmentos de la línea de comando (por ejemplo `vite`, `5173` o el nombre de un proyecto) aunque el proceso esté al 0 % de CPU.

## 6. Ejemplo de `config.json`

Ubicación: `~/.config/devdeck/config.json` (Linux) o `%AppData%\devdeck\config.json` (Windows).

```json
{
  "version": 1,
  "theme": "dark",
  "refresh_seconds": 2,
  "thresholds": {
    "cpu": 90,
    "ram": 90,
    "disk": 90
  },
  "window": {
    "width": 1200,
    "height": 760
  },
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

> [!NOTE]
> Si editas el JSON manualmente y introduces un error de sintaxis, DevDeck crea una copia de respaldo en `config.json.bak`, muestra un aviso en pantalla y arranca con valores seguros por defecto.
