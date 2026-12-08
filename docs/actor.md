# The actor

`backend/entry --actor <plan>` plays the person's part without a screen. It is a screen made of code: it sends
the helper the same messages the QML screen sends (`shell/main.qml`) and reads the same answers. So the same
message loop, game sessions, link client, lobby client and settings code run as under AppLoad, with the same
pace limits. It needs no new message and no new room API. The tablet build (arm64) and the PC build (amd64)
both have it.

Nothing starts it but a person or the desk: it runs only when called, and it ends by itself.

## Plans

| Plan | What it does |
|---|---|
| `solo` | Every game against the tablet, each level once. The step `game` passes when the end card has its data (a result, a winner, the points). A patience deal with no move left is an end (lost); a view that offers a move while no action is taken is a failure ("stuck"). |
| `host` | Enters the lobby, waits for a guest, asks for each room game the guest has, and plays it to its end. Unless `--calm`, it first walks the unhappy paths. |
| `guest` | Enters the lobby, says yes to the host's questions and plays each table. It stays until the host leaves the lobby. |
| `code` | Each room game with a table code. Without `--code` it opens the tables and prints `code <game> <code>` on stderr. `--code C` joins one game (`--games` names it). `--code -` reads such lines from stdin. |

The unhappy paths (host and guest together, on Four in a row or the first of Reversi, Mancala, Dots):

- a question taken back before the answer;
- a "no";
- a question that runs out (nobody answers);
- the guest leaves a table in the middle (the host sees "the other left");
- the host leaves a table in the middle;
- the guest's lobby connection is woken as after a dropped request, also in the middle of a game.

At a table the actor moves at once, but it waits like a person in two places:

- After a round of refused moves it keeps still until the room's screen changes, at most 2 seconds. Every try
  cancels the helper's held view request, and after fast play that request waits up to a second
  (`link/remote.go`, the pacing of held view requests). An actor that keeps trying never sees the other seat's
  last move.
- At the end card it stays 4 seconds before it ends the table. The other seat needs that time to see the end.

An actor never taps "again" in Draw and guess: one seat's tap starts the next match there for both.

## Options

| Option | Meaning |
|---|---|
| `--games a,b` | only these games |
| `--max-minutes N` | stop clean after N minutes (default 15; 0 to 1440) |
| `--data DIR` | the app's data folder to read the room settings from (default: the app's own) |
| `--room HOST:PORT` | the room's address, for a machine without the tablet's settings |
| `--name NAME` | the base of the lobby name (default: the name in the settings); the actor adds `-actor` |
| `--code C` | the code plan: join with this code; `-` reads codes from stdin |
| `--calm` | host and guest: no unhappy paths |
| `--real-pace` | solo: the pauses of the screen as on the tablet (default: short pauses, the same moves) |
| `--seed N` | the seed of the run: the actor's moves and, solo, every deal, puzzle and throw of the helper (default: from the clock; the last line names it) |

## The person's data

The actor reads `room.json` of the data folder: the room's address, the start URL, the room's label and the name.
It writes nothing there. It works in a temp folder of its own with a fresh device key, and removes it at the end.
In the lobby it is `<name>-actor` (letters and digits of the name, at most five, then `-actor`), never the
person's own name. A test compares the data folder before and after, byte for byte and time for time.

## The room left clean

At the end, also after a fault, `--max-minutes` or a signal (INT, TERM, HUP, or a closed output pipe), the actor
ends every table it still has and leaves the lobby. The step `clean stop` says what it did. The room's log shows
each table ended and each lobby place given back.

## The report

stdout has one JSON line per step, fields in this order:

```
{"plan":"host","game":"fourrow","step":"end","ok":true,"ms":5123,"detail":"win after 12 moves"}
```

The last line has the counts and the verdict:

```
{"failed":0,"ms":383446,"passed":21,"plan":"host","seed":1765196400123456789,"steps":22,"stop":"","verdict":"pass"}
```

