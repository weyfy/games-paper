#!/bin/bash
# Runs the QML tests of tools/qmltest/ and of each game's testdata/ (tst_*.qml) with qmltestrunner in the tools image (tools/Dockerfile):
# offscreen, no network, the source read only. Before each test the settings folder of shell/Prefs.qml is empty;
# a file tst_<name>.ini next to the test becomes its screen.ini (a settings file as a tablet keeps it).
# GAMESPAPER_QMLTEST_SHOTS names a folder for the pictures a test saves (/shots inside); unset, none are saved.
#   tools/qml-test.sh                       all tests
#   tools/qml-test.sh tools/qmltest/tst_cardback.qml
set -euo pipefail
cd "$(dirname "$0")/.."
docker image inspect gamespaper-tools >/dev/null 2>&1 || nice -n 19 docker build -q -t gamespaper-tools tools >/dev/null
if [ $# -eq 0 ]; then set -- tools/qmltest/tst_*.qml games/*/testdata/tst_*.qml; fi
shotmount=()
if [ -n "${GAMESPAPER_QMLTEST_SHOTS:-}" ]; then mkdir -p "$GAMESPAPER_QMLTEST_SHOTS"; shotmount=(-v "$(cd "$GAMESPAPER_QMLTEST_SHOTS" && pwd):/shots"); fi
nice -n 19 docker run --rm --network none --cpu-shares 128 -e LANG=C.UTF-8 -e QT_QPA_PLATFORM=offscreen \
  -v "$PWD:/src:ro" "${shotmount[@]}" -w /src gamespaper-tools sh -c '
  status=0
  for f in "$@"; do
    rm -rf /home/root/.config/gamespaper; mkdir -p /home/root/.config/gamespaper
    if [ -f "${f%.qml}.ini" ]; then cp "${f%.qml}.ini" /home/root/.config/gamespaper/screen.ini; fi
    /usr/lib/qt6/bin/qmltestrunner -input "$f" || status=1
  done
  if [ -d /shots ]; then chown -R "$(stat -c %u:%g /shots)" /shots; fi
  exit $status' sh "$@"
