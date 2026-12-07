import QtQuick
import "../../shell"

// One card picture: 18 simple shapes of our own, each in its own outline, filled with one of six colours.
// The shape alone tells the pictures apart, so the game stays playable with colour off. Painted once.
Canvas {
    id: pic
    property int kind: 0
    readonly property color fill: Theme.seatColour(kind % 6)
    onKindChanged: requestPaint()
    onFillChanged: requestPaint()
    onWidthChanged: requestPaint()
    onPaint: {
        const c = getContext("2d"), s = Math.min(width, height)
        c.reset()
        c.translate(Math.round((width - s) / 2), Math.round((height - s) / 2))
        c.scale(s, s)
        c.lineWidth = Math.max(3, s * 0.035) / s
        c.lineJoin = "round"
        c.fillStyle = fill; c.strokeStyle = Theme.ink
        const poly = (pts) => { c.beginPath(); c.moveTo(pts[0][0], pts[0][1]); for (const p of pts) c.lineTo(p[0], p[1]); c.closePath() }
        const round = (n, r, x, y, turn) => {
            const pts = []
            for (let i = 0; i < n; i++) { const a = turn + i * 2 * Math.PI / n; pts.push([x + r * Math.cos(a), y + r * Math.sin(a)]) }
            return pts
        }
        const disc = (x, y, r) => { c.beginPath(); c.arc(x, y, r, 0, 2 * Math.PI); c.closePath() }
        const both = () => { c.fill(); c.stroke() }
        const up = -Math.PI / 2
        switch (kind) {
        case 0: disc(0.5, 0.5, 0.4); both(); break // circle
        case 1: poly([[0.14, 0.14], [0.86, 0.14], [0.86, 0.86], [0.14, 0.86]]); both(); break // square
        case 2: poly([[0.5, 0.1], [0.9, 0.84], [0.1, 0.84]]); both(); break // triangle
        case 3: poly([[0.5, 0.06], [0.88, 0.5], [0.5, 0.94], [0.12, 0.5]]); both(); break // diamond
        case 4: { // star
            const pts = []
            for (let i = 0; i < 10; i++) { const r = i % 2 ? 0.19 : 0.45, a = up + i * Math.PI / 5; pts.push([0.5 + r * Math.cos(a), 0.54 + r * Math.sin(a)]) }
            poly(pts); both(); break
        }
        case 5: poly([[0.36, 0.1], [0.64, 0.1], [0.64, 0.36], [0.9, 0.36], [0.9, 0.64], [0.64, 0.64], [0.64, 0.9],
            [0.36, 0.9], [0.36, 0.64], [0.1, 0.64], [0.1, 0.36], [0.36, 0.36]]); both(); break // plus
        case 6: { // cross: the plus turned by 45°
            const base = [[-0.13, -0.42], [0.13, -0.42], [0.13, -0.13], [0.42, -0.13], [0.42, 0.13], [0.13, 0.13], [0.13, 0.42],
                [-0.13, 0.42], [-0.13, 0.13], [-0.42, 0.13], [-0.42, -0.13], [-0.13, -0.13]]
            const k = Math.SQRT1_2
            poly(base.map(p => [0.5 + k * (p[0] - p[1]), 0.5 + k * (p[0] + p[1])])); both(); break
        }
        case 7: // ring: an outer circle and a hole
            c.beginPath(); c.arc(0.5, 0.5, 0.42, 0, 2 * Math.PI, false); c.closePath()
            c.moveTo(0.5 + 0.2, 0.5); c.arc(0.5, 0.5, 0.2, 0, 2 * Math.PI, true); c.closePath(); both(); break
        case 8: poly(round(6, 0.43, 0.5, 0.5, 0)); both(); break // hexagon
        case 9: // heart
            c.beginPath(); c.moveTo(0.5, 0.88)
            c.bezierCurveTo(0.12, 0.62, 0.04, 0.38, 0.2, 0.22); c.bezierCurveTo(0.34, 0.1, 0.48, 0.18, 0.5, 0.32)
            c.bezierCurveTo(0.52, 0.18, 0.66, 0.1, 0.8, 0.22); c.bezierCurveTo(0.96, 0.38, 0.88, 0.62, 0.5, 0.88)
            c.closePath(); both(); break
        case 10: { // moon: a circle less an overlapping one
            const ax = 0.46, ay = 0.5, ar = 0.4, bx = 0.66, by = 0.4, br = 0.34
            const dx = bx - ax, dy = by - ay, d = Math.sqrt(dx * dx + dy * dy)
            const l = (ar * ar - br * br + d * d) / (2 * d), h = Math.sqrt(ar * ar - l * l)
            const mx = ax + l * dx / d, my = ay + l * dy / d
            const p1 = [mx + h * dy / d, my - h * dx / d], p2 = [mx - h * dy / d, my + h * dx / d]
            const ang = (p, x, y) => Math.atan2(p[1] - y, p[0] - x)
            c.beginPath()
            c.arc(ax, ay, ar, ang(p2, ax, ay), ang(p1, ax, ay) + 2 * Math.PI, false)
            c.arc(bx, by, br, ang(p1, bx, by), ang(p2, bx, by), true)
            c.closePath(); both(); break
        }
        case 11: poly([[0.5, 0.06], [0.9, 0.48], [0.65, 0.48], [0.65, 0.92], [0.35, 0.92], [0.35, 0.48], [0.1, 0.48]]); both(); break // arrow
        case 12: poly([[0.5, 0.08], [0.92, 0.46], [0.79, 0.46], [0.79, 0.9], [0.21, 0.9], [0.21, 0.46], [0.08, 0.46]]); both(); break // house
        case 13: poly([[0.16, 0.08], [0.84, 0.08], [0.58, 0.5], [0.84, 0.92], [0.16, 0.92], [0.42, 0.5]]); both(); break // hourglass
        case 14: // drop
            c.beginPath(); c.moveTo(0.5, 0.06)
            c.bezierCurveTo(0.38, 0.3, 0.2, 0.46, 0.2, 0.62); c.arc(0.5, 0.62, 0.3, Math.PI, 0, true)
            c.bezierCurveTo(0.8, 0.46, 0.62, 0.3, 0.5, 0.06); c.closePath(); both(); break
        case 15: poly(round(5, 0.44, 0.5, 0.54, up)); both(); break // pentagon
        case 16: // three dots
            for (const p of [[0.5, 0.27], [0.26, 0.7], [0.74, 0.7]]) { disc(p[0], p[1], 0.17); both() }
            break
        default: poly([[0.6, 0.04], [0.2, 0.56], [0.46, 0.56], [0.36, 0.96], [0.8, 0.42], [0.54, 0.42], [0.68, 0.04]]); both() // bolt
        }
    }
}
