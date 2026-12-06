# Development

## How the app is made

Games is an AppLoad app with a backend. AppLoad loads the app folder `gamespaper`:

| File | What |
|---|---|
| `manifest.json` | the app's id `gamespaper`, its name, the QML entry `/shell/main.qml` |
| `icon.png` | the icon in AppLoad's list |
| `resources.rcc` | the screen: every `.qml`, `.js` and `.png` of `shell/` and of the listed games, packed by Qt's `rcc` |
| `backend/entry` | the helper: one static Go program; AppLoad starts it and talks to it over a socket |

The helper holds the rules, the chess engine and the save files. The screen only draws views and sends taps.
The app opens no network connection.

| Folder | What |
|---|---|
| `helper/` | the backend: AppLoad's socket protocol (`appload.go`), the message loop (`main.go`), save files (`store.go`), the self-check (`check.go`) |
| `kit/` | the contract between the helper and each game (`kit.go`) |
| `games/<id>/` | one game: rules in Go, screen in `Page.qml`, tests |
| `games/wordlists/` | the word lists of Five letters and Letters |
| `shell/` | the list page, the top bar, buttons, choices, fonts |
| `tools/` | the build image, the emulator, the art and word-list tools |

## Build and test

| Step | Command |
|---|---|
| Tablet build (arm64, static) | `./build.sh` writes `dist/gamespaper` |
| PC build for the emulator (amd64) | `./build.sh pc` writes `dist/pc/gamespaper` |
| Tests: gofmt, go vet, every test | `./build.sh test` |
| Only the generated files | `./build.sh gen` |
| One Go command | `tools/go.sh go test ./games/chess/...` |
| Self-check of a built helper | `dist/pc/gamespaper/backend/entry --check` |

The builds need only Docker:

- Go comes from the image `golang:1.25`. Its cache is `~/.cache/gamespaper-go`.
- Qt's `rcc` comes from the image `gamespaper-tools`, made from `tools/Dockerfile`: Debian trixie with Qt 6.8 (the
  Qt of the tablet's OS 3.27) and AppLoad's PC emulator. `build.sh` builds it on the first run.

Each run of `build.sh` first writes `helper/registry_gen.go` and `application.qrc` from `games.list`. Both files are
generated and not in git.

The Go build is reproducible: the same sources give the same `backend/entry`, byte for byte (`-trimpath`,
`-buildvcs=false`: no path and no git revision in the binary). `resources.rcc` holds
the time of each file, so its bytes differ between two builds. `tools/rcc-list.py dist/gamespaper/resources.rcc`
lists its content (sha256, size, path of every file; it needs python3 and zstd); two builds of the same sources
give the same list.

## The emulator

`tools/emulate.sh` runs `dist/pc/gamespaper` in AppLoad's PC emulator, in the container `gamespaper-emu`. The
container has no network. Each start begins with an empty data folder.

```
./build.sh pc
tools/emulate.sh start              # upright, 1620 x 2160
tools/emulate.sh start landscape    # on its side, 2160 x 1620
tools/emulate.sh shot NAME          # dist/shots/NAME.png
tools/emulate.sh click X Y          # a tap at a pixel of the screen
tools/emulate.sh drag X1 Y1 X2 Y2   # a stroke
tools/emulate.sh key KEY            # a key, as xdotool names it: a, Return, BackSpace
tools/emulate.sh log                # the app's output
tools/emulate.sh stop
```

`GAMESPAPER_SHOTS=DIR` writes the pictures to another folder. The pictures in `docs/screenshots/` were taken this
way, upright, at full size.

## Add a game

A game is a folder `games/<id>/` and a line `<id>` in `games.list`. The id is lowercase letters and digits, at most
24 characters, and starts with a letter.

- `<id>.go`: package `<id>` with `func Def() kit.Def`. `Def` gives the id, the title, one short line for the list,
  and two functions: `New` starts a game from the options the screen sends, `Load` rebuilds a game from a save.
  A game implements `kit.Game`: `View` (what the screen draws, as JSON), `Act` (one action of the player) and
  `Save`. A game in which the tablet plays also implements `kit.Thinker`; a game with a clock `kit.Clocked`.
  `kit/kit.go` describes each one.
- `Page.qml`: the screen of the game. It gets `app` and reads the view as `app.view`. It sends an action with
  `app.act({...})` and starts a new game with `app.newGame({...})`. It uses `Bar` from `shell/` for its top line,
  so Back, Turn and Redraw are there. `games/fifteen/Page.qml` is a short example.
- `<id>_test.go`: legal and illegal actions, the end of a game, the puzzle generator, and a hostile save.

A save file is hostile input. Read it with `kit.Decode`, then check every number and every length. A save that
does not load moves aside to `<id>.json.bad`, and the game starts new.

The screen of the tablet is slow and grey. Keep pages still: no animation, no scrolling, buttons large enough for
a finger. A page must work upright and on its side (`app.landscape`).

## Messages between the screen and the helper

| Number | Way | Content |
|---|---|---|
| 1 | screen to helper | ready |
| 2 | screen to helper | open a game: the saved one, else a new one with the defaults |
| 3 | screen to helper | new game with options |
| 4 | screen to helper | one action |
| 5 | screen to helper | leave the game: save, stop the tablet's thinking |
| 101 | helper to screen | the list of games |
| 102 | helper to screen | the view of the open game |
| 105 | helper to screen | a notice or an error |

The helper saves the game after every action that changes it. Numbers 60 to 69 and 160 to 169 are free for a
later game that needs its own messages.

## Pictures and word lists

These tools run once after a change of their sources; their results are committed.

- `tools/make-art.sh` draws `games/chess/pieces/*.png`, `hatch.png` and `icon.png` from the SVG pieces in
  `games/chess/pieces/svg/`. It needs the image `gamespaper-art` (`tools/Dockerfile.art`: the tools image plus
  librsvg), which it builds when missing.
- `tools/filter-words.sh` keeps only the words of `games/wordlists/` that Debian's spelling lists `wngerman` and
  `wamerican` also hold. It drops names and brands. No word comes from the spelling lists.

## Release

The release zip `gamespaper-<version>-arm64.zip` holds the folder `gamespaper` of `./build.sh`. The version is in
the file `VERSION`; `manifest.json` has no version field.
