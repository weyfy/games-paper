# Parts from other projects

Games as a whole is GPL-2.0-or-later (`LICENSE`). Each part below keeps its own licence; its licence text is
beside it. Each part was compared with its source; the commit or release is named.

| Part | Where | Licence | Source | Changes |
|---|---|---|---|---|
| Blunder chess engine, by Christian Dean | `games/chess/blunder/` | MIT, `games/chess/blunder/LICENSE` | https://github.com/algerbrex/blunder, commit `7144218cc116396921e9dcdf2c13ce77cf43dd62`, folder `engine/` | package renamed to `blunder`; the changes are listed in `games/chess/blunder/VENDORED.md` |
| Chess pieces "cburnett", by Colin M.L. Burnett | `games/chess/pieces/svg/` | GPL-2.0-or-later, `games/chess/pieces/LICENSE.md` and `LICENSE` | https://github.com/lichess-org/lila, commit `f5e4ae098c0da00c5aa710cd03c36528da8f1c74`, folder `public/piece/cburnett` (lila's `COPYING.md` names the set as GPLv2+) | none; the 12 SVG files are equal to the source |
| Chess pieces as pictures, and the app icon | `games/chess/pieces/*.png`, `icon.png` | GPL-2.0-or-later (made from the cburnett pieces) | `tools/make-art.sh` | drawn from the SVG files: grey levels, a white edge; the icon is the black knight |
| Word lists, German and English | `games/wordlists/de.txt`, `en.txt` | BSD-3-Clause, `games/wordlists/LICENSE-scribble.rs` | https://github.com/scribble-rs/scribble.rs, commit `1bda7ed8b880bb598dede5096c0e2f3f58abe0b8`, `internal/game/words/de` and `en_us` | lines removed only; German names, places and brands dropped with the CC0 list below (see `games/wordlists/README.md`); every line is in the source |
| German check list (five-letter words) | `games/wordlists/check-de.txt` | CC0-1.0, `games/wordlists/LICENSE-german-wordlist` | https://github.com/enz/german-wordlist, commit `1071d87d9535b57b80ec076c699f2578a28ee9dc`, file `words` | lowercased; only words of five letters of the German alphabet (a to z, ä, ö, ü, ß); `deny.txt` words dropped; 9639 words, 59,476 bytes (`games/wordlists/README.md`) |
| English check list (five-letter words) | `games/wordlists/check-en.txt` | SCOWL licence (MIT-like; public-domain and BSD-like parts), `games/wordlists/LICENSE-scowl` | SCOWL via Debian `wamerican-large_2020.12.07-4_all.deb`, file `/usr/share/dict/american-english-large` | only lines of five lowercase letters a to z; `deny.txt` words dropped; 6746 words, 40,476 bytes (`games/wordlists/README.md`) |
| German check lists (words of four and of six letters) | `games/wordlists/check-de-four.txt`, `check-de-six.txt` | CC0-1.0, `games/wordlists/LICENSE-german-wordlist` | https://github.com/enz/german-wordlist, commit `1071d87d9535b57b80ec076c699f2578a28ee9dc`, file `words` | the same cut as the five-letter list, with four or six letters; 3476 words, 17,930 bytes and 20,864 words, 149,841 bytes (`games/wordlists/README.md`) |
| English check lists (words of four and of six letters) | `games/wordlists/check-en-four.txt`, `check-en-six.txt` | SCOWL licence (MIT-like; public-domain and BSD-like parts), `games/wordlists/LICENSE-scowl` | SCOWL via Debian `wamerican-large_2020.12.07-4_all.deb`, file `/usr/share/dict/american-english-large` | the same cut as the five-letter list, with four or six letters; 3459 words, 17,295 bytes and 11,177 words, 78,239 bytes (`games/wordlists/README.md`) |
| Crossword tiles word list, German | `games/wordlists/tiles-de.txt` | CC0-1.0, `games/wordlists/LICENSE-german-wordlist` | https://github.com/enz/german-wordlist, commit `1071d87d9535b57b80ec076c699f2578a28ee9dc`, file `words` | a changed cut, see the header of the file: lowercased, ß written ss; only words of 2 to 13 letters of a to z, ä, ö, ü; `deny.txt` words dropped; 505,750 words, 5,599,235 bytes (`games/wordlists/README.md`) |
| Crossword tiles word list, English | `games/wordlists/tiles-en.txt`, `short-en.txt`, `abbrev-en.txt` | SCOWL licence (MIT-like; public-domain and BSD-like parts), `games/wordlists/LICENSE-scowl` | SCOWL via Debian `wamerican-large_2020.12.07-4_all.deb` and `wamerican`, files `/usr/share/dict/american-english-large` and `american-english` | a changed cut, see the header of the file: only lines of 2 to 13 lowercase letters a to z; words of 2 and 3 letters only if both lists and the hand-written `short-en.txt` hold them; words of 4 or more letters made only of roman numeral letters dropped (8 everyday words kept); the abbreviations of `abbrev-en.txt` dropped; `deny.txt` words dropped; 109,323 words, 1,038,219 bytes (`games/wordlists/README.md`) |
| Inter 4.1 (Regular, Bold) | `shell/fonts/Inter-*.ttf` | SIL OFL 1.1, `shell/fonts/Inter-OFL.txt` | https://github.com/rsms/inter, release v4.1, `Inter-4.1.zip`, folder `extras/ttf` | none; the files are equal to the release |
| Source Serif 4, 4.005R (Regular, Bold) | `shell/fonts/SourceSerif4-*.ttf` | SIL OFL 1.1, `shell/fonts/SourceSerif4-OFL.txt` | https://github.com/adobe-fonts/source-serif, release 4.005R, `source-serif-4.005_Desktop.zip`, folder `TTF` | none; the files are equal to the release |
| The tools image | `tools/Dockerfile` | MIT, `tools/LICENSE-t3-paper` | T3 Paper, https://github.com/weyfy/t3-paper, `tools/Dockerfile` | image name and comment |

