#!/bin/bash
# Runs dist/pc/gamespaper in AppLoad's PC emulator (Xvfb in the container gamespaper-tools, tools/Dockerfile).
# No network (--network none), at most 3 GB of memory, full size, a fresh data folder per start. Screenshots go to dist/shots/
# unless GAMESPAPER_SHOTS names another folder.
# Linked games: GAMESPAPER_NETWORK names a Docker network for the container (default none), and
# GAMESPAPER_ROOM the game room's address on it (for example gamesroom:8116, the room container's name). Only an
# internal Docker network (docker network create --internal NAME): start refuses any other with exit 2.
#   tools/emulate.sh start [portrait|landscape] | shot NAME | click X Y | drag X1 Y1 X2 Y2 | key KEY | log [N] | stop
# GAMESPAPER_SEED names a folder whose *.json files are copied into the fresh data folder before the app starts
# (saves, _records.json, _evenings.json: the screenshots of docs/play-together.md), and a screen.ini into the
# settings folder (the kept settings of shell/Prefs.qml). Read only; nothing goes back.
# GAMESPAPER_TIME_LIMIT: how long a started emulator runs, counted inside the container (as timeout(1) reads it: 30m,
# 2h); default 2h. Then the container stops by itself.
# Coordinates are pixels of the emulator's screen: 1620x2160 upright, 2160x1620 in landscape (GAMESPAPER_SCALE=1).
set -euo pipefail
cd "$(dirname "$0")/.."
shots=${GAMESPAPER_SHOTS:-$PWD/dist/shots}
container=${GAMESPAPER_EMULATOR_NAME:-gamespaper-emu}
network=${GAMESPAPER_NETWORK:-none}
room=${GAMESPAPER_ROOM:-}
seed=${GAMESPAPER_SEED:-}
scale=${GAMESPAPER_SCALE:-1}
limit=${GAMESPAPER_TIME_LIMIT:-2h}
case "${1:-start}" in
start)
  orientation=${2:-portrait}
  # none, or a network without a way out: the room and the emulator reach each other and nothing else.
  if [ "$network" != none ] && [ "$(docker network inspect -f '{{.Internal}}' "$network" 2>/dev/null)" != true ]; then
    echo "GAMESPAPER_NETWORK=$network: only none or an internal Docker network (docker network create --internal NAME)" >&2
    exit 2
  fi
  test -x dist/pc/gamespaper/backend/entry || { echo "Run ./build.sh pc first" >&2; exit 1; }
  docker image inspect gamespaper-tools >/dev/null 2>&1 || nice -n 19 docker build -q -t gamespaper-tools tools >/dev/null
  mkdir -p "$shots"
  docker rm -f "$container" >/dev/null 2>&1 || true
  # --network none unless a linked game is tested; X runs inside the container, so its socket stays there too.
  seedmount=()
  if [ -n "$seed" ]; then seedmount=(-v "$(cd "$seed" && pwd):/seed:ro"); fi
  docker run -d --name "$container" --network "$network" --memory=3g --memory-swap=3g --cpu-shares 128 -e LANG=C.UTF-8 -e TZ=UTC -e DISPLAY=:98 \
    -e GAMESPAPER_DATA=/tmp/gamespaper -e GAMESPAPER_ROOM="$room" -e SCALE="$scale" -e ORIENTATION="$orientation" \
    -v "$PWD/dist/pc:/opt/appload/applications_root:ro" -v "$shots:/shots" "${seedmount[@]}" -w /opt/appload \
    gamespaper-tools timeout -k 30s "$limit" sh -c 'mkdir -p /tmp/gamespaper /home/root/.config/gamespaper; if [ -d /seed ]; then cp /seed/*.json /tmp/gamespaper/ 2>/dev/null || true; cp /seed/screen.ini /home/root/.config/gamespaper/ 2>/dev/null || true; fi; w=1620; h=2160
      if [ "$ORIENTATION" = landscape ]; then w=2160; h=1620; fi
      sed -i "s#width: 1620 / 2#width: $((w / SCALE))#; s#height: 2160 / 2#height: $((h / SCALE))#; s#width: 1620\$#width: $w#; s#height: 2160\$#height: $h#" _start.qml
      rm -f /tmp/.X98-lock; Xvfb :98 -screen 0 $((w / SCALE))x$((h / SCALE))x24 >/dev/null 2>&1 & sleep 1; exec nice -n 19 ./appload gamespaper' >/dev/null ;;
shot) docker exec "$container" sh -c "import -window root /shots/$2.png && chown $(id -u):$(id -g) /shots/$2.png" && echo "$shots/$2.png" ;;
click) docker exec "$container" xdotool mousemove "$2" "$3" click 1 ;;
drag) docker exec "$container" sh -c "xdotool mousemove $2 $3 mousedown 1; sleep 0.2; xdotool mousemove $(( ($2 + $4) / 2 )) $(( ($3 + $5) / 2 )); sleep 0.2; xdotool mousemove $4 $5; sleep 0.2; xdotool mouseup 1" ;;
key) docker exec "$container" xdotool key "$2" ;;
exec) shift; docker exec "$container" "$@" ;;
log) docker logs "$container" 2>&1 | grep -v '^-\?[0-9]*$' | tail -"${2:-30}" ;;
stop) docker rm -f "$container" >/dev/null ;;
esac
