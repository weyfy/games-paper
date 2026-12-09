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
The app opens no network connection, except in a linked game: then the helper asks a game room in the home
network, only while that game's page is open ([link.md](link.md)). The tablet never listens.

| Folder | What |
|---|---|
| `helper/` | the backend: AppLoad's socket protocol (`appload.go`), the message loop (`main.go`), save files (`store.go`), the self-check (`check.go`) |
| `kit/` | the contract between the helper and each game (`kit.go`) |
| `games/<id>/` | one game: the logic in Go, the screen in `Page.qml`, the rules text in `rules.md`, tests |
| `games/wordlists/` | the word lists of Hidden word, Wordsteps and Letters |
| `shell/` | the list page, the top bar, buttons, choices, fonts |
| `link/` | linked games, the tablet's side: messages, client, reconnect ([link.md](link.md)) |
| `room/` | the game room for linked games, and its browser page (`room/web/`) |
| `tools/` | the build image, the emulator, the art and word-list tools |

## Build and test

| Step | Command |
|---|---|
| Tablet build (arm64, static) | `./build.sh` writes `dist/gamespaper` |
| PC build for the emulator (amd64) | `./build.sh pc` writes `dist/pc/gamespaper` |
| Tests: gofmt, go vet, every test; the race detector for link, room and helper | `./build.sh test` |
| The game room (amd64; `ROOM_ARCH=arm64` for arm64) | `./build.sh room` writes `dist/room/gamesroom` |
| Only the generated files | `./build.sh gen` |
| One Go command (no network, 3 GB at most; a test stops after 30 min unless it gives its own `-timeout`) | `tools/go.sh go test -timeout 10m ./games/chess/...` |
| The QML tests of `tools/qmltest/` and of each game's `testdata/` (qmltestrunner, offscreen; card backs, the keys of a sheet, a card and the rules page, the end texts of Word steps) | `tools/qml-test.sh` |
| Every game played at random to the end, also against the tablet; the tablet's strength (about 10 min) | `tools/go.sh env GAMES_PLAY=long go test -count=1 -timeout 30m -run 'TestPlay\|TestTopLevel\|TestChildCanWin' ./helper/` |
| The plan solo on every game, without the pace (about 14 min) | `tools/go.sh env GAMES_ACTOR_ALL=1 go test -count=1 -timeout 30m -run TestActorSoloAllGames -v ./helper/` |
| The patience pack from n fixed deals per level (n=20: about 11 min) | `tools/go.sh env GAMES_ACTOR_SEEDS=20 go test -count=1 -timeout 30m -run TestActorSoloDeadDeals -v ./helper/` |
| Random actions and save files for one game, 30 s | `tools/go.sh env GAMES_FUZZ=chess go test -timeout 5m -run '^$' -fuzz FuzzGame -fuzztime 30s ./helper/` |
| Self-check of a built helper | `dist/pc/gamespaper/backend/entry --check` |
| The actor: the person's part without a screen, solo or two devices in the room ([actor.md](actor.md)) | `dist/pc/gamespaper/backend/entry --actor solo --games fourrow`; `tools/actor-run` |

The builds need only Docker:

- Go comes from the image `golang:1.25`, pinned by its digest (`GO_IMAGE` in `build.sh`; `tools/go.sh` reads it there). Its cache is `~/.cache/gamespaper-go`.
- Qt's `rcc` comes from the image `gamespaper-tools`, made from `tools/Dockerfile`: Debian trixie with Qt 6.8 (the
  Qt of the tablet's OS 3.27) and AppLoad's PC emulator. `build.sh` builds it on the first run.
