#!/usr/bin/env bash
# Mide el consumo en reposo de DevDeck: % de CPU medio y memoria PSS de la
# aplicación y de todos sus procesos hijos (WebKit incluido).
#
# Uso: scripts/medir-consumo.sh [binario] [segundos]
#   binario   por defecto build/bin/devdeck
#   segundos  duración de la medida, por defecto 60
#
# Variables opcionales:
#   DEVDECK_TAB  pestaña que se deja visible (por defecto dashboard)
#   WARMUP       segundos de espera antes de medir (por defecto 10)
#   OCULTA=1     oculta la ventana antes de medir, como al mandarla a la
#                bandeja (necesita xdotool)
#
# Sin pantalla (CI, SSH) arranca un Xvfb propio si está instalado.
# Usa una configuración temporal para no tocar la tuya.
set -euo pipefail

bin=${1:-build/bin/devdeck}
secs=${2:-60}
tab=${DEVDECK_TAB:-dashboard}
warmup=${WARMUP:-10}

[[ -x $bin ]] || { echo "no existe $bin; compila antes con 'just build'" >&2; exit 1; }

cfg=$(mktemp -d)
cleanup() {
  [[ -n ${pid:-} ]] && kill $(tree_all) 2>/dev/null || true
  wait "${pid:-}" 2>/dev/null || true
  [[ -n ${xvfb:-} ]] && kill "$xvfb" 2>/dev/null || true
  rm -rf "$cfg"
}
trap cleanup EXIT
mkdir -p "$cfg/devdeck"
printf '{"version":1,"theme":"dark","refresh_seconds":2,"thresholds":{"cpu":90,"ram":90,"disk":90},"window":{"width":1100,"height":700},"last_tab":"%s","notifications":false}\n' "$tab" >"$cfg/devdeck/config.json"

if [[ -z ${DISPLAY:-} && -z ${WAYLAND_DISPLAY:-} ]]; then
  command -v Xvfb >/dev/null || { echo "sin pantalla y sin Xvfb" >&2; exit 1; }
  for n in $(seq 90 120); do [[ -e /tmp/.X11-unix/X$n ]] || break; done
  Xvfb ":$n" -screen 0 1280x800x24 >/dev/null 2>&1 &
  xvfb=$!
  export DISPLAY=":$n"
  sleep 1
fi
XDG_CONFIG_HOME=$cfg "$bin" >/dev/null 2>&1 &
pid=$!

# Todos los descendientes del proceso lanzado (devdeck y los procesos de WebKit).
tree_all() {
  local queue=("$pid") p
  while ((${#queue[@]})); do
    p=${queue[0]}; queue=("${queue[@]:1}")
    echo "$p"
    for c in $(cat /proc/"$p"/task/*/children 2>/dev/null); do queue+=("$c"); done
  done
}
ticks() { # utime+stime de la lista de procesos, en ticks de reloj
  local sum=0 p f
  for p in "$@"; do
    f=$(cat /proc/"$p"/stat 2>/dev/null) || continue
    f=${f##*) }; set -- $f
    sum=$((sum + ${12} + ${13}))
  done
  echo "$sum"
}
pss() { # PSS total en kB
  local sum=0 p v
  for p in "$@"; do
    v=$(awk '/^Pss:/{print $2}' /proc/"$p"/smaps_rollup 2>/dev/null) || continue
    sum=$((sum + ${v:-0}))
  done
  echo "$sum"
}

sleep "$warmup"
kill -0 "$pid" 2>/dev/null || { echo "DevDeck terminó antes de medir" >&2; exit 1; }
estado=visible
if [[ ${OCULTA:-} == 1 ]]; then
  command -v xdotool >/dev/null || { echo "OCULTA=1 necesita xdotool" >&2; exit 1; }
  xdotool search --sync --pid "$pid" --name DevDeck windowunmap >/dev/null
  estado=oculta
  sleep 3
fi
mapfile -t procs < <(tree_all)
t0=$(ticks "${procs[@]}")
sleep "$secs"
mapfile -t procs < <(tree_all)
t1=$(ticks "${procs[@]}")
hz=$(getconf CLK_TCK)

awk -v d=$((t1 - t0)) -v hz="$hz" -v s="$secs" -v kb="$(pss "${procs[@]}")" -v tab="$tab" -v est="$estado" -v n="${#procs[@]}" 'BEGIN {
  printf "pestaña: %s  ventana: %s  procesos: %d  duración: %d s\n", tab, est, n, s
  printf "CPU media: %.2f %% de un núcleo\n", d / hz / s * 100
  printf "PSS: %.0f MB\n", kb / 1024
}'
