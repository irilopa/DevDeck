---
name: DevDeck
version: 0.2.0
direction: "Panel de instrumentos nocturno"
colors:
  # Cada rol tiene valor oscuro (por defecto) y claro; ver frontend/src/app.css
  background:      { dark: "#101720", light: "#edf2f7" }
  rail:            { dark: "#0c121a", light: "#f9fbfd" }
  surface:         { dark: "#151e29", light: "#ffffff" }
  surface-raised:  { dark: "#1c2836", light: "#eef3f8" }
  outline:         { dark: "#2b3643", light: "#dde4ec" }
  outline-strong:  { dark: "#405063", light: "#c3ceda" }
  outline-input:   { dark: "#63758a", light: "#7b8998" }
  on-surface:      { dark: "#edf4fc", light: "#142438" }
  on-surface-muted:{ dark: "#a6b8cc", light: "#4a5d71" }
  series-cpu:      { dark: "#82b8ff", light: "#2459ba" }
  series-memory:   { dark: "#b794ff", light: "#7c4dd6" }
  series-swap:     { dark: "#c9c2b4", light: "#6a604f" }
  state-ok:        { dark: "#3ddc97", light: "#12714c" }
  state-warn:      { dark: "#f5b83d", light: "#8a5c00" }
  state-danger:    { dark: "#ff7a7a", light: "#c62f2f" }
typography:
  families: ["Inter Variable (interfaz)", "JetBrains Mono Variable (cifras, PID)"]
  body-sizes: { caption: 12px, body: 14px, title: 16px }
  display-sizes: { metric: 40px, metric-compact: 24px }
spacing: { unit: 4px, card-padding: 20px, grid-gap: 16px }
radius: { card: 10px, control: 6px }
motion: { reduced-motion: "se desactiva el movimiento decorativo" }
targets: { min-hit-area: 44px }
---

# DevDeck: sistema de diseño

## Dirección
Una herramienta que se mira durante horas y que se consulta de un vistazo. Por eso:
fondo azul oscuro, navegación en una superficie propia y paneles planos con un borde fino.
En el Dashboard, la CPU encabeza el gráfico con escala de 0 a 100 %. Swap, Sistema y Discos
comparten una franja compacta, seguida de las tablas de procesos.

## Color
- **Series de datos** (CPU azul, memoria violeta, swap gris cálido) identifican *qué* se mide.
- Recepción y envío de Red tienen colores propios y comparten escala dentro de cada interfaz.
- Los controles y la selección usan un acento propio, separado de las series.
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
- Confirmaciones, paleta de comandos (`Ctrl+K`) y ayuda de atajos (`?`) con `<dialog>` nativo: en confirmaciones, la acción segura (Cancelar) lleva el foco inicial; la paleta se navega por completo con flechas, `Enter` y `Esc`.
- Los elementos fijados (`pin`) se destacan con un tinte suave del acento y aparecen al principio de sus listas y en la franja compacta de accesos rápidos del Dashboard.
- En el visor de logs, las secuencias de color ANSI se traducen a tokens semánticos del tema (sin inyectar HTML crudo) para conservar contraste WCAG AA en modo oscuro y claro.
- Las gráficas son `role="img"` con una descripción textual del valor actual.
- El punto de actividad es estático. `prefers-reduced-motion` desactiva las animaciones decorativas.

## Responsive
La cuadrícula usa el ancho del contenido. Desde 760 px, CPU y memoria comparten
la primera fila. Entre 580 y 759 px, la CPU ocupa toda su fila. Por debajo de 580 px
los paneles se apilan. La navegación usa iconos a partir de 820 px de ancho hacia
abajo y pasa a una barra superior a 560 px. Las etiquetas compactas acompañan a los
iconos. A 360 px o menos, el nombre de la sección activa aparece junto a la marca.
