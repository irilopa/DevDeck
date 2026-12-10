<script lang="ts">
  let { name, size = 20 }: { name: string; size?: number } = $props()

  // Trazos propios de 24×24, con el mismo grosor y esquinas redondeadas.
  const paths: Record<string, string> = {
    // navegación
    dashboard: 'M4 14a8 8 0 1 1 16 0M12 14l4-5M5 18h14',
    docker: 'M3 9h3v3H3zM7 9h3v3H7zM11 9h3v3h-3zM7 5h3v3H7zM11 5h3v3h-3zM2 14c1 4 5 6 10 6 6 0 9-3 10-8-1-1-3-1-4 0-1-2-3-3-5-2',
    network: 'M12 5a2 2 0 1 0 0 .01M5 19a2 2 0 1 0 0 .01M19 19a2 2 0 1 0 0 .01M12 7v5m0 0-6 5m6-5 6 5',
    services: 'M4 5h16v5H4zM4 14h16v5H4zM8 7.5h.01M8 16.5h.01',
    alerts: 'M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9m-8 12a2 2 0 0 0 4 0',
    settings: 'M5 7h9M18 7h1M5 17h1M10 17h9M16 5v4M8 15v4',
    // acciones
    play: 'M7 5l12 7-12 7z',
    stop: 'M7 7h10v10H7z',
    restart: 'M20 12a8 8 0 1 1-2.3-5.7M20 4v5h-5',
    pause: 'M8 6v12M16 6v12',
    logs: 'M5 5h14M5 10h14M5 15h9M5 20h6',
    diagnose: 'M5 4h14v16H5zM8 12h2l2-4 2 7 2-3h1',
    more: 'M5 12h.01M12 12h.01M19 12h.01',
    terminal: 'M4 6l6 6-6 6M12 19h8',
    copy: 'M9 9h10v11H9zM5 15V4h10',
    trash: 'M4 7h16M10 7V4h4v3M6 7l1 13h10l1-13M10 11v6M14 11v6',
    back: 'M15 5l-7 7 7 7',
    down: 'M12 5v14m0 0-6-6m6 6 6-6',
    search: 'M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14M20 20l-4-4',
    save: 'M12 4v11m0 0-4-4m4 4 4-4M5 20h14',
    clear: 'M5 7h14M8 7l1 12h6l1-12M10 3h4',
    warn: 'M12 4l9 16H3zM12 10v4M12 17.5v.01',
    check: 'M5 12l5 5 9-10',
    box: 'M4 8l8-4 8 4v8l-8 4-8-4zM4 8l8 4m0 0 8-4m-8 4v8',
    folder: 'M3 6h6l2 2h10v11H3z',
    close: 'M6 6l12 12M18 6L6 18',
    star: 'M12 3.5l2.6 5.4 5.9.8-4.3 4.1 1 5.8-5.2-2.8-5.2 2.8 1-5.8-4.3-4.1 5.9-.8z',
    'star-on': 'M12 3.5l2.6 5.4 5.9.8-4.3 4.1 1 5.8-5.2-2.8-5.2 2.8 1-5.8-4.3-4.1 5.9-.8z',
  }
  // Iconos que van rellenos (estado activo).
  const filled = new Set(['star-on'])
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill={filled.has(name) ? 'currentColor' : 'none'} stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <path d={paths[name] ?? ''} />
</svg>
