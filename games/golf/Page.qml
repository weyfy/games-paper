import QtQuick
import "../../shell/solo"

// Golf: seven columns of five cards, the stock and the waste under them. The columns take the free height: a
// covered card shows up to 0.8 of itself, its whole sign, and the step stays the same as the column empties.
SoloTable {
    id: page
    title: "Golf"
    levels: [[1, "Classic: nothing on a king"], [2, "Ranks go round"]]
    sureLevels: [2]
    help: "Tap a column's card when it is one up or down from the waste. Tap the stock for a new card."
    cw: Math.min(Math.round(210 * u), Math.floor((boardW - 8 * gap) / 7), Math.floor((boardH - 2 * gap) / 3.3 / 1.4))
    readonly property int x0: Math.round((boardW - 7 * cw - 6 * gap) / 2)
    readonly property int step: Math.max(Math.round(ch * 0.3), Math.min(Math.round(ch * 0.8), Math.floor((boardH - 2 * gap - 2 * ch) / 4)))
    stepMax: step / ch
    readonly property int colH: ch + 4 * step
    function colX(i) { return x0 + i * (cw + gap) }
    placeName: (p) => p === "s" ? "the stock" : p === "w" ? "the waste" : "column " + (Number(p.slice(1)) + 1)
    lay: function (n, v) {
        if (n === "s") return { x: colX(0), y: topY + colH + 2 * gap, mode: "stock" }
        if (n === "w") return { x: colX(2), y: topY + colH + 2 * gap, mode: "fan" }
        return { x: colX(Number(n.slice(1))), y: topY, mode: "col", h: colH }
    }
}
