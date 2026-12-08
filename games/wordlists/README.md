# Word lists of the word games

Not a game: the games `words` (Hidden word), `wordsteps`, `letters` and `letterstwo` read these lists. Remove this folder
only after all four.

`de.txt` and `en.txt` are the answers. The check lists are the words that Hidden word takes as a guess; a guess
that is not in them costs no row: `check-de.txt` and `check-en.txt` of five letters, `check-de-four.txt` and
`check-en-four.txt` of four, `check-de-six.txt` and `check-en-six.txt` of six. Each answer of four, five or six
letters is in its check list (`wordlists_test.go`). Wordsteps uses the check lists of five letters only.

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
- Names out of the German answers (2026-12-07): a German answer stays only if the CC0 list below holds it,
  in any case. This drops 95 names, places, brands and abbreviations. Count now: German 4461.
- Known flaws: the filter also drops good German compounds ("eierschachtel") and British spellings ("colour").
  The lists were made for a drawing game, so they hold mostly things one can draw.

## Making the lists again

`tools/filter-words.sh SOURCES` makes all eight lists from their sources in one run, with every step above:
the answers (Scribble.rs lines, spelling lists, `deny.txt`, the CC0 list for German) and the check lists below.
`--check` writes nothing and says per list whether a run gives the same bytes. The script downloads nothing:
`SOURCES` is a folder with the files named at its head, and a missing one stops the run before a list changes.

- Run with the real sources on 2026-12-08: `--check` gave all four lists byte for byte (German 4461, English
  4483, check lists 9639 and 6746 words). All six sources are pinned by sha256 in the script; a source with
  other bytes stops the run before a list changes.
  - `ngerman` (Debian wngerman): 4864ca7300aae638c611114092ed566ba232b35e42280fcfb5509c5d121b307d
  - `american-english` (Debian wamerican): 9e66281f7e51445eab6857488ff6e3d768afffadb7fb1adbef5e4617bee4a53b
  - `american-english-large` (Debian wamerican-large): 9ee3f26881da2cc824c856dbfff3a7c69da492c8b26761e8445361727fe67ad8
- Step 2 lowers only A to Z of the German spelling list, as the first run did (mawk). A full lowering could
  keep more German words.

- Run on 2026-12-08 for the lists of four and six letters: `--check` gave the four older lists byte for byte;
  the four new lists are its first output.

## Check lists (Hidden word)

Five letters cut on 2026-12-07, four and six letters on 2026-12-08 (`LC_ALL=C.UTF-8`); `tools/filter-words.sh`
makes all six the same way, from the same two sources.

- `check-de.txt`: 9639 words, 59,476 bytes.
  - Source: https://github.com/enz/german-wordlist, commit 1071d87d9535b57b80ec076c699f2578a28ee9dc, file `words`
    (685,829 lines, sha256 20095928ca70974fb5d86e44f10181cee16e2831b0d4b1a4ddd12c261aebc5e9).
  - Licence: CC0 1.0, copy in `LICENSE-german-wordlist` (the file `COPYING` of the same commit).
  - Cut: every word lowercased; kept only words of exactly five letters of a to z, ä, ö, ü and ß (the game's
    German alphabet, umlauts as the game writes them); sorted, doubles dropped; words of `deny.txt` dropped.
- `check-en.txt`: 6746 words, 40,476 bytes.
  - Source: SCOWL, as Debian packs it: `wamerican-large_2020.12.07-4_all.deb`
    (https://deb.debian.org/debian/pool/main/s/scowl/, sha256 fde2ca38a9281b3b0f9e1c54ed505d97776987f7fbe661ae842c70d4d7ab4afc),
    file `/usr/share/dict/american-english-large` (170,421 lines).
  - Licence: the SCOWL licence (MIT-like, with public-domain and BSD-like parts from WordNet and Ispell), copy in
    `LICENSE-scowl` (the package's `copyright` file). It allows a public copy with the notice.
  - Cut: kept only lines of exactly five lowercase letters a to z (this drops names, which start with a capital,
    and words with signs); sorted, doubles dropped; words of `deny.txt` dropped.
- `check-de-four.txt`: 3476 words, 17,930 bytes. `check-de-six.txt`: 20,864 words, 149,841 bytes. Same source
  and cut as `check-de.txt`, with four or six letters.
- `check-en-four.txt`: 3459 words, 17,295 bytes. `check-en-six.txt`: 11,177 words, 78,239 bytes. Same source and
  cut as `check-en.txt`, with four or six letters.
- All six lists ship in the app (embedded in the helper): together 363,257 bytes (the five-letter lists 99,952;
  the lists of four and six letters added 263,305 in 0.7.0).
- Known flaws: the German list holds every inflected form ("gehst"), and lowercasing makes nouns match too.
  The English list is American; British spellings such as "fibre" and "metre" are not in it.
