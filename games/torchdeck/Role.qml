import QtQuick
import "../../shell"

// The drawing of a card's role in Torch and deck, as a path in a unit square, so that no picture file is needed.
// Every drawing has a black outline: the shape alone names the role when colour is off.
//   monster: a horned head with eyes and teeth (red with colour)
//   trap:    jaws with spikes (violet with colour)
//   blade:   a sword (blue with colour)
//   oil:     a flask with a drop (yellow with colour)
//   flame:   one mark of the torch; `lit` false draws a burnt-out stub
Canvas {
    id: c
    property string kind: "monster"
    property bool lit: true
    readonly property color tone: !Theme.on ? (kind === "oil" ? Theme.paper : Theme.ink)
        : kind === "monster" || kind === "flame" ? Theme.red : kind === "trap" ? Theme.violet
        : kind === "blade" ? Theme.blue : Theme.yellow
    // Paint again only when what it shows changes (docs/refresh.md).
    readonly property string look: kind + " " + tone + (lit ? " lit " : " out ") + width + "x" + height
    onLookChanged: requestPaint()
    antialiasing: true
    onPaint: {
        const g = getContext("2d")
        g.reset()
        const s = Math.min(width, height)
        g.translate((width - s) / 2, (height - s) / 2)
        g.scale(s, s)
        g.lineJoin = "round"; g.lineCap = "round"
        g.lineWidth = Math.max(0.045, 3 / s)
        g.strokeStyle = Theme.ink
        g.fillStyle = tone
        const fillStroke = () => { g.fill(); g.stroke() }
        if (kind === "monster") {
            g.beginPath() // horns
            g.moveTo(0.2, 0.42); g.lineTo(0.08, 0.06); g.lineTo(0.36, 0.28)
            g.moveTo(0.8, 0.42); g.lineTo(0.92, 0.06); g.lineTo(0.64, 0.28)
            g.closePath(); fillStroke()
            g.beginPath() // the head
            g.moveTo(0.14, 0.45)
            g.bezierCurveTo(0.14, 0.18, 0.86, 0.18, 0.86, 0.45)
            g.lineTo(0.8, 0.78)
            g.bezierCurveTo(0.7, 0.96, 0.3, 0.96, 0.2, 0.78)
            g.closePath(); fillStroke()
            g.fillStyle = Theme.paper // eyes
            g.beginPath(); g.moveTo(0.26, 0.44); g.lineTo(0.44, 0.5); g.lineTo(0.28, 0.56); g.closePath(); fillStroke()
            g.beginPath(); g.moveTo(0.74, 0.44); g.lineTo(0.56, 0.5); g.lineTo(0.72, 0.56); g.closePath(); fillStroke()
            g.beginPath() // teeth
            g.moveTo(0.3, 0.68); g.lineTo(0.36, 0.8); g.lineTo(0.43, 0.68); g.lineTo(0.5, 0.8)
            g.lineTo(0.57, 0.68); g.lineTo(0.64, 0.8); g.lineTo(0.7, 0.68); g.closePath(); fillStroke()
        } else if (kind === "trap") {
            g.beginPath() // the lower jaw with spikes
            g.moveTo(0.06, 0.62); g.lineTo(0.94, 0.62); g.lineTo(0.86, 0.86); g.lineTo(0.14, 0.86); g.closePath(); fillStroke()
            g.beginPath()
            for (let i = 0; i < 5; i++) {
                const x = 0.12 + i * 0.17
                g.moveTo(x, 0.62); g.lineTo(x + 0.085, 0.3); g.lineTo(x + 0.17, 0.62)
            }
            g.closePath(); fillStroke()
            g.beginPath() // the spring
            g.moveTo(0.5, 0.86); g.lineTo(0.5, 0.97)
            g.moveTo(0.3, 0.97); g.lineTo(0.7, 0.97); g.stroke()
            g.beginPath() // the warning point
            g.arc(0.5, 0.12, 0.07, 0, 2 * Math.PI); g.fillStyle = Theme.ink; g.fill()
        } else if (kind === "blade") {
            g.beginPath() // the blade, point up and right
            g.moveTo(0.92, 0.08); g.lineTo(0.84, 0.3); g.lineTo(0.36, 0.72); g.lineTo(0.28, 0.64); g.lineTo(0.7, 0.16)
            g.closePath(); fillStroke()
            g.beginPath() // the guard
            g.moveTo(0.16, 0.6); g.lineTo(0.24, 0.52); g.lineTo(0.48, 0.76); g.lineTo(0.4, 0.84); g.closePath()
            g.fillStyle = Theme.ink; g.fill()
            g.beginPath() // the grip and the pommel
            g.moveTo(0.3, 0.7); g.lineTo(0.12, 0.88); g.lineWidth = Math.max(0.09, 6 / s); g.stroke()
            g.beginPath(); g.arc(0.1, 0.9, 0.06, 0, 2 * Math.PI); g.fill()
        } else if (kind === "oil") {
            g.beginPath() // the flask
            g.moveTo(0.4, 0.1); g.lineTo(0.6, 0.1); g.lineTo(0.6, 0.36)
            g.bezierCurveTo(0.9, 0.44, 0.92, 0.94, 0.5, 0.94)
            g.bezierCurveTo(0.08, 0.94, 0.1, 0.44, 0.4, 0.36)
            g.closePath(); fillStroke()
            g.beginPath() // the stopper
            g.rect(0.36, 0.04, 0.28, 0.08); g.fillStyle = Theme.ink; g.fill()
            g.beginPath() // a drop inside
            g.moveTo(0.5, 0.48); g.bezierCurveTo(0.62, 0.64, 0.64, 0.8, 0.5, 0.8)
            g.bezierCurveTo(0.36, 0.8, 0.38, 0.64, 0.5, 0.48); g.fill()
        } else if (kind === "flame") {
            if (lit) {
                g.beginPath()
                g.moveTo(0.5, 0.04)
                g.bezierCurveTo(0.62, 0.3, 0.86, 0.42, 0.84, 0.66)
                g.bezierCurveTo(0.82, 0.88, 0.66, 0.96, 0.5, 0.96)
                g.bezierCurveTo(0.34, 0.96, 0.18, 0.88, 0.16, 0.66)
                g.bezierCurveTo(0.14, 0.46, 0.34, 0.34, 0.5, 0.04)
                g.closePath(); fillStroke()
                g.beginPath() // the bright core
                g.moveTo(0.5, 0.5); g.bezierCurveTo(0.6, 0.64, 0.64, 0.86, 0.5, 0.86)
                g.bezierCurveTo(0.36, 0.86, 0.4, 0.64, 0.5, 0.5)
                g.fillStyle = Theme.on ? Theme.yellow : Theme.paper; g.fill()
            } else {
                g.beginPath() // a burnt-out stub: a short hollow stick
                g.rect(0.36, 0.62, 0.28, 0.32)
                g.fillStyle = Theme.paper; fillStroke()
                g.beginPath(); g.moveTo(0.42, 0.56); g.lineTo(0.5, 0.44); g.lineTo(0.58, 0.56); g.stroke()
            }
        }
    }
}
