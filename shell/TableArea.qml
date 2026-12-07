import QtQuick

// The layout of a table game: the tablet lies flat, the players sit at its sides. A square board in the middle;
// each side with players gets a strip between the board and the edge for that player's band and dice.
// `slot()` places an item in a strip, turned so that it faces the player of that side.
Item {
    id: a
    property real u: 1
    property var sides: ["near", "far"] // the sides with players
    property int strip: Math.round(300 * u)
    property int thin: Math.round(20 * u)
    property int gap: Math.round(16 * u)
    function th(s) { return sides.indexOf(s) >= 0 ? strip : thin }
    readonly property int boardSize: Math.max(0, Math.min(width - th("left") - th("right"), height - th("near") - th("far")))
    readonly property int bx: Math.round(th("left") + (width - th("left") - th("right") - boardSize) / 2)
    readonly property int by: Math.round(th("far") + (height - th("near") - th("far") - boardSize) / 2)
    // The rotation that turns an item to face the player at side s.
    function facing(s) { return ({ near: 0, left: 90, far: 180, right: 270 })[s] || 0 }
    // The depth of the strip at side s: from the edge to the board.
    function depth(s) {
        if (s === "near") return height - by - boardSize
        if (s === "far") return by
        if (s === "left") return bx
        return width - bx - boardSize
    }
    // Slot k of n along side s, `from` pixels from the outer edge and `thick` deep. The result {x, y, w, h, r}
    // places an item of w x h at x, y with rotation r. Slot 0 is at the player's left hand.
    function slot(s, k, n, from, thick) { return span(s, k, k, n, from, thick) }
    // Slots k0..k1 of n together: one place over several slots (a band and a dice pad side by side).
    function span(s, k0, k1, n, from, thick) {
        const across = s === "near" || s === "far"
        const along = across ? width - th("left") - th("right") : height - th("near") - th("far")
        const start = across ? th("left") : th("far")
        const len = along / Math.max(1, n)
        const off = start + (k0 + k1 + 1) * len / 2
        let cx, cy
        if (s === "near") { cx = off; cy = height - from - thick / 2 }
        else if (s === "far") { cx = width - off; cy = from + thick / 2 }
        else if (s === "left") { cx = from + thick / 2; cy = off }
        else { cx = width - from - thick / 2; cy = height - off }
        const w = Math.round((k1 - k0 + 1) * len - a.gap), h = Math.round(thick)
        return { x: Math.round(cx - w / 2), y: Math.round(cy - h / 2), w: w, h: h, r: a.facing(s) }
    }
}
