# Lista de mejoras de DevDeck

Tareas ordenadas por prioridad. Cada una indica dónde tocar y cuándo se da por terminada.
Al cambiar el puente Go, actualiza también el contrato del frontend y los simuladores (`frontend/src/lib/mock.ts`, `types.ts`).

## Prioridad alta: uso diario

- [ ] **1. Bajar el consumo en reposo** (en parte)
  - Medido: unos 4,6 % de CPU y 244 MB (PSS) con el Dashboard visible y refresco cada 2 s. Objetivo: menos de 3 % y menos de 150 MB.
  - Hacer: perfilar con `pprof` el muestreo de `internal/sysmon` y la emisión de eventos de `internal/api`. Evitar enviar al frontend datos que no han cambiado. Reducir el top de procesos a una lectura cada 2 o 3 ciclos. Comprobar que no se repinta nada con la ventana minimizada o en la bandeja.
  - Hecho cuando: hay un script o paso de `just` que mide CPU y PSS durante 60 s y los números quedan dentro del objetivo y anotados en el README.
  - Hecho: `just medir` (`scripts/medir-consumo.sh`), pausa del muestreo con la ventana minimizada u oculta (de 0,9 % a menos de 0,1 %), lectura de procesos desde `/proc/<pid>/stat` (el doble de rápida y 10 veces menos memoria asignada) y top de procesos cada 3,5 s como mucho.
  - Pendiente: con el Dashboard visible sigue en torno a 3,1 % (Xvfb sin GPU), casi todo es WebKit redibujando. La memoria (unos 390 MB de PSS) es sobre todo WebKit, y el objetivo de 150 MB no es realista con WebKitGTK.

- [x] **2. Abrir en el navegador el puerto publicado de un contenedor**
  - Hacer: en `ContainerRow.svelte`, convertir cada puerto de `FormatPorts` (`internal/dockerx/parse.go`) en un enlace `http://localhost:PUERTO` que se abre con `BrowserOpenURL` de Wails. Solo puertos TCP publicados.
  - Hecho cuando: un clic en «8080→80/tcp» abre el navegador; los puertos sin publicar no son clicables.

- [x] **3. Lanzar Compose desde una carpeta**
  - Ahora `Projects` (`internal/dockerx/compose.go`) solo encuentra proyectos que ya tienen contenedores.
  - Hacer: botón «Abrir proyecto…» que elige un `compose.yaml` o `docker-compose.yml`, lo guarda en la configuración (lista de proyectos recientes) y permite `up -d`, `down`, `pull` y ver los logs aunque no haya contenedores.
  - Hecho cuando: se puede levantar un proyecto desde cero sin terminal y sigue en la lista al reiniciar la app.

- [x] **4. Variables de entorno de la sesión real**
  - Ahora se muestran las de `os.Environ()` del proceso DevDeck (`internal/api/services.go`, `internal/devenv`), que difieren de las de la terminal cuando se abre desde el menú.
  - Hacer: leer el entorno de una shell de login (`$SHELL -lic env`, con tiempo límite y sin pasar por texto concatenado) o, como mínimo, indicar claramente en la interfaz de dónde salen las variables.
  - Hecho cuando: `PATH` y las variables de `~/.bashrc` o `~/.zshrc` aparecen igual que en la terminal, o la pantalla avisa de la diferencia.

## Prioridad media: comodidad

- [x] **5. Contenedores favoritos**
  - Hacer: marcar con una estrella y mostrar arriba de la lista. Guardar los nombres (no los ID, que cambian al recrear) en `config.json`.

- [x] **6. Umbral de disco por punto de montaje**
  - Ahora `Thresholds.Disk` (`internal/config`) es uno para todos.
  - Hacer: mapa `punto de montaje → umbral` con el valor global como predeterminado; editable en Ajustes. Subir `Config.Version` y migrar ficheros antiguos en `Normalize`.
  - Hecho sin subir `Config.Version`: el campo nuevo (`disk_mounts`) es opcional y los ficheros antiguos siguen valiendo tal cual.

- [x] **7. Matar el proceso que ocupa un puerto**
  - Hacer: en `PortsPane.svelte`, acción «Terminar proceso» que reutiliza el flujo SIGTERM → SIGKILL con confirmación del Dashboard. Si el puerto es de un contenedor, ofrecer parar el contenedor.
  - La parte del proceso ya existía («Liberar puerto»). Añadido: si el puerto lo publica un contenedor, se muestra el contenedor y se ofrece detenerlo.

- [x] **8. Paleta de comandos (Ctrl+K)**
  - Hacer: buscador global de contenedores, servicios, puertos y pestañas con acciones rápidas (reiniciar, ver logs, abrir puerto).

- [x] **9. Logs más útiles**
  - Hacer: filtro por nivel o texto con resaltado, pausar el seguimiento al desplazarse hacia arriba, copiar la selección y exportar a fichero.
  - Hecho: la búsqueda con resaltado, la pausa al subir y guardar ya existían; se añade filtro «Avisos y errores» / «Solo errores» (las trazas de pila heredan el nivel), «Copiar» copia la selección si la hay y un botón avisa de las líneas nuevas mientras el seguimiento está en pausa.

- [x] **10. Uso de disco de Docker**
  - Hacer: resumen tipo `docker system df` (imágenes, contenedores, volúmenes y caché de compilación) con lo que se puede recuperar, enlazado al prune que ya existe.
  - Hecho: bloque «Espacio en disco» en la pestaña Docker (total, recuperable y detalle por tipo), con «Limpiar…» para imágenes y volúmenes. Nota: «Recuperable» cuenta todas las imágenes sin uso, como Docker, pero la limpieza de imágenes solo borra las huérfanas; el diálogo muestra la cifra exacta. La caché de compilación y los contenedores parados no tienen botón propio todavía.

## Prioridad baja: alcance y calidad

- [ ] **11. Traducción al inglés**
  - Los textos ya están centralizados en `frontend/src/lib/i18n.ts`. Hacer: añadir `en`, elegir idioma por el del sistema y opción en Ajustes. Los errores de Go que llegan a la interfaz también necesitan clave de traducción.

- [ ] **12. Probar en Windows de verdad**
  - Ahora compila, pero no se ha ejecutado. Hacer: una pasada manual con lista de comprobación (Docker Desktop, `taskkill`, notificaciones, terminal) y, si se puede, un trabajo de CI en `windows-latest` que arranque los tests de Go.

- [ ] **13. Tests de extremo a extremo de la interfaz**
  - Hacer: Playwright contra `just dev` con los simuladores (`?docker=permission`, `?net=empty`, etc.) para cubrir los flujos con confirmación: eliminar contenedor, prune, parar servicio.

- [ ] **14. Integración de Docker en CI**
  - Hacer: activar `DEVDECK_DOCKER_TESTS=1` en un trabajo de GitHub Actions (los runners de Ubuntu traen Docker).

- [ ] **15. Recordar la posición de la ventana en X11**
  - En Wayland no se puede, pero en X11 sí. Guardarla solo cuando la sesión no sea Wayland.

## Ideas para más adelante

- Varios hosts de Docker (contextos de `docker context`, conexión por SSH).
- Historial de métricas más largo que 120 muestras, guardado en disco y con gráfica de 24 h.
- Widget mínimo en la bandeja con CPU, RAM y contenedores en marcha.
- Soporte para Podman mediante su socket compatible con la API de Docker.
