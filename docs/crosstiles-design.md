# Crossword tiles: the design

Crossword tiles (`games/crosstiles/`) is a word game of this app: two players lay letter tiles on a board so that
the rows and columns read words, as in a crossword. Its rules, numbers and tables are its own; this file gives the
rules in full, the reason for each choice and the measured numbers. The rule text the player reads is
`games/crosstiles/rules.md`.

## The rules

- **Players.** Two: a person against the tablet (three levels), two people at one tablet (a cover page hides
  the rack between turns: "Hand the tablet to Anna", then a tap shows the rack), or two people on two tablets
  through the room. German or English, a whole or a short game, picked at the start.
- **Board.** 13 by 13 squares. The middle square (row 7, column 7) is plain and carries a diamond; the first
  word must cover it. 36 squares carry a bonus, of three kinds, placed by a seeded draw (see "The pattern"):
  - **L2** (20 squares): the letter laid on it counts twice.
  - **W2** (8 squares): every word through a tile laid on it counts twice.
  - **P5** (8 squares): every word through a tile laid on it gets 5 points more (added before a W2 doubles).
  - A bonus counts only in the turn its square is covered.
- **Tiles.** A whole game: 81 letter tiles and 3 blanks (84). A short game: half of each letter's count (at
  least one of each), 39 letter tiles in German and 38 in English, and 2 blanks. A blank stands for the letter
  its player picks when laying it and is worth 0. Each player draws 8 tiles; the rack is refilled to 8 after
  each turn while the bag holds tiles.
- **A turn** is one of three:
  - **Lay**: one or more tiles in one row or one column with no gap (tiles already on the board may fill the
    line between them). They must touch a tile on the board (the first word: cover the middle, at least two
    tiles). Every line of two or more letters that holds a new tile must be in the game's word list.
  - **Swap**: put back any number of tiles and draw as many; only while the bag holds 8 or more.
  - **Pass**.
- **Score of a lay.** Each new word counts its letter values (a blank 0), with the bonuses of the squares
  covered this turn. Then:
  - **Many tiles** (own rule): a lay of 5 tiles gets 3 more, 6 tiles 8, 7 tiles 15, all 8 tiles 30.
  - **More words** (own rule): each word of the lay beyond the first gets 2 more.
