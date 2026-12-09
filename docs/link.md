# Linked games

A linked game is played on two devices: two tablets, or a tablet and a browser. Sea battle is the first.
The rules run in a small program, the game room. The tablets only ask it; they never listen.

## The parts

| Part | Folder | What it does |
|---|---|---|
| Game room | `room/`, `room/cmd/gamesroom` | One Go program, standard library only. It keeps every table in memory, serves each seat its own view, serves the browser page, and can play the other side. |
| Link | `link/` | The tablet's side: messages, the HTTP client, reconnect, the code. It is a `kit.Game`, so the helper treats it like any game. |
| Seated games | `kit.Seated` | A game that knows seats: `Seats()`, `ViewFor(seat)`, `ActFor(seat, action)`. Sea battle has it. |
| Browser page | `room/web/` | Both grids, mouse and touch, readable on a phone. It shows the same rules as the tablet. |

The room runs on any Linux machine in the home network, for example a home server, in Docker. It needs no
disk: nothing is written. It stays off until somebody plays (see Energy).

## How a game becomes linked

1. Its rules are a `kit.Game` in Go, with tests.
2. It adds `kit.Seated`: one view per seat, hiding what the other seat must not see. An action names no seat;
   the room adds the seat of the token that sent it.
   Its `kit.Def` gets `CheckView`: the tablet checks each view from the room with it before the page draws
   it (sizes, codes, places). `link.Start` and `link.Load` refuse a game without it.
3. It is added to the room's list (`room/cmd/gamesroom/main.go`) and, for the browser, gets a script
   `room/web/g/<id>.js` that draws its view.
4. Its page offers "With a code": "Show a code" and "Type a code". The helper then makes a `link.Remote`
   instead of the game, and the page draws the same view as before.
5. To play without a code, by name in the lobby, the game follows the recipe in
   [play-together.md](play-together.md), section 7. Sea battle does both.

The tablet mode ("Against the tablet") stays local and needs no room.

## Which games gain most

| Game | Gain | Why |
|---|---|---|
| Sea battle | high | Hidden fleets: two screens are needed to play it fair. Done. |
| Four in a row, Dots and boxes, Go, Chess | high | Two players now share one tablet. Two tablets let each sit at their own. |
| Hidden word | middle | One player sets the hidden word, the other guesses it. |
| Sudoku, Nonogram, Bridges, Fifteen, Patience, Letters | low | One player. A race on the same puzzle is possible, but not asked. |

## Protocol

HTTP/1.1 and JSON on one port (8116). Every body is at most 2 KiB.

| Call | What |
|---|---|
| `GET /api/hello` | the room's name, version and games |
| `GET /api/rules?game=` | the rules text of a game |
| `POST /api/new` `{game, opts}` | makes a table; gives seat 0, a token and a 6-digit code |
| `POST /api/join` `{code}` | takes the first free seat; gives its number (1 to 5) and a token |
| `GET /api/view?since=N` | the table when it is newer than N; else it waits (90 s at most) |
| `POST /api/act` `{n, act}` | one action of this seat; n counts up, so a repeat is applied once |
| `POST /api/leave` | ends the table for all (a game of more players: only when the opener leaves) |

- The token is 128 random bits, sent as `Authorization: Bearer`. It is the only key to a seat.
- Answers: 200; 400 bad message; 409 out of step (fetch again); 410 gone; 422 the rules refused (the same
  n gives the same answer); 429 too many tries or tables; 503 the room is full.
- The tablet's states: connecting, starting, waiting, play, away, offline, ended.
- The room and the tablets update together. `/api/hello` keeps `v` 1 in 0.7.0: a tablet of 0.6.0 refuses any
  other. A game whose messages changed (War in 0.7.0) ends on the side of the other version with "This tablet can
  not show what the game room sent. The game ended: update Games on both tablets and the game room." The lobby refuses a question between versions in plain
  words (`docs/play-together.md`).

## Security

Every byte from the network is treated as hostile.

- The room answers only private addresses (RFC 1918, RFC 4193, loopback, link-local). The tablet connects
  only to them. `-allow` narrows that to some private ranges, `-deny` refuses single addresses, for example
  `-allow 192.0.2.0/24 -deny 192.0.2.1` (a router that forwards outside traffic). A refused address gets 403.
