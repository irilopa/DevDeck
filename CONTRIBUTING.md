# Contribuir a DevDeck

Gracias por contribuir a DevDeck. Este documento describe el flujo recomendado para informar problemas, proponer mejoras y enviar cambios.

## Antes de empezar

- Busque en las [incidencias abiertas](https://github.com/irilopa/DevDeck/issues) para evitar duplicados.
- Describa un solo problema o propuesta por incidencia.
- No publique secretos, credenciales, variables de entorno privadas ni detalles de una vulnerabilidad.
- Para cambios grandes de comportamiento o arquitectura, abra antes una incidencia para acordar el enfoque.

Si el tema afecta a la seguridad, siga [SECURITY.md](SECURITY.md).

## Preparar el entorno

Se requieren:

- la versión de Go indicada en [`go.mod`](go.mod);
- Bun;
- Just;
- Wails CLI 2.17.1;
- en Linux, GCC, `pkg-config`, GTK 3 y WebKitGTK 4.1.

En Ubuntu 24.04 o posterior:

```bash
sudo apt install gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
```

Clone el repositorio e instale las dependencias del frontend:

```bash
git clone https://github.com/irilopa/DevDeck.git
cd DevDeck
cd frontend && bun install --frozen-lockfile && cd ..
```

Inicie el entorno de desarrollo:

```bash
just dev
```

## Estructura del proyecto

- `main.go`: inicia la aplicación Wails y conecta los servicios.
- `internal/api/`: contrato entre la interfaz y la lógica de aplicación.
- `internal/`: lógica de monitorización, Docker, red, servicios, alertas y configuración.
- `frontend/src/components/`: componentes Svelte.
- `frontend/src/lib/`: tipos, cliente, textos, datos simulados y pruebas.
- `build/`: recursos de Wails.
- `packaging/`: recursos y configuración de los paquetes.
- `DESIGN.md`: decisiones visuales, de interacción y accesibilidad.

Consulte [`AGENTS.md`](AGENTS.md) para las convenciones detalladas del repositorio.

## Estilo

### Go

- Ejecute `gofmt` antes de enviar cambios.
- Mantenga las importaciones de Wails fuera de `internal/`.
- Añada pruebas `TestXxx` junto al paquete modificado.
- Evite capturas amplias de errores o fallos silenciosos.

### Frontend

- Use indentación de dos espacios en Svelte y TypeScript.
- Nombre los componentes con PascalCase, por ejemplo `ContainerRow.svelte`.
- Añada los textos visibles en `frontend/src/lib/i18n.ts`.
- Preserve el soporte para temas claro y oscuro, movimiento reducido y navegación por teclado.
- Si cambia el contrato de Wails, actualice los tipos y los datos simulados.

## Comprobar los cambios

Antes de abrir una solicitud de extracción, ejecute:

```bash
just lint
just test
```

En una copia limpia, compile el frontend antes de ejecutar las pruebas Go:

```bash
cd frontend
bun install --frozen-lockfile
bun run build
cd ..
go test -race ./...
```

Las pruebas de integración de Docker requieren un *daemon* local:

```bash
DEVDECK_DOCKER_TESTS=1 go test -race ./internal/dockerx -run TestIntegration
```

Para cambios visuales, incluya capturas de antes y después y compruebe, cuando sea posible, ambos temas y una ventana estrecha.

## Solicitudes de extracción

1. Cree una rama desde `main`.
2. Mantenga el cambio enfocado y añada las pruebas necesarias.
3. Ejecute las comprobaciones aplicables (`just lint-full` y `just test`).
4. Describa el problema, la solución y las decisiones relevantes siguiendo GitHub Flavored Markdown (GFM) en español.
5. Enlace la incidencia relacionada, si existe.
6. Indique las comprobaciones ejecutadas y cualquier prueba manual pendiente.

Use mensajes de commit siguiendo **Conventional Commits en español** (`<tipo>(<alcance opcional>): <descripción breve en imperativo>`, asunto ≤ 72 caracteres, sin punto final):

```text
feat(docker): añade puertos clicables en contenedores
fix(netmon): corrige clasificación Winsock2 en Windows
docs(readme): actualiza guía de atajos y funciones
```

> [!IMPORTANT]
> Mantenga sincronizada la documentación (`README.md`, `CONTRIBUTING.md`, `DESIGN.md` y `AGENTS.md`) cuando cambien comandos, atajos, arquitectura o requisitos.

## Revisión

Los cambios se revisan atendiendo a corrección funcional, seguridad, privacidad, compatibilidad, accesibilidad, mantenibilidad y cobertura de pruebas. Mantenga la conversación técnica centrada en el cambio propuesto.
