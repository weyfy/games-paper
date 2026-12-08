import QtQuick
import ".."

// A drawn card back, inside the card's inner frame; the card's own colour is the ground (Card.qml, `back`).
// stripes: broad white bands that fall to the right. checks: a white checkerboard of four columns.
// Both are white on a solid ground, so they read in 16 greys and with colour off. Drawn at the item's own size,
// on whole pixels where the shapes are straight.
Canvas {
    id: c
    property string kind: "stripes"
    property int corner: 8
    property int line: 2
    readonly property string look: kind + width + "x" + height + corner + line
    antialiasing: true
    onLookChanged: requestPaint()
    onPaint: {
        const g = getContext("2d")
        g.reset()
        if (width <= 0 || height <= 0) return
        const w = width, h = height, half = line / 2
        g.save()
        g.beginPath(); g.roundedRect(half, half, w - line, h - line, corner, corner); g.clip()
        g.fillStyle = Theme.paper
        if (kind === "stripes") {
            const band = Math.max(3, Math.round(w * 0.1)), step = band * 2
            for (let x = -h; x < w + h; x += step) {
                g.beginPath()
                g.moveTo(x, 0); g.lineTo(x + band, 0); g.lineTo(x + band + h, h); g.lineTo(x + h, h)
                g.closePath(); g.fill()
            }
        } else if (kind === "checks") {
            const cols = 4, sq = Math.floor(w / cols)
            const rows = Math.ceil(h / sq), x0 = Math.round((w - cols * sq) / 2), y0 = Math.round((h - rows * sq) / 2)
            for (let r = 0; r < rows; r++)
                for (let k = 0; k < cols; k++)
                    if ((r + k) % 2 === 0) g.fillRect(x0 + k * sq, y0 + r * sq, sq, sq)
        }
        g.restore()
        g.lineWidth = line
        g.strokeStyle = Theme.paper
        g.beginPath(); g.roundedRect(half, half, w - line, h - line, corner, corner); g.stroke()
    }
}