- The Host header must be an address or a plain home name. This stops DNS rebinding from a web page.
- A POST needs `Content-Type: application/json`. A browser sends `Origin` and `Sec-Fetch-Site`; they must
  then be the room itself (`Sec-Fetch-Site` `same-origin` or `none`). The tablet's helper sends the room's own
  `Origin`. A program that sends neither passes: in a browser the JSON type alone needs a preflight, and the
  room allows none.
- A strict Content-Security-Policy: no inline script, no outside source.
- Messages are decoded strictly: unknown fields and trailing data are refused. Numbers are range-checked.
- An action is a game move of its own seat. It never names a file, a path or a command.
- At most 2 seats per table, 6 for a game of more players (Poker, `kit.Crowd`). The code closes when the last
  seat is taken; a device after that gets "No game has this code." A game of more players also closes its
  code when the opener deals: seats nobody took stay empty (peer word "left").
- In a game of more players, a seat that leaves does not end the table: the game folds for it. Only the
  opener's leave ends it. A seat whose device has not asked for 45 s may be played by the game on its turn.
  The room judges this only while it answers another seat's request: it keeps no timer for it.
- One address can still open 4 open tables. With six seats that is at most 24 seats and tokens; the room holds at
  most 16 tables, so 96 tokens. Connections stay 64, 16 per address.
- Codes: 6 digits. After 5 wrong codes, an address waits 30 s. After 5 wrong codes in the room, every open
  code changes. The host's screen shows the new one.
- Limits: 4 open tables per address and 16 tables in all. An ended table counts only against the 16: at that
  limit a new table replaces the oldest ended table of the same address, else the oldest ended one. One address
  keeps at most 5 ended tables (its oldest go first), so its churn can not push out another player's "ended"
  answer. A table goes when every seat has left. 3 open view requests per seat. 64 connections, 16 of
  them from one address.
- A game that fails (a panic in its own code: its view, a move, its computer player, a new table) ends its own
  table only: the seats read "The room closed this game." The room answers on, its other tables play on. The
  log names the game, never a move or a name.
- Every game the room makes deals from ChaCha8 seeded from crypto/rand (`cards.Secure`): what one player sees
  tells nothing about the hidden cards, dice or words.
- Every answer of the API says `Cache-Control: no-store`.
- Timeouts: 5 s for request headers, 10 s to read a body, 90 s hold, 30 s idle connection.
- The tablet checks every view before the page sees it: the game's `CheckView` (Sea battle: 100 cells with
  known codes, at most 10 ships of 1 to 5 cells, places inside the grid). A game without `CheckView` can not
  be linked. A view that fails ends the game with a notice. The page clamps the ships again when it draws.
- The tablet takes the room's count one step at a time; a jump is an error and waits like one.
- View requests are paced by a token bucket: 10 tokens, one more each second. Each answer takes a token.
  A request waits only when the bucket is empty, and only for the next token. The first look is free.
  A request that the player's own move cancels takes no token; a failed one has its own back-off.
- So a room that answers at once forever gets at most 71 requests in the first minute (the first look,
  the 10, then 60) and 60 a minute after. Each answer can cause at most one redraw. An answer that changes nothing on the screen causes none.
- An answer never rewrites the save file. A higher count in a view stays in memory; the save keeps the
  count of the seat's own last action. The first look after a resume takes the room's count again.
- Why 1 s and 10: a quick person moves about once a second. The tests in `link/pace_test.go` check that a
  move every 1.2 s for 60 moves is never late. With 2 s per token, changes came up to 1.7 s late from move 24.
  Faster play (every 300 ms, 100 moves) shows each change at most 1 s late. A pen game (120 new views in
  90 s) shows each within 1 s. The burst lets a short fast streak pass unpaced.
- A table closes after 20 minutes without players, 4 hours after its start in any case.

Plain token, not a keyed check (HMAC): a key that people type is only 6 digits. Anyone who sees one signed
message can try all million keys offline. The code only opens the seat; the random token guards it after.
The network itself is trusted as much as the home Wi-Fi: there is no TLS. Anyone on the same Wi-Fi who
records the traffic can read the token.

## Energy

- Nothing runs when the app is closed. The helper exits with the app.
- Leaving the game page stops every request and closes kept connections.
- One open request per device while a game is on screen. It returns after 90 s, or when something changes.
  Someone turning away (30 s without a request) or coming back counts as a change: the room wakes the other
  held requests then, inside their own hold. Requests that end start no timer; the others only look again.
- After an error the tablet tries again after 2, 5, 15, 30 and 60 s, then shows "offline" with a retry button.
  "Try again" taps the room's switch again before it asks the room.
