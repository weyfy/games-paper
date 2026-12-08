# The screen's refresh

An e-ink panel keeps a faint ghost of what it showed before when an area changes from one picture to another
in a quick update. A full-screen refresh removes the ghost, but it flashes the whole screen for about a second
(docs/colour.md). Games keeps the whole screen calm and cleans only the area that changes, once, when it changes.

Three rules make that work. All three live in shared places, so a game follows them by using the shell.

## 1. Only the changed items draw again

The helper sends a new view after each move. A `Repeater` whose model is a list from that view makes every item
new at each view, so the whole area draws again, changed or not: a 400 by 100 area for one changed square of
four, in a Qt test. So a Repeater over the view counts its items, and each item reads its own entry:

```qml
Repeater {
    id: rep1; readonly property var items: page.v ? page.v.cards : []
    model: items.length
    Rectangle {
        readonly property var modelData: rep1.items[index]
        ...
    }
}
```

The items stay when a view comes; an item whose look did not change does not draw at all (100 by 100 for the
one changed square in the same test).

A count keeps the items only while the count stays. When it changes, Qt makes every item of the Repeater new:
in the emulator one move in Free cells dropped five cards of a column and made four new. A list whose length
changes in play (a pile of cards, the throws of a turn) keeps rows instead: a `ListModel` that grows and
shrinks only at its end, so a move makes new only the items that came and drops only those that went.

```qml
Repeater {
    id: rep2; readonly property var items: pile.cards
    readonly property int n: items.length
    onNChanged: fit()
    Component.onCompleted: fit()
    function fit() {
        while (rows.count > n) rows.remove(rows.count - 1)
        while (rows.count < n) rows.append({ row: rows.count })
    }
    model: ListModel { id: rows }
    Card { readonly property var modelData: rep2.items[index]; ... }
}
```

Used by `shell/solo/SoloTable.qml` (the cards of each pile) and `shell/dice/RaceTrack.qml` (the throws of a
turn). A count stays right where the length changes only with a new game or a setting (seats, lanes, the
target frames of a pick).

`helper/keepdraw_test.go` fails on a Repeater whose model reads the view and is neither a count nor kept rows.

## 2. A picture that changes in place draws from black (`shell/Clean.qml`)

`Clean` lies on top of an area and follows what the area shows (`look`). When `look` changes, the area is black
once for 300 ms, then shows its new picture. The panel draws the new picture from black, so no ghost of the old
one stays; the rest of the screen does not move. It is one single-shot timer per change: nothing runs while
nothing changes, and nothing repeats.

Used by:

| Where | `look` | Games |
|---|---|---|
| `games/pairs/Page.qml`, each card | the card's picture | Pairs |
| `shell/cards/Card.qml` | the card's face | Crazy eights, Sixty-six, Rummy, Go fish, War, Poker |
| `games/patience/Card.qml` | the card's face | Solitaire, Torch and deck; through `shell/solo/SoloTable.qml`: Spider, Free cells, Golf, Pyramid, Yukon, Clock patience |
| `shell/DieFace.qml` | the die's value | Backgammon, Ludo, Yacht, Snakes and ladders, Liar's dice, Harbour market (with the dice pad of `shell/DicePad.qml`); through `shell/dice/DiceFrame.qml`: Pig, Hundred, Ten thousand, Ship, captain and crew, Shut the box; the small dice of a turn in `shell/dice/RaceTrack.qml` (Pig, Hundred) |
| `games/fifteen/Page.qml`, each tile | the tile's number | Fifteen |
| `games/reversi/Page.qml`, each disc | the disc's colour | Reversi |
| `shell/KeyPad.qml`, the keys | the key page (abc, àé, 123) and capitals or small letters | The tablet's name (`shell/NameSheet.qml`, Together); the two names for tonight's sheet (`shell/PairSheet.qml`) |
| `shell/Rosette.qml` | the stars and the ring's colour | The end card of every game after a win (`shell/EndCard.qml`, `shell/DuoEnd.qml`) |

An area that was black within the last 300 ms (the touch answer) is clean already and gets no second step.
A new item (a card dealt, a die rolled onto an empty tray) shows at once: it draws on paper, not over an old
picture.

## 3. The touch answer is black, and stays black until the answer

While a finger is down the area uses the fast mode, and the pressed thing turns black (`Theme.pressed`). In
Pairs the pressed card (and, while a miss is on show, the two miss cards) stays black after the finger lifts,
until the helper's next view is on screen, so the new face draws from black. If no view comes (an error), the
cards show again after 2 s.

## 4. A Canvas paints when its look changes, and only then

Each Canvas names what it shows in one string, `look`: its kind, its colour, its value and its size. It paints
on `onLookChanged: requestPaint()` and nowhere else: no timer, no `onWidthChanged`, no signal of the page. A
page at rest paints nothing; a turn of the tablet changes the size, so each drawing paints once.

```qml
Canvas {
    readonly property string look: tone + " " + s + " " + width + "x" + height
    onLookChanged: requestPaint()
    onPaint: { ... }
}
```

The pen is the one kept case: the line under the pen (`shell/PenPad.qml`, `live`) and the sheet of the pen test
(`games/pentest/Page.qml`) paint each piece of a stroke as the pen moves. `helper/canvas_test.go` fails on a
Canvas without `look` and on any other `requestPaint`; its list `canvasKept` names the kept lines and why.

## What is a guess

The emulator shows the black step and that only the changed items redraw. How long the panel needs to clear a
ghost is a guess: 300 ms is a little more than one quick black-and-white update. If a faint ghost stays on the
tablet, raise `time` in `Clean.qml`; if the step feels slow, lower it. **Redraw** in the bar stays the full
clean refresh, on request only.
