#!/bin/bash
# Writes games/crosstiles/tables.go: the tiles and points of each letter of Crossword tiles, computed from the
# game's word lists (games/wordlists/tiles-de.txt and tiles-en.txt) by the rule in games/crosstiles/tablerule.go,
# and the bonus pattern, the draw of games/crosstiles/pattern.go for the seed in tables.go or the one given.
# Run it after the word lists change; games/crosstiles/tables_test.go fails while tables.go differs from the
# rule's output. Runs at development time, in the Go container of tools/go.sh.
#
#   tools/crosstiles-tables.sh          the pattern's seed stays
#   tools/crosstiles-tables.sh 3        the pattern of seed 3
set -euo pipefail
cd "$(dirname "$0")/.."
tools/go.sh env CROSSTILES_TABLES=write CROSSTILES_PATTERN_SEED="${1:-}" go test -count=1 -run '^TestTables$' ./games/crosstiles/
