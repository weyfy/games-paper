import QtQuick
import "../../shell/solo"

// Yukon: seven columns. Upright the four foundations stand above the right columns; on its side they stand two
// by two beside the tools, and the columns take the whole height.
SoloTable {
    id: page
    title: "Yukon"
    levels: [[1, "Yukon: other colour"], [2, "Russian: same suit"]]
    sureLevels: [1]
    help: "Hold any face-up card to move it with the cards on it, or drag it. Tap a card to send it home."
    cw: Math.min(Math.round(205 * u), Math.floor((boardW - 8 * gap) / 7))
    readonly property int x0: Math.round((boardW - 7 * cw - 6 * gap) / 2)
    toolsTop: land ? 2 * (ch + gap) : 0
    function colX(i) { return x0 + i * (cw + gap) }
    placeName: (p) => p[0] === "f" ? "its foundation" : "column " + (Number(p.slice(1)) + 1)
    emptyText: (p) => p[0] === "f" ? "A" : "K"
    lay: function (n, v) {
        const i = Number(n.slice(1))
        if (n[0] === "f") {
            if (land) return { x: width - toolsW + Math.round(20 * u) + (i % 2) * (cw + gap), y: topY + Math.floor(i / 2) * (ch + gap), mode: "top" }
            return { x: colX(3 + i), y: topY, mode: "top" }
        }
        const y = land ? topY : topY + ch + gap
        return { x: colX(i), y: y, mode: "col", h: boardH - (y - topY) }
    }
}
