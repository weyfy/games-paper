#!/bin/bash
# Runs the QML tests of tools/qmltest/ and of each game's testdata/ (tst_*.qml) with qmltestrunner in the tools image (tools/Dockerfile):
# offscreen, no network, at most 3 GB of memory, the source read only. Before each test the settings folder of shell/Prefs.qml is empty;
# a file tst_<name>.ini next to the test becomes its screen.ini (a settings file as a tablet keeps it).
# GAMESPAPER_QMLTEST_SHOTS names a folder for the pictures a test saves (/shots inside); unset, none are saved.
# GAMESPAPER_TIME_LIMIT: the time one test file may take, counted inside the container (as timeout(1) reads it: 90s,
# 10m); default 10m. A file over it is stopped, the other files still run, and the run ends with exit 124.
#   tools/qml-test.sh                       all tests
#   tools/qml-test.sh tools/qmltest/tst_cardback.qml
set -euo pipefail
cd "$(dirname "$0")/.."
docker image inspect gamespaper-tools >/dev/null 2>&1 || nice -n 19 docker build -q -t gamespaper-tools tools >/dev/null
limit=${GAMESPAPER_TIME_LIMIT:-10m}
if [ $# -eq 0 ]; then set -- tools/qmltest/tst_*.qml games/*/testdata/tst_*.qml; fi
shotmount=()
if [ -n "${GAMESPAPER_QMLTEST_SHOTS:-}" ]; then mkdir -p "$GAMESPAPER_QMLTEST_SHOTS"; shotmount=(-v "$(cd "$GAMESPAPER_QMLTEST_SHOTS" && pwd):/shots"); fi
nice -n 19 docker run --rm --network none --memory=3g --memory-swap=3g --cpu-shares 128 -e LANG=C.UTF-8 -e QT_QPA_PLATFORM=offscreen -e TIME_LIMIT="$limit" \
  -v "$PWD:/src:ro" "${shotmount[@]}" -w /src gamespaper-tools sh -c '
  status=0 late=0
  for f in "$@"; do
    rm -rf /home/root/.config/gamespaper; mkdir -p /home/root/.config/gamespaper
    if [ -f "${f%.qml}.ini" ]; then cp "${f%.qml}.ini" /home/root/.config/gamespaper/screen.ini; fi
    timeout -k 30s "$TIME_LIMIT" /usr/lib/qt6/bin/qmltestrunner -input "$f"; rc=$?
    if [ $rc -eq 124 ] || [ $rc -eq 137 ]; then echo "$f: stopped after the time limit of $TIME_LIMIT" >&2; late=1
    elif [ $rc -ne 0 ]; then status=1; fi
  done
  if [ -d /shots ]; then chown -R "$(stat -c %u:%g /shots)" /shots; fi
  if [ $late -eq 1 ]; then exit 124; fi
  exit $status' sh "$@"
