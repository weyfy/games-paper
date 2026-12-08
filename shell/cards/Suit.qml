import QtQuick
import ".."

// One suit sign, drawn as a path so that no font needs it (the shapes of games/patience/Suit.qml).
// Four colours with colour on: spades black, hearts red, diamonds blue, clubs green.
// Colour off: spades and clubs filled black, hearts and diamonds hollow. The shape always names the suit.
Canvas {
    id: c
    property int s: 0 // 0 spades, 1 hearts, 2 diamonds, 3 clubs
    readonly property bool hollow: (s === 1 || s === 2) && !Theme.on
    property bool twoTone: false // hearts and diamonds red, spades and clubs ink (colour.md)
    readonly property color tone: !Theme.on ? Theme.ink
        : twoTone ? (s === 1 || s === 2 ? Theme.red : Theme.ink)
        : [Theme.ink, Theme.red, Theme.blue, Theme.green][s] || Theme.ink
    antialiasing: true
    // Paint again only when what it shows changes (docs/refresh.md).
    readonly property string look: tone + (hollow ? " hollow " : " ") + s + " " + width + "x" + height
    onLookChanged: requestPaint()
    onPaint: {
        const g = getContext("2d")
        g.reset()
        g.scale(width, height)
        g.fillStyle = tone
        g.beginPath()
        if (s === 1) {
            g.moveTo(0.5, 0.95)
            g.bezierCurveTo(0.05, 0.6, 0.0, 0.25, 0.27, 0.12)
            g.bezierCurveTo(0.42, 0.05, 0.5, 0.2, 0.5, 0.28)
            g.bezierCurveTo(0.5, 0.2, 0.58, 0.05, 0.73, 0.12)
            g.bezierCurveTo(1.0, 0.25, 0.95, 0.6, 0.5, 0.95)
        } else if (s === 2) {
            g.moveTo(0.5, 0.03); g.lineTo(0.86, 0.5); g.lineTo(0.5, 0.97); g.lineTo(0.14, 0.5)
        } else if (s === 0) {
            g.moveTo(0.5, 0.02)
            g.bezierCurveTo(0.05, 0.32, 0.0, 0.62, 0.27, 0.7)
            g.bezierCurveTo(0.42, 0.75, 0.5, 0.66, 0.5, 0.6)
            g.bezierCurveTo(0.5, 0.66, 0.58, 0.75, 0.73, 0.7)
            g.bezierCurveTo(1.0, 0.62, 0.95, 0.32, 0.5, 0.02)
            g.closePath(); g.fill()
            g.beginPath(); g.moveTo(0.5, 0.55); g.lineTo(0.64, 0.98); g.lineTo(0.36, 0.98)
        } else {
            for (const p of [[0.5, 0.27], [0.28, 0.57], [0.72, 0.57]]) {
                g.beginPath(); g.arc(p[0], p[1], 0.21, 0, 2 * Math.PI); g.fill()
            }
            g.beginPath(); g.arc(0.5, 0.5, 0.14, 0, 2 * Math.PI); g.fill()
            g.beginPath(); g.moveTo(0.5, 0.45); g.lineTo(0.64, 0.98); g.lineTo(0.36, 0.98)
        }
        g.closePath()
        if (hollow) {
            g.lineWidth = Math.max(0.07, 3 / width)
            g.lineJoin = "round"
            g.strokeStyle = Theme.ink
            g.stroke()
        } else {
            g.fill()
        }
    }
}
