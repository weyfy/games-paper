import QtQuick
import ".."

// The figure of a court card, own drawing: a jack in a cap with a feather, a queen with long hair and a low
// crown, a king with a tall crown, a beard and a fur collar. Each wears a robe in a light fill of its suit with a
// white panel that holds the suit sign. Ink outlines carry the shapes, so the three read apart in 16 greys and
// with colour off. Drawn as a path at the item's own size, so the lines are sharp on every card size.
// The bust (crown to shoulders) fits the width; the robe runs down to the bottom of the item, so a tall slot
// shows a standing figure and a square one a bust.
Canvas {
    id: c
    property string rank: "K"   // J, Q or K
    property int s: 0           // 0 spades, 1 hearts, 2 diamonds, 3 clubs
    property bool twoTone: false
    readonly property real k: Math.min(width / 100, height / 120) // pixels per drawing unit
    readonly property real tall: k > 0 ? height / k : 120          // the item's height in drawing units
    readonly property real ox: (width - 100 * k) / 2

    readonly property color robe: !Theme.on ? Theme.grey1
        : twoTone ? (s === 1 || s === 2 ? Theme.rose : Theme.grey1)
        : [Theme.grey1, Theme.rose, Theme.sky, Theme.mint][s] || Theme.grey1
    readonly property color crown: Theme.on ? Theme.yellow : Theme.paper
    readonly property color hair: Theme.on ? Theme.wood : Theme.grey2
    readonly property color beard: Theme.on ? Theme.grey2 : Theme.grey3
    readonly property color cap: Theme.on ? Theme.lilac : Theme.grey3
    readonly property string look: rank + s + robe + crown + hair + width + "x" + height

    antialiasing: true
    onLookChanged: requestPaint()

    // The suit sign on the robe's panel.
    readonly property real signU: Math.min(22, Math.max(12, tall - 104))
    Suit {
        s: c.s; twoTone: c.twoTone
        width: Math.round(c.signU * c.k); height: width
        x: Math.round(c.ox + (50 - c.signU / 2) * c.k)
        y: Math.round((c.rank === "K" ? 98 : 92) * c.k)
        visible: c.tall - (c.rank === "K" ? 98 : 92) >= c.signU
    }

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

        // The queen's hair falls behind her head and shoulders.
        if (rank === "Q") {
            g.beginPath()
            g.moveTo(26, 98); g.lineTo(28, 50)
            g.bezierCurveTo(28, 22, 72, 22, 72, 50)
            g.lineTo(74, 98); g.closePath()
            shape(hair)
        }
        // The robe: round shoulders, then straight down to the bottom, a little wider at the hem.
        g.beginPath()
        g.moveTo(12, H); g.lineTo(15, 98)
        g.quadraticCurveTo(17, 80, 36, 78); g.lineTo(64, 78)
        g.quadraticCurveTo(83, 80, 85, 98); g.lineTo(88, H); g.closePath()
        shape(robe)
        // The panel for the suit sign.
        const top = rank === "K" ? 92 : 84
        if (H - top > 10) {
            g.beginPath(); g.rect(37, top, 26, H - top); shape(Theme.paper)
        }
        // The jack's tunic has a belt, when the robe is long enough to show it.
        if (rank === "J" && H > 160) {
            const b = Math.round(84 + (H - 84) * 0.5)
            g.beginPath(); g.rect(15, b, 70, 8); shape(Theme.ink)
            g.beginPath(); g.rect(44, b - 2, 12, 12); shape(crown)
        }
        // The head, its eyes and a small mouth.
        g.beginPath(); g.arc(50, 52, 19, 0, 2 * Math.PI); shape(Theme.paper)
        dot(43, 50, 2.8); dot(57, 50, 2.8)
        if (rank !== "K") {
            g.beginPath(); g.moveTo(44, 60); g.quadraticCurveTo(50, 65, 56, 60); g.stroke()
        }
        if (rank === "K") {
            // A full beard under the eyes, and a fur collar with three spots.
            g.beginPath()
            g.moveTo(31, 54); g.quadraticCurveTo(32, 80, 50, 90); g.quadraticCurveTo(68, 80, 69, 54)
            g.quadraticCurveTo(60, 62, 50, 60); g.quadraticCurveTo(40, 62, 31, 54); g.closePath()
            shape(beard)
            g.beginPath(); g.roundedRect(18, 80, 64, 13, 6, 6); shape(Theme.paper)
            dot(28, 86.5, 2.5); dot(72, 86.5, 2.5)
            // The tall crown with three points, each with a ball.
            g.beginPath()
            g.moveTo(29, 38); g.lineTo(28, 12); g.lineTo(39, 24); g.lineTo(50, 6); g.lineTo(61, 24)
            g.lineTo(72, 12); g.lineTo(71, 38); g.closePath()
            shape(crown)
            g.beginPath(); g.moveTo(29, 32); g.lineTo(71, 32); g.stroke()
        } else if (rank === "Q") {
            // A necklace of dots, and a low crown of five points.
            for (const x of [38, 44, 50, 56, 62]) dot(x, 84 + Math.abs(x - 50) * -0.12 + 2, 2.4)
            g.beginPath()
            g.moveTo(32, 38); g.lineTo(32, 26); g.lineTo(40, 32); g.lineTo(45, 22); g.lineTo(50, 30)
            g.lineTo(55, 22); g.lineTo(60, 32); g.lineTo(68, 26); g.lineTo(68, 38); g.closePath()
            shape(crown)
        } else {
            // A V collar, a fringe, and a flat cap with a feather.
            g.beginPath(); g.moveTo(38, 78); g.lineTo(50, 94); g.lineTo(62, 78); g.closePath(); shape(Theme.paper)
            g.beginPath(); g.moveTo(32, 44); g.quadraticCurveTo(50, 32, 68, 44); g.lineTo(66, 38)
            g.quadraticCurveTo(50, 28, 34, 38); g.closePath(); shape(hair)
            g.beginPath()
            g.moveTo(64, 30); g.quadraticCurveTo(78, 14, 92, 6); g.quadraticCurveTo(86, 22, 68, 34); g.closePath()
            shape(Theme.paper)
            g.beginPath(); g.moveTo(66, 32); g.quadraticCurveTo(80, 18, 90, 9); g.stroke()
            g.beginPath(); g.ellipse(20, 26, 58, 16); shape(cap)
            g.beginPath(); g.roundedRect(30, 36, 40, 6, 3, 3); shape(cap)
        }
    }
}
