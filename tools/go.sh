#!/bin/bash
# Runs a command in the Go container at the lowest priority, in games-paper/ (the module root).
#   tools/go.sh go test ./games/chess/...
set -euo pipefail
cd "$(dirname "$0")/.."
# The same pinned image as build.sh.
GO_IMAGE=$(sed -n 's/^GO_IMAGE=//p' build.sh)
cache=~/.cache/gamespaper-go
mkdir -p "$cache"
exec nice -n 19 ionice -c3 docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOPATH=/cache/gopath -e GOCACHE=/cache/build \
  -e CGO_ENABLED=0 -v "$cache:/cache" -v "$PWD:/src" -w /src "$GO_IMAGE" "$@"
