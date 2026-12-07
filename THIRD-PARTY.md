# Parts from other projects

Games as a whole is GPL-2.0-or-later (`LICENSE`). Each part below keeps its own licence; its licence text is
beside it. Each part was compared with its source; the commit or release is named.

| Part | Where | Licence | Source | Changes |
|---|---|---|---|---|
| Blunder chess engine, by Christian Dean | `games/chess/blunder/` | MIT, `games/chess/blunder/LICENSE` | https://github.com/algerbrex/blunder, commit `7144218cc116396921e9dcdf2c13ce77cf43dd62`, folder `engine/` | package renamed to `blunder`; the changes are listed in `games/chess/blunder/VENDORED.md` |
| Chess pieces "cburnett", by Colin M.L. Burnett | `games/chess/pieces/svg/` | GPL-2.0-or-later, `games/chess/pieces/LICENSE.md` and `LICENSE` | https://github.com/lichess-org/lila, commit `f5e4ae098c0da00c5aa710cd03c36528da8f1c74`, folder `public/piece/cburnett` (lila's `COPYING.md` names the set as GPLv2+) | none; the 12 SVG files are equal to the source |
| Chess pieces as pictures, and the app icon | `games/chess/pieces/*.png`, `icon.png` | GPL-2.0-or-later (made from the cburnett pieces) | `tools/make-art.sh` | drawn from the SVG files: grey levels, a white edge; the icon is the black knight |
| Word lists, German and English | `games/wordlists/de.txt`, `en.txt` | BSD-3-Clause, `games/wordlists/LICENSE-scribble.rs` | https://github.com/scribble-rs/scribble.rs, commit `1bda7ed8b880bb598dede5096c0e2f3f58abe0b8`, `internal/game/words/de` and `en_us` | lines removed only (see `games/wordlists/README.md`); every line is in the source |
| Inter 4.1 (Regular, Bold) | `shell/fonts/Inter-*.ttf` | SIL OFL 1.1, `shell/fonts/Inter-OFL.txt` | https://github.com/rsms/inter, release v4.1, `Inter-4.1.zip`, folder `extras/ttf` | none; the files are equal to the release |
| Source Serif 4, 4.005R (Regular, Bold) | `shell/fonts/SourceSerif4-*.ttf` | SIL OFL 1.1, `shell/fonts/SourceSerif4-OFL.txt` | https://github.com/adobe-fonts/source-serif, release 4.005R, `source-serif-4.005_Desktop.zip`, folder `TTF` | none; the files are equal to the release |
| The tools image | `tools/Dockerfile` | MIT, `tools/LICENSE-t3-paper` | T3 Paper, https://github.com/weyfy/t3-paper, `tools/Dockerfile` | image name and comment |

## Used to build or test, not shipped

| Part | Licence | How it is used |
|---|---|---|
| AppLoad, https://github.com/asivery/rm-appload, commit `df974a6d641f37492df04013c53df2e5d6403488` | GPL-3.0 | built inside the image `gamespaper-tools` as the PC emulator; never part of the app |
| Go (image `golang:1.25`, pinned by digest), Qt 6.8 (Debian trixie) | BSD-3-Clause; LGPL-3.0 and others | compiler and `rcc` |
| Debian `wngerman`, `wamerican` | GPL-2.0-or-later; SCOWL licence | `tools/filter-words.sh` reads them to choose which lines of the word lists stay; none of their text ships |
| librsvg, ImageMagick | LGPL-2.1-or-later; ImageMagick licence | `tools/make-art.sh` draws the PNG files with them |

The Go module `gamespaper` has no outside dependencies (`go.mod` has no `require`).

## Why the whole is GPL-2.0-or-later

The cburnett pieces are GPL-2.0-or-later, and the app ships them. MIT (Blunder), BSD-3-Clause (word lists) and
the SIL OFL 1.1 (fonts, which stay in their own files) allow that. The fonts are not changed, so their reserved
names do not apply.