## In the release zip

The zip and the app folder on the tablet carry these texts in `gamespaper/licenses/`: `LICENSE` (the whole app),
this file, `LICENSE-blunder`, `LICENSE-chess-pieces.md`, `LICENSE-scribble.rs`, `LICENSE-german-wordlist`,
`LICENSE-scowl`, `Inter-OFL.txt` and `SourceSerif4-OFL.txt`. `./build.sh` copies them from the places named above;
the paths in the table are those of the source, https://github.com/weyfy/reGames.

## Used to build or test, not shipped

| Part | Licence | How it is used |
|---|---|---|
| AppLoad, https://github.com/asivery/rm-appload, commit `df974a6d641f37492df04013c53df2e5d6403488` | GPL-3.0 | built inside the image `gamespaper-tools` as the PC emulator; never part of the app |
| Go (image `golang:1.25`, pinned by digest), Qt 6.8 (Debian trixie) | BSD-3-Clause; LGPL-3.0 and others | compiler and `rcc` |
| Debian `wngerman`, `wamerican` | GPL-2.0-or-later; SCOWL licence | `tools/filter-words.sh` reads them to choose which lines of the word lists stay; none of their text ships |
| librsvg, ImageMagick | LGPL-2.1-or-later; ImageMagick licence | `tools/make-art.sh` draws the PNG files with them |

The Go module `gamespaper` has no outside dependencies (`go.mod` has no `require`).

## Why the whole is GPL-2.0-or-later

The cburnett pieces are GPL-2.0-or-later, and the app ships them. MIT (Blunder), BSD-3-Clause (word lists),
CC0 (German check list), the SCOWL licence (English check list) and the SIL OFL 1.1 (fonts, which stay in their
own files) allow that. The fonts are not changed, so their reserved names do not apply.