- **Check.** Before a lay counts, the page shows the words and points ("Check: INS 8, HI 8, PAN 6, OPS 8, more
  words +6 = 36."); the player then taps Lay. A word the list does not hold is refused with a line that says so
  ("VOERRUN" is not in the word list. The move does not count; try again.); the refusal costs nothing and the
  player keeps the turn.
- **The end.**
  - When the bag runs empty, each player has 2 more turns (the page shows the turns left).
  - The game ends sooner when a player lays the last tile of the rack with the bag empty.
  - 4 turns in a row without a tile laid (passes and swaps of both players) end it too.
  - Each tile left on a rack costs its owner its points. The player who emptied the rack gains nothing from
    the other rack. The higher score wins; equal scores are a draw.

## Tile tables: computed from the word list

The letter counts and values are not set by hand. `games/crosstiles/tablerule.go` computes them from the game's
own word list (`games/wordlists/tiles-de.txt`, `tiles-en.txt`); `tools/crosstiles-tables.sh` writes the result
to `games/crosstiles/tables.go`, and `tables_test.go` fails while the two differ.

- f(l): how often letter l occurs in all words of the list, each word once.
- Counts: every letter once, and the other 81 minus the alphabet's size shared out in proportion to f, by the
  largest remainder (on equal remainders the earlier letter first).
- Values: 1 + 1.5 × log2(f of the most common letter / f(l)), rounded half up, kept within 1 to 10. A letter half
  as common is worth 1.5 points more.

| German | a | b | c | d | e | f | g | h | i | j | k | l | m | n | o | p | q | r | s | t | u | v | w | x | y | z | ä | ö | ü |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| tiles | 4 | 2 | 2 | 3 | 10 | 2 | 3 | 3 | 4 | 1 | 2 | 3 | 3 | 5 | 2 | 2 | 1 | 5 | 5 | 5 | 3 | 1 | 2 | 1 | 1 | 2 | 2 | 1 | 1 |
| points | 3 | 5 | 5 | 5 | 1 | 6 | 5 | 4 | 3 | 10 | 5 | 4 | 5 | 3 | 5 | 6 | 10 | 3 | 3 | 3 | 5 | 8 | 7 | 10 | 10 | 7 | 7 | 9 | 8 |

| English | a | b | c | d | e | f | g | h | i | j | k | l | m | n | o | p | q | r | s | t | u | v | w | x | y | z |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| tiles | 5 | 2 | 3 | 3 | 7 | 2 | 3 | 2 | 6 | 1 | 1 | 4 | 3 | 5 | 4 | 3 | 1 | 5 | 6 | 5 | 3 | 2 | 1 | 1 | 2 | 1 |
| points | 2 | 5 | 3 | 3 | 1 | 6 | 4 | 4 | 2 | 10 | 6 | 3 | 4 | 2 | 2 | 4 | 10 | 2 | 2 | 2 | 4 | 6 | 7 | 9 | 5 | 8 |

German has Ä, Ö and Ü as tiles of their own and no ß tile: ß is written ss, as German writes it in capitals.

## The reasons

- **13 by 13**: a board the tablet shows whole at a finger's size on e-ink, with room for the score, the
  last move and the rack. Upright a square is 118 px (13.1 mm at 229 dpi), on its side 109 px (12.1 mm); with
  the two-tablet name row 116 px (12.9 mm) and 99 px (11.0 mm). A rack tile is 112 px upright, 124 px on its side.
- **The pattern** is drawn, not drawn by hand: `makePattern(seed)` in `pattern.go`. Its rules: 36 bonus squares
  (20 L2, 8 W2, 8 P5); a quarter turn about the middle maps the pattern onto itself and no mirror does (a
  pinwheel); no bonus on the middle, on the two long diagonals or where the middle row or column meets the edge;
  no two bonus squares share an edge. The generator takes the 35 groups of four squares that a quarter turn
  moves into each other and that hold no barred square; with math/rand/v2's PCG (seed, 0) it shuffles them and
  places W2, W2, P5, P5 and five times L2, each on the next group that touches no square placed before; up to 200
  shuffles per seed, and the first that places all and keeps the rules is the pattern. The game uses seed 3
  (`patternSeed` and `patternTable` in `tables.go`; `pattern_test.go` and `tables_test.go` hold that the draw
  gives that table and that it keeps the rules). The draws of seeds 1 and 2 were set aside by the
  desk's own check. A pinwheel gives each direction of
  play the same chances; no square counts a letter or a word three times, and the middle is plain, so a first
  word gets no bonus: the first player's head start stays small (measured below).
- **P5, a flat bonus** (own kind of square): five points more for each word through it, whatever its letters.
  It pays a short word or a word of cheap letters as well as a long one, so a player with a rack of common letters
  still has a target. In the corners it pulls play to the edge, where the W2 squares alone pull little.
- **8 tiles on the rack**: more letters give more ways to cross on a small board and make the many-tile bonus
  reachable. The bonus grows with the tiles laid (3, 8, 15, 30), so a player weighs a long lay now against keeping
  good tiles: a bonus for the whole rack only would be rare and all-or-nothing.
- **More words +2**: rewards laying along a word so that short crossing words form, a habit that the many-tile
  bonus alone does not teach.
- **84 tiles**: half the board's 169 squares, for a game of about 20 turns per player (measured below).
- **The 2 last turns** once the bag is empty: both players see them coming on the page and can plan the end;
  no player is caught by a sudden end with a full rack.
- **Swap only while the bag holds 8**: a swap must be able to draw a whole new rack.
- **The list decides, not the players**: on a tablet, doubting the other's word means stopping and arguing; the list
  decides at once, a refused word costs nothing, and the rules page says the list has gaps.
- **The look**: white tiles with a heavy ink frame, the points as white digits in a small ink tab at the upper
  left, the letter a little down and right of the middle; a blank shows a slanted letter and no tab. With Colour
  on, W2 is lilac, P5 mint and L2 white with thin grey stripes; each square keeps its sign and the middle its
  diamond, so with Colour off (every square white, as before) the signs carry it. A tile put this turn keeps the
  select frame and fill, the last move the yellow fill and a dot, now in the lower right. The page test checks
  that no square or tile is filled sky, rose, red or wood and that every tab lies in its tile's upper left
  quarter; `look_test.go` checks the picture the same way.

## Measured numbers

Runs of the tablet seat against itself (`sim_test.go`, `CROSSTILES_SIM=200`), on this machine (amd64), with the
pattern of seed 3 and the levels below. Values of 2026-12-09. The arm64 numbers are those of the first build in
the arm64 emulator (qemu user mode), before the search kept only its best moves; they were not measured again.

### The own rules matter

200 games hard against hard per language, then the same games again with a player that does not count the bonus
when it chooses (`TestRuleEffect`):

| | German | English |
|---|---|---|
| many-tile bonus earned in | 1696 of 3842 moves | 1645 of 3848 moves |
| it changes the chosen move in | 562 turns (14.6%) | 662 turns (17.2%) |
| it changes the winner in | 15 games (7.5%) | 29 games (14.5%) |
| more-words bonus earned in | 2126 moves | 1915 moves |
| it changes the chosen move in | 305 turns (7.9%) | 399 turns (10.4%) |
| it changes the winner in | 6 games (3.0%) | 7 games (3.5%) |

### Levels and balance (200 games per pair, whole game)

| Pair | German | English |
|---|---|---|
| hard (3) against easy (1) | 200-0 | 200-0 |
| hard against middle (2) | 200-0 | 199-1 |
| middle against easy | 186-14 | 190-10 |
| first player wins, easy against easy (1,000 games) | 52.5 of 100 | 50.6 of 100 |
| first player wins, middle against middle (1,000 games) | 49.2 of 100 | 50.1 of 100 |
| first player wins, hard against hard (1,000 games) | 43.6 of 100 | 46.1 of 100 |

The first player's share counts decided games; `TestSimGames` holds it between 42 and 58 of 100. Short game,
200 games per pair: hard beats easy 200-0 (German) and 199-1 (English); hard beats middle 198-2 and 182-18;
middle beats easy 165-35 and 179-21.

- **Easy (Gentle, level 1)** lays only everyday words: the answers of the app's drawing and guessing games
  (`wordlists/de.txt`, `en.txt`, German ß as ss) and the hand lists of short words (`short-de.txt`, 199 words;
  `short-en.txt` without 82 rare words, `rareShort` in `ai.go`), as far as the game's list holds them. It keeps
  its best 24 moves and plays one of the better half, never the best; it does not weigh the tiles it keeps. Cap
  40,000 search steps.
- **Middle (Fair, level 2)** lays the same everyday words and also each answer with a common ending the game's
  list holds (German e, en, n, er, ern, es, s, st, t, te, ten, in, nen; English s, es, d, ed, r, er, ers, st,
  est, ing, y, ly). It picks at random among its best 6 moves by points and does not weigh the tiles it keeps.
  Cap 60,000 steps.
- **Hard (Strong, level 3)** knows the whole list, weighs the tiles it keeps and plays its best move. Cap
  1,500,000 steps.
- **The step between.** A player for the measure only ("child", `sim_test.go`): it knows Middle's words, finds
  every move, and lays its best one half of the time and a random one the other half. `TestLevels` holds the
  bounds: the child wins 20 to 60 of 100 games against Middle, Middle at least 75 of 100 against Easy, Hard at
  least 70 of 100 against Middle, and the stronger side has the higher mean score; a draw counts half. 1,000
  games per line (`CROSSTILES_LEVELS=1000`; 100 games in every test run):

| Line, wins of 100 | German whole | German short | English whole | English short |
|---|---|---|---|---|
| child against Middle | 50.3 | 44.7 | 32.7 | 34.2 |
| Middle against Easy | 93.7 | 81.4 | 93.5 | 88.3 |
| Hard against Middle | 100.0 | 98.8 | 98.7 | 91.4 |

Mean scores, whole German game: child 292 and Middle 295; Middle 326 and Easy 204; Hard 565 and Middle 226.

- **Words a grown reader may not know**, judged by the builder in 200 different words drawn by how often they
  were laid (100 games of each level against itself, `CROSSTILES_LAID=100`): Easy German 1 of 200, English 3
  (fro, sup, tat); Middle German 13 (rare forms such as "blaust", "sendens", "zugern"), English 4 (buss, fard,
  fie, mopy); Hard (no goal) German about 65 and English about 45 of 200.
- The seat never lays a word of `wordlists/rude.txt`, and knows only its own rack, the board and the count of
  tiles in the bag.

### Game length

| | turns of both players | tiles per lay | mean score per player |
|---|---|---|---|
| whole, hard against hard (de / en) | 19.3 / 19.1 | 4.2 / 4.2 | 466 / 345 |
| whole, middle against middle | 30.4 / 26.1 | 2.6 / 3.0 | 292 / 275 |
| whole, easy against easy | 35.4 / 32.6 | 2.2 / 2.4 | 217 / 219 |
| short, hard against hard | 9.2 / 8.8 | 4.2 / 4.3 | 206 / 153 |

A whole game takes 19 to 35 turns of both players together, a short one 9 to 14. At 35 seconds per turn of a
person (an assumption, not measured with people) two people play a whole game in 11 to 21 minutes and a short
one in 5 to 8; against the tablet, whose turns take a moment, the person's own turns take about half of that.

### Speed and memory

| Level | slowest move in the games above, amd64 | slowest / mean move with two blanks, amd64 | slowest / mean move, arm64 (first build) |
|---|---|---|---|
| easy | 6 ms | 3 ms / 1 ms | 275 ms / 33 ms |
| middle | 25 ms | 4 ms / 2 ms | 630 ms / 167 ms |
| hard | 76 ms | 60 ms / 15 ms | 1.544 s / 334 ms |

The search counts steps, not time (`think_test.go`, 24 positions per level): the cap stopped 1 (easy), 0 and 0
as dealt, and with two blanks in the rack 19 (easy), 14 (middle) and 1 (hard). One strong move with two blanks
allocates at most 1.46 MB (German) and 1.13 MB (English) (`TestSearchMemory`).

- Word lists: German 505,750 words, English 109,323 (2 to 13 letters). Built into a search tree (a trie in flat
  arrays) when a game in that language starts: German in 61 ms on amd64 (285 ms on arm64 in the first build),
  English in 17 ms (64 ms).
- The German count, step by step (recounted on 2026-12-09 from the source, `tools/filter-words.sh`): 685,829
  lines in `german-wordlist`; 170,191 of more than 13 letters and 475 with other signs go, 515,163 stay; lowered,
  9,316 are doubles, and ß written ss makes 89 more (9,405 doubles), 505,758 stay; 8 words of `deny.txt` go:
  505,750.
- Memory added by the trees (`TestLazyLoad`): German and a hard move +31.8 MB, English +9.3 MB, both +41.0 MB on
  amd64; +27.8, +11.8 and +39.6 MB on arm64 in the first build.
- The app's zip, written as the release tool writes it: 7,177,037 bytes before this game, 8,794,449 with it
  (+1,617,412).

## Proof in the repository

- `rules_test.go`: the rule table, 75 cases (first word, crossing words, each kind of square, a blank, the own
  rules, swap, pass, a refused word, the end and its count).
- `gen_test.go`: the search equals a slow search that tries every placement on 500 random positions (10,564
  moves); the score of each move equals a second, simple count (307,956 moves).
- `tables_test.go`: the tables equal the rule's output. `tools/filter-words.sh --check` says "same bytes" for
  all ten word lists.
- `hostile_test.go`: hostile actions and damaged saves are refused. The helper's fuzz of random actions and saves
  (`GAMES_FUZZ=crosstiles`, `-fuzz FuzzGame -fuzztime 10m ./helper/`): 3,346,421 runs, no failure.
  `helper/secrecy_test.go`: no view of a seat holds the other rack or the bag's order.
- `pattern_test.go`: the draw of seed 3 gives the pattern of `tables.go`, and the pattern keeps its rules.
- `search_test.go`: the search keeps only its best moves, lays no barred word and stops at its cap.
- `sim_test.go`, `think_test.go`: the balance, the levels (`TestLevels`), the own rules and the times above.
- `begin_test.go`: who lays first, why a game ended, and the rules page says what the code does.
- `look_test.go`, `words_test.go`: the pictures keep the game's own colours; no text of the game uses a word
  of another game; the German count above adds up.
- `testdata/tst_page.qml`: the page upright and on its side, cell sizes, signs with Colour off, the end card's
  reason, and the look of squares and tiles with Colour on and off.
