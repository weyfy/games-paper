# Mystery cards: the design

Mystery cards (`games/mystery/`, id `mystery`) is an own deduction game with hidden hands for three or four
seats. This page holds its full rules, the reasons behind them and the measured numbers.

## Story and tone

On a small coast ship the lighthouse key is gone. One of the crew hid it, in one part of the ship, inside one
plain thing: a prank or a mix-up, and nobody is hurt. The end line gives the answer as three cards
("The answer: Cook · Galley · Kettle."). The cards are crew roles, ship parts and things on board, with no person's
name.

## Rules

- 19 cards in three kinds: 5 crew (who), 6 ship parts (where), 8 things (in what).
- One card of each kind is drawn at random and lies face down: that is the answer, the three cards to find.
- The other 16 cards are dealt: 4 to each of four seats; with three seats 5 each and one card lies open for all.
- Lanterns: each seat has 2, at three and at four seats.
- The person asks first (on two tablets the first of the two); each new game the next seat in the order
  starts. The turn goes round in a fixed order.
- A turn is a question or a final answer.
- Question: name 2 or 3 different cards (any kinds, also own cards) and one other seat. That seat says aloud
  how many of the named cards it holds (0 to 3). All seats hear the count.
- With a lantern: the asked seat also shows one of the counted cards to the asker alone; the others hear only
  that a card was shown. A lantern is spent only when a card is shown (a count of 0 keeps it).
- Final answer: name one card of each kind. Right: that seat wins at once. Wrong: the answer is told to all,
  and that seat misses its next 2 turns (the brig). A second wrong answer puts the seat out. A seat that is out
  still answers questions, and others may still ask it; the tablet shows its card at once, so the game never
  waits for it. The page of a person who is out says which card was shown and to whom.
- The card a tablet shows: one it showed this asker before, if one of them is named again; else one of the
  named cards it holds, drawn at random, never by its place in the question.
- The tide: after 10 rounds (10 turns of each seat, skipped turns count) the game ends and nobody wins.
- The game also ends with no winner when every seat is out.
- The end page shows the answer and, for each seat, how many card places its sheet knew and how many answer
  cards it had found.

Two rules carry the game: a question asks one chosen seat for a count of a set of cards, and the lantern is a
small budget of private shows per seat.

## The note sheet

- A row per card (grouped by kind) and a column per seat, the own seat first, then the others in turn order.
- A tap on a cell turns it round: empty, holds (a disc), not (a cross), maybe (a "?"), empty.
- "The sheet fills itself": on, the helper fills every cell that follows from what this seat knows: its hand,
  the open card, the counts it heard, the cards shown to it, the wrong answers told to all, and the card
  counts of each hand. Filled cells show a lighter mark (a grey ring, a thin grey cross) and do not take a tap.
  It never fills a cell from anything this seat did not see: the helper deduces it from the seat's own
  knowledge, the same function the tablet seats think with (`know.go`).
- The switch is on at Gentle and Fair, off at Strong; the New sheet
  offers "The sheet": "As the level says", "Fills itself" or "By hand". The page has the switch "Fill: on" / "Fill: off"
  beside the question buttons; turned off, the filled cells stay as marks the seat can change.
- A row's name box is a card button: a tap picks it for a question; a frame marks the cards I may show.
- Above the sheet stands the last round in words, one line per seat: every turn since the seat's own, so the
  answer to its own question stays in view and a person marking by hand misses no turn. A card shown is named
  only in the lines of the two seats that saw it ("You saw the barrel.", "You showed the deckhand."); the others
  read "One card shown."

## The tablet seats

They know only their own seat: their hand, the open card, the public counts and wrong answers, and the cards
shown to them (`knowFor`, tested in `secret_test.go`).

- Gentle: forgets a quarter of the cards shown to it and an eighth of the other turns, asks about random open
  cards, guesses from a short list.
- Fair: draws every plain conclusion (the same deduction as the sheet) and asks about cards still open;
  answers when one answer is left, or takes a chance in its last turn.
- Strong: counts the possible deals that fit everything it knows (an exact solver, `solve.go`) and asks the
  question that tells it most about the answer (the shared information of reply and answer). It answers when
  the answer is certain, at its last chance, or when one answer has half the chance near the tide.

## Reasons

- 19 cards: 16 dealt cards share out evenly to four seats; with three seats one card open keeps the hands even.
- A count instead of a show: every seat learns from every question, so a quiet seat still follows the game.
- Lanterns: a show is worth a lot; two per seat make it a choice. The same two for every seat keep the rule
  short; the balance runs below show that no place in the order needs an extra one.
- Own cards may be named: a question can hide what the asker looks for, and the count stays honest.
- The brig, not out at once: one wrong answer costs time, so a seat with a good guess near the tide may try.
- The tide at 10 rounds: a game of 3 or 4 seats ends in time (10 to 20 minutes); in the runs under 5% end by it.

## Measured

Balance runs (`sim_test.go`, `GAMES_BALANCE=1`), 1,000 games each, all seats the same level and two lanterns
each, the first seat turning round from game to game as in play; wins by position in the order of the round
(first asker first). The normal test run plays 600 games at Fair with four seats and holds each position at 15
to 35%.

| Seats | Level | Wins by position | Ended by the tide | Turns per game |
|---|---|---|---|---|
| 4 | Gentle | 240 247 241 239 (24.0 24.7 24.1 23.9%) | 33 (3.3%) | 30.4 |
| 4 | Fair | 250 248 247 251 (25.0 24.8 24.7 25.1%) | 4 (0.4%) | 25.2 |
| 4 | Strong | 245 265 237 253 (24.5 26.5 23.7 25.3%) | 0 | 17.9 |
| 3 | Gentle | 332 324 332 (33.2 32.4 33.2%) | 12 (1.2%) | 19.0 |
| 3 | Fair | 323 324 346 (32.3 32.4 34.6%) | 7 (0.7%) | 16.9 |
| 3 | Strong | 310 334 356 (31.0 33.4 35.6%) | 0 | 12.0 |

Level against level (`TestHardBeatsEasy`), 4 seats, two seats of each level in alternate places, the first
seat turning round, 200 games:

| Levels | Wins |
|---|---|
| Strong against Gentle | 163 : 37 |
| Strong against Fair | 143 : 57 |
| Fair against Gentle | 132 : 66 (2 by the tide) |

Each position of four lies in 15 to 35% at every level; the tide ends under 5%. No game ended with every
seat out.

Game length: 4.5 to 7.6 rounds at four seats, 4 to 6.3 rounds at three. A person's turn is four or five taps
(two or three cards, a seat, Ask) and some sheet taps; at about 30 s a person turn and 2.5 s a tablet turn,
a game with one person and three tablet seats lasts about 10 to 15 minutes, two people on two tablets 12 to 20.

Think times on the PC (`think_test.go`): Gentle median 5 µs, slowest 80 µs; Fair 4 µs, slowest 58 µs; Strong
3.5 ms median, 95% under 14.7 ms, slowest 15.7 ms. The emulator is AppLoad's PC emulator (amd64), so it gives
the same times; the tablet's arm64 core was not measured. Even 100 times slower, the slowest turn at Strong
stays under 2 s, and the search at Strong stops after a fixed number of steps (`solve.go`).

## Play modes

- Alone: one person and two or three tablet seats (New: three or four seats, a level, the sheet switch).
- Two tablets: through the game room, "Two tablets" or "With a code"; the room holds the game and each tablet
  gets only its own seat's view. The other places are tablet seats at Gentle.
