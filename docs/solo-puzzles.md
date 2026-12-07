# Solo puzzles: Mines, Peg solitaire, Knight's tour, Eight queens

Four old public-domain puzzles for one player, listed under Puzzles. Games draws its own boards and uses only
the plain names. Each has Undo and Hint, saves after every move, and needs no timer. Where a choice was made,
it is named here.

## Mines

A field of hidden cells, some with a mine. A number tells how many of the eight cells round it hold a mine.

- **Sizes.** Small 9 × 9 with 10 mines, medium 12 × 12 with 24, large 16 × 14 with 44. The cells stay finger-sized
  upright and on its side (about 170, 130 and 100 pixels upright); the field never scrolls.
- **The first tap is safe.** The field is made at the first tap. That cell and its eight neighbours hold no mine,
  so the first tap opens an area.
- **No guess.** The generator keeps a field only when a solver opens every safe cell from the first tap by sure
  steps alone. So the numbers always prove a next safe cell or mine. The proof test makes 2000 fields per size
  from random first taps; a second check, which shares no rule with the solver, confirms that every step is sure.
  A large field takes under a millisecond on average here, a few milliseconds at worst: far below the tablet's limit.
- **Open and Flag.** A switch beside the field picks what a tap does. A tap on an open number whose flags are all
  set opens its other neighbours.
- **Hint.** It takes a wrong flag away first; otherwise it opens one cell the numbers prove safe.

Sources:
- Minesweeper (video game), Wikipedia: https://en.wikipedia.org/wiki/Minesweeper_(video_game)

## Peg solitaire

A peg jumps over a neighbour, across or down, into the empty hole behind it. The jumped peg comes off. The goal is
one peg left; the finish in the hole that was empty at the start is the perfect one.

- **The board.** The cross of 33 holes, every hole full but the middle one.
- **The 37-hole board is not offered.** From its middle, one peg cannot be reached at all. From a start that can be
  solved, the hint helped in only 11 of 140 positions of random play within the tablet's time. On the cross it
  makes a jump or names a way back in 57 of 130. The board stays in the code for its tests.
- **Counting.** The status shows the pegs left after every jump.
- **Hint.** It makes one jump from which one peg can still be reached. When none is found, it says how many jumps
  back a way exists, or that the current position is proven lost. The search uses the class rule, which names the
  holes where the last peg can stand, and a table of all end positions with eight pegs or fewer. One hint looks at
  no more than 100,000 positions per step, about 0.2 seconds here and about 3 seconds on the tablet.

Sources:
- Peg solitaire, Wikipedia: https://en.wikipedia.org/wiki/Peg_solitaire

## Knight's tour

Move a chess knight so that it visits every square of the board once.

- **Sizes.** 5 × 5, 6 × 6 and 8 × 8. On 5 × 5 a tour can only start on a square of the corners' colour. The rules
  say so; a start on the other colour is allowed, and Hint then says that no tour starts there.
- **Move numbers.** Each visited square keeps its number; the squares the knight can reach next are ringed.
- **Stuck at once.** The game says so the moment no move is left, and warns earlier when an unvisited square can no
  longer all be reached: those squares get a cross.
- **Hint.** It moves the knight one step on a tour that can still be finished: Warnsdorff's order first, with a
  search back when that fails.

Sources:
- Knight's tour, Wikipedia: https://en.wikipedia.org/wiki/Knight%27s_tour

## Eight queens

Set n queens on an n × n board so that no two share a row, a column or a diagonal.

- **Sizes.** 6 to 10; 8 is the classic. The counts of answers (4, 40, 92, 352, 724) are checked by a test.
- **Attacks.** Every free square under attack shows a grey dot, with colour or without. Queens that attack each
  other stand on a framed square with a cross: light red and red with colour, grey and black without.
- **Hint.** It picks the answer that keeps the most queens on the board. A queen outside that answer is taken away
  first; otherwise the next queen of it, from the top row, is set.

Sources:
- Eight queens puzzle, Wikipedia: https://en.wikipedia.org/wiki/Eight_queens_puzzle
