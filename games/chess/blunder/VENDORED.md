# Blunder, vendored

- Source: https://github.com/algerbrex/blunder, commit 7144218cc116396921e9dcdf2c13ce77cf43dd62 (2024-05-17).
- Licence: MIT (LICENSE in this folder, kept as it came).
- Files: the engine package `engine/` of that commit, renamed to package `blunder`. Not copied: the UCI loop, the tuner, the tests.

## Changes for the Games app
1. `utils.go`: a local `integer` constraint replaces `golang.org/x/exp/constraints` (no outside module).
2. `search.go`: no "info" lines on stdout (stdout is not a terminal here); the field `lastScore` keeps the last score.
3. `time_mangager.go`: the field `Abort *atomic.Bool` stops a search from another goroutine.
4. `tables.go`: no spinner and no output while the tables are made.
5. `magic.go` and the new `known_magics.go`: each square tries its known magic number first. The search for
   magic numbers took 1.34 s at start on the build VM; with the known numbers it takes about 0 ms.
   The search still runs if a known number fails, so a wrong number costs time, not correctness.
6. `gofmt` formatted `magic.go` and `time_mangager.go`.
7. New `api.go`: the small interface the chess game uses (`New`, `SetPosition`, `Best`, `RootScores`, `Stop`).

`../chess_test.go` (TestRulesMatchBlunder) compares Blunder's legal moves with the app's own rules in 4689 positions.
