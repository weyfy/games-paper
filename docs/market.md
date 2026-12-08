# Harbour market

An original trading game for 2 to 4 seats on one island harbour. Each seat is a person or the tablet at level
1, 2 or 3. The game id is `market`.

## Sources and the line we hold

- The genre mechanics are free: a ring track, two dice, buying plots, rent that rises with sets and buildings,
  auctions, trades, loans and going broke. Their oldest source is a 1904 patent game in the public domain.
- Everything else is our own: the round harbour of 28 places, the six trade goods with their drawn signs, the
  ferry, the lighthouses, one sea deck of weather events, the season pay, the season clock, buildings per set,
  the automatic debt sale and the worth count at the end.
- No square board, no corner squares, no prison, no parking place, no pay for passing the start, no second deck,
  no money notes, no tokens. Names of places are plain harbour words.

## The harbour

28 places lie on a round ring round the harbour basin. The ring is drawn as an oval, not as a square.

| No | Place | No | Place |
|---|---|---|---|
| 0 | Harbour office (start) | 14 | Timber quay 1 |
| 1 | Fish quay 1 | 15 | Timber quay 2 |
| 2 | Fish quay 2 | 16 | Open water |
| 3 | Open water | 17 | Timber quay 3 |
| 4 | Fish quay 3 | 18 | Wine quay 1 |
| 5 | Salt quay 1 | 19 | Wine quay 2 |
| 6 | Salt quay 2 | 20 | South light |
| 7 | West pier (ferry) | 21 | East pier (ferry) |
| 8 | Salt quay 3 | 22 | Wine quay 3 |
| 9 | Open water | 23 | Open water |
| 10 | Wool quay 1 | 24 | Spice quay 1 |
| 11 | Wool quay 2 | 25 | Spice quay 2 |
| 12 | North light | 26 | Spice quay 3 |
| 13 | Wool quay 3 | 27 | Open water |

- 18 quays in six sets of three. Each good has an area colour and its own drawn sign. The sign carries the
  good with colour off.

| Good | Colour (areas) | Sign |
|---|---|---|
| Fish | sky | a fish: an oval body and a tail |
| Salt | grey | a heap: a triangle on a line |
| Wool | lilac | a ball of wool: a circle with two curves |
| Timber | wood | logs: three round ends in a stack |
| Wine | rose | a cup on a foot |
| Spice | yellow | a star of six points |

- Two lighthouses (North light, South light) can be bought.
- Two ferry piers (West pier, East pier) are joined. Land on one and the ferry takes you to the other. The ferry
  is free; the move shows from the first pier to the second.
- Five places are open water. Land there and draw the next sea event.
- The harbour office is the start. Land on it exactly and the office pays a pilot fee. Passing it pays nothing.

## Money

- The first seat starts with 1000 coins; each later seat starts with 20 more than the seat before (the balance test: moving first wins 54 % of two-seat games without it, about 51 % with it). At the start of each new season, every seat in play gets the season
  pay. There is no other pay for going round.
- The worth of a seat is coins, plus each plot at its price less its loan, plus each building step at cost.

## A turn

1. Before rolling, the seat may build, sell a building step, take or repay a loan, and offer one trade.
2. Roll two dice: real dice tapped on the pad, or the tablet rolls. Doubles give nothing extra.
3. Move round the ring. The screen marks the place you came from and the place you reach.
4. Resolve the place:
   - A free plot: buy it at its price, or pass. A pass sends it to an auction.
   - A plot of another seat: pay the rent. A plot under loan earns no rent.
   - Open water: draw a sea event and follow it.
   - A ferry pier: sail to the other pier.
   - The office: take the pilot fee.
5. After the move the seat may again build, sell, loan, repay and offer a trade. Then it ends the turn.

## Rent

- A quay: its base rent. All three quays of a set in one hand: double base rent.
- Buildings stand on a whole set. Each step raises all three quays at once: stall, warehouse, trading house.
  Each step costs its build price for each quay of the set. A set under loan cannot build.
- A lighthouse: its rent with one light; more when the owner holds both lights.
- Prices and rents are in `games/market/board.go` and the table below. The balance test chose them.

