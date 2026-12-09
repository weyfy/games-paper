# Who plays, and playing together on two tablets

This is the design for two things that belong together:

1. **Who plays?** One step, the same in every game: against the tablet, two people at one tablet, or two tablets.
2. **Together.** Two tablets find each other once in the game room and then play game after game.
   Nobody types a code.

Status: built on 2026-12-07 for Sea battle (S8). The other two-tablet games follow the recipe in section 7.
Example names: Anna, Ben, Cleo. `u` is one design pixel (1/1620 of the short side).
Marks such as M1 or S4 name the decisions of the design review; each stands at its place below.

## Why

- Before, the choice hid behind "New", and each game worded it differently ("Opponent", "Play", "Host for a
  second device").
- Before, two tablets met through a 6-digit code, typed again for every game. That suits a guest's browser. It
  does not suit two people on one sofa.
- Each tablet belongs to one person. The app knows "Anna is here", and Ben asks her with one tap.

## The parts at a glance

| Part | Where | What the player sees |
|---|---|---|
| Who plays | a game's New sheet, first row (`shell/WhoPlays.qml`) | cards: Against the tablet, Two people, one tablet, Two tablets |
| Lobby | the Together tab, first of six tabs (`shell/LobbyCard.qml`) | Connect or Leave; the others' names; one line per state |
| Invitation | a card over any page (`shell/InviteCard.qml`) | "Ben invites you", the game, who starts, [Not now] [Play] |
| Waiting | a card under the game's bar (`shell/WaitCard.qml`) | "Waiting for Anna …" [Take back] |
| Names | Settings, or `install.sh --name` (`shell/KeyPad.qml`, `shell/NameSheet.qml`) | "Name of this tablet: Ben" |
| In the game | name band and end card (`shell/PairBand.qml`, `shell/EndCard.qml`) | names, whose turn, rounds; Again, Another game |
| Help | Rules on the list: "Playing together" (`shell/TogetherHelp.qml`) | short paragraphs |

## 1. Who plays

The first row of a game's New sheet is one shared part, `shell/WhoPlays.qml`. A game says its ways in its Go
`kit.Def` (`Ways: []string{kit.WayTablet, kit.WayTablets}`). The helper sends them with the list (`ways`); the
shell keeps no list by hand.

```
┌──────────────────────────────── New game ─────────────────────────────────┐
│  Who plays?                                                                │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐          │
│  │   [tablet sign]  │  │ [two heads sign] │  │ [2 tablets sign] │ (✓)      │
│  │ Against the      │  │ Two people,      │  │   Two tablets    │          │
│  │ tablet           │  │ one tablet       │  │   with Anna      │          │
│  └──────────────────┘  └──────────────────┘  └──────────────────┘          │
│  With         [Anna] [Cleo]           (only with more than one partner)    │
│  Who starts   [Ben] [Anna] [Chance]                                        │
│  With a code                                          [Close] [Invite Anna] │
└────────────────────────────────────────────────────────────────────────────┘
```

Rules:

- The cards are equal: a third of the sheet wide, 260 u high, a drawn sign of 120 u, the label below. Corners
  are round and antialiased. A missing way leaves its card out; the others keep their size, centred.
- The chosen card has a filled background, a double frame and a check in a filled circle. It reads with colour off.
- Card words (S2), fixed for the whole app: "Against the tablet", "Two people, one tablet", "Two tablets".
- The Two tablets card has a second line: "with Anna", "with Anna or Cleo", "connects first",
  "nobody else is here yet", "update needed", or "set the game room first".
- Without a room address the card is dimmed. A tap says "Set the game room's address in Settings first."
- When the only other tablet runs another version, the card is dimmed too (M6). A tap reads
  "Anna's Games is an older version. Update it to play together."
- Under the cards come only the rows of the chosen way. Against the tablet: the game's Level. Two tablets: With
  (more than one partner) and Who starts (this tablet's name, the other's name, Chance).
- The button says what happens: "Start", "Connect and wait", "Invite Anna", or "Wait for someone".
- "With" starts on the last partner of this evening (C4), else the only one. "Wait for someone" asks the first
  who arrives, the last partner first.
- "With a code" stays as a quiet button under the rows. It opens the old code sheet: for a browser, or for a
  tablet outside the lobby. Its button reads "Play", never "Join".
- While two tablets are together, a tap on a game's tile opens the sheet on Two tablets (M8). Close shows the
  saved game; the saved game stays until Start or Invite.
- A tap outside the sheet does nothing; Close closes it. The sheet keeps its tallest height while open, so
  Start stays in place when a choice hides a row (O10).
- Without a together game on screen, "New" opens the sheet on the way of the shown game.
- Table games with two to four seats (`TableSetup.qml`) get no Two tablets way (S7). One table for two to four
  people does not fit a lobby of two tablets; their sheets stay as they are.
- Games with one way (puzzles, tools) keep their sheet without this row.

Words that never show (the whole app): host, join, link, online, multiplayer, AI, computer, bot. Pronouns for
the other person never show either (S3): the app says the name ("Anna's turn", "Anna left").

## 2. Together

### The Together tab (the lobby)

The lobby lives in the Together tab (S1). There is no band over the list and no extra page.

| State | The card on the tab | Button |
|---|---|---|
| no game room set | "Play together" / "Set the game room's address in Settings first." | [Settings] |
| off | "Play together" / "Connect to the game room. The other tablet connects too." | [Connect] |
| connecting | "Play together" / "Connecting to the game room." (through the room's switch when set) | [Cancel] |
| alone | "Together as Ben" / "Nobody else is here yet. On the other tablet: open Games, tap Together, then Connect." | [Leave] |
| together | "Together as Ben", chips: ● Anna | [Leave] |
| asked | chips, then "Waiting for Anna: Sea battle." | [Take back] |
| waiting for someone | "Waiting for someone to connect: Sea battle." | [Take back] |
| away | "Anna is away. Ask Anna to wake the tablet." (S10) | |
| playing elsewhere | "Anna is playing a game." | |
| older version | "Anna's Games is an older version. Update it to play together." (M6) | |
| no answer, retrying | "The game room does not answer. Trying again." | [Leave] |
| offline | "The game room does not answer." | [Try again] [Leave] |

"The game room" is the room's label in texts (`install.sh --room-label`, S16).

```
┌────────────────────────────────────────────────────────────────────────┐
│ Games                                                 Rules  Settings   │
├────────────────────────────────────────────────────────────────────────┤
│ [Together ● 2] [Board] [Cards] [Dice] [Puzzles] [Words]                 │
│ ┌────────────────────────────────────────────────────────────────────┐ │
│ │  Together as Ben         (● Anna)                         [Leave]  │ │
│ └────────────────────────────────────────────────────────────────────┘ │
│ ┌───────────────────────────┐                                           │
│ │ Sea battle                │   (the games both tablets have)           │
│ └───────────────────────────┘                                           │
```

- A chip is a round pill, a touch high: the person's sign (disc, square, …) in their colour, then the name. The
  sign reads without colour. An away person has a hollow ring.
- The card's sign of two tablets is filled green when connected; with colour off it reads by the title.
- At most two chips show, then "+N" (S11). A name is cut at 10 characters plus "…".
- A device is away after 30 s without an open request (S10). The chip shows the ring and the line under it says
  "Anna is away. Ask Anna to wake the tablet."
- The tab lists the games this tablet has and plays on two tablets. With others here, only the games someone
  else has too (M6). With none: "No game here plays on both tablets. Update Games on both."
- Connect is a deliberate tap. It enters the lobby with this tablet's name and device key. Opening the app never
  connects.
- Leave, closing the app, or the room's own end close it. The tab then shows "off".
- No tab switches by itself (M7). The only change when someone comes is the tab's label: "Together ● 2".

### The tabs

Six tabs, left to right (S9, E2): **Together**, Board, Cards, Dice, Puzzles, Words. Cards and Dice were one tab,
"Cards and dice". Now each fits one page, upright and on its side: 14 card games, 11 dice games. The pen test and
the colour test moved into Settings, under Tools.

- `kinds` in `shell/ListPage.qml` is the one place that sorts games into tabs. A game without an entry shows
  under Board.
- Old saved tab names stay as aliases: "table" opens Cards, "tool" opens Board. An unknown name opens Board
  (`TestListOldTabNameOpensASensibleTab`).
- Each tile has a record line under its name, e.g. "Won 3", "Solved 2" or "Best 41 moves". A tile without a
  finished game shows none. A long game name wraps; it is never cut.
- The app opens on the last used tab (S1). A first run opens on Board (`Prefs.listTab: "board"`): a person who
  plays alone sees games first, not a Connect card.

| Game | Tab | Two tablets |
|---|---|---|
| Chess | Board | Together (lobby) and with a code |
| Four in a row | Board | Together (lobby) and with a code |
| Dots and boxes | Board | Together (lobby) and with a code |
| Go | Board | Together (lobby) and with a code |
| Mill | Board | Together (lobby) and with a code |
| Draughts | Board | Together (lobby) and with a code |
| Reversi | Board | Together (lobby) and with a code |
| Mancala | Board | Together (lobby) and with a code |
| Five in a row | Board | Together (lobby) and with a code |
| Backgammon | Board | |
| Sea battle | Board | Together (lobby) and with a code |
| Code breaker | Board | Together (lobby) and with a code |
| Solitaire | Cards | |
| Ludo | Dice | |
| Yacht | Dice | |
| Snakes and ladders | Dice | |
| Dominoes | Dice | Together (lobby) and with a code |
| Liar's dice | Dice | Together (lobby) and with a code |
| Crazy eights | Cards | Together (lobby) and with a code |
| Sixty-six | Cards | Together (lobby) and with a code |
| Rummy | Cards | Together (lobby) and with a code |
| Go fish | Cards | Together (lobby) and with a code |
| War | Cards | Together (lobby) and with a code |
| Torch and deck | Cards | |
| Harbour market | Dice | Together (lobby) and with a code |
| Poker | Cards | with a code; tablets and browsers, not the lobby |
| Spider | Cards | |
| Free cells | Cards | |
| Golf | Cards | |
| Pyramid | Cards | |
| Yukon | Cards | |
| Clock patience | Cards | |
| Ten thousand | Dice | Together (lobby) and with a code |
| Pig | Dice | Together (lobby) and with a code |
| Hundred | Dice | Together (lobby) and with a code |
| Ship, captain and crew | Dice | Together (lobby) and with a code |
| Shut the box | Dice | Together (lobby) and with a code |
| Sudoku | Puzzles | |
| Nonogram | Puzzles | |
| Bridges | Puzzles | |
| Fifteen | Puzzles | |
| Pairs | Puzzles | |
| Sudoku race | Puzzles | Together (lobby) and with a code |
| Deep halls | Puzzles | |
| Mines | Puzzles | |
| Peg solitaire | Puzzles | |
| Knight's tour | Puzzles | |
| Eight queens | Puzzles | |
| Hidden word | Words | |
| Letters | Words | |
| Letters for two | Words | Together (lobby) and with a code |
| Draw and guess | Words | Together (lobby) and with a code |
| Categories | Words | Together (lobby) and with a code |
| Pen test | Settings, Tools | |
| Colour test | Settings, Tools | |

### Asking and answering

1. Ben picks a game, Two tablets, the options, and taps "Invite Anna".
2. Ben's game page shows a card under the bar: "Waiting for Anna …" [Take back] (S12). The bar stays usable.
   Back to the list takes the question back too. Rules does not.
3. Anna's tablet shows the invitation over whatever page is open:

```
┌──────────────────────────────────────────────┐
│  Ben invites you                              │
│  Sea battle                                   │
│  Ben starts.                                  │
│                         [Not now]   [Play]    │
└──────────────────────────────────────────────┘
```

4. "Play" opens the game on both. A solo game Anna had open is saved first, as on every leave.
5. "Not now" tells Ben: "Anna says: not now." His sheet and his game stay as they were.

The invitation card (S5):

- It appears only while no finger or pen is down, so a tap meant for the page never lands on it.
- Its buttons ignore taps for its first second.
- It sits at z 70: over the sheets (40), the waiting card (45) and the rules page (60); under the name sheet
  (72) and the notices (100).
- It shows no countdown: a countdown would redraw the e-ink screen every second.
- A game with real dice says so before the yes: "Real dice: each player types their own throw. The tablets
  cannot check it." (the text of `dicecore.RealTwo`, `TestTogetherInviteSaysTheOptions`).
- Doppelkopf and Skat name the home rules picked; Crossword tiles names its language and length, for example
  "English words, short game." (`crosstiles.AskLine`).

Expiry (S4):

- A held request waits at most 90 s.
- A question runs out 60 s after the asked tablet first got it, and at most 3 min after it was asked.
- A late Play reads "The question ran out." with [Ask Ben]. That asks back with the same game and options, and
  Ben still starts.
- If the asked tablet leaves, the asker reads "Anna left."

Tickets (M2):

- A yes makes the table. The answerer's seat ticket comes in the reply to answer. The asker's comes with its next
  lobby look.
- A take back after a yes gets 409: "Anna said yes. The game starts."
- A yes after a take back gets 410: "Ben took it back."

Corner cases, decided:

| Case | What happens |
|---|---|
| Ben picks Two tablets while not connected | The button says "Connect and wait". It connects and asks the first who arrives, the last partner first (C4). |
| Both ask each other for the same game | A yes for both (M3). The earlier question decides who starts. |
| Both ask each other for different games | Both questions stand; each tablet shows the other's invitation. |
| Anna plays with Cleo | Ben's question gets "Anna is playing." |
| Anna's tablet sleeps | Her chip shows the ring. Ben can ask; the question waits up to 3 min. |
| A third tablet is connected | It sees the chips. It is asked only when chosen in "With". |
| The room is off | Connect starts it through the switch when room.json has `start`, else "The game room does not answer." |
| The same name twice | The room adds a number: "Anna 2". A device key that comes back gets its old place and name (M5). |
| Anna's Games is older | The question is not possible; the card and the lobby line say why (M6). Asked anyway, the room says "Games on the other tablet is older than the game room. Update Games on that tablet to play together." |
| This tablet is older than the room | Every question gets "Games on this tablet is older than the game room. Update Games on this tablet to play together." |
| The room is older than this tablet | Connect ends with "The game room is older than Games on this tablet. Update the game room to play together." |
| A tablet runs a game with a code | Its lobby rests until that game ends or its page closes; the others see it away (M1). |

### In the game

- A band under the bar shows two pills: sign, name and rounds won this evening. The pill of the person whose
  turn it is is filled in their light colour (black with colour off), with a heavy frame and a diamond.
- The sentence beside the pills names the turn: "Your turn", "Anna's turn", "Anna places a fleet",
  "Anna is ready", "Anna is away". An ended table shows no turn and no sentence.
- The game's own lines name the other person too: "Anna's turn.", "Anna's ships afloat", "You win: Anna's whole
  fleet is sunk."
- The end card (S13): **Again** (asks the other with the same options; the other starts), **Another game** (back
  to the list, still together), **Look at the board**. Rules stays in the bar. The card shows the rounds:
  "Rounds: Ben 2, Anna 1."
- After Again the asker's end card waits. A "Not now" brings it back with the notice.
- After the result the table takes no more moves: a game's own New match, Next race or Again (in the band,
  after Look at the board) asks through the lobby like the end card's Again (`shell/main.qml`, `act`; the
  room refuses a move with "This round is over: Again asks for the next one.").