`--seed` with the `seed` of that line plays a solo run again, the same moves in the same games
(`TestActorSeedRepeats`). Three games do not repeat, and the test leaves them out: Chess (levels 5 to 8 think
until a time limit and keep what they learned from move to move), Sudoku race (the tablet fills its grid by
the clock) and Poker (every deal is shuffled with crypto randomness, so that no seed shows the cards). A run
with one of them may differ there; every other solo game repeats.

`verdict` is `pass`, `fail` (a step failed, or none passed) or `stopped` (`stop` says `max-minutes` or `signal`).
A step the stop cuts short is no fault: it goes to stderr, not into the report.
The exit status: 0 pass, 1 fail, 2 usage, 3 stopped. The report holds no table code and no key: codes and long
numbers read `******`, the room's address reads "the room". `GAMESPAPER_ACTOR_TRACE=1` writes every message to
stderr, cleaned the same way.

## The desk's runner

`tools/actor-run` starts two actors and prints one table. It copies nothing: the app must be installed where it
runs. Each device is an SSH name or `local` (this PC, with `dist/pc/gamespaper/backend/entry`). It works with
BusyBox sh, sed and awk.

```
tools/actor-run --plan solo TABLET                      # one tablet alone
tools/actor-run --room HOST:PORT TABLET local           # the tablet hosts, this PC is the guest
tools/actor-run TABLET1 TABLET2                         # two tablets: the lobby games, then poker by code
tools/actor-run --plan code TABLET1 TABLET2             # every room game by table code
tools/actor-run --room HOST:PORT local local           # two actors on this PC
```

The table has one line per game: the host's result, the guest's result and the time. The reports stay in
`actor-reports/<time>/`, one `.jsonl` and one `.err` per actor and plan. Table codes go from the host to the guest
through a pipe and are not written to the folder. Exit 0 only when every actor passed. Ctrl-C stops both
actors; they end their tables and leave the lobby.

The room must be on: on a tablet the actor starts it through the settings' start URL, as the screen does.

## An actor on the real screen (design, not built)

The question: can a test drive the real Games screen on the tablet, the QML pages and not only the helper?

What exists. AppLoad starts an app when the person taps it in AppLoad's list. AppLoad has a QML call
(`AppLoadLauncher.launchApplication`) for code that runs inside the system's screen program. AppLoad offers no
command, file or socket that starts an app from outside. So nothing can start the Games screen without a tap.
The only way would be a patch to the system's screen program that watches for a trigger, and the brief forbids
that: it is a listener and an outside trigger.

The design, if it is ever built:

1. The person taps Games, as always.
2. At start the helper looks for one order file, for example `/home/root/.cache/gamespaper-actor-order`. The
   helper takes it only if it is a plain file owned by root with mode 0600, not a link, at most 1 KB, and younger
   than 10 minutes. It removes the file before the first step, also when the order is bad. One file, one run.
3. The order names a plan and games, as `--actor` does. The helper switches to a temp data folder, so saves,
   settings and name stay untouched.
4. A QML actor (`shell/Actor.qml`, loaded only when the helper says so) calls the screen parts' own handlers:
   the same functions the buttons call, never touch events of the input device and never screen pictures.
5. It writes a text report next to the order file (root only), then closes the app.

Risks:

- New attack surface: a file that makes the app act. On this tablet only root writes there, and root can do
  anything already; still, the code ships to every tablet.
- A stale or forgotten order would play while the person holds the tablet. The age limit and the single use
  narrow it; they do not remove it.
- The handlers are not functions today. Several hundred tap handlers sit inline in the game pages, one page per
  game (`onClicked` and the like). Calling them needs each page refactored into named functions. That touches every game screen,
  and a fault there would reach the person.
- The temp data folder needs a second start path in the helper. A fault there could write into the real folder.
- The screen actor would still not prove what a finger proves: hit areas, sizes, the refresh of e-ink.

The decision: not built. It adds attack surface (step 2) and a second data path (step 3) to the app on every
tablet. The emulator could test it, but the refactor of every game page is a larger change than the test is worth.
What a screen test needs today, the emulator gives: `tools/emulate.sh click`, `shot` and `log` drive the real
QML pages on the PC, with no change in the app.