- Each container of `tools/` runs with no network and at most 3 GB of memory, without swap (`--network none
  --memory=3g --memory-swap=3g`). The containers of `qml-test.sh`, `make-art.sh`, `make-pictures.sh` and
  `emulate.sh` also stop themselves after a time limit (`GAMESPAPER_TIME_LIMIT`, a duration as `timeout` reads it;
  default each QML test file 10m, the art 20m, the pictures 60m, a started emulator 2h); a run over it ends with
  exit 124. Two steps still use a network: `docker build` of the two images (it installs
  Debian's packages), and the emulator for a linked game (`GAMESPAPER_NETWORK`, an internal Docker network to the room).

Each run of `build.sh` first writes `helper/registry_gen.go` and `application.qrc` from `games.list`. Both files are
generated and not in git.

The Go build is reproducible: the same sources give the same `backend/entry`, byte for byte (`-trimpath`,
`-buildvcs=false`: no path and no git revision in the binary). `resources.rcc` holds
the time of each file, so its bytes differ between two builds. `tools/rcc-list.py dist/gamespaper/resources.rcc`
lists its content (sha256, size, path of every file; it needs python3 and zstd); two builds of the same sources
give the same list.

## The emulator

`tools/emulate.sh` runs `dist/pc/gamespaper` in AppLoad's PC emulator, in the container `gamespaper-emu`. The
container has no network. Each start begins with an empty data folder. For a linked game, `GAMESPAPER_NETWORK`
names an internal Docker network (`docker network create --internal NAME`) and `GAMESPAPER_ROOM` the room's address
on it. `start` refuses any other network (exit 2): the room and the emulator reach each other and nothing else.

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

`GAMESPAPER_SEED=DIR` copies the `*.json` files of DIR into the fresh data folder before the app starts: a saved
game near its end, `_records.json`, `_evenings.json`. The Records, Tonight and end-card pictures were taken from
such seeds. A `screen.ini` in DIR becomes the kept settings (`shell/Prefs.qml`), for example `cardBack=stripes`
and `colour=false` under `[General]`. Nothing is copied back. `GAMESPAPER_EMULATOR_NAME` names the container, so two emulators can run
side by side (Anna's and Ben's tablet at one room, each with its own name).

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
- `rules.md`: the rules for the player, in the fixed format of [Rules](#rules).
- One kind entry in `kinds` of `shell/ListPage.qml`: `table`, `board`, `puzzle`, `words`, `cards` or `tool`. The
  kind picks the tab of the list and the colour of the tile. A game without an entry shows under Board.

A game for players round the table uses the table kit: `kit/table` in Go, and `TableSetup`, `TableArea`,
`SeatBand` and `DicePad` in `shell/`. [table-games.md](table-games.md) describes it; `games/ludo/` is an example.

A save file is hostile input. Read it with `kit.Decode`, then check every number and every length. A save that
does not load moves aside to `<id>.json.bad`, and the game starts new. The first `.bad` is never
overwritten: a later one goes to `<id>.json.bad.2`. When the move fails, the notice says so, the file stays
in its place, and the helper writes nothing there until it starts again.

The screen of the tablet is slow and grey. Keep pages still: no animation, no scrolling, buttons large enough for
a finger. A page must work upright and on its side (`app.landscape`).

### No scrolling

The owner's rule: "eink is not good for scrolling generally".

- No screen scrolls by finger.
- First fit the content on one page: use columns, or close a gap.
- Keep text sizes and touch targets as they are.
- When it still does not fit, cut the content into pages.
- A page turn is one tap and one redraw: Back and Next, or Older and Newer.
- The list pages its tiles (`shell/ListPage.qml`); the rule book pages its text (`shell/RuleBook.qml`).
- Use no `ScrollView`, `ScrollBar` or `ScrollIndicator`.
- Give every `Flickable`, `ListView` or `GridView` the line `interactive: false`.
- `helper/noscroll_test.go` checks every QML file and fails on a new scroll area.
- Its allow-list `noScrollKept` names each kept case and its reason. It is empty now.

Colour: take every colour from a role in `shell/Theme.qml` (`Theme.select`, `Theme.good`, `Theme.bad` …), never a
value. Each role has a black-and-white form for **Colour: off**. Give every coloured mark a second sign: a shape, a
frame, a weight or a word. While the finger is down, draw the mark in `Theme.pressed`; after `app.calm`, in its
colour. `shell/EndCard.qml` shows the end of a game. [colour.md](colour.md) says why.

## Rules

Each game explains itself in `games/<id>/rules.md`. The Rules button in the top bar opens it over the game
(`shell/RulesPage.qml`). Rules in the list header opens the rule book (`shell/RuleBook.qml`), which lists all games.

The format is the same for every game:

- Line 1 is `# ` and the game's title in the list.
- Then come `## ` sections in this order: Goal, Setup, Your turn, End of the game, On this tablet.
  Setup may be left out.
- Use plain paragraphs and `- ` list lines only. No tables, links, bold, pictures or HTML.
- A sentence has at most 20 words. A file has 120 to 300 words.
- Describe the variant this app plays. "On this tablet" names the real buttons.
- Say a colour only with its condition, for example "red with colour". Colour can be off.

`helper/rules_test.go` checks each file and fails on a fault, so `./build.sh test` finds it.

Packing: Qt 6 reads no file in a qrc by XMLHttpRequest. So `build.sh` turns each `rules.md` into
`dist/gen/rules/<id>.qml`, a `QtObject` whose `text` holds the file. The qrc lists it as `games/<id>/Rules.qml`.
The reader loads it relative to `shell/`, like the game pages, because AppLoad adds its own qrc prefix.
A game without the file shows "No rules written yet."

The reader shows the rules in pages without scrolling. A page breaks only between sentences, and a heading never
ends a page. While it is open, the screen sends the helper message 5, as when leaving a game: the tablet stops
thinking and the chess clock stops. Closing sends message 2, and the game goes on as it was. The reader runs no
timer.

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
- `tools/make-pictures.sh` draws each game's picture (`games/<id>/tile.svg`) as PNG files at the sizes the shell
  shows, in colour and grey, and the sheet `docs/screenshots/pictures.png`. Rules and sizes: `docs/pictures.md`.
- `tools/filter-words.sh` keeps only the words of `games/wordlists/` that Debian's spelling lists `wngerman` and
  `wamerican` also hold. It drops names and brands. No word comes from the spelling lists.

## Release

The release zip `regames-<version>-arm64.zip` holds the folder `gamespaper` of `./build.sh`. Beside the app's four
files (`manifest.json`, `icon.png`, `resources.rcc`, `backend/entry`) the folder holds `licenses/` with the licence
texts (`THIRD-PARTY.md`, "In the release zip"); a new part with its own licence gets its line in `build.sh`.
The version is in the file `VERSION`; `manifest.json` has no version field.
