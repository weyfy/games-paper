#!/bin/bash
# Runs a command in the Go container at the lowest priority, in games-paper/ (the module root).
# No network (the module has no dependencies), at most 3 GB of memory and no swap, and a go test stops after
# 30 minutes unless the command gives its own -timeout.
#   tools/go.sh go test -timeout 10m ./games/chess/...
set -euo pipefail
cd "$(dirname "$0")/.."
# The same pinned image as build.sh.
GO_IMAGE=$(sed -n 's/^GO_IMAGE=//p' build.sh)
cache=~/.cache/gamespaper-go
mkdir -p "$cache"
exec nice -n 19 ionice -c3 docker run --rm --network none --memory=3g --memory-swap=3g -u "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOPATH=/cache/gopath -e GOCACHE=/cache/build -e GOFLAGS=-timeout=30m -e CGO_ENABLED=0 -v "$cache:/cache" -v "$PWD:/src" -w /src "$GO_IMAGE" "$@"
