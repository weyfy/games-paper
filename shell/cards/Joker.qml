import QtQuick
import ".."

// The joker of the card games' pack (Canasta), own drawing in the style of the court cards (Court.qml): a jester
// in a cap of three points with a bell on each, a ruff of points round the neck and a coat of two halves.
// Ink outlines carry the shapes, so it reads in 16 greys and with colour off. Drawn as a path at the item's
// own size; the coat runs down to the bottom of the item.
Canvas {
    id: c
    readonly property real k: Math.min(width / 100, height / 120) // pixels per drawing unit
    readonly property real tall: k > 0 ? height / k : 120          // the item's height in drawing units
    readonly property real ox: (width - 100 * k) / 2
    readonly property color coatA: Theme.on ? Theme.lilac : Theme.grey2
    readonly property color coatB: Theme.on ? Theme.yellow : Theme.paper
    readonly property color bell: Theme.on ? Theme.yellow : Theme.paper
    readonly property string look: coatA + "/" + coatB + width + "x" + height

    antialiasing: true
    onLookChanged: requestPaint()

    onPaint: {
        const g = getContext("2d")
        g.reset()
        if (k <= 0) return
        g.translate(ox, 0)
        g.scale(k, k)
        g.lineWidth = Math.max(2 / k, 3.5)
        g.lineJoin = "round"; g.lineCap = "round"
        g.strokeStyle = Theme.ink
        const H = tall - g.lineWidth / 2
        function shape(fill) { g.fillStyle = fill; g.fill(); g.stroke() }
        function dot(x, y, r) { g.beginPath(); g.arc(x, y, r, 0, 2 * Math.PI); g.fillStyle = Theme.ink; g.fill() }

        // The coat: two halves of two colours, round shoulders, straight down to the bottom.
        g.beginPath()
        g.moveTo(12, H); g.lineTo(15, 98); g.quadraticCurveTo(17, 82, 36, 80); g.lineTo(50, 80); g.lineTo(50, H)
        g.closePath(); shape(coatA)
        g.beginPath()
        g.moveTo(88, H); g.lineTo(85, 98); g.quadraticCurveTo(83, 82, 64, 80); g.lineTo(50, 80); g.lineTo(50, H)
        g.closePath(); shape(coatB)
        // Three buttons down the middle, when the coat is long enough to show them.
        for (let y = 104; y + 4 < H; y += 14) dot(50, y, 2.6)
        // The ruff: a ring of points round the neck.
        g.beginPath()
        g.moveTo(26, 78)
        for (let i = 0; i < 8; i++) {
            const x = 26 + i * 6
            g.lineTo(x + 3, 90); g.lineTo(x + 6, 78)
        }
        g.closePath(); shape(Theme.paper)
        // The head: a round face, two eyes and a wide smile.
        g.beginPath(); g.arc(50, 60, 17, 0, 2 * Math.PI); shape(Theme.paper)
        dot(44, 57, 2.6); dot(56, 57, 2.6)
        g.beginPath(); g.moveTo(41, 64); g.quadraticCurveTo(50, 73, 59, 64); g.stroke()
        // The cap: a band over the brow and three soft points, the middle one up, the others to the sides.
        g.beginPath()
        g.moveTo(32, 50); g.quadraticCurveTo(22, 32, 8, 30); g.quadraticCurveTo(24, 22, 40, 36)
        g.closePath(); shape(coatA)
        g.beginPath()
        g.moveTo(68, 50); g.quadraticCurveTo(78, 32, 92, 30); g.quadraticCurveTo(76, 22, 60, 36)
        g.closePath(); shape(coatA)
        g.beginPath()
        g.moveTo(36, 44); g.quadraticCurveTo(40, 22, 50, 8); g.quadraticCurveTo(60, 22, 64, 44)
        g.closePath(); shape(coatB)
        g.beginPath(); g.roundedRect(31, 42, 38, 8, 4, 4); shape(coatA)
        // A bell on each point.
        for (const p of [[8, 30], [50, 8], [92, 30]]) {
            g.beginPath(); g.arc(p[0], p[1], 5, 0, 2 * Math.PI); shape(bell)
        }
    }
}
