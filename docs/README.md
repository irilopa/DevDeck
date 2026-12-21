# Documentación de DevDeck

Bienvenido al centro de documentación técnica y operativa de **DevDeck**. Toda la documentación está escrita en español siguiendo el estándar **GitHub Flavored Markdown (GFM)** y se mantiene sincronizada con el código fuente.

## Mapa de documentos

| Documento | Audiencia | Contenido |
| --- | --- | --- |
| [`README.md`](../README.md) | Todos | Presentación del proyecto, requisitos, instalación rápida y atajos principales. |
| [`GUIA_USO.md`](GUIA_USO.md) | Usuarios y devs | Flujos diarios recomendados: depuración de contenedores, visor de logs, puertos, fijados, paleta `Ctrl+K` y `config.json`. |
| [`ARQUITECTURA.md`](ARQUITECTURA.md) | Contribuidores | Arquitectura por capas (Go + Wails v2 + Svelte 5), mapa de paquetes, ciclo de muestreo y modo desarrollo con mocks. |
| [`API_BRIDGE.md`](API_BRIDGE.md) | Contribuidores | Referencia del contrato entre [`internal/api.Bridge`](../internal/api/service.go) y [`frontend/src/lib/backend.ts`](../frontend/src/lib/backend.ts), además de todos los eventos push. |
| [`SEGURIDAD_Y_DESPLIEGUE.md`](SEGURIDAD_Y_DESPLIEGUE.md) | Mantenedores | Modelo de seguridad (polkit, sin shell, secretos bajo demanda), empaquetado `.deb` / Windows NSIS y pipelines de GitHub Actions. |
| [`DESIGN.md`](../DESIGN.md) | Diseño / Frontend | Sistema visual, paleta claro/oscuro, tipografía, accesibilidad WCAG AA y responsive. |
| [`CONTRIBUTING.md`](../CONTRIBUTING.md) | Contribuidores | Preparación del entorno, estilo, pruebas y flujo de Pull Requests. |
| [`AGENTS.md`](../AGENTS.md) | Agentes de IA | Convenciones del repositorio, Conventional Commits en español, estándar GFM y prohibición de cambios destructivos. |
| [`SECURITY.md`](../SECURITY.md) | Seguridad | Política de divulgación responsable de vulnerabilidades. |

## Por dónde empezar

- **Si vas a usar DevDeck a diario:** lee [`GUIA_USO.md`](GUIA_USO.md) para aprovechar al máximo la paleta `Ctrl+K`, los elementos fijados, los puertos clicables y el visor de logs.
- **Si vas a añadir una funcionalidad o corregir un fallo:** revisa [`ARQUITECTURA.md`](ARQUITECTURA.md), [`API_BRIDGE.md`](API_BRIDGE.md) y [`CONTRIBUTING.md`](../CONTRIBUTING.md).
- **Si vas a empaquetar o revisar seguridad y CI/CD:** consulta [`SEGURIDAD_Y_DESPLIEGUE.md`](SEGURIDAD_Y_DESPLIEGUE.md).
