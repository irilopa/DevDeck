# Documentación de DevDeck

Bienvenido al centro de documentación técnica y de usuario de **DevDeck**. Todo el contenido está escrito en español siguiendo el estándar **GitHub Flavored Markdown (GFM)** y se mantiene sincronizado con el código fuente.

## Mapa de documentos

| Documento | Audiencia | Contenido |
| --- | --- | --- |
| [`README.md`](../README.md) | Todos | Descripción, funcionalidades, stack, requisitos, instalación, ejecución y capturas `[PENDIENTE]`. |
| [`usuario.md`](usuario.md) | Usuarios | Guía de uso paso a paso sin tecnicismos, atajos, privacidad y `config.json`. |
| [`arquitectura.md`](arquitectura.md) | Contribuidores | Estructura de carpetas, comunicación Go ↔ Svelte, flujo de datos, diagramas Mermaid y seguridad. |
| [`backend.md`](backend.md) | Contribuidores | Paquetes de `internal/`, structs/DTOs, los 54 métodos expuestos en `Bridge`, errores y los 14 eventos push. |
| [`frontend.md`](frontend.md) | Contribuidores | Los 33 componentes Svelte 5 con sus props, módulos reactivos (`*.svelte.ts`), utilidades y navegación. |
| [`desarrollo.md`](desarrollo.md) | Contribuidores | Requisitos, instalación inicial, modo dev, pruebas, linting y convenciones. |
| [`build.md`](build.md) | Mantenedores | Compilación y empaquetado para Linux (`.deb`), Windows (NSIS), estado `[PENDIENTE]` de macOS y pipelines CI/CD. |
| [`problemas.md`](problemas.md) | Todos | Errores frecuentes verificados en el código y cómo solucionarlos. |
| [`DESIGN.md`](../DESIGN.md) | Diseño / Frontend | Sistema visual, paleta claro/oscuro, tipografía y accesibilidad. |
| [`CONTRIBUTING.md`](../CONTRIBUTING.md) | Contribuidores | Flujo de incidencias, estilo y Pull Requests. |
| [`AGENTS.md`](../AGENTS.md) | Agentes de IA | Convenciones del repositorio, Conventional Commits en español y prohibición de cambios destructivos. |
| [`SECURITY.md`](../SECURITY.md) | Seguridad | Política de divulgación responsable de vulnerabilidades. |

## Por dónde empezar

- **Para usar DevDeck en el día a día:** empieza por [`usuario.md`](usuario.md).
- **Para desarrollar o depurar:** revisa [`desarrollo.md`](desarrollo.md), [`arquitectura.md`](arquitectura.md), [`backend.md`](backend.md) y [`frontend.md`](frontend.md).
- **Para compilar, empaquetar o resolver fallos:** consulta [`build.md`](build.md) y [`problemas.md`](problemas.md).