- Leaving in the middle asks "End the game for both?" [Keep playing] [End it]. Under it: Ben sees:
  "Anna ended the game."
- When the other ends the game: "Anna ended the game." [Another game]. When the other chose another game:
  "Anna chose another game."
- A tablet that slept wakes its requests on the first touch after 70 s of quiet (M4). The shell sends `wake`.

### Records and tonight's sheet

- The tablet keeps a record per game: won, lost and drawn per level of the tablet, and the best result of a
  puzzle (fewest moves, shortest time). The end card says "New best: 41 moves" when one falls.
- A win shows a drawn rosette. It has one star per level of the tablet beaten, or a check where no tablet
  played. It reads with colour off. A loss shows kind words, no rosette. Nothing moves.
- After a win below the top level the end card offers the next one: "Try level 4 · Keen?". It starts the same
  game one level up.
- Levels have names from one place (`shell/Levels.qml`): Gentle, Easy, Fair, Keen, Strong, Master, for scales of
  2 to 6 levels. The Level row shows "3 · Fair"; a seat shows "The tablet, Fair". Chess (8 levels) keeps
  numbers.
- Two people on one tablet: the end card asks "For tonight's sheet: who won?" with their two names. One tap puts
  the round on the sheet. Rounds on two tablets go on the sheet by themselves.
