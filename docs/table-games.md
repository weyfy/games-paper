# Table games

The tablet lies flat in the middle of the table and is the board. Two to six players sit round it.
The dice are real: a player rolls on the table and taps the number the die shows.

## The table kit

- `kit/table` (Go): seats, colours, the dice setting, the tablet's pause and its roll.
- `shell/TableSetup.qml`: the set-up sheet. Each seat has a colour with a sign, a side and a player: a person
  or the tablet at a level.
- `shell/TableArea.qml`: a square board in the middle and a strip at each side with players. Backgammon
  draws a wider board in the same room.
- `shell/SeatBand.qml`: each player's band, turned to that player. The band of the player to move is the turn
  sign: filled, with a heavy frame and a diamond.
- `shell/DicePad.qml`: the dice entry, turned to the player who rolls. One die: six big buttons, one tap.
  Two or five dice: tap each number, then Enter.
- "Dice: real (tap the number)" is the default in every game. "The tablet rolls" is the other choice.

A tablet seat thinks only on its turn. Before each visible step it waits 2.5 s, so the last step and its line
can be read. Leaving the game stops the thought at once.

## Energy

- Nothing of a game runs while the app is closed. AppLoad ends the helper with the app.
- No game has a repeating timer or polling. The tablet's pause is one wait per step.
- The Yacht and Backgammon search stops after 3 s at most.
- The helper saves after a change. Leaving a game writes nothing when the save has not changed.
- Measured in the PC emulator, with Ludo open and waiting for a person: the helper used 0 CPU ticks
  in 60 s (one tick is 10 ms). Read from `/proc/<pid>/stat`, fields utime and stime, 60 s apart.

## Rule sources

The games follow traditional rules in the public domain. Board drawings and names are our own.

### Ludo