- View requests: 10 at once, then one a second at most (the token bucket, see Security). A held request of
  90 s refills the bucket. An honest game at human speed never waits for a token.
- After the tablet slept, the first touch (70 s or more after the last view) asks the room once.
- The room's own player thinks only on its turn, 10 s at most.
- A table of one seat starts only for a game whose room player thinks that way (`kit.Thinker`). War against
  the tablet, Go against the tablet and one screen for two are refused: "This game can not be played in the room."
- The room has no timer of its own. Old tables are cleared when the next request comes.
- The container is off until a tablet taps the switch. It stops after 20 minutes without players.

Measured on a PC (amd64), 60 s each, all threads counted. Wake-ups are context switches:

| Process | State | Wake-ups | CPU |
|---|---|---|---|
| helper | list page, no game | 2 in 60 s | 0 ticks |
| helper | Sea battle against the tablet, waiting for a tap | 2 in 60 s | 0 ticks |
| helper | hosting, waiting for the second device | 2 in the first 60 s; 104 in 200 s | 0 ticks |
| room (in Docker) | no table | 2 in 60 s | 0 ticks |
| room (in Docker) | one table, one request held | 0 in 55 s | 0 ticks |

The 2 wake-ups are Go's own runtime (its monitor thread and the garbage collector every 2 minutes).
While hosting, the wake-ups come in short bursts after each 90 s renewal of the held request. They use less
than one CPU tick (10 ms) in all; most likely Go's collector and memory return after the reply (not traced).

Every timer and goroutine, and when it stops:

| Where | What | Stops |
|---|---|---|
| helper | one goroutine per job (new game, move, network step) | when the job ends, or at once when the page closes |
| link | the back-off timer before a retry | on the retry, or when the job is cancelled |
| link | the wait for a view token (1 s at most) | on the next request, or when the job is cancelled |
| link | one held view request (90 s, client limit 110 s) | at a change, at 90 s, or when the page closes |
| link | idle connection close (180 s) | once; `Pause` closes at once when the page closes |
| room | one held view per open request (90 s) | at a change, at 90 s, or when the device goes |
| room | the room's own move (10 s at most) | at the move, or when the table changes or closes |
| room | HTTP server timeouts per connection | with the connection |
| Sea battle | the tablet player's short pause before its shot | at the shot, or when cancelled |

## What stays open

- Wi-Fi sleep and wake are untested on a device.
- A probe (`helper/device_test.go`, build tag `device`) played Sea battle on two real tablets through a
  real room. One shot took 27 ms. The other player's move showed later and later: 0.8, 2.8, 6.8, 14.8, then
  28.8 s, and it never recovered. Cause: the old pacing counted every quick answer, and in a lively game
  every answer is quick. The token bucket replaced it. The probe then played a whole game on the two
  tablets, with a 30 s Wi-Fi cut: the other player's shot showed within about 0.4 s in 32 of 34 turn
  changes, and within 1.3 s in all. The logs resolve 0.1 s.
- The room has no TLS. A device on the same Wi-Fi can read a token.
- Anyone in the home network can make wrong codes on purpose. That changes the open codes again and again.
- Pacing and the view check guard the tablet against a false room, not against a room that sends wrong
  moves inside the rules: the room decides the game.
- 28 games play on two tablets (the `Ways` of their `Def` hold `kit.WayTablets`); Poker plays in the room with
  tablets and browsers.
- Behind Docker's userland proxy, all clients may look like one address. Then the per-address limits act
  for everyone together.

## Research

- Long polling: RFC 6202, https://www.rfc-editor.org/rfc/rfc6202
- HTTP status codes 409, 410, 422: RFC 9110, https://www.rfc-editor.org/rfc/rfc9110
- 429 Too Many Requests: RFC 6585, https://www.rfc-editor.org/rfc/rfc6585
- Fetch metadata (`Sec-Fetch-Site`): https://www.w3.org/TR/fetch-metadata/
- Content-Security-Policy: https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Content-Security-Policy
- Private addresses: RFC 1918, https://www.rfc-editor.org/rfc/rfc1918; RFC 4193, https://www.rfc-editor.org/rfc/rfc4193
- DNS rebinding: https://en.wikipedia.org/wiki/DNS_rebinding
- Go's HTTP server and client: https://pkg.go.dev/net/http
- reMarkable developer mode: https://developer.remarkable.com/documentation/developer-mode
- The tablet's web interface is on the USB cable only; community tools open it on Wi-Fi:
  https://github.com/rM-self-serve/webinterface-wifi
