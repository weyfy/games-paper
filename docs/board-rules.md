# Board games: the rules Games plays, and where they come from

These are old public-domain games. Games draws its own boards and uses only the plain names.
Where sources disagree, the choice made here is named.

## Mill

Two players, nine pieces each, a board of three squares joined at the middle of their sides: 24 points.

- **Placing.** The first player places first. In turn, each player puts one piece on a free point until both
  have placed all nine.
- **Moving.** Then, in turn, a player moves one piece along a line to the next free point.
- **Flying** (an option, on by default). A player with only three pieces left may move a piece to any free point.
  With the option off, pieces always move along the lines.
- **Mills.** Three own pieces in a line along one side form a mill. Who closes a mill takes one piece of the other
  side at once. A piece in a mill may only be taken when all of that side's pieces stand in mills. A move that
  closes two mills at once still takes one piece.
- **The end.** A player with two pieces left, after all are placed, loses. A player who cannot move on their
  turn loses.
- **Draws.** The same position with the same player to move for the third time is a draw. So are 50 moves each
  (100 turns) without a take.

Sources:
- Nine men's morris, Wikipedia: https://en.wikipedia.org/wiki/Nine_men%27s_morris
- Rules with the "all pieces in mills" case: https://playingblanket.hu/en/pages/nine-mens-morris
- Threefold repetition as a draw: https://gamesrules.net/nine-mens-morris/
- 50 moves without a take as a draw: https://playnook.io/blog/nine-mens-morris-rules-and-strategy
- The Debian game's manual (flying as an option): https://dyn.manpages.debian.org/trixie/morris/morris.6

## Draughts

Two players, twelve pieces each, on the 32 dark squares of an 8 by 8 board. The player picks German or English
rules in the new-game sheet.

Both rule sets:
- **Moving.** A plain piece (a man) moves one square diagonally forward to a free square.
- **Capturing.** A piece jumps over a piece of the other side to the free square behind it. Men capture only
  forward. A capture is compulsory. After a jump, the same piece goes on jumping while it can; the whole chain is
  one move. Captured pieces leave the board after the move, so a piece cannot be jumped twice and it blocks the
  way until then.
