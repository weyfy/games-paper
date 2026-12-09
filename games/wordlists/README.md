# Word lists of the word games

Not a game: the games `words` (Hidden word), `wordsteps`, `letters`, `letterstwo` and `crosstiles` (Crossword tiles)
read these lists. Remove this folder only after all five.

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

`tools/filter-words.sh SOURCES` makes all ten lists from their sources in one run, with every step above:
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
- Run on 2026-12-09 for the lists of Crossword tiles: `--check` gave the eight older lists byte for byte; the two
  new lists are its first output, and a second `--check` gave all ten byte for byte.
- Second run on 2026-12-09 (roman numerals, `abbrev-en.txt`, the headers of the tiles lists): the eight other
  lists stayed byte for byte, `tiles-en.txt` lost 160 words, and a following `--check` gave all ten byte for byte.
- Third run on 2026-12-09 (one more product name in `deny.txt`, in its turned form): the nine other lists
  stayed byte for byte, `tiles-en.txt` lost one word, and a following `--check` gave all ten byte for byte.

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
- Foreign words: the German list keeps the words from other languages that German dictionaries take in, such as
  "cover", "lady" and "fake" and their German forms; nothing is dropped for being foreign.
- The tablet's words below Strong: Gentle and Fair lay only everyday words, never the whole list. They are the
  answers above (`de.txt`, `en.txt`) and the short words of `short-de.txt` and `short-en.txt`, each only if the
  game's list holds it; Fair also lays such a word with a common ending (`ai.go`, `levelDict`). `short-de.txt` is
  written by hand: 199 German words of two and three letters a grown reader knows, each in `tiles-de.txt`
  (`wordlists_test.go`). In English the two levels leave out 82 old, poetic or technical words of
  `short-en.txt` ("adz", "tor", "xi"; `ai.go`, `rareShort`); a person may still lay them.
- Known flaws: the German list holds every inflected form ("gehst"), and lowercasing makes nouns match too.
  The English list is American; British spellings such as "fibre" and "metre" are not in it.

## Crossword tiles (`tiles-de.txt`, `tiles-en.txt`)

Cut on 2026-12-09 by `tools/filter-words.sh` from the same two sources as the check lists (same licences, same
licence files). A word on the board counts only if its list holds it: the list decides, and it has gaps.

Both lists are changed copies, not the original lists: each is a cut of its source, as below. Each file says so in
its header (the `#` lines at its top: the source, its licence file, and what was cut), as the SCOWL notice asks of a
changed copy; the game reads the words after the header. The English check lists above are cut from SCOWL the same
way (lines of one length kept, doubles and `deny.txt` words dropped); this README is their note of the change.

- `tiles-de.txt`: 505,750 words of 2 to 13 letters, 5,599,235 bytes with its header.
  - Source and licence: `german-wordlist` (CC0), as for `check-de.txt`.
  - Cut: every word lowercased, then ß written ss; kept only words of 2 to 13 letters of a to z, ä, ö, ü; sorted,
    doubles dropped; words of `deny.txt` dropped.
  - ß: the game has no ß tile; ß is written ss, as German writes it in capitals ("straße" is laid as STRASSE).
  - Capitals: the source writes nouns with a capital; the game has no case, so a noun counts like any word.
  - Names: the source was made for word games and holds few names. Measured on 2026-12-09 with samples:
    4 of 40 common first names (each also a word: a judo grade, a plant), 10 of 40 places (most also plural nouns or
    verbs, such as "polen", "sachsen", "alpen"), 15 of 20 common surnames (all also nouns of trades or colours,
    such as "fischer", "braun"). No entry is all capitals. Nothing more is dropped: a rule that drops names would
    drop those words too.
  - Ä, Ö and Ü are letters of their own (own tiles). Two-letter words: 78.
- `tiles-en.txt`: 109,323 words of 2 to 13 letters, 1,038,219 bytes with its header.
  - Source and licence: `american-english-large` and `american-english` (SCOWL), as for `check-en.txt`.
  - Cut: lines of 2 to 13 lowercase letters a to z of `american-english-large` (this drops names and signs).
  - Two and three letters: both SCOWL lists are full of abbreviations and units at these lengths (kg, km, bd).
    A word of two or three letters stays only if both SCOWL lists hold it in lowercase and `short-en.txt` holds it.
    `short-en.txt` is written by hand: the 112 two-letter and 665 three-letter words that both lists hold, read
    line by line, keeping a word only if it is an English word in its own right. Left out: abbreviations and units,
    roman numerals, prefixes, slang spellings, names of Latin letters, and one slur. It is not taken from a
    tournament list or a publisher's list. Kept: 58 of two letters, 581 of three.
  - Four letters or more (second cut, 2026-12-09): roman numerals go, that is every word of the letters i, v, x,
    l, c, d and m only ("xxiv", "clxvi"), except eight words the smaller SCOWL list holds (civic, civil, dill,
    livid, mild, mill, mimic, vivid): 44 words. The abbreviations of `abbrev-en.txt` go: 116 words such as "blvd",
    "dept", "approx", "misc", written by hand from the list (the sources write them in lowercase without a mark,
    so no rule finds them); a shortened form that is also a word ("admin", "math", "temp") stays. 160 in all.
  - Then sorted, doubles dropped, words of `deny.txt` dropped.
- Words per length (2 to 13): German 78, 724, 3434, 9534, 20697, 36360, 56927, 83785, 83450, 80626, 71217, 58918;
  English 58, 581, 3346, 6714, 11163, 15843, 17835, 17152, 14372, 10659, 7175, 4426.
- In the app: both lists are embedded in the helper as text (gzip -9: 1,216,928 and 297,355 bytes). The game
  builds a search tree (a trie in flat arrays) from a language's list only when a game in that language starts.
- Rude words: the lists keep the rude words the sources hold (a person may lay them). The tablet seat never lays
  a word that a stem of `rude.txt` catches (`Barred`), unless `rude-allow.txt` holds it: German 1,806 words, English
  746, under 2 % of each list (`wordlists_test.go`).
- Known flaws: the German list holds every inflected form and many long compounds; the English list is American
  ("colour" is not in it) and holds no word longer than its source.
