import QtQuick
import "../../shell/solo"

// Free cells: the cells on the left and the four foundations on the right above eight columns. The card size
// lets a column of 19 cards fit at the smallest offset (a quarter card per card), upright and on its side.
SoloTable {
    id: page
    title: "Free cells"
    levels: [[4, "Four cells"], [3, "Three cells"], [2, "Two cells"]]
    levelTitle: "Cells"
    numbered: true
    help: "Tap a card to send it home or to a free place. Hold a card, then tap a place, or drag it."
    cw: Math.min(Math.round(205 * u), Math.floor((boardW - 9 * gap) / 8), Math.floor((boardH - gap) / 6.32 / 1.4))
    readonly property int x0: Math.round((boardW - 8 * cw - 7 * gap) / 2)
    function colX(i) { return x0 + i * (cw + gap) }
    placeName: (p) => p[0] === "c" ? "a cell" : p[0] === "f" ? "its foundation" : "column " + (Number(p.slice(1)) + 1)
    emptyText: (p) => p[0] === "f" ? "A" : ""
    lay: function (n, v) {
        const i = Number(n.slice(1))
        if (n[0] === "c") return { x: colX(i), y: topY, mode: "top" }
        if (n[0] === "f") return { x: colX(4 + i), y: topY, mode: "top" }
        return { x: colX(i), y: topY + ch + gap, mode: "col", h: boardH - ch - gap }
    }
}
