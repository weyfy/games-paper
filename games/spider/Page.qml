import QtQuick
import "../../shell/solo"

// Spider: ten columns. Upright the stock and the eight finished runs stand in a row above the columns; on its
// side they stand beside the tools, and the columns take the whole height. A column is at least 140 px wide.
SoloTable {
    id: page
    title: "Spider"
    levels: [[1, "One suit"], [2, "Two suits"], [4, "Four suits"]]
    levelTitle: "Suits"
    help: "Tap the stock to deal ten cards. Hold a card, then tap a column, or drag it."
    cw: Math.min(Math.round(205 * u), Math.floor((boardW - 11 * gap) / 10))
    readonly property int x0: Math.round((boardW - 10 * cw - 9 * gap) / 2)
    readonly property int fanY: Math.round(ch * 0.24)
    toolsTop: land ? 7 * fanY + ch + gap : 0
    function colX(i) { return x0 + i * (cw + gap) }
    placeName: (p) => p === "s" ? "the stock" : p[0] === "f" ? "a finished run" : "column " + (Number(p.slice(1)) + 1)
    lay: function (n, v) {
        const i = Number(n.slice(1))
        if (land) {
            const sx = width - toolsW + Math.round(20 * u)
            if (n === "s") return { x: sx, y: topY, mode: "stock" }
            if (n[0] === "f") return { x: sx + cw + gap, y: topY + i * fanY, mode: "top" }
            return { x: colX(i), y: topY, mode: "col", h: boardH }
        }
        if (n === "s") return { x: colX(0), y: topY, mode: "stock" }
        if (n[0] === "f") return { x: colX(2 + i), y: topY, mode: "top" }
        return { x: colX(i), y: topY + ch + gap, mode: "col", h: boardH - ch - gap }
    }
}