## Auction

- Every seat in play bids, the seat that passed included. Bidding goes round in turn order from the next seat.
- A bid raises the high bid by 10, 50 or 100 coins. A pass is final for this auction.
- The last seat that did not pass buys at its bid. If every seat passes before any bid, the plot stays free.
- Nothing is hidden: all bids show.

## Trade

- The seat on turn may offer one trade at a time to one other seat: its plots, the other's plots and coins
  one way.
- A plot of a set with buildings cannot change hands. A plot under loan moves with its loan.
- The other seat answers yes, no, or a counter offer. A counter offer goes back to the first seat, who answers
  yes or no. Then the trade ends.
- Each trade holds plots and coins only. Messages carry plot numbers, never names.

## Loans and going broke

- A loan on a plot pays half its price. The plot then earns no rent and its set cannot build.
- To repay, pay the loan and a tenth more.
- A seat that owes more than its coins raises money at once: the harbour sells building steps at half their
  cost, then takes loans, cheapest plots first. If that is not enough, the seat is broke.
- A broke seat leaves the game. Its coins go to the seat it owed. Its plots go to that seat with their loans, or
  back to the harbour when it owed the harbour.

## Seasons and the end

- One season is four rounds. The seasons run spring, summer, autumn, winter, and round again.
- Short game: 6 seasons. Normal game: 12 seasons. Long game: until one seat is left, at most 60 seasons.
- The game also ends when only one seat is left.
- At the end, the richest seat by worth wins. The end card lists each seat's coins, plots, buildings and worth.
- The top line always shows the season and what is left: "Season 3 of 6 · summer · 2 rounds left in it".

## Sea events

One deck of 28 events, shuffled at the start and again when it runs out. Texts are short and our own.

| Event | Effect |
|---|---|
| Good catch | Collect 60. |
| Storm in the night | Pay 15 for each building step you own. |
| Harbour festival | Every other seat pays you 20. |
| Customs check | Pay a tenth of your coins. |
| Fair wind | Sail on three places. |
| Head wind | Drift back two places. |
| Herring shoal | Every fish quay pays its owner 20. |
| Salt pans dry well | Every salt quay pays its owner 20. |
| Shearing time | Every wool quay pays its owner 20. |
| Timber raft | Every timber quay pays its owner 20. |
| Grape harvest | Every wine quay pays its owner 20. |
| Spice ship docks | Every spice quay pays its owner 20. |
| Fog bank | Nothing happens. |
| Lost net | Pay 30. |
| Rescue at sea | The harbour thanks you: collect 50. |
| Hired pilots | Pay each other seat 10. |
| Spring tide | Sail on to the next ferry pier and cross. |
| Keeper's call | Sail on to the next lighthouse. |
| Ice in the harbour | Pay 10 for each plot you own. |
| Merchant's bonus | Collect 25 for each whole set you own. |
| Old debt paid | Collect 40. |
| Salvage from a wreck | Collect 30. |
| Gale warning | Sail back to the harbour office. |
| Market day | Every seat in play collects 25. |
| Leaky roof | Pay 25 for each warehouse or trading house step. |
| Quay tax | Pay one twentieth of your plot prices. |
| Calm sea | Collect 10. |
| Night watch | Collect 20 from the seat with the most coins. |

## The tablet

All levels decide at once, by value. A tablet seat waits one pause before its own roll, so people can follow.
It bids and answers trades without a pause.

- Level 1 buys when it keeps a small reserve, bids up to 80 % of the price, builds only when rich, offers no
  trades.
- Level 2 values plots by how close they bring a set, keeps a reserve for the rents ahead, bids up to value,
  builds when a set is whole.
- Level 3 counts the chance that others land on its sets in the next rounds, keeps a reserve against the
  worst rent within twelve places, builds to the step with the best return, uses loans to build, and offers
  trades that complete a set.
- Every level answers a trade with one value rule: the change in its worth plus the change in set strength for
  both sides. A trade that completes the other seat's set counts as a large loss. It says yes only with a clear
  margin. Near the end the rule counts worth only, so a late trade cannot hand over a win.

## Screen

