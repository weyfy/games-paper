# Games for the reMarkable Paper Pro

Twelve small games for the reMarkable Paper Pro: chess, sudoku, nonogram, go and more. One app, one list,
made for e-ink. It works offline and saves each game after every move.

<p>
  <img src="docs/screenshots/list.png" width="49%" alt="The list of the twelve games">
  <img src="docs/screenshots/chess.png" width="49%" alt="Chess against the tablet, level 3">
</p>

Games is an app for [AppLoad](https://github.com/asivery/rm-appload). It is free software (GPL-2.0-or-later).
It is not made by or affiliated with reMarkable.

The code was written with [Claude Code](https://claude.com/claude-code) and tested on the author's own tablet.

Version: 0.1.0 (the file `VERSION`).

## The games

| Game | What you do |
|---|---|
| Chess | Play against the tablet at eight levels, or two players on one tablet. |
| Sudoku | New puzzles at three levels, with notes. |
| Nonogram | Fill cells by the numbers to find a picture. |
| Bridges | Join the islands: each number tells how many bridges it has. |
| Four in a row | Drop discs; four in a line wins. Against the tablet or a friend. |
| Dots and boxes | Draw lines, close boxes. Against the tablet or a friend. |
| Go | Go on a small board, for two players. |
| Five letters | Find the hidden word in six tries. German or English. |
| Letters | Find a long word letter by letter. German or English. |
| Patience | Klondike: sort the cards up from ace to king. |
| Fifteen | Slide the tiles into order. Three sizes. |
| Pen test | Draw, and read the pen's delay and the screen's refresh mode. |

Every game has a **Turn** button that turns the screen by 90 degrees and a **Redraw** button that clears ghosting.

<p>
  <img src="docs/screenshots/sudoku.png" width="32%" alt="Sudoku with notes">
  <img src="docs/screenshots/nonogram.png" width="32%" alt="A new nonogram, 10 by 10">
  <img src="docs/screenshots/fourrow.png" width="32%" alt="Four in a row against the tablet">
</p>
<p>
  <img src="docs/screenshots/go.png" width="32%" alt="Go on a small board">
  <img src="docs/screenshots/words.png" width="32%" alt="Five letters, German, after two guesses">
  <img src="docs/screenshots/patience.png" width="32%" alt="Patience (Klondike), a new deal">
</p>

The pictures come from AppLoad's PC emulator ([try it without a tablet](#try-it-without-a-tablet)). They show the
upright screen at the tablet's full size, 1620 × 2160, every pixel. Click a picture for its full size.

## What you need

- A **reMarkable Paper Pro** with [developer mode](https://developer.remarkable.com/documentation/developer-mode)
  and SSH. Turning developer mode on erases the tablet (factory reset), so sync your notebooks first.
- **xovi with AppLoad** on the tablet: [xovi](https://github.com/asivery/xovi), its extension
  qt-resource-rebuilder from [rm-xovi-extensions](https://github.com/asivery/rm-xovi-extensions), and
  [AppLoad](https://github.com/asivery/rm-appload). Each project's page says how to install it.
  The package manager [Vellum](https://github.com/vellum-dev/vellum) can install them as well.

Tested on one tablet only: a reMarkable Paper Pro with OS 3.27.3, installed with Vellum (`appload` 0.5.3,
`xovi` 0.3.3, `xovi-extensions` 19.0.0). There the self-check said "all 12 games ok". Other tablets and other OS
versions are not tested. The app is built for the Paper Pro's processor (arm64) and screen; it is not made for the
reMarkable 1 or 2.

## Install

1. Download `gamespaper-<version>-arm64.zip` from the
   [releases page](https://github.com/weyfy/games-paper/releases) and unpack it. It holds the folder `gamespaper`.
2. Connect the tablet with its USB cable. The root password is on the tablet: Settings, Help, About, Copyrights
   and licenses. Copy the folder:

   ```
   scp -r gamespaper root@10.11.99.1:/home/root/xovi/exthome/appload/
   ```

3. Run the self-check. It starts, saves and loads every game once; it writes no file:

   ```
   ssh root@10.11.99.1 /home/root/xovi/exthome/appload/gamespaper/backend/entry --check
   ```

   The last line says `all 12 games ok`.
4. On the tablet open AppLoad, tap its reload button once, then tap **Games**.

To install from a clone of this repository, build the app first (Docker only), then run the install script:

```
./build.sh
./install.sh                    # the tablet on its USB cable (root@10.11.99.1)
./install.sh mytablet           # or an SSH alias or user@address of your tablet
```

The script copies the folder and runs the self-check. An older install is not deleted: it moves to
`/home/root/appload-retired/`.

## Update and remove

Update: install the new version the same way, then tap AppLoad's reload button.

Remove: `./install.sh --remove` (or `./install.sh mytablet --remove`) moves the app folder to
`/home/root/appload-retired/`. Without the script, on the tablet:

```
rm -rf /home/root/xovi/exthome/appload/gamespaper
```

Saved games stay in `/home/root/.local/share/gamespaper/` and the screen settings in
`/home/root/.config/gamespaper/`. To delete them too:

```
rm -rf /home/root/.local/share/gamespaper /home/root/.config/gamespaper
```

## Add or remove a game

Each game is one folder under `games/` and one line in `games.list`.

- **Remove a game:** delete its line in `games.list` and its folder `games/<id>/`, then run `./build.sh`.
  The folder `games/wordlists/` serves Five letters and Letters; remove it only after both.
- **Add a game:** write a folder `games/<id>/` with `<id>.go` (the rules), `Page.qml` (the screen) and
  `<id>_test.go`, then add `<id>` as a line in `games.list`. [docs/development.md](docs/development.md#add-a-game)
  says what each file holds.

Nothing else names a game: `./build.sh` makes the game list of the helper and of the screen from `games.list`.

## Try it without a tablet

You need only Docker. AppLoad's PC emulator runs inside a container:

```
./build.sh pc                        # the PC build: dist/pc/gamespaper
tools/emulate.sh start               # upright; "tools/emulate.sh start landscape" for the side
tools/emulate.sh shot list           # a picture of the screen: dist/shots/list.png
tools/emulate.sh click 385 290       # a tap at that pixel: opens Chess
tools/emulate.sh stop
```

The emulator's screen is 1620 × 2160, as the tablet's. The first run builds the image `gamespaper-tools`
(Qt 6.8 and AppLoad); that takes several minutes.

## Build it yourself

```
./build.sh          # dist/gamespaper, for the tablet (arm64, static); Docker only
./build.sh test     # gofmt, go vet and every test
```

How the app is made, its files, the emulator and the tests: [docs/development.md](docs/development.md).

## If it does not work

- **Games is not in AppLoad's list.** Tap AppLoad's reload button. Check that the folder is
  `/home/root/xovi/exthome/appload/gamespaper` and holds `manifest.json`.
- **The app opens, but shows no games or an error.** Run the self-check (install step 3). It names the game that
  fails and the error.
- **A game starts new and its old game is gone.** A save file that does not load is kept as
  `/home/root/.local/share/gamespaper/<game>.json.bad`; the game starts new.

To report a fault, open an [issue](https://github.com/weyfy/games-paper/issues/new/choose).
[CONTRIBUTING.md](CONTRIBUTING.md) says what a report needs.

## Licences

Games as a whole is GPL-2.0-or-later ([LICENSE](LICENSE)), because the chess pieces are GPL-2.0-or-later.
The other parts keep their own licences; each licence text is beside its part.
[THIRD-PARTY.md](THIRD-PARTY.md) lists every part with its source.

- Chess engine: [Blunder](https://github.com/algerbrex/blunder) by Christian Dean, MIT.
- Chess pieces: "cburnett" by Colin M.L. Burnett, GPL-2.0-or-later, as kept by
  [lichess](https://github.com/lichess-org/lila).
- Word lists: [Scribble.rs](https://github.com/scribble-rs/scribble.rs), BSD-3-Clause.
- Fonts: [Inter](https://github.com/rsms/inter) and [Source Serif 4](https://github.com/adobe-fonts/source-serif),
  SIL Open Font License 1.1.
- AppLoad (GPL-3.0) is built only inside the test image for the emulator. It is never shipped.

"reMarkable" is a name of its owner and is used here only to say what the app works with.
