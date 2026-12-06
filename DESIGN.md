---
name: DevDeck
version: 0.2.0
direction: "Panel de instrumentos nocturno"
colors:
  # Cada rol tiene valor oscuro (por defecto) y claro; ver frontend/src/app.css
  background:      { dark: "#0a0d12", light: "#f4f6fa" }
  surface:         { dark: "#10141b", light: "#ffffff" }
  surface-raised:  { dark: "#171c26", light: "#eef1f6" }
  outline:         { dark: "rgb(255 255 255 / 0.08)", light: "rgb(15 23 42 / 0.10)" }
  on-surface:      { dark: "#e7ebf3", light: "#131a26" }
  on-surface-muted:{ dark: "#9aa5b8", light: "#536074" }
  series-cpu:      { dark: "#7aa2ff", light: "#3b64d9" }
  series-memory:   { dark: "#b794ff", light: "#7c4dd6" }
  series-swap:     { dark: "#4fd1e8", light: "#0e8fa8" }
  state-ok:        { dark: "#3ddc97", light: "#12875a" }
  state-warn:      { dark: "#f5b83d", light: "#9a6700" }
  state-danger:    { dark: "#ff7a7a", light: "#c62f2f" }
typography:
  families: ["Inter Variable (interfaz)", "JetBrains Mono Variable (cifras, PID)"]
  body-sizes: { caption: 12px, body: 14px, title: 16px }
  display-sizes: { metric: 40px, metric-compact: 24px }
spacing: { unit: 4px, card-padding: 16px, grid-gap: 16px }
radius: { card: 12px, control: 8px }
motion: { tab-transition: 160ms, live-dot: 2s pulse, reduced-motion: "se desactiva todo" }
targets: { min-hit-area: 44px }
---

# DevDeck: sistema de diseño

## Dirección
Una herramienta que se mira durante horas y que se consulta de un vistazo. Por eso:
fondo casi negro con un tinte azul, paneles planos separados por una línea fina de 1 px
(sin sombras difusas ni tarjetas idénticas) y un único protagonista por pantalla.
En el dashboard es la CPU: su gráfica ocupa el panel a sangre y la cifra grande
se superpone en la esquina.

## Color
- **Series de datos** (CPU azul, memoria violeta, swap cian) identifican *qué* se mide.
- **Estado** (verde, ámbar, rojo) indica *cómo va* y solo aparece en barras, cifras
  críticas y botones destructivos. Nunca se reutiliza para distinguir series.
- Los pares claro/oscuro están definidos con `light-dark()`; el tema "sistema" sigue
  `prefers-color-scheme`. Todos los textos cumplen WCAG AA (≥ 4.5:1) sobre su superficie.

## Tipografía
Dos familias: Inter para la interfaz y JetBrains Mono para magnitudes y PIDs, con
`tabular-nums` para que las cifras no bailen al refrescar. Tres tamaños de cuerpo
(12/14/16 px); las cifras de métrica son tamaño display aparte. Las fuentes van
empaquetadas: la app funciona sin red.

## Interacción y accesibilidad
- Objetivos pulsables ≥ 44 px. Foco visible con anillo de 2 px en todo control.
- Confirmaciones con `<dialog>` nativo: la acción segura (Cancelar) lleva el foco inicial.
- Las gráficas son `role="img"` con una descripción textual del valor actual.
- Movimiento mínimo: transición de 160 ms al cambiar de pestaña y un punto "en vivo".
  Con `prefers-reduced-motion` desaparece todo.

## Responsive
La cuadrícula de tarjetas usa container queries: el panel de CPU ocupa dos columnas
cuando hay ≥ 900 px de ancho y se apila debajo. La barra lateral se reduce a iconos
por debajo de 880 px.
