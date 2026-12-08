import QtQuick
import ".."

// A hand of cards as kept rows (docs/refresh.md, rule 1): each card keeps its own item and its place (a slot)
// while it stays in the hand. A played card leaves a gap, and the other cards do not draw again; a card that
// comes in fills the first gap. A new deal (no card in common with the hand before), more cards than places, half
// the places empty, or `fill: false` with a new card or a new order lays the hand out anew in the view's order:
// one redraw of the whole hand.
// The layout is the one of Hand.qml: up to 10 places in a row, else two or three rows, each card over the next
// so its left strip stays in sight. `picked`, `dims`, `lastIndex` and the tap name places in `cards`.
Item {
    id: hand
    property var cards: []       // faces, as the view sends them (a face may come twice: two packs)
    property var picked: []      // indexes in cards of selected cards
    property var dims: []        // indexes in cards of cards that can not be played now
    property int lastIndex: -1   // a card to mark as just taken
    property var lastIndexes: [] // more cards to mark as just taken
    property bool active: true
    property bool fill: true     // a new card fills a gap; false: a new card lays the hand out anew
    property bool backs: false   // draw backs only (the other player's fan); a tap gives the place
    property real u: 1
    property real maxCard: 210 * u
    property int minSlots: 0     // keep at least this many places (a hand that grows in play)
    property string emptyText: "" // a hand with no card: a grey frame with these words, so no paper band is left
    signal tapped(int index, string face)

    // The places of the layout; they change only with a new layout.
    property int slots: 1
    // map[row] is the index in cards of the model's row; it is set at each sync.
    property var map: []

    readonly property int n: slots
    readonly property real gap: Math.round(12 * u)
    readonly property real lift: 0.12
    readonly property real strip: 0.36
    function cardFor(r) {
        const per = Math.max(1, Math.ceil(n / r))
        const byWidth = width / (1 + strip * (per - 1))
        const byHeight = (height - gap * (r - 1)) / (r * 1.42 * (1 + lift))
        return Math.min(maxCard, byWidth, byHeight)
    }
    readonly property int rowCount: {
        let best = 1, size = 0
        for (let r = 1; r <= 4; r++) {
            const s = cardFor(r)
            if (s > size + 0.5) { best = r; size = s }
        }
        return best
    }
    readonly property int perRow: Math.max(1, Math.ceil(n / rowCount))
    readonly property int cw: Math.floor(cardFor(rowCount))
    readonly property int ch: Math.round(cw * 1.42)
    readonly property real step: perRow <= 1 ? 0 : Math.min(cw + gap, (width - cw) / (perRow - 1))

    onCardsChanged: sync()
    Component.onCompleted: sync()

    // sync keeps every row whose face is still in the hand, drops the others, and gives new cards a gap.
    function sync() {
        const cs = cards || []
        const used = []                         // used[j]: card j of the view has a row
        const keep = []                         // rows that stay
        for (let r = 0; r < rows.count; r++) {
            const f = rows.get(r).face
            let j = -1
            for (let k = 0; k < cs.length; k++)
                if (!used[k] && cs[k] === f) { j = k; break }
            keep.push(j)
            if (j >= 0) used[j] = true
        }
        const kept = keep.filter(j => j >= 0).length
        let fresh = 0
        for (let k = 0; k < cs.length; k++) if (!used[k]) fresh++
        const free = []
        if (kept > 0) {
            const taken = {}
            for (let r = 0; r < rows.count; r++) if (keep[r] >= 0) taken[rows.get(r).slot] = true
            for (let s = 0; s < slots; s++) if (!taken[s]) free.push(s)
        }
        // Without fill the kept cards must stand in the view's order (a mix changes it). A hand that lost half
        // its places lays out anew, with bigger cards.
        const pairs = []
        for (let r = 0; r < rows.count; r++) if (keep[r] >= 0) pairs.push([rows.get(r).slot, keep[r]])
        pairs.sort((a, b) => a[0] - b[0])
        let ordered = true
        for (let i = 1; i < pairs.length && !fill; i++) if (pairs[i][1] < pairs[i - 1][1]) ordered = false
        const shrunk = slots > 4 && cs.length * 2 <= slots
        if (kept === 0 || !ordered || shrunk || (fresh > 0 && !fill) || fresh > free.length) {
            rows.clear()
            slots = Math.max(1, cs.length, minSlots)
            const m = []
            for (let k = 0; k < cs.length; k++) { rows.append({ face: cs[k], slot: k }); m.push(k) }
            map = m
            return
        }
        for (let r = rows.count - 1; r >= 0; r--) if (keep[r] < 0) { rows.remove(r); keep.splice(r, 1) }
        let next = 0
        for (let k = 0; k < cs.length; k++) {
            if (used[k]) continue
            rows.append({ face: cs[k], slot: free[next++] })
            keep.push(k)
        }
        map = keep
    }

    Repeater {
        model: ListModel { id: rows }
        Card {
            id: c
            readonly property int idx: index < hand.map.length ? hand.map[index] : -1
            readonly property int row: Math.floor(model.slot / hand.perRow)
            readonly property int col: model.slot % hand.perRow
            readonly property bool sel: !!hand.picked && hand.picked.indexOf(idx) >= 0
            u: hand.u
            face: hand.backs ? "" : model.face
            width: hand.cw; height: hand.ch
            x: Math.round((hand.width - (hand.cw + hand.step * (Math.min(hand.perRow, hand.n - row * hand.perRow) - 1))) / 2 + col * hand.step)
            y: Math.round(row * (hand.ch * (1 + hand.lift) + hand.gap) + (sel ? 0 : hand.ch * hand.lift))
            z: model.slot
            selected: sel
            dim: !!hand.dims && hand.dims.indexOf(idx) >= 0
            last: idx >= 0 && (hand.lastIndex === idx || !!hand.lastIndexes && hand.lastIndexes.indexOf(idx) >= 0)
            pressed: tap.pressed
            MouseArea {
                id: tap
                anchors.fill: parent
                enabled: hand.active && c.idx >= 0
                onClicked: hand.tapped(c.idx, hand.backs ? "" : model.face)
            }
        }
    }

    Rectangle {
        visible: hand.emptyText !== "" && hand.cards.length === 0
        anchors.fill: parent
        radius: Math.round(16 * hand.u); antialiasing: true
        color: Theme.grey1
        border.width: Theme.line; border.color: Theme.grey2
        Label {
            anchors.centerIn: parent
            font.bold: true; font.pixelSize: Math.round(Theme.title * hand.u)
            text: hand.emptyText
        }
    }
}
