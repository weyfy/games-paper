import QtQuick
import "../../shell"

// The sign of a kind of card in Mystery cards, as a path in a unit square, so that no picture file is needed.
// Each sign has a black outline: the shape alone names the kind when colour is off.
//   who:   a sailor, a head under a cap and shoulders (red with colour)
//   where: a ship's hull with a mast and a flag (blue with colour)
//   what:  a crate with its boards (green with colour)
//   key:   the lighthouse key, for the answer
Canvas {
    id: c
    property string kind: "who"
    readonly property color tone: !Theme.on ? Theme.grey1 : kind === "who" ? Theme.rose : kind === "where" ? Theme.sky
        : kind === "what" ? Theme.mint : Theme.yellow
    // Paint again only when what it shows changes (docs/refresh.md).
    readonly property string look: kind + " " + tone + " " + width + "x" + height
    onLookChanged: requestPaint()
    antialiasing: true
    onPaint: {
        const g = getContext("2d")
        g.reset()
        const s = Math.min(width, height)
        if (s <= 0) return
        g.translate((width - s) / 2, (height - s) / 2)
        g.scale(s, s)
        g.lineJoin = "round"; g.lineCap = "round"
        g.lineWidth = Math.max(0.05, 3 / s)
        g.strokeStyle = Theme.ink
        g.fillStyle = tone
        const fillStroke = () => { g.fill(); g.stroke() }
        if (kind === "who") {
            g.beginPath() // the shoulders
            g.moveTo(0.14, 0.94); g.bezierCurveTo(0.14, 0.62, 0.86, 0.62, 0.86, 0.94); g.closePath(); fillStroke()
            g.beginPath() // the head
            g.arc(0.5, 0.42, 0.2, 0, Math.PI * 2); fillStroke()
            g.fillStyle = Theme.ink // the cap
            g.beginPath()
            g.moveTo(0.28, 0.32); g.bezierCurveTo(0.3, 0.1, 0.7, 0.1, 0.72, 0.32); g.lineTo(0.8, 0.34); g.lineTo(0.28, 0.34)
            g.closePath(); fillStroke()
        } else if (kind === "where") {
            g.beginPath() // the mast and the flag
            g.moveTo(0.5, 0.62); g.lineTo(0.5, 0.08); g.stroke()
            g.beginPath(); g.moveTo(0.5, 0.1); g.lineTo(0.8, 0.2); g.lineTo(0.5, 0.3); g.closePath(); fillStroke()
            g.beginPath() // the hull
            g.moveTo(0.06, 0.6); g.lineTo(0.94, 0.6); g.lineTo(0.78, 0.86); g.lineTo(0.22, 0.86); g.closePath(); fillStroke()
            g.beginPath() // the water
            g.moveTo(0.06, 0.95); g.bezierCurveTo(0.2, 0.88, 0.3, 1.0, 0.5, 0.95); g.bezierCurveTo(0.7, 0.88, 0.8, 1.0, 0.94, 0.95)
            g.stroke()
        } else if (kind === "what") {
            g.beginPath() // the crate
            g.rect(0.12, 0.2, 0.76, 0.7); fillStroke()
            g.beginPath() // its boards
            g.moveTo(0.12, 0.43); g.lineTo(0.88, 0.43); g.moveTo(0.12, 0.67); g.lineTo(0.88, 0.67)
            g.moveTo(0.12, 0.2); g.lineTo(0.88, 0.9)
            g.stroke()
        } else {
            g.beginPath() // the bow of the key
            g.arc(0.3, 0.5, 0.18, 0, Math.PI * 2); fillStroke()
            g.fillStyle = Theme.paper
            g.beginPath(); g.arc(0.3, 0.5, 0.07, 0, Math.PI * 2); fillStroke()
            g.fillStyle = tone
            g.beginPath() // the shaft and the bit
            g.moveTo(0.48, 0.45); g.lineTo(0.92, 0.45); g.lineTo(0.92, 0.7); g.lineTo(0.82, 0.7); g.lineTo(0.82, 0.55)
            g.lineTo(0.74, 0.55); g.lineTo(0.74, 0.66); g.lineTo(0.66, 0.66); g.lineTo(0.66, 0.55); g.lineTo(0.48, 0.55)
            g.closePath(); fillStroke()
        }
    }
}
