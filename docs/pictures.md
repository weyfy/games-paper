# Game pictures

Each game has a small picture, a kind of logo: `games/<id>/tile.svg`, drawn by hand. The colour test page has
one too: `tools/pics/colours.svg`. It shows in these places, each at a size drawn for it:

| Place | Size | Part |
|---|---|---|
| The list: the game's card, left of its name and blurb | 144 px | `shell/ListPage.qml` |
| The New sheet: at its head, left of its title | 96 px | `shell/Sheet.qml` (`pic`), via `WhoSheet.qml`, `TableSetup.qml` or the game's page |
| The rule book: each game's tile; the rules page's head | 96 px | `shell/RuleBook.qml`, `shell/RulesPage.qml` |
| Playing together: the question ("Anna invites you") and the asker's card ("Waiting for Ben …") | 96 px | `shell/InviteCard.qml`, `shell/WaitCard.qml` |
| The room's browser pages: the first card's heading | 48 px, the SVG | `room/web/index.html`, `room/web/poker.html` |

On the tablet a picture sits on whole pixels: each place puts it at a whole x and y and the cards around it are
placed with `Math.floor`, not `anchors.centerIn`, which may land on a half pixel. The picture brings no
animation and no timer: it is loaded once with its page and costs nothing while the page rests.

Shots of each place, every pixel: the list `docs/screenshots/list*.png` (every tab, upright and `-side`), the
New sheet `newsheet.png` and `together-who.png`, the rule book `rulebook.png` and `rulebook-side.png`, the
rules head `pics-rules-side.png`, the question `together-invite.png` and the asker's card `together-wait.png`,
the room's pages `room-first.png`, `room-first-phone.png` and `poker-web-first.png`.

## The family rules

All pictures follow the same rules, so they look like one set.

- View box `0 0 96 96`. Nothing is drawn outside 8 to 88 (a margin of 8); a board fills 10 to 86 or 12 to 84.
- One clear object, or one object with a small helper (a die, a pen, a fish). No scene, no background.
- Strokes are ink (`#000`), 4 wide, with round joins and caps. A glyph (a digit or letter) has stroke 5.
- Corners: a rectangle has radius 6; a bar thinner than 16 has radius 2.
- At most three palette colours (from `shell/Theme.qml`) plus ink and paper (white).
- It must read with colour off. Red, blue and green turn the same grey, so meaning comes from shape, ink
  outlines and light against dark, never from hue alone.
- No text. A single letter or digit is fine where the game is about letters or digits.
- Coordinates are even numbers where possible, so edges land on whole pixels at 96, 144 and 240 px.
- Shared parts: a die is a 36 to 38 square with pips of radius 4; a card is 36 by 52 with radius 6 and a blue
  back; suits are filled shapes without stroke (hearts red, spades ink); pieces are circles of radius 6 to 8
  with an ink outline.
- Own drawings only: nothing from a commercial game, no brand look. Poker shows cards and plain round chips,
  no money sign or money word.

## Sizes and sharpness

`tools/make-pictures.sh` draws each picture at each size the shell shows it: 96 px (New sheet, rule book, rules
head, the question) and 144 px (list card), in colour and in 16 greys for colour off. `shell/GamePic.qml` shows the largest drawn size that
fits, at its own size: QML never scales a picture. A game without a picture shows its first letter in a
round frame.

The PNG files hold image chunks only. `games/<id>/tile.sha256` holds the hash of the source they were drawn
from; `helper/pictures_test.go` fails when a game of `games.list` has no picture, or a source changed after its
PNG files were drawn; the export that makes the public copy fails when a picture
file of a listed game is missing from its copy, and when a PNG holds metadata. The tool also copies each source to `room/web/pics/<id>.svg` for the room, and draws the
sheet `docs/screenshots/pictures.png` with every picture at 96 and 240 px, in colour and grey; the sheet is written
with 8 bits a channel and stays under 1,000,000 bytes (the lint refuses a picture over 1 MB; the tool fails above it;
`helper/backs_test.go` fails when the sheet in the repository is larger).

## Court figures and card backs

The cards are drawn in QML, not from picture files, so they are sharp at every size a page gives them.

- `shell/cards/Court.qml` draws the figure of a jack, queen or king as a path at the item's own size: a jack in a
  cap with a feather, a queen with long hair and a low crown, a king with a tall crown, a beard and a fur collar.
  Each wears a robe in a light fill of its suit with a white panel that holds the suit sign; ink outlines carry
  the shapes, so the three read apart in 16 greys and with colour off. `shell/cards/Card.qml` shows it right of
  the corner strip (rank and suit stay in the strip); `games/patience/Card.qml` shows it under the corner.
- `shell/cards/Back.qml` draws the two other backs: `stripes` (white bands on red) and `checks` (a white
  checkerboard on green). `Card.back` picks one: `lattice` (the default, blue), `stripes` or `checks`. Each is
  white on one solid ground, so it reads in grey. Settings has the choice "Card backs" (`Prefs.cardBack`); it
  holds for the shell cards and the patience cards. A value that is none of the three draws the lattice
  (`Theme.backKind`). `helper/backs_test.go` fails when a page sets `back` to anything else.
- Both are Canvas items that paint once when their size or look changes, inside a Loader that is active only
  when the card shows them; the card face keeps its `Clean`.

Shots: `docs/screenshots/cards-court.png` (every court card on the shell and patience cards, large and small,
with `-side` and `-off`) and `cards-backs.png` (the three backs at three sizes and in a fan, with `-side` and
`-off`). Both pages are scratch scenes drawn with `qml6`, not pages of the app.

## The Pairs cards

Pairs shows its own card art: `games/pairs/art/<set>/<nn>-<name>.svg`, one animal per picture in the helper's
order, and `back.svg` for the card back. The set `animals` has 18 (a cat, a rabbit, an owl, a fish, a snail, a
turtle, a ladybird, a bee, a butterfly, a frog, a mouse, an elephant, a duck, a pig, a hedgehog, a whale, a crab
and a sheep). They follow the family rules above, with these additions:

- The animal fills about 80 of the 96: it is the whole card face.
- Each animal has an outline of its own (ears, shell, wings, legs), so two animals never differ by colour only.
- Flat fills from the palette, no gradient; eyes are ink dots of radius 3 or more, no line thinner than 4.

`tools/make-pictures.sh` draws them at the four sizes a card shows (152, 184, 232 and 280 px), in colour and grey;
the page shows the largest that fits the card, unscaled. `games/pairs/art/<set>.sha256` holds the sources' hashes,
and `games/pairs/art_test.go` fails when an animal, a size or a hash is missing or old.

To add or change a picture: draw `games/<id>/tile.svg` by these rules, run `tools/make-pictures.sh sheet` and
look at the sheet, then run `tools/make-pictures.sh` and commit the results.