- Portrait: the bar, the oval ring of 28 places, the working area inside the ring, a band of seats below.
- Landscape: the ring on the left as a near circle; the band of seats as a column on the right.
- Each quay shows its good's sign and colour, its owner's piece mark, and its building steps as small bars.
  A loan shows as a cross line over the quay.
- The working area: season line, dice, the current place as a large card with price and rents, the choice
  buttons, the event text and the last lines of play.
- The band: for each seat its piece, name, coins, plots by good and worth. The seat on turn has the turn mark.
- A move marks the place it came from with a frame and the place it reached with a fill. No animation.
- A tap on a quay opens its card: price, rents, owner, loan, and for its owner Build, Sell, Loan, Repay.
- Colour off: owners differ by piece sign, goods by drawn sign, buildings by bar count.
- The trade sheet: tap own plots, tap the other seat's plots, set coins with plus and minus, see both sides,
  then Offer.

## Linked mode (two tablets through the game room)

- Follows `docs/link.md` "How a game becomes linked": `kit.Seated` with `Seats()` 2, strict `CheckView`, room
  registration, tests with two helpers.
- Seat 0 of the market is the hosting tablet; seat 1 the joining tablet. Seats 2 and 3 may be tablet seats;
  the room plays them through `Think`.
- Nothing is hidden. `ViewFor(seat)` marks `you` and fills `can` only with that seat's own choices.
- A trade offer goes from one tablet to the other; that tablet answers yes, no or a counter offer.
- Actions carry plot numbers and coins only. Every action is far below 512 bytes.
- The view holds the last event's number, name and text (one line each). The view is bounded: 28 places, at
  most 4 seats, at most 6 log lines. It is a reply, not a request body.
- `TestBodiesFitTheLink`: the largest options are 220 bytes and the largest action (a counter offer with all 28
  plots) 128 bytes; the room allows 512 for each.
- In linked mode the dice are the tablet's; seats 2 and 3 may only be tablet seats.
- The host's card is the shared `shell/LinkCard.qml`; the game has no lobby of its own.
- The browser page (`room/web/g/market.js`) is not built yet; a browser player cannot join this game.

## Balance test

`go test -timeout 10m ./games/market -run TestBalance -v` plays tablet against tablet, level 2 in every seat, with the
tablet's dice. Two seats play 400 games per length; three and four seats play 100. `MARKET_BALANCE=full`
plays 400 for every setting (about four minutes). Numbers from the full run on 2026-12-06:

| Length | Seats | Turns (mean, most) | Ended before the last season | Leader of the last season won | First seat wins |
|---|---|---|---|---|---|
| Short | 2 | 48, 48 | 0 % | 86 % | 50 % |
| Short | 3 | 72, 72 | 0 % | 80 % | 33 % |
| Short | 4 | 96, 96 | 0 % | 79 % | 28 % |
| Normal | 2 | 96, 96 | 4 % | 92 % | 53 % |
| Normal | 3 | 139, 144 | 10 % | 85 % | 34 % |
| Normal | 4 | 182, 192 | 6 % | 88 % | 28 % |
| Long | 2 | 351, 480 | 46 % | 54 % | 52 % |
| Long | 3 | 353, 720 | 69 % | 31 % | 38 % |
| Long | 4 | 420, 960 | 68 % | 32 % | 32 % |

- A turn is one seat's roll and what follows it. Long ends when one seat is left or after 60 seasons.
- The set that was the winner's only whole set: fish 6.3 %, salt 8.3 %, wool 7.9 %, timber 6.3 %, wine 5.2 %,
  spice 3.6 % of games. No set alone wins more than 40 %.
- Levels over 500 two-seat seeds: level 3 beats level 1 in 72.8 %, level 3 beats level 2 in 62.2 %, level 2
  beats level 1 in 58.6 %.
- The trade tricks (`trade_test.go`): junk for a set plot, a loaned plot, ping-pong (598 round trips), the
  reserve drain, the late trade (the tablet pays 610 early and 190 in the last round), the kingmaker, and a
  flood of offers (level 2 against level 3 wins 77 of 200 without offers and 0 of 200 with a flood).
