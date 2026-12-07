import QtQuick
import "../../shell/solo"

// Clock patience: the twelve hours on a ring of five by three places (12 at the top, 6 at the bottom), the
// kings' pile in the middle with the card in hand beside it. At each hour the turned cards lie under its
// face-down pile and show their rank; an empty hour shows its rank as a word.
SoloTable {
    id: page
    title: "Clock patience"
    finishText: "Play all"
    lossWord: "The kings came first"
    dealHint: "Hint: tap the middle pile to turn its top card."
    help: "Tap the middle pile to start. Then tap the card in hand: it goes to its hour."
    readonly property real blockH: 1.6
    cw: Math.min(Math.round(205 * u), Math.floor((boardW - 6 * gap) / 5), Math.floor((boardH - 3 * gap) / 5.7 / 1.4))
    readonly property int pitchX: cw + Math.max(gap, Math.floor((boardW - 5 * cw) / 6))
    readonly property int x0: Math.round((boardW - 5 * cw - 4 * (pitchX - cw)) / 2)
    readonly property int pitchY: Math.round(ch * (blockH + 0.3)) + gap
    readonly property var names: ["A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"]
    // Hour h (1..12) -> [column, row, drop]: the corners of the ring sit lower, so it reads round.
    function hourSpot(h) {
        const m = { 10: [0, 0, 0.3], 11: [1, 0, 0.08], 12: [2, 0, 0], 1: [3, 0, 0.08], 2: [4, 0, 0.3], 3: [4, 1, 0],
            4: [4, 2, -0.3], 5: [3, 2, -0.08], 6: [2, 2, 0], 7: [1, 2, -0.08], 8: [0, 2, -0.3], 9: [0, 1, 0] }
        return m[h]
    }
    function blockAt(i) { // pile index 0..12 -> its top left
        if (i === 12) return Qt.point(x0 + 2 * pitchX, topY + pitchY + Math.round(0.3 * ch))
        const s = hourSpot(i + 1)
        return Qt.point(x0 + s[0] * pitchX, topY + s[1] * pitchY + Math.round(s[2] * ch) + Math.round(0.3 * ch))
    }
    placeName: function (p) {
        if (p === "h") return "the card in hand"
        const i = Number(p.slice(1))
        return i === 12 ? "the kings in the middle" : "hour " + (i + 1)
    }
    emptyText: (p) => p[0] === "u" ? names[Number(p.slice(1))] : ""
    lay: function (n, v) {
        if (n === "h") return { x: x0 + 3 * pitchX, y: topY + pitchY + Math.round(0.3 * ch), mode: "top" }
        const b = blockAt(Number(n.slice(1)))
        if (n[0] === "c") return { x: b.x, y: b.y, mode: "stock" }
        return { x: b.x, y: b.y + Math.round(0.6 * ch), mode: "top" }
    }
}
