import QtQuick
import ".."

// A hand of cards in rows. Up to 10 cards lie side by side; more take two or three rows, each card overlapping
// the next so that its left strip (rank and suit) stays in sight. The layout picks the row count that gives
// the largest cards. A selected card stands higher and has a heavy frame. A tap gives the card's index.
Item {
    id: hand
    property var cards: []      // faces, as the view sends them
    property var picked: []     // indexes of selected cards
    property var dims: []       // indexes of cards that can not be played now
    property int lastIndex: -1  // a card to mark as just taken
    property var lastIndexes: [] // more cards to mark as just taken
    property bool active: true  // taps are taken
    property real u: 1
    property real maxCard: 210 * u // the widest a card gets
    signal tapped(int index, string face)

    readonly property int n: Math.min(cards ? cards.length : 0, 60)
    readonly property real gap: Math.round(12 * u)
    readonly property real lift: 0.12 // a selected card stands this share of its height higher
    readonly property real strip: 0.36 // the visible part of a card under the next one
    function cardFor(rows) {
        const per = Math.max(1, Math.ceil(n / rows))
        const byWidth = width / (1 + strip * (per - 1))
        const byHeight = (height - gap * (rows - 1)) / (rows * 1.42 * (1 + lift))
        return Math.min(maxCard, byWidth, byHeight)
    }
    readonly property int rows: {
        let best = 1, size = 0
        for (let r = 1; r <= 4; r++) {
            const s = cardFor(r)
            if (s > size + 0.5) { best = r; size = s }
        }
        return best
    }
    readonly property int perRow: Math.max(1, Math.ceil(n / rows))
    readonly property int cw: Math.floor(cardFor(rows))
    readonly property int ch: Math.round(cw * 1.42)
    readonly property real step: perRow <= 1 ? 0 : Math.min(cw + gap, (width - cw) / (perRow - 1))
    readonly property real rowWidth: cw + step * (perRow - 1)

    Repeater {
        model: hand.n
        Card {
            readonly property int row: Math.floor(index / hand.perRow)
            readonly property int col: index % hand.perRow
            readonly property int inRow: Math.min(hand.perRow, hand.n - row * hand.perRow)
            readonly property bool sel: hand.picked && hand.picked.indexOf(index) >= 0
            u: hand.u
            face: hand.cards[index]
            width: hand.cw; height: hand.ch
            x: Math.round((hand.width - (hand.cw + hand.step * (inRow - 1))) / 2 + col * hand.step)
            y: Math.round(row * (hand.ch * (1 + hand.lift) + hand.gap) + (sel ? 0 : hand.ch * hand.lift))
            z: index
            selected: sel
            dim: hand.dims && hand.dims.indexOf(index) >= 0
            last: hand.lastIndex === index || !!hand.lastIndexes && hand.lastIndexes.indexOf(index) >= 0
            pressed: tap.pressed
            MouseArea {
                id: tap
                anchors.fill: parent
                enabled: hand.active
                onClicked: hand.tapped(index, hand.cards[index])
            }
        }
    }
}
