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
- 18 pictures of our own (`games/pairs/Picture.qml`): each has its own shape, and one of six seat colours.
  The shape alone tells them apart, so colour off stays playable.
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