- **Kings.** A man that reaches the far row becomes a king; the move ends there, even inside a chain.
- **The end.** A player with no pieces, or no legal move, on their turn loses.
- **Draws (this app's choice for both).** The same position with the same player to move for the third time, or
  40 moves each (80 turns) without a capture or a man moving.

English rules:
- Black (red with colour on) moves first.
- A king moves and captures one square in any diagonal direction.
- With several captures, the player may choose any of them, but must finish the chain chosen.

German rules (Dame, as described for the German federation's 8 by 8 game):
- White (red with colour on) moves first.
- A king flies: it moves any distance along a free diagonal, captures a piece at any distance on the diagonal when
  the square right behind it is free, and lands on that square. It then goes on capturing from there.
- The capture that takes the most pieces is compulsory. At equal count, a capture with a king goes before one
  with a man.

Where sources disagree:
- Some German pages let men capture backward too, as in the 10 by 10 game (dame100-korbach.de). This app keeps
  men capturing forward, as the German 8 by 8 rules do.
- Some German online rooms drop the king precedence (brettspielnetz.de). This app keeps it.
- In the German game a flying king lands right behind the captured piece; some rule sets allow any free square
  behind it. This app uses "right behind".

Sources:
- English draughts, Wikipedia: https://en.wikipedia.org/wiki/English_draughts
- English draughts, MathWorld: https://mathworld.wolfram.com/EnglishDraughts.html
- English draughts rules: https://draughts.github.io/english-draughts.html
- European Draughts Confederation, rules page: https://europedraughts.org/?p=704
- Dame (Spiel), German Wikipedia copy: https://de-academic.com/dic.nsf/dewiki/298456
- Dame (Spiel), dewiki: https://dewiki.de/Lexikon/Dame_(Spiel)

## Reversi

Two players, 64 discs that are dark on one face and light on the other, an 8 by 8 board.

- **Start.** Four discs in the middle, two of each side, crosswise: the light ones on d4 and e5, the dark ones on
  d5 and e4 (counted from the top left). Dark (red with colour on) moves first. This is the fixed modern start;
  the oldest form of the game let the players place the first four discs freely.
- **A turn.** The player puts one disc of their side on a free square so that it encloses, in at least one
  straight line (across, up and down, or diagonal), an unbroken row of the other side's discs between the new
  disc and another disc of their own. All enclosed discs in all lines turn. Discs turned in this turn do not turn
  further lines.
- **Passing.** A player without such a square passes; a player with one must play. Here the pass happens by itself
  and the status line names it.
- **The end.** When neither side can play, the game ends, often with a full board. More discs wins; an equal count
  is a draw. Empty squares are not given to the winner (some tournament rules do; the winner is the same).

Sources:
- Reversi, Wikipedia: https://en.wikipedia.org/wiki/Reversi
- The rules page of the GNOME version: https://help.gnome.org/users/iagno/stable/rules.html.en

## Mancala

The store variant of the sowing game: two rows of six pits, four seeds in each pit, and a store at each end.
Each player owns the near row and the store on their right.

- **A turn.** The player takes all seeds from one of their own non-empty pits and sows them one by one,
  counter-clockwise, into the following pits and their own store. The other player's store is skipped.
- **Extra turn.** If the last seed falls in the player's own store, they move again.
- **Capture.** If the last seed falls in an empty pit on the player's own side and the pit opposite holds seeds,
  the player puts those seeds and the last seed into their store. If the pit opposite is empty, nothing is taken
  and the seed stays (some rule sets take the single seed anyway; this app does not).
- **The end.** When all six pits of one side are empty, the game ends; the other player puts the seeds left on
  their side into their own store. More seeds in the store wins; 24 to 24 is a draw. The end is checked after
  every sowing, also after one that ends in the store.
- **Limit.** A game that reaches 1000 sowings is called a draw; real games end far sooner.

Sources:
- Mancala, Wikipedia (the sowing family and its common store variant): https://en.wikipedia.org/wiki/Mancala
- Mancala rules, Official Game Rules: https://officialgamerules.org/game-rules/mancala/

## Five in a row

Two players place stones of their colour in turn on the free squares of an empty 15 by 15 board. Stones are never
moved or taken off.

- **Start.** The board is empty. Dark (red with colour on) places first. No opening rule limits the first stones.
- **The win.** The first player with five stones in an unbroken line across, down or diagonally wins. This app
  plays the free variant: six or more in a line also wins. Some rule sets need exactly five, and the strict ones
  also forbid the first player certain double threats; this app has neither limit.
- **The draw.** A full board without such a line is a draw.
- **For children.** A 3 by 3 board where three in a row wins, with the same turns. Perfect play by both sides
  draws.

Sources:
- Gomoku, Wikipedia (free-style and the other rule sets): https://en.wikipedia.org/wiki/Gomoku
- Tic-tac-toe, Wikipedia (the 3 by 3 game): https://en.wikipedia.org/wiki/Tic-tac-toe

## Fox and geese

One fox against thirteen geese on a cross of 33 points, joined by lines across, down and, on every other point, on a
slant.

- **Start.** The geese stand on the lower part of the cross, the fox in the middle. The geese move first.
- **Geese.** A goose moves to the next free point across or down: forward or sideways, never back and never on a
  slant. Geese never jump.
- **Fox.** The fox moves to the next free point along any line. Or it jumps over a goose next to it onto the free
  point just behind; that goose is taken. After a jump it may jump again, or stop.
- **The end.** The geese win when the fox cannot move. The fox wins when five geese or fewer are left, or when the
  geese cannot move.
- **Draws.** The same position with the same side to move for the third time is a draw. So are 600 turns in all.

Sources:
- Fox games, Wikipedia (the cross board, thirteen geese, geese that may not move back):
  https://en.wikipedia.org/wiki/Fox_games

## Konane

Two players on a square of 6 by 6 or 8 by 8 points, every point filled at the start, the colours alternating like
the squares of a chessboard.

- **Opening.** The first player takes one own stone off a corner or one of the two middle points on the long
  diagonal. The second player then takes off one own stone next to that gap.
- **Jumps.** From then on every move is a jump: a stone jumps across or down, never on a slant, over a stone of
  the other side onto the free point just behind it, and that stone is taken. It may jump on in the same line,
  never turning, and may stop after any jump.
- **The end.** The player who cannot jump on their turn loses. There are no draws.

Sources:
- Konane, Wikipedia: https://en.wikipedia.org/wiki/Konane

## Honeycomb

The connection game of 1942 on a rhombus of six-sided cells, 7, 9 or 11 cells a side. The app calls it Honeycomb.

- **Start.** The board is empty. The first player owns the top and bottom edges, the second player the left and
  right edges. The first player places first.
- **Turns.** In turn, a player places one stone on any free cell. Stones never move and are never taken.
- **Swap.** Right after the first stone the second player may swap instead of placing: that stone becomes theirs
  and moves to its mirror cell across the long diagonal, so it serves their edges the same way. Then the first
  player moves again.
- **The win.** The first player whose stones form an unbroken chain of touching cells between their two edges
  wins. A full board always holds exactly one such chain, so there are no draws.

Sources:
- Connection games on six-sided cells and the swap rule (pie rule), Wikipedia:
  https://en.wikipedia.org/wiki/Pie_rule
