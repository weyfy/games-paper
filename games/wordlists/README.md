# Word lists of the word games

Not a game: the games `words` and `letters` read these lists. Remove this folder only after both games.

- Source: Scribble.rs, `internal/game/words/de` and `internal/game/words/en_us`,
  commit 1bda7ed8b880bb598dede5096c0e2f3f58abe0b8 (https://github.com/scribble-rs/scribble.rs).
- Licence: BSD 3-Clause, copy in `LICENSE-scribble.rs`.
- Change: only lines of plain lowercase letters are kept (German: also ä, ö, ü, ß).
  Lines with spaces, digits or signs (names such as "bill gates", "ac/dc") are dropped.
- Filter (`tools/filter-words.sh`, run once on 2026-12-06): a word stays only if a spelling list holds it.
  German: Debian `wngerman` (GPL-2+), any case. English: Debian `wamerican` (SCOWL), lowercase entries only.
  This drops names and brands ("yoshi", "batman", "eminem"). Counts: German 5136 to 4562, English 4740 to 4489.
- Deny list (`deny.txt`, 2026-12-07): rude or dark words the games must never give as the answer. The filter
  drops them; `wordlists_test.go` fails if one is in a list. Counts now: German 4556, English 4483.
- The spelling lists only choose which lines stay; no word comes from them. The shipped lists stay BSD 3-Clause.
- Known flaws: the filter also drops good German compounds ("eierschachtel") and British spellings ("colour").
  The lists were made for a drawing game, so they hold mostly things one can draw.
