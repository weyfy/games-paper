# Games for the reMarkable Paper Pro

Fifty-three small games for the reMarkable Paper Pro: chess, sudoku, go, backgammon, card games, patience, dice
games, puzzles, table games for up to six players, and 28 games that two people play on two tablets. One app, one list, made for the colour
e-ink screen. It works offline, except a game on two tablets or with a browser, and saves each game after every
move.

<p>
  <img src="docs/screenshots/list.png" width="49%" alt="The list, tab Board: twelve board games, each card with its picture, the two-tablets sign on most cards">
  <img src="docs/screenshots/chess.png" width="49%" alt="Chess against the tablet, level 3">
</p>

Games is an app for [AppLoad](https://github.com/asivery/rm-appload). It is free software (GPL-2.0-or-later).
It is not made by or affiliated with reMarkable.

The code was written with [Claude Code](https://claude.com/claude-code) and tested on the author's own tablet.

Version: 0.6.0 (the file `VERSION`).

## New in 0.6.0
- **Fifteen new games.** Six patience games: Spider, Free cells, Golf, Pyramid, Yukon and Clock patience. Five
  dice games: Ten thousand, Pig, Hundred, Ship, captain and crew, and Shut the box. Four puzzles: Mines, Peg
  solitaire, Knight's tour and Eight queens ([the games](#the-games)).
- **The five dice games play on two tablets**, as well as against the tablet or with players round one tablet.
  28 games now play on two tablets.
- **Pairs has its own pictures**: eighteen animals drawn for the game, and a card back with a paw.
- **A calmer screen.** Only the area that changes cleans, once, from black; the rest of the screen stays still.
  The patience and dice tables draw again only what changed. [docs/refresh.md](docs/refresh.md) says how.
- Cards and dice now has 25 games on three pages; Puzzles has 11.

<p>
  <img src="docs/screenshots/spider.png" width="32%" alt="Spider with two suits: ten columns, the stock and the finished runs above them">
  <img src="docs/screenshots/tenthousand.png" width="32%" alt="Ten thousand: three dice set aside for 250, the next throw on the table">
  <img src="docs/screenshots/mines.png" width="32%" alt="Mines on a field of 12 by 12: numbers, one flag, the last hint framed">
</p>
<p>
  <img src="docs/screenshots/list-cards-2.png" width="32%" alt="The tab Cards and dice, page 2 of 3: Harbour market, Poker, the six patience games and four of the dice games">
  <img src="docs/screenshots/list-puzzles.png" width="32%" alt="The tab Puzzles: eleven games on one page, the four new puzzles at the end">
  <img src="docs/screenshots/list-together-3.png" width="32%" alt="The tab Together, page 3 of 3: the five dice games with the two-tablets sign">
</p>

## New in 0.5.1
- **No screen scrolls by finger.** E-ink is slow at scrolling, so every list and text that does not fit has
  pages, and a page turn is one tap. A test reads the screens' source and fails on any new scroll area.
- The chess move list pages with Older and Newer. The Moves sheet shows two columns: a game of 35 moves fits
  one page.
- Cards and dice, then fourteen games, fits one page, upright and on its side.
- The colour test fits one page. An info sheet shows one Close.

## New in 0.5.0
- **Eleven new games.** Letters for two, Code breaker, Crazy eights, Sixty-six, Rummy, Go fish, War, Torch and
  deck, Deep halls, Harbour market and Poker ([the games](#the-games)).
- **Two tablets for 23 games.** Every game whose card shows the two-tablets sign plays on two tablets through
  the lobby: invite, Play, and Again for the next round. At a table of two tablets the screen names the other
  person.
- **Poker for up to six seats**: tablets, browsers in the home network, and seats the tablet plays. Play chips
  only.
- **Hidden cards stay hidden.** On two tablets each side sees only its own hand; the other hand shows on the end
  card. A test reads every view of every game with hidden state, for each seat and each watcher.
- **A game that fails does not stop the others.** Its save is kept as `<game>.json.bad`, a notice says so, and
  the game starts new.
- **A picture for each game**, an own drawing: on its card in the list, at the head of the New sheet, in the rule
  book, and on the question from the other tablet ([docs/pictures.md](docs/pictures.md)).
- **Wider boards in landscape** for Backgammon, Mancala and Categories.
- Dots and boxes, level 1, is gentler: a child wins most games.

<p>
  <img src="docs/screenshots/list-together.png" width="32%" alt="The tab Together: the games that play on two tablets, three pages">
  <img src="docs/screenshots/list-cards.png" width="32%" alt="The tab Cards and dice, page 1 of 3, as in 0.6.0: Solitaire to Torch and deck, the two-tablets sign on the games for two tablets">
  <img src="docs/screenshots/poker-open.png" width="32%" alt="Poker against three seats the tablet plays: the own two cards below, chips only">
</p>
<p>
  <img src="docs/screenshots/newsheet.png" width="32%" alt="The New sheet of Four in a row, the game's picture at its head">
  <img src="docs/screenshots/together-invite.png" width="32%" alt="The question from the other tablet: Anna invites you, Four in a row with its picture">
  <img src="docs/screenshots/rulebook-side.png" width="32%" alt="The rule book in landscape: four tiles in a row, each with the game's picture">
</p>

## New in 0.4.1
- Two tablets: the other player's move shows at once. Before, a lively game slowed down until each move showed up to 29 s late.

## New in 0.4.0
- **Sea battle.** Hide your fleet, find theirs. Place ships by drag or at random, then shoot by tap.
  A cross is a hit, a dot a miss, a heavy frame a sunk ship.
- **Two devices.** Play Sea battle against a second tablet, or against a browser on a computer or phone.
  Both join a small game room in your home network ([below](#sea-battle-on-two-devices)).
- Alone, play Sea battle against the tablet at three levels. It needs no network.

<p>
  <img src="docs/screenshots/seabattle-play.png" width="49%" alt="A linked game of Sea battle: crosses for hits, dots for misses, framed sunk ships">
  <img src="docs/screenshots/list-two-players.png" width="49%" alt="The list, tab Two players, with Sea battle">
</p>

## New in 0.3.0
- **Table games.** The tablet lies flat in the middle of the table and is the board. Players sit round it.
  Ludo (2 to 4), Yacht (1 to 6), Snakes and ladders (2 to 6) and Pairs (2 to 4).
- **Backgammon** for two players, with all legal moves ringed.
- **Real dice.** Roll your own dice on the table and tap the numbers. Or let the tablet roll.
- **A set-up sheet** for each table game: players, sides, colours with signs, and tablet players at three levels.
- Each player's band and dice buttons turn to that player's side. The band of the player to move is filled.
- **The list has tabs:** Table, Two players, Puzzles, Words and cards, Tools. No scrolling; a full tab gets pages.
- More in [docs/table-games.md](docs/table-games.md), with the rule sources.

## New in 0.2.2

- **Rules.** Every game has a Rules button in its top bar. The rules fill the screen in pages, with Back and Next.
  There is no scrolling. While the rules are open, the game waits, and the chess clock stops.
- **The rule book.** Rules in the list header shows all games. Tap one to read its rules.
- **Sharper display.** Hints and status lines are black, not grey. Frames that carry meaning are black and thicker.
  The end card no longer covers the top bar. Pen strokes are at least 4 pixels wide.
- Missed keys in Five letters are a black letter, struck through in red. Go's ring on a black stone is easier to see.
- Bridges: the hint lane is now drawn green, as the status line says.

<p>
  <img src="docs/screenshots/rules.png" width="49%" alt="The rules of Solitaire, page 1 of 2, with Back and Next">
  <img src="docs/screenshots/rulebook.png" width="49%" alt="The rule book: a tile with its picture for each game, in pages">
</p>

## New in 0.2.1

- Round corners and letters are drawn smooth. Settings → Letters → Hard edges gives the old drawing.
- The colour band of a game in the list follows the round corner.
- Patience is now listed as Solitaire.

## New in 0.2.0

- **Colour.** Each game uses colour for a meaning: your own digits, the two players, the last move, a finished
  row, a wrong entry, the red suits. A shape, frame or word always says the same, so no mark needs colour.
- **Answers to every touch.** A touched cell or piece gets a black mark at once, then its colour. After a choice,
  the moves or targets show. The last move stays marked.
- **Drag** a chess piece, a patience card or a fifteen tile; tapping one, then the other, still works.
- **Wrong entries** in Sudoku, Nonogram and Bridges are marked. Hint and undo where a game lacked them.
- **An end card** for win, loss and draw: Again, Back to the list, or Look at the board.
- **Settings** in the list: **Colour** on or off. Off gives the black and white of 0.1.0.
  **Show wrong entries** on or off.
- **Colour test**, a page in the list: every colour of the app as a patch, a line and text, on white and on grey.
  Open it on your tablet to see how its screen shows the colours.

The touch answer is drawn in the fast black-and-white mode; then only the changed part is drawn again in colour.
Games never refreshes the whole screen for one move. [docs/colour.md](docs/colour.md) says why, with the sources.

## The games

The games in the order of the list, tab by tab: Board, Cards and dice, Puzzles, Words.

| Game | What you do |
|---|---|
| Chess | Play against the tablet at eight levels, two players on one tablet, or two tablets. |
| Four in a row | Drop discs; four in a line wins. Against the tablet, a friend, or a second tablet. |
| Dots and boxes | Draw lines, close boxes. Against the tablet, a friend, or a second tablet. |
| Go | Go on a small board, for two players on one tablet or on two tablets. |
| Mill | Nine pieces each; three in a line takes a piece. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Draughts | Jump the other side's pieces. German or English rules; against the tablet at four levels, a friend across the table, or a second tablet. |
| Reversi | Enclose discs to turn them your colour. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Mancala | Sow seeds round the board and fill your store. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Five in a row | Five in a line wins on a 15 by 15 board; three in a row on 3 by 3 for children. Against the tablet, a friend, or a second tablet. |
| Backgammon | Race fifteen checkers home and off. Two dice, the tablet at three levels, or a friend across the table. |
| Sea battle | Hide your fleet, find theirs. Against the tablet at three levels, a second tablet or a browser. |
| Code breaker | Hide a code of four pegs, find theirs in ten tries; two counts answer each try. On two tablets, or against the tablet. |
| Solitaire | Klondike patience: sort the cards up from ace to king. |
| Ludo | A race round the board for 2 to 4 players with one real die. Tablet players at three levels. |
| Yacht | Five dice and a score sheet for 1 to 6 players. Tablet players at three levels. |
| Snakes and ladders | Up the ladders, down the snakes, 2 to 6 players. Each game draws a new board. |
| Dominoes | Double-six, the draw game: match the open ends, empty your hand. Against the tablet at three levels or a second tablet. |
| Liar's dice | Five hidden dice each: bid on the whole table, or call a lie. Against the tablet at three levels or a second tablet. |
| Crazy eights | Match suit or rank; an eight names a new suit. Against the tablet at three levels, or a second tablet: each sees only the own hand. |
| Sixty-six | Tricks with 24 cards, trumps and marriages; first to 66, first to 7 game points. Against the tablet at three levels, or a second tablet. |
| Rummy | Lay down sets and runs, add to any meld, go out first; first to 100 points. Against the tablet at three levels, or a second tablet. |
| Go fish | Ask for a rank you hold, fish when the other has none; more books of four win. Against the tablet at three levels, or a second tablet. |
| War | Turn a card each; the higher one takes both, equal cards start a war. Pure luck, against the tablet, two on one tablet or a second tablet. |
| Torch and deck | A dungeon in one deck of playing cards for one player. Fight, slip past, keep the torch alight. |
| Harbour market | Buy quays round a harbour, build, trade and outlast a season clock. 2 to 4 seats, tablet players at three levels, or a second tablet. |
| Poker | Two own cards, five shared cards, bets with play chips; the best five cards win the pot. 2 to 6 seats: tablets, browsers, and seats the tablet plays at three levels. |
| Spider | Two packs in ten columns: build runs from king to ace in one suit. One, two or four suits. |
| Free cells | Every card face up; park cards in the cells and sort the suits home. Four, three or two cells, numbered deals. |
| Golf | Clear seven columns onto one pile, each card one rank up or down. |
| Pyramid | Take out pairs that make 13, a king alone, and clear the pyramid. |
| Yukon | Solitaire without a stock: any face-up card moves with the cards on it. Yukon or Russian patience. |
| Clock patience | Turn each card to its hour on the clock before the fourth king. Pure luck. |
| Ten thousand | Six dice: set aside 1s, 5s and sets, throw the rest or stop and write the turn; after the first to 10000 the others have one last turn. 2 to 4 players, tablet players at three levels, or a second tablet. |
| Pig | One die: throw as long as you dare, a 1 loses the turn's points; first to 100. 2 to 4 players, tablet players at three levels, or a second tablet. |
| Hundred | Pig with two dice: a 1 loses the turn, two 1s lose the whole score. 2 to 4 players, tablet players at three levels, or a second tablet. |
| Ship, captain and crew | Five dice, three throws: load a 6, a 5 and a 4, then the other two dice are the cargo. 2 to 4 players, tablet players at three levels, or a second tablet. |
| Shut the box | Nine tiles, two dice: shut tiles that add up to the throw; the fewest points left wins. Alone, or 2 to 4 players taking turns, tablet players at three levels, or a second tablet. |
| Sudoku | New puzzles at three levels, with notes. |
| Nonogram | Fill cells by the numbers to find a picture. |
| Bridges | Connect the islands: each number tells how many bridges it has. |
| Fifteen | Slide the tiles into order. Three sizes. |
| Pairs | Turn two cards; a pair is yours. 2 to 4 players, tablet players with a memory at three levels. |
| Sudoku race | One sudoku on both sides: the first correct grid wins. Each side sees only the other's count of filled cells. Against the tablet at three speeds or a second tablet. |
| Deep halls | A turn-based dungeon crawl for one player: eight levels, three heroes, own monsters. Tap to walk and strike. |
| Mines | Open the field and flag the mines; the numbers always tell the next safe cell, so no guess is needed. Three sizes. |
| Peg solitaire | Jump pegs off the cross of 33 holes until one is left. Undo, and a hint that knows the way. |
| Knight's tour | Visit every square once with a knight, on boards of 5, 6 or 8 squares a side. |
| Eight queens | Set queens so that none attacks another; attacked squares show a dot. Boards of 6 to 10. |
| Five letters | Find the hidden word in six tries. German or English. |
| Letters | Find a long word letter by letter. German or English. |
| Letters for two | Set a word, find theirs; the roles swap each round. On two tablets, or against the tablet at three levels. |
| Draw and guess | One player draws a word with the pen, the other guesses it. Against the tablet or a second tablet. |
| Categories | One letter, five categories: handwrite a word for each, then mark the answers. Against the tablet or a second tablet. |

Two tools sit in Settings: the **pen test** (draw, and read the pen's delay and the screen's refresh mode) and
the **colour test** (every colour of the app, to check your screen).

Every game has a **Rules** button that explains the game, a **Turn** button that turns the screen by 90 degrees
and a **Redraw** button that clears ghosting.

<p>
  <img src="docs/screenshots/ludo.png" width="32%" alt="Ludo for four players, the dice buttons at the side of the player to move">
  <img src="docs/screenshots/yacht.png" width="32%" alt="Yacht for four players: kept dice ringed, the sheet shows each open row's score">
  <img src="docs/screenshots/snakes.png" width="32%" alt="Snakes and ladders for four players on a board drawn for this game">
</p>
<p>
  <img src="docs/screenshots/pairs.png" width="32%" alt="Pairs for four players, one card turned">
  <img src="docs/screenshots/backgammon.png" width="32%" alt="Backgammon against the tablet, its last move marked at the edge">
  <img src="docs/screenshots/table-setup.png" width="32%" alt="The set-up sheet of Ludo: players, sides, colours with signs, tablet levels">
</p>
<p>
  <img src="docs/screenshots/eights-play.png" width="49%" alt="A linked game of Crazy eights: the own hand below, the other hand as a count, cards that do not fit pale">
  <img src="docs/screenshots/eights-end.png" width="49%" alt="The end of a deal of Crazy eights: the points and the other hand face up">
</p>
<p>
  <img src="docs/screenshots/sixtysix-play.png" width="49%" alt="Sixty-six: the stock, the trump card, the led card, the last trick and the points; the own hand below">
  <img src="docs/screenshots/sixtysix-end.png" width="49%" alt="The end of a deal of Sixty-six: the points, the game points and the other hand face up">
</p>
<p>
  <img src="docs/screenshots/rummy-play.png" width="49%" alt="Rummy: the stock, the top discard and the score; melds on the table, the one a selected card fits framed">
  <img src="docs/screenshots/rummy-end.png" width="49%" alt="The end of a deal of Rummy: who went out, the points and the score to 100">
</p>
<p>
  <img src="docs/screenshots/gofish-play.png" width="49%" alt="Go fish: the stock, what was asked last, both rows of books; the own hand below, the fished card marked">
  <img src="docs/screenshots/gofish-end.png" width="49%" alt="The end of a game of Go fish: the books of each player and the games won">
</p>
<p>
  <img src="docs/screenshots/war-play.png" width="49%" alt="War: both face-down piles with their counts, the cards of the last battle between them, the taker framed">
  <img src="docs/screenshots/war-end.png" width="49%" alt="The end of a game of War: who holds more cards after the battles, and the games won">
</p>
<p>
  <img src="docs/screenshots/drawguess-draw.png" width="32%" alt="Draw and guess: the drawer draws the secret word with the pen">
  <img src="docs/screenshots/drawguess-guess.png" width="32%" alt="Draw and guess: the guesser sees the drawing and spells a guess with the letter keys">
  <img src="docs/screenshots/drawguess-end.png" width="32%" alt="The end card of Draw and guess">
</p>
<p>
  <img src="docs/screenshots/categories-play.png" width="32%" alt="Categories on two tablets: handwritten answers, only the other's line count shows">
  <img src="docs/screenshots/categories-mark.png" width="32%" alt="Categories: both answers side by side, one marked wrong">
  <img src="docs/screenshots/categories-end.png" width="32%" alt="The end card of Categories against the tablet, its typed answers beside the handwriting">
</p>
<p>
  <img src="docs/screenshots/market-play.png" width="32%" alt="Harbour market: the ring of quays, the landed quay as a card in the middle, the seat band below">
  <img src="docs/screenshots/market-trade.png" width="32%" alt="Harbour market: the trade sheet with both sides' plots and coins">
  <img src="docs/screenshots/market-end.png" width="32%" alt="The end card of Harbour market: the seats by worth">
</p>
<p>
  <img src="docs/screenshots/poker-play.png" width="49%" alt="Poker for six seats: the own two cards large, the other hands face down, hearts and diamonds red">
  <img src="docs/screenshots/poker-showdown.png" width="49%" alt="A Poker showdown: the hands face up, the main pot and a side pot">
</p>
<p>
  <img src="docs/screenshots/sudoku.png" width="32%" alt="Sudoku: given digits bold black, own digits blue, wrong ones struck through in red">
  <img src="docs/screenshots/nonogram.png" width="32%" alt="A nonogram, the hinted cell ringed in green">
  <img src="docs/screenshots/bridges.png" width="32%" alt="Bridges: the hint lane green, the chosen island and its targets blue">
</p>
<p>
  <img src="docs/screenshots/fourrow.png" width="32%" alt="Four in a row: red against blue on a wooden board">
  <img src="docs/screenshots/dots.png" width="32%" alt="Dots and boxes, red against blue">
  <img src="docs/screenshots/go.png" width="32%" alt="Go on a small board, the last stone ringed">
</p>
<p>
  <img src="docs/screenshots/words.png" width="32%" alt="Five letters, German, after two guesses">
  <img src="docs/screenshots/letters.png" width="32%" alt="Letters, five misses">
  <img src="docs/screenshots/patience.png" width="32%" alt="Solitaire (Klondike patience) with a hint">
</p>
<p>
  <img src="docs/screenshots/fifteen.png" width="32%" alt="Fifteen: each tile tinted by its home row">
  <img src="docs/screenshots/endcard.png" width="32%" alt="The end card of a lost game of Letters">
  <img src="docs/screenshots/colourtest.png" width="32%" alt="The colour test page">
</p>
<p>
  <img src="docs/screenshots/torchdeck-play.png" width="32%" alt="Torch and deck: the torch as twenty flames, a room of three cards with their roles">
  <img src="docs/screenshots/torchdeck-off.png" width="32%" alt="Torch and deck in black and white: a monster chosen, each way with its cost">
  <img src="docs/screenshots/torchdeck-end.png" width="32%" alt="Torch and deck: the end card with the story of the run">
</p>
<p>
  <img src="docs/screenshots/deephalls-play.png" width="32%" alt="Deep halls: a level with two foes, yellow tiles mark where each stood before">
  <img src="docs/screenshots/deephalls-off.png" width="32%" alt="Deep halls in black and white: dashed rings and a grey health bar">
  <img src="docs/screenshots/deephalls-end.png" width="32%" alt="Deep halls: the end card with the story of the run">
</p>
<p>
  <img src="docs/screenshots/spider.png" width="32%" alt="Spider with two suits: ten columns, the stock and the finished runs above them">
  <img src="docs/screenshots/freecells.png" width="32%" alt="Free cells: four cells, four suit places and eight columns, a hint framed">
  <img src="docs/screenshots/golf.png" width="32%" alt="Golf: seven columns of five cards over the stock and the waste">
</p>
<p>
  <img src="docs/screenshots/pyramid.png" width="32%" alt="Pyramid: seven rows of cards, the stock, the drawn card and the waste below">
  <img src="docs/screenshots/yukon.png" width="32%" alt="Yukon: seven columns, face-down cards under five face-up cards each">
  <img src="docs/screenshots/clock.png" width="32%" alt="Clock patience: twelve hours on a ring, the kings' pile in the middle">
</p>
<p>
  <img src="docs/screenshots/tenthousand.png" width="32%" alt="Ten thousand: three dice set aside for 250, the next throw on the table">
  <img src="docs/screenshots/pig.png" width="32%" alt="Pig: the turn's points, a lane per player to the goal, one die to tap">
  <img src="docs/screenshots/hundred.png" width="32%" alt="Hundred: two dice, the turn's points shown light on the lane">
</p>
<p>
  <img src="docs/screenshots/ship.png" width="32%" alt="Ship, captain and crew: ship, captain and crew aboard, the cargo of five">
  <img src="docs/screenshots/shutbox.png" width="32%" alt="Shut the box: two tiles shut, one chosen for the throw of 7">
</p>
<p>
  <img src="docs/screenshots/mines.png" width="24%" alt="Mines on a field of 12 by 12: numbers, one flag, the last hint framed">
  <img src="docs/screenshots/pegs.png" width="24%" alt="Peg solitaire on the cross: a picked peg and its target ringed, the last hint framed">
  <img src="docs/screenshots/knight.png" width="24%" alt="Knight's tour on 8 by 8: visited squares numbered, the next squares ringed">
  <img src="docs/screenshots/queens.png" width="24%" alt="Eight queens: dots on attacked squares, two queens that attack each other framed">
</p>

The pictures come from AppLoad's PC emulator ([try it without a tablet](#try-it-without-a-tablet)). They show the
upright screen at the tablet's full size, 1620 × 2160, every pixel. Click a picture for its full size.
The emulator shows exact colours; the tablet's colour screen shows them softer.

## Two tablets together

Two people, each with a tablet, find each other once in the game room and then play game after game.
Nobody types a code. The 28 games whose card shows the two-tablets sign play this way;
[docs/play-together.md](docs/play-together.md) has the design.

1. On each tablet: open Games, tap **Together**, then **Connect**. The first time, the tablet asks for its name.
2. Each tablet shows the other's name. Tap a game: its sheet opens on **Two tablets**. Tap **Invite Anna**.
3. Anna's tablet shows the question over any page. **Play** opens the game on both tablets.
4. After a round, **Again** asks once more, and the other person starts.
5. **Leave** ends the connection. Closing the app does the same. Nothing runs in the background after that.

The New sheet of a game starts with **Who plays?**: Against the tablet, Two people, one tablet, or Two tablets.
The list has five tabs: Together, Board, Cards and dice, Puzzles, Words. The pen test and the colour test are in Settings.

`./install.sh --name Anna` names a tablet; `--room-label "the box"` sets the room's name in texts.
The game room takes `-lobby-allow` (the addresses that may use the lobby) and `-lobby-per-address` (default 2).
One address may hold 4 open tables; an ended table does not count against that.

**Safety.** The room speaks plain HTTP on the home network, so a device on the same Wi-Fi that listens in can
read a tablet's messages, its device key among them, and take its place in the lobby. No setting of the room
closes that. Where not every device on the Wi-Fi is trusted, start the room with `-lobby-allow` and the
tablets' own fixed addresses: other devices then play only with a code.

<p>
  <img src="docs/screenshots/together-lobby.png" width="32%" alt="The Together tab: Together as Ben, Anna's chip, and Sea battle">
  <img src="docs/screenshots/together-invite.png" width="32%" alt="The question over the list: Anna invites you, Four in a row with its picture, Not now and Play">
  <img src="docs/screenshots/together-turn-a.png" width="32%" alt="Sea battle on two tablets: the band names Anna and Ben and whose turn it is">
</p>
<p>
  <img src="docs/screenshots/together-who.png" width="32%" alt="The New sheet of Four in a row with its picture: Who plays, Two tablets with Ben, Who starts">
  <img src="docs/screenshots/together-end-b.png" width="32%" alt="The end card: Anna wins, rounds, Again, Another game, Look at the board">
  <img src="docs/screenshots/together-who-mono.png" width="32%" alt="The same sheet with colour off: the check sign marks the choice">
</p>

## Sea battle on two devices

Sea battle can be played alone against the tablet, at three levels. For two players, it needs a game room:
a small program on any Linux machine in your home network, for example a home server.

```
./build.sh room                       # dist/room/gamesroom, for amd64 (ROOM_ARCH=arm64 for arm64)
dist/room/gamesroom -listen :8116     # it writes no file and answers only home network addresses
```

In Settings, change **Game room** to that machine's address, for example `192.0.2.10:8116`.
In Sea battle, **New**, **With a code**, **Show a code** shows a code; the other side chooses **Type a code**.
`./install.sh --room 192.0.2.10:8116` sets the address as well.
A browser in the same network opens `http://192.0.2.10:8116/` and types the code.
[docs/link.md](docs/link.md) explains the protocol, its security and its energy use.

<p>
  <img src="docs/screenshots/seabattle-host.png" width="32%" alt="The host's card: a six-digit code and the room address in large type">
  <img src="docs/screenshots/seabattle-play.png" width="32%" alt="A linked game: crosses for hits, dots for misses, framed sunk ships">
  <img src="docs/screenshots/seabattle-end.png" width="32%" alt="The end card: a tick in a green circle and You win">
</p>
<p>
  <img src="docs/screenshots/seabattle-browser.png" width="66%" alt="The browser page: your fleet and their waters side by side">
  <img src="docs/screenshots/seabattle-browser-phone.png" width="22%" alt="The same page on a phone, one grid above the other">
</p>
<p>
  <img src="docs/screenshots/poker-web-play.png" width="66%" alt="Poker in the browser: the seats, the board, the own two cards and the bet buttons">
  <img src="docs/screenshots/poker-web-phone.png" width="22%" alt="The Poker page on a phone, two seats to a row">
</p>
<p>
  <img src="docs/screenshots/letterstwo.png" width="32%" alt="Letters for two, the finder's view: found letters on green lines, missed keys struck through">
  <img src="docs/screenshots/letterstwo-setter.png" width="32%" alt="The setter's view of the same round: the whole word, letters still hidden in red">
  <img src="docs/screenshots/letterstwo-end.png" width="32%" alt="The end card of a linked match: a tick in a green circle and You win">
</p>
<p>
  <img src="docs/screenshots/codebreaker.png" width="32%" alt="Code breaker against the tablet: rows of four pegs, each with an In place and an Elsewhere count">
  <img src="docs/screenshots/codebreaker-off.png" width="32%" alt="The same game with colour off: each peg shows its sign, In place counts in black">
  <img src="docs/screenshots/codebreaker-linked.png" width="32%" alt="The end card of a linked match: Draw, points 3 to 3">
</p>
<p>
  <img src="docs/screenshots/fourrow-setup.png" width="32%" alt="The New game sheet of Four in a row, Play with another device chosen">
  <img src="docs/screenshots/fourrow-linked.png" width="32%" alt="Four in a row on two tablets: You win, games you 1, they 0">
  <img src="docs/screenshots/fourrow-off.png" width="32%" alt="A linked game of Four in a row with colour off: black and white discs">
</p>
<p>
  <img src="docs/screenshots/reversi-setup.png" width="32%" alt="The New game sheet of Reversi, Play with another device chosen">
  <img src="docs/screenshots/reversi-linked.png" width="32%" alt="Reversi on two tablets: You win, 43 discs to 21">
  <img src="docs/screenshots/reversi-off.png" width="32%" alt="The other tablet of the same game with colour off: They win">
</p>
<p>
  <img src="docs/screenshots/mill-setup.png" width="32%" alt="The New game sheet of Mill: who plays, side, level and jumping">
  <img src="docs/screenshots/mill-linked.png" width="32%" alt="Mill on two tablets: Draw, games you 0, they 0, draws 1">
  <img src="docs/screenshots/mill-off.png" width="32%" alt="The other tablet of the same game with colour off: Draw">
</p>
<p>
  <img src="docs/screenshots/draughts-setup.png" width="32%" alt="The New game sheet of Draughts: the four ways to play, rules, side and level">
  <img src="docs/screenshots/draughts-linked.png" width="32%" alt="Draughts on two tablets: They win, games you 0, they 1">
  <img src="docs/screenshots/draughts-off.png" width="32%" alt="Draughts against the tablet with colour off: You lose">
</p>
<p>
  <img src="docs/screenshots/fiverow-setup.png" width="32%" alt="The New game sheet of Five in a row: the four ways to play, board, side and level">
  <img src="docs/screenshots/fiverow-linked.png" width="32%" alt="Three in a row on two tablets: They win, games you 0, they 1">
  <img src="docs/screenshots/fiverow-off.png" width="32%" alt="Three in a row against the tablet with colour off: You win">
</p>
<p>
  <img src="docs/screenshots/mancala-setup.png" width="32%" alt="The New game sheet of Mancala: the four ways to play, side and level">
  <img src="docs/screenshots/mancala-linked.png" width="32%" alt="Mancala on two tablets: They win, games you 0, they 1">
  <img src="docs/screenshots/mancala-off.png" width="32%" alt="Mancala against the tablet with colour off: You lose, 39 to 9">
</p>
<p>
  <img src="docs/screenshots/dots-setup.png" width="32%" alt="The New game sheet of Dots and boxes: the four ways to play, boxes, side and level">
  <img src="docs/screenshots/dots-linked.png" width="32%" alt="Dots and boxes on two tablets: You win, games you 1, they 0">
  <img src="docs/screenshots/dots-off.png" width="32%" alt="Dots and boxes against the tablet with colour off: You lose, 5 boxes to 11">
</p>
<p>
  <img src="docs/screenshots/goban-setup.png" width="32%" alt="The New game sheet of Go, Play with another device chosen">
  <img src="docs/screenshots/goban-linked.png" width="32%" alt="Go on two tablets: You win, games you 1, they 0">
  <img src="docs/screenshots/goban-off.png" width="32%" alt="Go for two on one tablet with colour off: White wins by 6.5">
</p>
<p>
  <img src="docs/screenshots/chess-setup.png" width="32%" alt="The New game sheet of Chess, Play with another device chosen">
  <img src="docs/screenshots/chess-linked.png" width="32%" alt="Chess on two tablets, black side: You win, games you 1, they 0">
  <img src="docs/screenshots/chess-off.png" width="32%" alt="Chess against the tablet with colour off: You lose">
</p>

Dominoes plays through the same room: the room deals, and each tablet shows only its own tiles.

<p>
  <img src="docs/screenshots/dominoes-setup.png" width="32%" alt="The New sheet of Dominoes: opponent, level and points for the match">
  <img src="docs/screenshots/dominoes-play.png" width="32%" alt="Dominoes: the line bends at the edge, the newest tile yellow, fitting tiles framed in blue">
  <img src="docs/screenshots/dominoes-end.png" width="32%" alt="The end of a linked match of Dominoes: both hands open, the line behind the card">
</p>
<p>
  <img src="docs/screenshots/dominoes-host.png" width="32%" alt="The host's card in Dominoes: a six-digit code, the own tiles below">
  <img src="docs/screenshots/dominoes-off.png" width="32%" alt="Dominoes with colour off: heavy frames and a grey fill carry the marks">
</p>

Liar's dice plays through the same room: the room rolls, and each tablet shows only its own dice until a call lifts both cups.

<p>
  <img src="docs/screenshots/liarsdice-setup.png" width="32%" alt="The New sheet of Liar's dice: opponent and level">
  <img src="docs/screenshots/liarsdice-play.png" width="32%" alt="Liar's dice: the other cup closed, the bid on the table, a raise chosen below">
  <img src="docs/screenshots/liarsdice-end.png" width="32%" alt="The end of a match of Liar's dice: the tablet's cup lifted, the end card">
</p>
<p>
  <img src="docs/screenshots/liarsdice-host.png" width="32%" alt="The host's card in Liar's dice: a six-digit code, the own dice below">
  <img src="docs/screenshots/liarsdice-off.png" width="32%" alt="Liar's dice with colour off: a heavy frame and a grey fill mark the dice of the bid face">
</p>

Sudoku race plays through the same room: the room makes the puzzle, and each tablet shows only its own grid and the other's count.

<p>
  <img src="docs/screenshots/sudokurace-setup.png" width="32%" alt="The New sheet of Sudoku race: opponent, tablet speed and puzzle level">
  <img src="docs/screenshots/sudokurace-play.png" width="32%" alt="Sudoku race: two count bars above the grid, a repeated number marked in its corner">
  <img src="docs/screenshots/sudokurace-end.png" width="32%" alt="The end of a race against the tablet: the end card, a wrong number crossed out">
</p>
<p>
  <img src="docs/screenshots/sudokurace-host.png" width="32%" alt="The host's card in Sudoku race: a six-digit code, the grid below">
  <img src="docs/screenshots/sudokurace-off.png" width="32%" alt="Sudoku race with colour off: black corners mark repeats, notes small in an empty cell">
</p>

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

   The last line says `all 54 games ok` (53 games and the pen test).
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
- **Add a game:** write a folder `games/<id>/` with `<id>.go` (the logic), `Page.qml` (the screen),
  `rules.md` (the rules for the player) and `<id>_test.go`, then add `<id>` as a line in `games.list`. [docs/development.md](docs/development.md#add-a-game)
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
