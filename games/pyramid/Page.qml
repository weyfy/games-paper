import QtQuick
import "../../shell/solo"

// Pyramid: seven rows, each over the row above from 0.36 to 0.7 of its height down (rowY): every card shows its top
// strip with rank and suit, more of it where the page has room. Under it the stock, the drawn card, the waste and the cards taken out.
SoloTable {
    id: page
    title: "Pyramid"
    levels: [[1, "Classic: one pass, all 52 out"], [2, "Three passes, clear the pyramid"]]
    sureLevels: [2]
    tapChooses: true
    help: "Tap two cards that make 13, or a king. Tap the stock to draw. Hold a card, then tap its partner."
    cw: Math.min(Math.round(205 * u), Math.floor((boardW - 8 * gap) / 7), Math.floor((boardH - 2 * gap) / 4.16 / 1.4))
    // Each row lies over the one above from at least 0.36 of a card down, more where the page has free height
    // (upright the width sets the card size), up to 0.7, so the pyramid and the row under it fill the board.
    readonly property int rowY: Math.max(Math.round(ch * 0.36), Math.min(Math.round(ch * 0.7), Math.floor((boardH - 2 * ch - 2 * gap) / 6)))
    readonly property int x0: Math.round((boardW - 7 * cw - 6 * gap) / 2)
    readonly property int lowY: topY + 6 * rowY + ch + 2 * gap
    function colX(i) { return x0 + i * (cw + gap) }
    function rowOf(i) { let r = 0; while ((r + 1) * (r + 2) / 2 <= i) r++; return r }
    placeName: function (p) {
        if (p === "s") return "the stock"
        if (p === "h") return "the drawn card"
        if (p === "w") return "the waste"
        if (p === "o") return "the cards out"
        const i = Number(p.slice(1)), r = rowOf(i)
        return "card " + (i - r * (r + 1) / 2 + 1) + " of row " + (r + 1)
    }
    emptyText: (p) => p === "o" ? "Out" : ""
    lay: function (n, v) {
        if (n === "s") return { x: colX(0), y: lowY, mode: "stock" }
        if (n === "h") return { x: colX(1), y: lowY, mode: "top" }
        if (n === "w") return { x: colX(2), y: lowY, mode: "fan" }
        if (n === "o") return { x: colX(6), y: lowY, mode: "top" }
        const i = Number(n.slice(1)), r = rowOf(i), j = i - r * (r + 1) / 2
        return { x: Math.round(x0 + (6 - r) * (cw + gap) / 2 + j * (cw + gap)), y: topY + r * rowY, mode: "blank" }
    }
}