- **Records** in the list's bar opens the Records page: every game's line, and the last two weeks as a row of
  stamps, one per day with a finished game. "Clear records" asks once. It keeps tonight's sheet.
- **Tonight** on the Records page shows this evening's rounds and the tally, and the last ten evenings with
  Earlier and Later.
- An evening is the tablet's own date, by its clock. The room does not change for it.
- Both live in the app's data folder beside the saves (`_records.json`, `_evenings.json`). They are written
  whole: first a new file, then a rename. A file that does not parse is kept as `<name>.bad` and the app starts
  empty. A bad single entry (a day, an evening, one game's record) is left out alone, with a notice; the rest
  stays. A clock outside 2000 to 2099 writes no day and no evening.
  Nothing leaves the tablet.

### Names

- Each tablet has one name: 1 to 12 letters, digits, spaces or hyphens. Latin letters with accents count as
  letters (C5).
- `install.sh --name` sets it. Settings changes it with a drawn letter pad (`shell/KeyPad.qml`). The pad stays
  although the review said it could wait (C7): the brief asked for it.
- Without a name, Connect asks for one first.
- A name is plain text. Go checks it on the tablet and in the room.

### Help

- Rules on the list opens the rule book. Its first button is "Playing together" (S14): how to connect, ask,
  answer, sleep and leave, in short paragraphs.

## 3. The room's side

The calls, in the style of `docs/link.md`: JSON, 2 KiB at most, strict decode, the same Origin and Host rules.
Every call after enter carries `Authorization: Bearer <lobby token>`.

| Call | What |
|---|---|
| `POST /api/lobby/enter` `{name, key, proto, games}` | joins the lobby; gives a lobby token and the lobby (M5, M6) |
| `GET /api/lobby?since=N` | the lobby when newer than N, else it waits, at most 90 s |
| `POST /api/lobby/ask` `{to, game, opts, first}` | asks one device; the game's own check of `opts` runs now |
| `POST /api/lobby/answer` `{ask, yes}` | yes: makes the table; the reply holds the answerer's ticket (M2) |
| `POST /api/lobby/takeback` `{ask}` | the asker withdraws |
| `POST /api/lobby/leave` | leaves the lobby |

- The device key is 128 random bits (M5). The helper makes it once per install and keeps it in room.json. A
  key that comes back takes its old id, name, sign and rounds; its old token dies.
- `proto` is the lobby's protocol version: 2 since 0.7.0, 1 in 0.6.0. `games` lists the tablet's two-tablet games.
  A question needs the room's proto on both tablets and a game both have (M6). The room runs the games of its own
  version, so the room and all tablets update together.
- The lobby shows each tablet only the games that it has too. A tablet of 0.6.0 reads at most 32 games per person;
  it still sees the newer tablet and its "older version" line.
- A room of 0.6.0 refuses a list of more than 32 games with "The room did not understand: too many games." The
  tablet shows "The game room is older than Games on this tablet. Update the game room to play together." instead.
- A device id is a small number of this evening, not a secret. The lobby token is the only key to a place.
- The table is made only at yes. An open question holds no game state.
- An enter wakes the other tablets only when it brings news: a new device, or a new name, games or protocol, or
  a device back from away. The same enter again wakes nobody.
- The table is a table as before: the seat ticket is the same `Ticket`, so the game runs as one made with a code.
- The table's view also carries the lobby, so a running game needs no second request (M1).
- When a round has its result, the table's view says `over`. The tablet's lobby request takes over from then.
- The room keeps the evening's rounds per pair and game in memory. Nothing is written.

Limits (each has a test, section 5):

| Limit | Value |
|---|---|
| devices in the lobby | 8 (`link.MaxLobby`) |
| enters of one device key | 1 per 5 s (429 above it) |
| enters from one address | 1 per 2 s (429 above it) |
| lobby places of one address | 2 (`-lobby-per-address`, 1 to 8) |
| open questions per asker | 1 |
| questions per device per minute | 10 |
| held lobby requests per device | 3 |
| a question's life | 60 s after shown, 3 min at most |
| away | 30 s without an open request |
| gone | 20 min away (the room's Idle) |
| device keys remembered | 64 |

Who may use the lobby (S6):

- `-lobby-allow 192.0.2.22,192.0.2.25` names the addresses that may use the lobby. Others get 403 and still play
  with a code. Empty: every address that may play.
- `-lobby-per-address` limits the places of one address, so one device can not fill the lobby.
- The reason for addresses and no house key: the room has no disk and holds no secret. A house key would need a
  place to keep it, a way to hand it to each tablet, and a way back when it is lost. A lost key would lock the
  family out of their own games. Fixed addresses from the router give the same fence with nothing to lose.
- The limit: all of it is plain HTTP. A device on the Wi-Fi that listens in reads a tablet's key and can enter
  with it, from its own address, into that tablet's place. `-lobby-allow` is the fence against that; the
  README's safety part says so.

## 4. The tablet's side

- The helper runs a lobby job, `link.Hall`, beside the games under the same lock. It is not a `kit.Game`.
- Screen to helper: message 61 `{do: connect|leave|retry|wake|ask|again|answer|takeback|askback|name, …}`.
- Helper to screen: 161, the lobby as this tablet sees it; 162 `{game}`, open this page (a yes made a table).
- A together game is a `link.Paired`: a `link.Remote` with names, rounds and the lobby in its view.
- One request per device (M1): the table's view request while a together game or a game with a code runs on
  screen, else the lobby's. A tap (ask, answer, take back) does not wait: the held lobby request gives way and
  comes back after.
- The held lobby request uses the same token bucket as a table's view requests (`link/remote.go`). An honest room
  answers once per hold and is never paced. A hostile room that answers at once gets at most Burst + 10 min /
  Refill + 1 requests in 10 minutes.
- No answer from the room: the lobby backs off, then rests and shows "The game room does not answer."
  [Try again]. Nothing runs while it rests.
- Leave sends `leave` with a 1 s limit (S15). It never holds up the end of the app.
- Every text from the room (names, game ids, options, signs, rounds) is checked in Go before the shell sees it.
- room.json gets `label` (`install.sh --room-label`, default "the game room"; S16), `name`, and `key`.
- A yes keeps the tablet's own game of the same kind: its save moves to `<game>.solo.json` while the game
  together uses `<game>.json`, and moves back when that game is done and the reader goes back to the list (or
  taps New on its page). The screen asks nothing.
  `install.sh` writes them through the helper (`entry --set`), so a reinstall keeps the key.

## 5. Energy

| State | What runs | Test |
|---|---|---|
| app closed | nothing | `TestTogetherStopLeaves` |
| app open, not connected | nothing on the network, no timer, no goroutine | `TestTogetherEveningOneRequestPerTablet` (off step) |
| connected, list or a solo game on screen | one held request, renewed every 90 s | `TestTogetherEveningOneRequestPerTablet` |
| together game on screen | the game's one held request | `TestTogetherEveningOneRequestPerTablet`, `TestTogetherAgainFromOneSide` |
| game with a code on screen | the game's one held request | `TestTogetherCodeGameRestsTheLobby` |
| room does not answer | back-off, then nothing until Try again | `TestHallOfflineRunsNothingUntilTryAgain` |
| after Leave | nothing; leave reached the room within 1 s | `TestHallLeaveHasOneSecond`, `TestTogetherStopLeaves` |
| the room itself | no timer of its own; no goroutine left after held requests end | `TestLobbyLeavesNoGoroutine` |

Connect is always a tap, so a person who plays alone never wakes the room or the Wi-Fi.

## 6. Safety

- Everyone who may use the lobby can see the names in it. The room answers only home addresses (`-allow`,
  `-deny`), and `-lobby-allow` narrows the lobby to the family's tablets (S6).
- A stranger in the lobby can ask, but can not take a seat without a question. No game starts without a Play tap.
- Names are data from the network: bounded, checked, shown as plain text; every `Text` of the screen says
  `Text.PlainText` (`TestEveryTextIsPlain`).
- A full lobby or a flood of questions never grows the room's memory (`TestLobbyMemoryStaysBounded`), nor do
  the rounds and starters of pairs that come and go (`TestPairMemoryStaysBounded`).
- The same enter again and again wakes no tablet (`TestEnterSpamWakesNobody`).
- One address that makes and ends tables fast keeps another player's "ended" answer (`TestChurnKeepsOthersEndedAnswer`).
- A game that fails ends its own table only (`TestGameFaultEndsOnlyItsTable`, `TestGameFaultInTheLobby`).
- A yes keeps the tablet's own game (`TestTogetherKeepsTheSoloGame`).
- Fuzz tests cover the new decoders (C6): `FuzzLobbyBodies` (room) and `FuzzParseLobby` (tablet).
- `TestHallRefusesHostileLobbies` shows a hostile room's lobby never reaches the screen.

## 7. Convert a game

The recipe for a game that plays only with a code and should join the lobby; all 28 two-tablet games have
taken it. Sea battle is the worked example (`games/seabattle/`). A conversion changes only the
game's folder; the shell and the room need nothing new.

1. In the game's Go `Def`, add its ways, in the order of the cards:

   ```go
   Ways: []string{kit.WayTablet, kit.WayTablets},
   ```

   A game also playable by two people at one tablet adds `kit.WayTwo` in the middle.
2. If the game decides who starts itself, add `kit.Starter`. The room seats the starting tablet there:

   ```go
   func (g *state) FirstSeat() int { return g.First }
   ```

3. Add `kit.Ender`, so the room counts the evening's rounds and the tablet's lobby takes over after a round:

   ```go
   func (g *state) Outcome() (bool, int) { return g.winner >= 0, g.winner }
   ```

4. In `Page.qml`, put the one New sheet of the app, `shell/WhoSheet.qml`, with the game's own rows inside. It
   holds the "Who plays?" cards, the rows, "With a code" (Show a code, Type a code, the room address), the lobby
   start through `app.play`, and the tap on the list (`app.startWay`):

   ```qml
   WhoSheet {
       id: newSheet
       app: page.app; game: "<id>"; lk: page.lk
       current: <the way of the game on screen: "tablet" or "two"; "" for the first card>
       linkOpts: ({ mode: "linked", <the options both tablets share> })
       onStart: (way) => page.app.newGame({ mode: way, <the options of a game on this tablet> })
       Choice { id: lv; visible: newSheet.way === "tablet"; <the level> }
   }
   ```

   A game with seats (Harbour market) sets `cards: false` and `seatWay` from its seats: the second seat reads
   "The other tablet", and the shared seat words are "A person", "The tablet, level N", "The other tablet" and
   "This tablet". A card game sets `gameId` on `shell/cards/CardTable.qml`, which holds the sheet.
5. Put the one card of a linked game, `shell/LinkCard.qml`, over the board: the code, the room's state, the end.
   A table that stays open while seats wait (Poker) sets `open: true`.
6. Hide New while a together round runs: `visible: !page.app.togetherLive` on the bar's New button.
7. The name band stands in the bar (`shell/Bar.qml`) at every together table: the bar grows by it, so the board
   moves down by itself. A page that knows the turn better than the view's `myTurn` sets the bar's `turn`, and a
   line of its own (placing a fleet) in `bandText`.
8. Give the shared end card the together lines:

   ```qml
   EndCard {
       together: !!page.lk && !!page.lk.together
       lossWord: <together> ? page.lk.with + " wins" : <as before>
       result: <as before, but "" when page.lk.state === "ended">
   }
   ```

   The duo games' `shell/DuoEnd.qml` does it by itself.
9. Name the other person in every line the game shows at a together table: no "they", no "the other player".
   The card table has `theirName` and `theirIn`; Sea battle does it in one function, `gameText()`.
10. Never show the forbidden words. Use "Show a code" and "Type a code", the okText "Show a code" and "Play",
    and "Code from the other tablet". `helper/who_test.go` fails when a game that can link does not use
    `WhoSheet` and `LinkCard`, or shows one of the old words.
11. Rewrite the game's "On this tablet" rules: Two tablets through Together, Connect, Invite, Play; "With a code"
    for a browser or a tablet that can not connect.
12. Test: a helper test in the style of `TestTogetherEveningOneRequestPerTablet`, and an emulator evening on two
    tablets with pictures.

The pen games (Draw and guess, Categories) use the same steps. Their pages go in the Words tab.

## 8. Stop rules

- The room ends a table 4 h after it was made: "This game ran for 4 hours. The room ends a game after 4 hours."
- A house may also stop the room's container a few hours after its start (M9). This design does not change that.
- The room ends a table nobody asked for in 20 minutes. The tablets then read:
  "Both tablets slept more than 20 minutes. The game ended."
- A room that stops reads "The game room stopped."

## Acceptance on both tablets

Done means it works on the two tablets. The steps, after the room and both tablets are installed:

1. Ben: Games, Together, Connect. The card reads "Together as Ben" and "Nobody else is here yet …".
2. Anna: Games, Together, Connect. Both tabs read "Together ● 2"; each shows the other's chip.
3. Ben: Sea battle, Invite Anna. Anna's tablet shows the invitation over any page; Play opens Sea battle on both.
4. Both play a round. The band names whose turn it is; the end card reads "You win" and "Ben wins".
5. Ben: Again. Anna: Not now. Ben's end card comes back with "Anna says: not now."
6. Anna sleeps her tablet for 2 minutes. Ben's lobby shows "Anna is away" within about 3.5 minutes.
7. Anna wakes it and touches the screen. Within a few seconds her chip is full again.
8. Ben: Games, End it. Anna reads "Ben ended the game."
9. Both: Leave. The room's log shows "lobby: device N left" for both.
10. With colour off (Settings, Colour), the chips, the band and the cards still read.

The device probe `TestDeviceTogether` (`helper/device_test.go`, build tag `device`) plays the same scenes
from a test binary on a tablet and logs the times.

## Ideas from the review

| Idea | Decision |
|---|---|
| C1. Connect reads "Play together" | skipped: the card's title says "Play together"; the button says what it does |
| C2. A chip shows what the person does ("Ben, in Sudoku") | skipped: it tells the other tablet more than needed |
| C3. A puzzle race on two tablets | open; Sudoku race now exists with a code and waits for section 7 |
| C4. The last partner is the default of "With" | taken |
| C5. Names with accented letters | taken; Latin letters with accents were already allowed |
| C6. Fuzz tests for the new decoders | taken: `FuzzLobbyBodies`, `FuzzParseLobby` |
| C7. The letter pad can wait | not taken: the brief asked for it; `KeyPad.qml` is built |
| C8. Undo by consent ("Anna asks to take back her move") | open |

## Changed while building

- **A tap waited for the held request.** An ask, answer or take back waited up to 90 s behind the held lobby
  request. Tests with a 3 s hold had hidden it. The held request now gives way at once
  (`TestTogetherTapsDoNotWaitForTheHold`).
- **Rules took the question back.** Leaving for the rules reader took Ben's question back. Now only back to the
  list does (the leave message carries `back`).
- **A late yes was a dead end.** It now reads "The question ran out." with [Ask Ben] (`TestTogetherLateYesAsksBack`).
- **Master's token bucket.** Master replaced the pacing in `link/remote.go` with a token bucket. The lobby's held
  request now uses its own bucket of the same type; there is no second pacing rule (`TestHallHostileLobbyIsPaced`).
- **The tab asked for a set address.** At start the lobby did not know room.json, so the Together tab read "no
  room". The helper now hands room.json to the lobby at start (`TestTogetherStartKnowsTheRoom`).
- **Again from one side did not arrive.** The table's held answer drops changes the board does not show, and the
  lobby's question was one. A finished round now marks the table `over`, and the tablet's lobby request takes
  over (`TestTogetherAgainFromOneSide`). A later end of that table reaches the other end card through the
  lobby's answer: the table's request runs once more and fetches why (`TestTogetherAnotherGameReachesTheEndCard`).
- **End it did not reach the other tablet.** Leaving the page cancelled the end on its way. The helper now lets
  a leaving game finish its one short request (`TestTogetherEveningOneRequestPerTablet`, end step).
- **The bar was dead under the link card.** The card covered the bar, so Games, New and Rules did nothing. The
  card now starts under the bar. This fault was on master too.
- **The band showed a turn, or a placing line, after the end.** An ended table now shows neither.
- **"Their turn." and "The other player" at a together table.** The lines now name the other person.
- **Forbidden words in Sea battle.** The rules and the code sheet said Host and Join. They now say Together,
  Connect, Invite, Play, and "Show a code" or "Type a code".
- **No end card after a no to Again.** It now comes back with the notice.
- **New match restarted the table for one tablet only.** In Liar's dice (and Dominoes, Sudoku race, and the
  band's Again of the board games) the game's own button acted on the table after the result, when both
  tablets already listened to the lobby: Ben's tablet began a new match, Anna's never saw it and Ben's said
  "Anna is away". Such a tap now goes through the lobby; the room refuses the move
  (`TestPlayingIsBusyButAgainWorks`).
- **"Another game" did not reach the other end card.** Ben's card still said "You win" after Anna went back to
  the list. Two gaps: the room woke only the table's requests when the table ended, not the lobby's that both
  tablets hold after a round, and the helper did not read a lobby without the table. Now the end of a lobby's
  table wakes the lobby (`TestLeavingALobbyTableWakesTheLobby`); the lobby answer shows the table gone, the
  table's request fetches why once, and the card says "Anna chose another game."
  (`TestTogetherAnotherGameReachesTheEndCard`, with a 30 s hold).
- **Sixty-six's match never reached 7 on two tablets.** Each deal ended the table's round, so Again made a new
  table and the game points began at 0 again. The room's round is now the match (`Outcome`, `TestEnds`); Again
  after a deal deals the next one on the same table.
- **"Matches won: you 0" under a band that says 1.** Liar's dice, Sudoku race, Go fish, War and Crazy eights
  counted only their own table. At a table of two tablets they now show the evening's count, as the band does.
- **Type errors in the page log.** Views without score or result raised them; the page now guards both.
- **A game with a code held a second request.** While connected, the lobby's request ran beside it. The lobby
  now rests during such a game (`TestTogetherCodeGameRestsTheLobby`).
- **A take back while the question was on its way was lost.** Ben tapped Ask, then Take back before his tablet
  heard the room's answer. The take back dropped the ask on its way, and that ask's answer then faulted: Anna
  kept the question and Ben's lobby stood still until the next tap. Now each answer removes only its own request
  from the queue; an ask taken back after it went out brings its take back once the room shows it open; and
  after a caught fault the lobby starts its next step at once (`TestHallTakeBackWhileTheAskIsOnItsWay`,
  `TestTogetherTakeBackWhileTheAskIsOnItsWay`, `TestTogetherLobbyGoesOnAfterAFault`). The protocol did not
  change.
- **Test names after the merge.** Master's `helper/linked_tiles_test.go` uses `pad` too; mine is now `slate`.
- **Private addresses in the tests.** The public copy's check refused them. The tests now use `room.example:8116`.
  The room's allow test builds its addresses in code, like `addrN`.

## Known limits

- Away shows late on the other tablet: up to about 3.5 minutes (seen: about 3). A peer's away change does not
  wake held requests, so it shows when the other tablet's 90 s hold ends: 90 s hold + 30 s away + 90 s hold.
- An app that AppLoad hides without closing sends no leave (S15). This case is not tested on a tablet. The room
  shows it away after 30 s and drops it after 20 minutes.
- While a game with a code runs, questions to that tablet wait, and the others see it away.

## What stays open

- More than two tablets at one table.
- A game that goes on after the room closed.
- Undo by consent between two players (C8).

## Later

- **The browser lobby.** The room's page could get the same lobby: type a name, see who is here, ask and be
  asked. A phone or a laptop would then look like a tablet ("● Cleo"). Until then a browser plays with a code.