- Source: the traditional cross-and-circle race game, as described in Wikipedia, "Ludo"
  (https://en.wikipedia.org/wiki/Ludo).
- Built: a ring of 40 fields, four pieces each, a six to come out and to roll again, capture by landing.
- Options: compulsory capture; no jumping over own pieces in the home row.
- The tablet weighs a capture, leaving the yard, reaching home and the danger behind a piece.

### Yacht

- Source: the traditional twelve-row dice game, as described in Wikipedia, "Yacht (dice game)"
  (https://en.wikipedia.org/wiki/Yacht_(dice_game)).
- Rows: Ones to Sixes, Full house (sum), Four of a kind (sum of the four), Little straight 1-5 (30),
  Big straight 2-6 (30), Choice (sum), Yacht (50).
- Option, on by default: 35 extra points for 63 or more in Ones to Sixes. This is a later custom.
- The tablet: level 1 keeps the number it has most of and writes the row with most points, at times a
  careless row. Level 2 keeps the same way and writes the row of best worth (points against the row's
  usual value, and the bonus). Level 3 computes the exact expectation over every keep and every roll left
  in the turn (252 sets of five dice).
- Measured alone over 400 games with the bonus: level 1 about 104, level 2 about 135, level 3 about 165
  points on average. `TestLevels` checks the order and that level 3 beats level 1 in at least 7 of 10 games.

### Snakes and ladders

- Source: the traditional race game on 100 squares, as described in Wikipedia, "Snakes and ladders"
  (https://en.wikipedia.org/wiki/Snakes_and_ladders).
- Built: one die, no extra roll for a six, several pieces may share a square.
- Each new game draws its own board: eight ladders and eight snakes of 8 to 35 squares. None cross or come
  near each other on the drawing. "Again" keeps the board; "New" draws a new one.
- Option, how to reach square 100: exact roll (default; a roll past 100 stays), bounce back, or any roll.
- The tablet player has no choice to make. With real dice a person rolls for it; with the tablet's dice it
  rolls for itself after the pause. There are no levels, so no level can beat another.

### Pairs

- Source: the traditional memory card game, as described in Wikipedia, "Concentration (card game)"
  (https://en.wikipedia.org/wiki/Concentration_(card_game)). Our cards carry pictures, not playing cards.
- Built: two cards a turn; a pair is taken and the player turns again; a miss passes the turn. Most pairs
  wins; equal counts share the win.
- 18 animal pictures of our own (`games/pairs/art/animals/`, docs/pictures.md): each animal has its own
  outline, so colour off stays playable. The back shows a paw on the card back's colour.
- Sizes: 16 cards (4 by 4) for a small table, 24 (6 by 4), 36 (6 by 6) for a large one.
- The tablet remembers each card it sees: level 1 keeps half and forgets 30 % at each turn, level 2 keeps
  80 % and forgets 8 %, level 3 keeps all. It takes a pair it knows, else it turns an unknown card.
- Measured, 200 games of 24 cards each, two tablets: level 3 beat level 1 in 197 (lost 1), level 3 beat
  level 2 in 177 (lost 11), level 2 beat level 1 in 197 (lost 2). `TestLevels` checks the order.

### Backgammon

- Source: the traditional rules, as described in Wikipedia, "Backgammon"
  (https://en.wikipedia.org/wiki/Backgammon), sections on rules and on gammons and backgammons.
- Built: fifteen checkers each, two dice, doubles play four times, the bar, entering, bearing off.
  Play as many dice as possible; if only one of two can be played, the higher one where possible.
- Variant: no doubling cube. The player chosen in the set-up begins, or chance picks one; that player rolls
  both dice for the first turn. A win counts as a single game, a gammon or a backgammon.
- The board is wider than tall, as a real one: its long side runs along the two players' sides.
- The rules live in `games/backgammon/rules.go`. `TestStepsAgainstReference` checks the legal steps of
  3000 random positions against a plain brute-force search over every order of the dice.
- The tablet tries every legal play of its dice and scores the position after it, with no look-ahead.
  Level 1 counts the race (pips), hits and its own blots, and plays at random one turn in four.
  Level 2 adds made points, most in the home board. Level 3 weighs each blot by the share of the 36 rolls
  that hit it, values a row of points and an anchor, and bears off without waste.
- Measured, 300 games each, two tablets with random dice and changing first player: level 2 beat level 1
  in 236, level 3 beat level 2 in 180, level 3 beat level 1 in 259. `TestLevels` checks the order.
- Strength against people is not measured. Level 3 is a one-step scorer: a fair beginner's opponent,
  far below programs that search ahead or learned from many games.

### The five push-your-luck dice games

Ten thousand, Pig, Hundred, Ship, captain and crew and Shut the box share `games/dicecore` (seats, real or
tablet dice, undo, the save) and `shell/dice/` (the bands, the board, the dice, the buttons). Each plays alone
where the game allows it, against the tablet at three levels, with two to four people on one tablet, and on
two tablets through the room: two people, nothing hidden. On two tablets the tablet rolls unless the players
choose real dice; then each player types the own throw, the room checks only that each die is 1 to 6, and both
screens say that real dice are in use. With real dice a person also rolls for a tablet seat. Level 3 is exact for a stated aim, by backward induction; the tests check it
against a brute force on small cases. The win rates are tablet games with tablet dice, first seat alternating,
the same seeds on every run;
"a child" keeps dice at random and stops when it likes.

#### Ten thousand

- Source: the traditional six-dice game, as in old German game booklets and the English Wikipedia
  (https://en.wikipedia.org/wiki/Dice_10000). This game uses the name Ten thousand only.
- Built: 1 = 100, 5 = 50, three 1s = 1000, three of 2 to 6 = 200 to 600, four alike 1000, five 2000, six 3000,
  three pairs 1500 (four alike and a pair count as three pairs), 1 to 6 = 2500. Only dice of one throw count
  together. All six scored: throw all six again. No opening minimum. The first to the goal (10000, or 5000)
  gives everyone else one last turn; the highest score wins.
- `TestScoringTable` checks every combination of the table from known dice, mixed sets and sets with a die
  that does not score; `TestNothingChance` checks that six dice score nothing in 1080 of 46656 throws.
- Level 3: the exact stop rule for the most points per turn (a whole turn is worth 608 points on average); in
  the last round, the exact rule for the chance to pass the leader. Level 2 keeps by a rule of thumb and stops
  by a table; level 1 keeps every scoring die and stops at 250.
- Measured, 200 games each: a child beat level 1 in 41 %, level 3 beat level 1 in 67 %, level 2 in 64 %.

#### Pig and Hundred

- Source: the English Wikipedia, "Pig (dice game)" (https://en.wikipedia.org/wiki/Pig_(dice_game)).
- Pig: one die; a 1 loses the turn's points; the first to the goal (100, or 50) wins at once.
- Hundred is the variant "Two-Dice Pig" of that article: a single 1 loses the turn's points, two 1s lose the
  whole score, doubles are not special. A game of the same name in old German game booklets multiplies
  doubles and has no choice to hold; this game keeps the choice.
- Level 3: the exact rule for the most points per turn (with one die the known "hold at 20"); it holds once the
  turn reaches the goal. Levels 1 and 2 hold at fixed points: Pig 8 and 12, Hundred 6 and 10.
- Measured, 600 games each, Pig: a child beat level 1 in 71 %, level 3 beat level 1 in 77 %, level 2 in 61 %.
  Hundred: 68 %, 70 %, 53 %.
- Level 3 maximises points per turn, not the chance to win the game; near the end a rule that weighs the
  scores would win a little more often.

#### Ship, captain and crew

- Source: the traditional tavern game, as in the English Wikipedia
  (https://en.wikipedia.org/wiki/Ship,_captain,_and_crew).
- Built: five dice, three throws; a 6, then a 5, then a 4, set aside as they come, several in one throw; the
  other two dice are the cargo; with a throw left the cargo may be thrown again. No crew after three throws:
  cargo 0. The highest cargo wins the round, a tie at the top wins nothing; 3, 5 or 9 rounds.
- Level 3: the first seat of a round aims at the most cargo (4.08 a turn on average); a later seat aims at the
  chance to beat the best cargo so far. Level 2 throws the cargo again below 6; level 1 keeps the first cargo.
- Measured, 1200 games each: a child beat level 1 in 57 %, level 3 beat level 1 in 58 %, level 2 in 52 %.
  Luck rules this game: the levels differ little. Over 12000 games level 3 beat level 2 in 53.1 % (one
  standard error 0.5 %), level 1 in 58.8 %.

#### Shut the box

- Source: the traditional pub game, as in the English Wikipedia (https://en.wikipedia.org/wiki/Shut_the_box).
- Built: tiles 1 to 9, two dice; shut any open tiles that add up to the throw; one die allowed once 7, 8 and 9
  are shut; the score is the sum of the open tiles. Alone, or two to four players with one turn each; the
  lowest score wins, a shut box wins at once.
- Level 3: alone or first, the lowest score on average (11.0 with all nine open); later seats, the chance to
  beat the lowest score so far. Level 2 shuts the fewest tiles; level 1 the most tiles, the lowest first.
- Measured, 1000 games each: a child beat level 1 in 64 %, level 3 beat level 1 in 86 %, level 2 in 56 %.

The slowest tablet answer measured on the PC: Ten thousand 5.6 ms (the first plan), Shut the box 0.24 ms, Hundred
0.12 ms, Ship 0.03 ms, Pig 0.02 ms. Not measured on the tablet's arm64 core: even 100 times slower, the slowest
answer takes 0.6 s, under the 3 s limit. Each plan is built once and kept while the game is open.
