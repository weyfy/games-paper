# reGames: games for the reMarkable Paper Pro

Seventy-seven small games for the reMarkable Paper Pro: chess, sudoku, go, backgammon, card games, patience, dice
games, puzzles, table games for up to six players, and 47 games that two people play on two tablets. One app, one list, made for the colour
e-ink screen. It works offline, except a game on two tablets or with a browser, and saves each game after every
move.

<p>
  <img src="docs/screenshots/list.png" width="49%" alt="The list, tab Board: twelve board games, each card with its picture, the two-tablets sign on most cards">
  <img src="docs/screenshots/chess.png" width="49%" alt="Chess against the tablet, level 3">
</p>

reGames is an app for [AppLoad](https://github.com/asivery/rm-appload); on the tablet its tile is called
"Games". It is free software (GPL-2.0-or-later). It is not made by or affiliated with reMarkable.

**Made by AI.** Claude, the AI model of Anthropic, wrote this app as a coding agent in
[Claude Code](https://claude.com/claude-code): the code, the drawings, the rules pages, the tests and this page.
The parts by other people are named in [THIRD-PARTY.md](THIRD-PARTY.md). A person set the goals, chose what to
build and tried the games on their own tablets.

Version: 0.7.9 (the file `VERSION`).

## New in 0.7.9
- **Crossword tiles.** A word game of this app's own design for two: lay letter tiles on a 13 by 13 board so
  that every row and column reads a word, in German or English, as a whole game or a short one. The word list
  decides at once; a word it does not hold costs nothing. A line shows the words and points before a move counts.
  Laying many tiles at once and making several words in one move bring more points. Against the tablet (Gentle,
  Fair, Strong; Gentle and Fair lay only everyday words), at one tablet, or on two tablets, where each sees only
  their own tiles. You lay first (at one tablet: the first name); after Again the other player begins. The end
  card says why the game ended.
- **Old maid.** A deal in which every card but the old maid pairs at once ended the game before the first draw.
  Such a deal is now shuffled again.
- **Updating to 0.7.9.** Saved games load. Crossword tiles against the tablet or at one tablet needs only the
  tablet. On two tablets it needs a game room of 0.7.9: an older room says "This room does not have that game."
  The other games play with the room they have. The app grows by about 1.6 MB for the two word lists.

## New in 0.7.8
- **Mystery cards.** Who hid the lighthouse key on a small coast ship, where, and in what? Ask a seat how many
  of two or three cards it holds; with a lantern it also shows you one of them, and nobody else sees which.
  Every seat has two lanterns and a note sheet, which fills itself at Gentle and Fair. Three or four seats:
  alone against two or three tablet seats at three levels, or two people on two tablets with tablet seats
  beside them.
- **Doppelkopf.** When the list ends, the waiting seats read who must name a compulsory solo, not a
  reservation nobody made.
- **Canasta.** Where the count lies under the melds, it shows the score before the hand, so before and this
  hand add up to the game score. After a long turn the last-turn line keeps the take short instead of growing
  past its length.
- **River delta.** On its side, a build button too wide for the box puts its cost on a line below. The season
  wheel's hand no longer touches the season's word.
- **Licence texts in the zip.** The release zip now carries the licence texts of the app and of its parts (chess
  engine, chess pieces, word lists, fonts) in `gamespaper/licenses/`. The zips before 0.7.8 lacked them.
- **Updating to 0.7.8.** Saved games load. Mystery cards against the tablet needs only the tablets. On two
  tablets it needs a game room of 0.7.8: an older room says "This room does not have that game." The other
  games play with the room they have. On two tablets both show the new Doppelkopf words once both hold 0.7.8.

## New in 0.7.7
- **Night raid.** A game of hidden ranks for two at sea, of this app's own design. Each side sets up 16 boats
  in its two back rows: a lighthouse, fireships, lanterns and five ranks of sails. Boats move one cell; when
  two meet, the higher rank stays. A fireship sinks with any boat it meets, a lantern lights a boat and shows
  its rank, and in the fog a meeting shows no rank. Reach the other side's lighthouse to win. Against the
  tablet at three levels, or two people on two tablets, each setting up at the same time.
- **A new name: reGames.** The project and its release zip are called reGames now
  (`regames-0.7.7-arm64.zip`); the old links still lead here. On the tablet nothing changes: the tile is
  still "Games", and an update keeps every saved game.
- **Updating to 0.7.7.** Night raid against the tablet needs only the tablets. On two tablets it needs a game
  room of 0.7.7: an older room says "This room does not have that game." The other games play with the room
  they have.

## New in 0.7.6
- **River delta.** A trading and building game of this app's own design for two. Huts on tiles gather four
  goods in their seasons, boats open the land up the river, and each winter the sea covers three bare tiles.
  The board is a mirror image, so neither player starts on better land. Trade at a market whose prices move,
  make offers, and fill guild orders. Against the tablet (Gentle, Fair, Strong), at one tablet, or on two
  tablets, where each sees only their own goods.
- **Canasta reads better.** The line under the discard pile says what froze it, a wild card or a red three.
  The last-turn line reads in whole phrases. The rules page tells when a red three freezes the pile and how
  the game ends. When room is short, the count of a hand takes a compact form and keeps clear of the melds.
  The last page of a game shows no next first meld.
- **Canasta is safer.** A saved game whose score runs past a million points is refused. When the game refuses
  the move the tablet chose, the tablet plays a safe one.
- **Doppelkopf.** The line of home rules also shows while a game is named, so a deal that forces a
  compulsory solo shows it too.
- **A clearer end text on two tablets.** When a tablet can not show what the game room sent, the text says
  to update Games on both tablets and the game room.
- **Updating to 0.7.6.** River delta against the tablet or at one tablet needs only the tablets. River delta
  on two tablets needs a game room of 0.7.6: an older room says "This room does not have that game." The
  other games play with the room they have.

## New in 0.7.5
- **Canasta.** The classic rummy game for two with two packs and four jokers: fifteen cards, two cards drawn,
  the frozen pile, red and black threes, natural and mixed canastas, and going out with two canastas. The
  hand shows one place per rank with its count, so 45 cards fit as well as 15. After each hand the count
  shows every line with its reason. Against the tablet at three levels, or two people on two tablets.
- **Updating to 0.7.5.** Canasta against the tablet needs only the tablets. Canasta on two tablets needs a
  game room of 0.7.5: an older room says "This room does not have that game." The other games play with the
  room they have.

## New in 0.7.4
- **Both players read the home rules.** In Skat and Doppelkopf the home rules picked for the evening stand
  in one line: on the invitation, on the list, and on the table while a deal's bidding runs (Skat) or while
  it asks healthy or reservation (Doppelkopf). Before, only the tablet that asked knew them.
- **A saved Doppelkopf game keeps each announcement with its moment.** A save that holds this list and an
  announcement made too late no longer loads. A game saved by 0.7.3 has no list: it loads and plays on.
- **Updating to 0.7.4.** Against the tablet nothing changes. Skat and Doppelkopf on two tablets need a game
  room of 0.7.4 and 0.7.4 on both tablets. A tablet that says "The game room sent something this tablet can
  not show" has met another version: update the room and both tablets. The other games play with the room
  they have. Do not go back to 0.7.3 in the middle of a Doppelkopf evening: 0.7.3 does not read the new save.

## New in 0.7.3
- **Doppelkopf.** The four-player trick game with two packs and hidden partners, after the association's
  tournament rules: weddings, solos, announcements and a count that shows each game point with its reason.
  Play against three tablet players at three levels, or two people on two tablets across from each other.
  Three home rules are off unless you turn them on.
- **Updating to 0.7.3.** Doppelkopf against the tablet needs only the tablets. Doppelkopf on two tablets
  needs a game room of 0.7.3: an older room says "This room does not have that game." The other games play
  with the room they have.

## New in 0.7.2
- **Skat.** The German trick game for three, by the official order. Bid in game values, take the Skat or
  play hand, and play suit, grand or null, with hand, schneider, schwarz and ouvert. The count shows how each
  game's value comes about. Against two tablet players at three levels, or two people on two tablets with the
  tablet in the third seat. Kontra and Re, Ramsch, Bock rounds and tournament points are switches, all off
  by default.
- **Updating to 0.7.2.** Skat against the tablet needs only the tablets. Skat on two tablets needs a game
  room of 0.7.2: an older room says "This room does not have that game." The other games play with a room
  of 0.7.0 as before.

## New in 0.7.1
- **Keys under a card.** While an end, waiting, link or question card shows, a typed key changes nothing
  behind it. This holds for "End the game for both?" too. After the rules were read over an end card, the
  keys type on the next game again. Backspace on the rules page does nothing; Escape closes them.
- **War fills the page.** Larger cards: the hand of three takes the lower third, the last battle the
  rest, upright and on its side.
- **Hidden word on its side:** the grid stands at the top and the keys at the foot.
- **Code breaker** shows the end of a match before the New match sheet.
- **Isles:** a hit in the battle box is a black die. The last line of play is shorter and never moves
  the map.
- **Dominosa on its side:** the set is a list in columns with larger entries.
- **Records:** old Five letters games show under Hidden word at Strong.
- **Updating to 0.7.1.** Only the tablets change. A game room of 0.7.0 works with 0.7.1.
- For builders: the emulator script refuses a Docker network with a way out. The test, art and picture
  containers and the emulator stop themselves after a time limit (`GAMESPAPER_TIME_LIMIT`). The build's
  containers run without a network and under a memory cap. The test player gives up a Word steps ladder
  after its move budget.

## New in 0.7.0
- **A happy end.** A win shows a rosette with one star for each level you have beaten, and **Try level 4 · Keen?**
  starts the next level. The levels have names (Gentle, Easy, Fair, Keen, Strong).
- **Records.** Games keeps a record on the tablet: wins, losses and draws per level, and your best puzzle
  results. **Records** in the list shows them, with the last two weeks.
- **Tonight's sheet.** Two people playing in one evening get tonight's sheet: who won each round, by the
  tablet's clock. It stays on the tablet.
- **The list has six tabs:** Together, Board, Cards, Dice, Puzzles, Words.
- **Hidden word.** Five letters becomes Hidden word: four, five or six letters, German or English, and the
  level gives the tries. Only real words count: a guess that is not in the word list is refused and uses no
  row. The word of the day is the same on every tablet with the same date and the same version of Games,
  without a network, and can be played again. After an update, the word for a day may change.
- **A flower in Letters.** Letters and Letters for two draw a flower that drops a petal for each miss, in
  place of the old drawing. The keys take the full width. Their pictures in the list show a daisy.
- **Fuller pages and drawn cards.** Dominoes, Liar's dice, Go fish, Code breaker, Pyramid and Ten thousand use
  the whole page. Jack, queen and king are drawn figures. Settings has **Card backs**: lattice, stripes or
  checks, for every card game.
- **More to do alone.** Every Solitaire deal can be won: a solver checks it first. War gives each player a hand
  of three cards, so you choose what to play. Go has a player in the tablet (9 x 9, three levels). Nonogram
  has 46 drawn pictures. A War game saved by 0.6.0 cannot go on: Games sets it aside, says so and starts a
  new one.
- **The next level in more games.** Categories, Dominoes, Liar's dice, Letters for two, Sudoku race, Code
  breaker, Sea battle and Go offer the next level after a win against the tablet.
- **A keyboard cover** types in Hidden word, Letters for two and Draw and guess. Backspace deletes a letter
  and never leaves the game. While a panel is open, only its own keys work.
- **A quick take back holds.** A question in the lobby that you take back at once after asking no longer stays
  on the other tablet.
- **Three old board games.** Fox and geese: thirteen geese try to shut in one fox. Konane: a jumping game
  from Hawaii where the player who cannot jump loses. Honeycomb: link your two edges of a six-sided board
  with a chain of stones. Each plays against the tablet at four levels, across the table or on two tablets.
- **Four card duels.** Hearts, Cribbage, Spite and malice and Old maid: against the tablet or on two tablets,
  each tablet sees only its own hand.
- **Four pen-and-dice duels.** Folded drawing (the folded paper figure for two tablets), Dice sheets (a
  roll-and-write game of this app's own design), Racetrack (the folk race on dot paper, with a new track every
  day) and Word steps (the word ladder).
- **Isles and the Dice cup.** Isles is a conquest game on an invented map of seven isles, for 2 to 4 players
  at one tablet or on two tablets, in about an hour or a short game of 20 minutes. The Dice cup throws one to
  six dice for any game on the table.
- **Four new puzzles**, each with exactly one answer that logic finds: Pipes, Galaxies, Dominosa and Tents.
  Each has today's puzzle, the same on every tablet all day, a hint that says why, undo, and a record of the
  fewest mistakes. Puzzles has 15 on two pages.
- **When two versions meet**, the tablet says which side is older and what to update.
- **Word steps leaves out rude words.** The ladder the tablet shows is "the tablet's way"; it is not always
  the shortest. If your own ladder is shorter, the end screen says so.
- **Puzzles never wait forever.** In the very unlikely case that the tablet cannot make a Pipes, Galaxies,
  Dominosa or Tents puzzle, it says "could not make a puzzle, try again". Tap **New** again.
- **Isles has limits.** A region holds at most 999 armies. Placing more is refused with a message that says
  how many more the region can take.
- **Safer records.** A best from a day whose date was set too far ahead no longer blocks later days. One
  bad round in an evening no longer drops the whole evening. When a broken save cannot be moved aside,
  Games says so and does not write over it.
- **Updating to 0.7.0.** Update the game room first, then every tablet: the room and the tablets must carry
  the same version. Do not go back from a later version to 0.7.0 if you want to keep the records: 0.7.0
  puts a records file of a later version aside whole (it stays as `_records.json.bad`).
- For builders: `tools/filter-words.sh SOURCES` makes the word lists again from local sources. It
  downloads nothing.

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
- In Hidden word a right place has a heavy frame (green with colour), a letter elsewhere has a dot, and a letter not in the word is grey with its key struck through. Go's ring on a black stone is easier to see.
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

The games in the order of the list, tab by tab: Board, Cards, Dice, Puzzles, Words.

| Game | What you do |
|---|---|
| Chess | Play against the tablet at eight levels, two players on one tablet, or two tablets. |
| Four in a row | Drop discs; four in a line wins. Against the tablet, a friend, or a second tablet. |
| Dots and boxes | Draw lines, close boxes. Against the tablet, a friend, or a second tablet. |
| Go | Go on a small board. Against the tablet at three levels on 9 x 9, for two players on one tablet, or on two tablets. |
| Mill | Nine pieces each; three in a line takes a piece. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Draughts | Jump the other side's pieces. German or English rules; against the tablet at four levels, a friend across the table, or a second tablet. |
| Reversi | Enclose discs to turn them your colour. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Mancala | Sow seeds round the board and fill your store. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Five in a row | Five in a line wins on a 15 by 15 board; three in a row on 3 by 3 for children. Against the tablet, a friend, or a second tablet. |
| Backgammon | Race fifteen checkers home and off. Two dice, the tablet at three levels, or a friend across the table. |
| Sea battle | Hide your fleet, find theirs. Against the tablet at three levels, a second tablet or a browser. |
| Code breaker | Hide a code of four pegs, find theirs in ten tries; two counts answer each try. On two tablets, or against the tablet. |
| Fox and geese | Thirteen geese try to shut in one fox; the fox jumps and takes geese. Play the tablet as fox or geese at four levels, a friend across the table, or a second tablet. |
| Konane | An old Hawaiian jumping game on a full 6 by 6 or 8 by 8 board; who cannot jump loses. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Honeycomb | Link your two edges of a six-sided board (7, 9 or 11 a side) with a chain of stones; a swap after the first stone keeps the start fair. Against the tablet at four levels, a friend across the table, or a second tablet. |
| Solitaire | Klondike patience: sort the cards up from ace to king. "Winnable deals only" gives deals that are proven to come out. |
| Ludo | A race round the board for 2 to 4 players with one real die. Tablet players at three levels. |
| Yacht | Five dice and a score sheet for 1 to 6 players. Tablet players at three levels. |
| Snakes and ladders | Up the ladders, down the snakes, 2 to 6 players. Each game draws a new board. |
| Dominoes | Double-six, the draw game: match the open ends, empty your hand. Against the tablet at three levels or a second tablet. |
| Liar's dice | Five hidden dice each: bid on the whole table, or call a lie. Against the tablet at three levels or a second tablet. |
| Crazy eights | Match suit or rank; an eight names a new suit. Against the tablet at three levels, or a second tablet: each sees only the own hand. |
| Sixty-six | Tricks with 24 cards, trumps and marriages; first to 66, first to 7 game points. Against the tablet at three levels, or a second tablet. |
| Rummy | Lay down sets and runs, add to any meld, go out first; first to 100 points. Against the tablet at three levels, or a second tablet. |
| Go fish | Ask for a rank you hold, fish when the other has none; more books of four win. Against the tablet at three levels, or a second tablet. |
| War | Three cards in hand, one laid face down at a time; the higher one takes both, equal cards start a war. Against the tablet at three levels, two on one tablet or a second tablet. |
| Old maid | Draw from the other fan, lay down pairs, do not keep the last queen. For children; against the tablet or a second tablet. |
| Cribbage | Fifteens, pairs and runs in the play and the show, pegged on a drawn board to 121. Against the tablet at three levels, or a second tablet. |
| Spite and malice | Two packs, kings wild: build up from ace to queen and empty your stock of 20 first. Against the tablet at three levels, or a second tablet. |
| Hearts | Four at the table: pass three, avoid hearts and the queen of spades, or take them all. Three tablet players at three levels, or two tablets across with the tablet in the other two seats. |
| Skat | Bid game values, take the Skat or play hand, then alone against two: suit, grand or null, with the count of each game shown. Two tablet players at three levels, or two tablets with the tablet in the third seat. Kontra and Re, Ramsch and Bock as switches. |
| Doppelkopf | Four players, two packs, hidden partners: the two queens of clubs play together. Against three tablet players at three levels, or two people on two tablets with two tablet players. Home rules: without nines, poverty, the second heart ten beats the first. |
| Canasta | Two packs and four jokers: meld sets of one rank, take the whole pile, build canastas of seven and go out with two. Against the tablet at three levels, or two tablets. Games to 5000, or a shorter 1500 or 3000. |
| Mystery cards | Find three hidden cards: who, where and in what. Ask a seat how many of two or three cards it holds, spend one of two lanterns to be shown one, and keep a note sheet that can fill itself. A wrong answer costs two turns; the tide ends the game after ten rounds. Three or four seats: against tablet seats at three levels, or two tablets. |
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
| Nonogram | Fill cells by the numbers to find a picture: 46 drawn pictures that show in colour when solved, or random patterns. |
| Bridges | Connect the islands: each number tells how many bridges it has. |
| Fifteen | Slide the tiles into order. Three sizes. |
| Pairs | Turn two cards; a pair is yours. 2 to 4 players, tablet players with a memory at three levels. |
| Sudoku race | One sudoku on both sides: the first correct grid wins. Each side sees only the other's count of filled cells. Against the tablet at three speeds or a second tablet. |
| Deep halls | A turn-based dungeon crawl for one player: eight levels, three heroes, own monsters. Tap to walk and strike. |
| Mines | Open the field and flag the mines; the numbers always tell the next safe cell, so no guess is needed. Three sizes. |
| Peg solitaire | Jump pegs off the cross of 33 holes until one is left. Undo, and a hint that knows the way. |
| Knight's tour | Visit every square once with a knight, on boards of 5, 6 or 8 squares a side. |
| Eight queens | Set queens so that none attacks another; attacked squares show a dot. Boards of 6 to 10. |
| Pipes | Turn the pieces until one net of pipes reaches every cell, with no loop and no open end. Boards of 5, 7 or 9, three levels. |
| Galaxies | Cut the board into galaxies with walls: each holds one dot and looks the same after a half turn round it. Boards of 7 or 10, two levels. |
| Dominosa | Find every domino of the set in a grid of numbers. Double three, double four or double six, two levels. |
| Tents | Put one tent beside each tree; tents never touch, and the numbers say how many tents each row and column holds. Boards of 6, 8 or 10, three levels. |
| Hidden word | Find the word the tablet hides. Four to six letters. |
| Letters | Find a long word letter by letter. German or English. |
| Letters for two | Set a word, find theirs; the roles swap each round. On two tablets, or against the tablet at three levels. |
| Crossword tiles | Lay letter tiles so that rows and columns read words; German or English, whole or short game. Against the tablet at three levels, a friend across the table, or a second tablet. |
| Draw and guess | One player draws a word with the pen, the other guesses it. Against the tablet or a second tablet. |
| Categories | One letter, five categories: handwrite a word for each, then mark the answers. Against the tablet or a second tablet. |
| Folded drawing | Draw a head, a body and legs on two tablets; of the part before you see only the join marks. Both whole figures show at the end. |
| Dice sheets | Three dice, one number a round, a 4 x 4 sheet; rows and columns score their best pattern. Alone for a record, against the tablet, or a second tablet. |
| Racetrack | Steer a car on dot paper: change the speed by one dot a move and do not leave the track. Alone, against the tablet, or a second tablet; six tracks and a new one every day. |
| Word steps | Change one letter a step from the start word to the goal word, in German or English. Alone or on two tablets; fewer steps win. |
| Isles | Take regions on seven isles in dice battles; whole isles bring armies, and the player behind gets more. 2 to 4 players, tablet players at three levels, real or tablet dice, a short game of about 20 minutes, or a second tablet. |
| River delta | Build huts on a river delta, trade at a moving market and fill guild orders; each winter the sea covers bare land. Against the tablet at three levels, a friend at one tablet, or a second tablet; a short game of eight seasons. |
| Night raid | Hidden ranks on a sea of 8 by 8 with fog: set up 16 boats, meet the other side's boats and reach their lighthouse. A fireship sinks with what it meets, a lantern shows a rank. Against the tablet at three levels, or two tablets. |
| Dice cup | One to six drawn dice for a game on the table: tap to throw, tap a die to hold it; the sum and the last five throws. |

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
  <img src="docs/screenshots/war-hand.png" width="49%" alt="War against the tablet: the three cards of the own hand below, the last battle above them, the tablet's three cards face down at the top">
  <img src="docs/screenshots/goban-tablet.png" width="49%" alt="Go against the tablet on the 9 x 9 board, the tablet's last stone ringed">
</p>
<p>
  <img src="docs/screenshots/hearts-play.png" width="49%" alt="Hearts: the three other places with their points round the open trick; the own hand below, cards that may not be played grey">
  <img src="docs/screenshots/cribbage-play.png" width="49%" alt="Cribbage: the drawn peg board, the count of the play and the cards laid; the own hand below">
</p>
<p>
  <img src="docs/screenshots/skat-count.png" width="49%" alt="Skat: the count of a won clubs game, with the line of its value, the card points and the two cards put away">
  <img src="docs/screenshots/skat-bid.png" width="49%" alt="Skat bidding: the next game values to bid and what each game kind of the hand is worth">
</p>
<p>
  <img src="docs/screenshots/doppelkopf-known.png" width="49%" alt="Doppelkopf: a trick with the parties known, Re and Kontra under each place, and your hand of four cards">
  <img src="docs/screenshots/doppelkopf-count.png" width="49%" alt="Doppelkopf: the count of a normal game that Re won, with one line per game point and what each place gets">
</p>
<p>
  <img src="docs/screenshots/canasta-hand25.png" width="49%" alt="Canasta: a hand of 25 cards as one place per rank with its count, both sides' melds and a pile frozen by a wild card with its line">
  <img src="docs/screenshots/canasta-count.png" width="49%" alt="Canasta: the count of a hand, one line per item with its reason for both sides, then the score and each side's next minimum">
</p>
<p>
  <img src="docs/screenshots/mystery-question.png" width="49%" alt="Mystery cards: a question, two or three cards and a seat picked, the note sheet below">
  <img src="docs/screenshots/mystery-answer.png" width="49%" alt="Mystery cards: the last round in words, a card shown only to the two seats that saw it">
</p>
<p>
  <img src="docs/screenshots/spite-play.png" width="49%" alt="Spite and malice: the four builds in the middle, both stocks and side piles; the own hand below">
  <img src="docs/screenshots/oldmaid-play.png" width="49%" alt="Old maid: the other fan as backs, the last card drawn, the pairs laid down; the own fan below">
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
  <img src="docs/screenshots/folded-anna.png" width="32%" alt="Folded drawing on two tablets: the own part on the sheet, the join marks of the part above as a strip">
  <img src="docs/screenshots/folded-end-anna.png" width="32%" alt="The end of Folded drawing: a whole figure of head, body and legs">
  <img src="docs/screenshots/dicesheets-two-anna.png" width="32%" alt="Dice sheets on two tablets: three dice, the own 4 x 4 sheet, a tick when the other wrote">
</p>
<p>
  <img src="docs/screenshots/racetrack-play.png" width="32%" alt="Racetrack: the car on dot paper, the nine rings of the next move, the line it drove">
  <img src="docs/screenshots/racetrack-two-anna.png" width="32%" alt="Racetrack on two tablets: both cars in the players' colours and signs">
  <img src="docs/screenshots/wordsteps-play.png" width="32%" alt="Word steps: the ladder from the start word, the letter keys below">
</p>
<p>
  <img src="docs/screenshots/isles-battle.png" width="32%" alt="Isles: the map of seven isles, a battle with the dice of both sides">
  <img src="docs/screenshots/isles-two-anna.png" width="32%" alt="Isles on two tablets: the regions in the players' colours and signs">
  <img src="docs/screenshots/dicecup-six.png" width="32%" alt="The Dice cup with six dice, one of them held, the sum and the last five throws">
</p>
<p>
  <img src="docs/screenshots/delta-winter.png" width="49%" alt="River delta: the flood covered three tiles, the market and the guild orders">
  <img src="docs/screenshots/delta-two-anna.png" width="49%" alt="River delta on two tablets: own goods open, the other's goods as a count">
</p>
<p>
  <img src="docs/screenshots/raid-fight.png" width="49%" alt="Night raid: the sea of 8 by 8 with fog cells, own boats with their ranks, the other side's backs, and the line of a meeting">
  <img src="docs/screenshots/raid-over.png" width="49%" alt="The end of Night raid: both set-ups open on the board, the boats each side lost and the count">
</p>
<p>
  <img src="docs/screenshots/dicesheets-two-side-end-anna.png" width="49%" alt="The end of Dice sheets on its side: both sheets with the points of each row and column">
  <img src="docs/screenshots/wordsteps-two-end-anna.png" width="49%" alt="The end of Word steps on two tablets: both ladders and the tablet's way">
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
  <img src="docs/screenshots/words.png" width="32%" alt="Hidden word, five letters, English: heavy frames, dots and grey letters">
  <img src="docs/screenshots/letters.png" width="32%" alt="Letters, six misses of eight: six petals of the flower lie on the ground, two are left">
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
<p>
  <img src="docs/screenshots/g4-pipes.png" width="24%" alt="Pipes on 7 by 7: the connected pieces thick, a hinted piece framed">
  <img src="docs/screenshots/g4-galaxies.png" width="24%" alt="Galaxies on 10 by 10: walls round the dots, a hinted cell framed">
  <img src="docs/screenshots/g4-dominosa.png" width="24%" alt="Dominosa with a double six set: laid dominoes, the list of the set, a hinted number framed">
  <img src="docs/screenshots/g4-tents.png" width="24%" alt="Tents on 8 by 8: trees, tents and grass, met counts checked, a hinted cell framed">
</p>

The pictures come from AppLoad's PC emulator ([try it without a tablet](#try-it-without-a-tablet)). They show the
upright screen at the tablet's full size, 1620 × 2160, every pixel. Click a picture for its full size.
The emulator shows exact colours; the tablet's colour screen shows them softer.

## Two tablets together

Two people, each with a tablet, find each other once in the game room and then play game after game.
Nobody types a code. The 47 games whose card shows the two-tablets sign play this way;
[docs/play-together.md](docs/play-together.md) has the design.

1. On each tablet: open Games, tap **Together**, then **Connect**. The first time, the tablet asks for its name.
2. Each tablet shows the other's name. Tap a game: its sheet opens on **Two tablets**. Tap **Invite Anna**.
3. Anna's tablet shows the question over any page. **Play** opens the game on both tablets.
4. After a round, **Again** asks once more, and the other person starts.
5. **Leave** ends the connection. Closing the app does the same. Nothing runs in the background after that.

The New sheet of a game starts with **Who plays?**: Against the tablet, Two people, one tablet, or Two tablets.
The list has six tabs: Together, Board, Cards, Dice, Puzzles, Words. The pen test and the colour test are in Settings.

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
  <img src="docs/screenshots/crosstiles-check.png" width="32%" alt="Crossword tiles: white tiles with their points in a black tab; the tiles put this turn in heavy frames, and the Check line with the words and points before Lay">
  <img src="docs/screenshots/crosstiles-linked-ben.png" width="32%" alt="Crossword tiles on two tablets: Ben's own tiles and his Check line">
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

1. Download `regames-<version>-arm64.zip` from the
   [releases page](https://github.com/weyfy/reGames/releases) and unpack it. It holds the folder `gamespaper`
   (the app's name inside the tablet; a release before 0.7.7 has a zip called `gamespaper-...`).
2. Connect the tablet with its USB cable. The root password is on the tablet: Settings, Help, About, Copyrights
   and licenses. Copy the folder:

   ```
   scp -r gamespaper root@10.11.99.1:/home/root/xovi/exthome/appload/
   ```

3. Run the self-check. It starts, saves and loads every game once; it writes no file:

   ```
   ssh root@10.11.99.1 /home/root/xovi/exthome/appload/gamespaper/backend/entry --check
   ```

   The last line says `all 78 games ok` (77 games and the pen test).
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
  The folder `games/wordlists/` serves Hidden word, Letters, Letters for two, Word steps and Crossword tiles; remove it only after all five.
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

To report a fault, open an [issue](https://github.com/weyfy/reGames/issues/new/choose).
[CONTRIBUTING.md](CONTRIBUTING.md) says what a report needs.

## Licences

Games as a whole is GPL-2.0-or-later ([LICENSE](LICENSE)), because the chess pieces are GPL-2.0-or-later.
The other parts keep their own licences; each licence text is beside its part.
[THIRD-PARTY.md](THIRD-PARTY.md) lists every part with its source.
The release zip carries all licence texts in `gamespaper/licenses/`.

- Chess engine: [Blunder](https://github.com/algerbrex/blunder) by Christian Dean, MIT.
- Chess pieces: "cburnett" by Colin M.L. Burnett, GPL-2.0-or-later, as kept by
  [lichess](https://github.com/lichess-org/lila).
- Word lists: [Scribble.rs](https://github.com/scribble-rs/scribble.rs), BSD-3-Clause;
  [german-wordlist](https://github.com/enz/german-wordlist), CC0 1.0; SCOWL (via Debian `wamerican-large` and
  `wamerican`), SCOWL licence. `games/wordlists/README.md` says what each list holds.
- Fonts: [Inter](https://github.com/rsms/inter) and [Source Serif 4](https://github.com/adobe-fonts/source-serif),
  SIL Open Font License 1.1.
- AppLoad (GPL-3.0) is built only inside the test image for the emulator. It is never shipped.

"reMarkable" is a name of its owner and is used here only to say what the app works with.
