import QtQuick
import ".."

// A board of points with kept cells, for the games of kit/points (Fox and geese, Konane, Honeycomb). One item per
// point stays for the whole game and reads its own value from `cells`, so a move draws only the points it changes.
// Shapes, as in kit/points (points in row order, row 0 at the top):
//   cross   the cross of 33 points on a 7 by 7 grid; lines across, down, and diagonal through the points whose
//           column and row add up to an even number.
//   square  a grid of cols by rows squares; a point is a square.
//   hex     a rhombus of six-sided cells, each row half a cell to the right of the row above. `tall`: the same
//           rhombus stood up (flat tops; each column half a cell lower than the one to its left), so it fits an
//           upright page; top, bottom, left and right keep their meaning. The edges of side 1 (top and bottom) are
//           a solid band; those of side 2 (left and right) a band with an ink rim, like the stones.
// Marks, each with its own shape so they read without colour: the last move (a disc under it; where it came from,
// a small open square), a target (a ring with a dot), a stone that may be taken (a square frame), a taken stone (a
// cross), the chosen piece (a thick ring), a hint (a double ring), the winning chain (a square in the stone), and
// the point under the finger (a black ring). The page sets them; `tapped` gives the point a finger let go on.
// `piece`: a page's own drawing of a piece; the Loader that holds it has `who` (1 or 2) and `size`.
Item {
    id: b
    property real u: 1
    property bool calm: true
    property string shape: "square"
    property int cols: 8
    property int rows: 8
    property bool tall: false
    property int step: 100            // square and cross: the distance of two points; hex: a cell across its flats
    property var cells: []            // per point: 0 empty, 1 or 2
    property var last: []             // points the last move reached
    property var from: []             // points the last move left
    property var targets: []          // where the chosen piece may go, or where a stone may be placed
    property var marked: []           // stones that may be taken
    property var taken: []            // stones the last move took
    property var hint: []
    property var path: []             // the winning chain
    property int sel: -1              // the chosen piece
    property bool active: false       // the finger may play
    property Component piece: null
    property int pend: -1             // the point under the finger
    signal tapped(int p)

    readonly property real r3: Math.sqrt(3)
    readonly property bool hex: shape === "hex"
    // Each point's place on the grid, [column, row], in point order.
    readonly property var places: {
        const out = []
        for (let r = 0; r < rows; r++)
            for (let c = 0; c < cols; c++)
                if (shape !== "cross" || (c >= 2 && c <= 4) || (r >= 2 && r <= 4)) out.push([c, r])
        return out
    }
    // Each point's middle on the screen, in whole pixels.
    function centre(c, r) {
        if (!hex) return [Math.round((c + 0.5) * step), Math.round((r + 0.5) * step)]
        if (tall) return [Math.round(c * step * r3 / 2 + step / r3), Math.round((r + c / 2) * step + step / 2)]
        return [Math.round((c + r / 2) * step + step / 2), Math.round(r * step * r3 / 2 + step / r3)]
    }
    readonly property var centres: places.map(pl => centre(pl[0], pl[1]))
    width: !hex ? cols * step : tall ? Math.ceil((cols - 1) * step * r3 / 2 + 2 * step / r3) : Math.ceil((cols + (rows - 1) / 2) * step)
    height: !hex ? rows * step : tall ? Math.ceil((rows + (cols - 1) / 2) * step) : Math.ceil((rows - 1) * step * r3 / 2 + 2 * step / r3)

    function ev(x) { return 2 * Math.round(x / 2) }
    function has(list, p) { return !!list && list.indexOf(p) >= 0 }
    function pointAt(x, y) {
        let best = -1, bd = 0
        for (let i = 0; i < centres.length; i++) {
            const dx = x - centres[i][0], dy = y - centres[i][1]
            const d = dx * dx + dy * dy
            if (best < 0 || d < bd) { best = i; bd = d }
        }
        if (best < 0) return -1
        if (shape === "cross") return bd < step * step * 0.2 ? best : -1
        if (shape === "square") {
            const dx = Math.abs(x - centres[best][0]), dy = Math.abs(y - centres[best][1])
            return dx < step / 2 && dy < step / 2 ? best : -1
        }
        return bd < step * step * 0.25 ? best : -1
    }

    // Square and cross: the board.
    Rectangle {
        visible: !b.hex
        anchors.fill: parent
        color: Theme.board
        border.width: Theme.outline; border.color: Theme.ink
        radius: b.shape === "cross" ? Math.round(16 * b.u) : 0; antialiasing: radius > 0
    }
    // Square: the lines between the squares.
    Repeater {
        model: b.shape === "square" ? b.cols + b.rows - 2 : 0
        Rectangle {
            readonly property bool across: index >= b.cols - 1
            readonly property int k: across ? index - b.cols + 2 : index + 1
            readonly property int w: Math.max(2, Math.round(3 * b.u))
            x: across ? 0 : k * b.step - w / 2; y: across ? k * b.step - w / 2 : 0
            width: across ? b.width : w; height: across ? w : b.height
            color: Theme.ink
        }
    }
    // Cross: the lines across and down.
    // The lines are fixed per shape; the Repeaters count them, so a new list never makes every line new (docs/refresh.md).
    readonly property var crossLines: [[2, 0, 4, 0], [2, 1, 4, 1], [0, 2, 6, 2], [0, 3, 6, 3], [0, 4, 6, 4], [2, 5, 4, 5],
        [2, 6, 4, 6], [0, 2, 0, 4], [1, 2, 1, 4], [2, 0, 2, 6], [3, 0, 3, 6], [4, 0, 4, 6], [5, 2, 5, 4], [6, 2, 6, 4]]
    readonly property var crossSlants: {
        if (b.shape !== "cross") return []
        const out = []
        for (const pl of b.places) {
            const c = pl[0], r = pl[1]
            if ((c + r) % 2 !== 0) continue
            for (const d of [[1, 1], [1, -1]]) {
                const c2 = c + d[0], r2 = r + d[1]
                if (c2 < 0 || r2 < 0 || c2 > 6 || r2 > 6) continue
                if ((c2 >= 2 && c2 <= 4) || (r2 >= 2 && r2 <= 4)) out.push([c, r, c2, r2])
            }
        }
        return out
    }
    Repeater {
        model: b.shape === "cross" ? b.crossLines.length : 0
        Rectangle {
            readonly property var l: b.crossLines[index]
            readonly property int w: 2 * Math.max(2, Math.round(3 * b.u))
            x: b.centre(l[0], l[1])[0] - w / 2; y: b.centre(l[0], l[1])[1] - w / 2
            width: b.centre(l[2], l[3])[0] - b.centre(l[0], l[1])[0] + w; height: b.centre(l[2], l[3])[1] - b.centre(l[0], l[1])[1] + w
            color: Theme.ink
        }
    }
    // Cross: the diagonal lines, one step each.
    Repeater {
        model: b.crossSlants.length
        Rectangle {
            readonly property var l: b.crossSlants[index]
            readonly property int w: Math.max(3, Math.round(4 * b.u))
            readonly property var p: b.centre(l[0], l[1])
            readonly property var q: b.centre(l[2], l[3])
            width: Math.round(Math.hypot(q[0] - p[0], q[1] - p[1])); height: w
            x: Math.round((p[0] + q[0] - width) / 2); y: Math.round((p[1] + q[1] - height) / 2)
            rotation: Math.atan2(q[1] - p[1], q[0] - p[0]) * 180 / Math.PI
            antialiasing: true
            color: Theme.ink
        }
    }
    // Hex: the cells and the edge bands, drawn once for a size and a colour setting.
    Canvas {
        id: grid
        visible: b.hex
        anchors.fill: parent
        antialiasing: true
        readonly property string look: [b.hex, b.tall, b.cols, b.rows, b.step, Theme.on].join(",")
        onLookChanged: requestPaint()
        onPaint: {
            const g = getContext("2d")
            g.reset()
            if (!b.hex) return
            const R = b.step / b.r3
            const a0 = b.tall ? 0 : 30   // the angle of the first corner, degrees from the right, clockwise
            const pt = (i, deg) => {
                const a = deg * Math.PI / 180
                return [b.centres[i][0] + R * Math.cos(a), b.centres[i][1] + R * Math.sin(a)]
            }
            g.lineJoin = "round"
            for (let i = 0; i < b.centres.length; i++) {
                g.beginPath()
                for (let k = 0; k < 6; k++) {
                    const p = pt(i, a0 + 60 * k)
                    if (k === 0) g.moveTo(p[0], p[1]); else g.lineTo(p[0], p[1])
                }
                g.closePath()
                g.fillStyle = Theme.board
                g.fill()
                g.lineWidth = Math.max(2, Math.round(3 * b.u))
                g.strokeStyle = Theme.ink
                g.stroke()
            }
            // The outer edges of a side: the corners each cell of that edge shows to the outside.
            const n = b.cols
            const edges = b.tall
                ? { top: [240, 300, 360], bottom: [60, 120, 180], left: [120, 180, 240], right: [300, 360, 420] }
                : { top: [210, 270, 330], bottom: [30, 90, 150], left: [90, 150, 210], right: [270, 330, 390] }
            const band = (cellsOf, angles, side) => {
                g.beginPath()
                for (const i of cellsOf) {
                    const p0 = pt(i, angles[0]), p1 = pt(i, angles[1]), p2 = pt(i, angles[2])
                    g.moveTo(p0[0], p0[1]); g.lineTo(p1[0], p1[1]); g.lineTo(p2[0], p2[1])
                }
                const w = Math.max(10, Math.round(b.step * 0.16))
                g.lineCap = "round"
                if (side === 1) {
                    g.lineWidth = w; g.strokeStyle = Theme.player1; g.stroke()
                } else {
                    g.lineWidth = w; g.strokeStyle = Theme.ink; g.stroke()
                    g.lineWidth = w - 2 * Math.max(3, Math.round(w * 0.22)); g.strokeStyle = Theme.player2; g.stroke()
                }
            }
            const row = (r) => { const o = []; for (let c = 0; c < n; c++) o.push(r * n + c); return o }
            const col = (c) => { const o = []; for (let r = 0; r < n; r++) o.push(r * n + c); return o }
            band(col(0), edges.left, 2); band(col(n - 1), edges.right, 2)
            band(row(0), edges.top, 1); band(row(n - 1), edges.bottom, 1)
        }
    }

    Repeater {
        model: b.places.length
        Item {
            id: pt
            readonly property int p: b.cells.length > index ? b.cells[index] : 0
            readonly property int d: b.ev(b.step * (b.shape === "cross" ? 0.72 : 0.8))
            readonly property bool isLast: b.has(b.last, index)
            readonly property bool isFrom: b.has(b.from, index)
            x: b.centres[index][0]; y: b.centres[index][1]
            // The last move: a disc under the piece; where it came from, a small open square.
            Rectangle {
                visible: pt.isLast
                width: b.ev(Math.min(b.step * 0.96, pt.d * 1.3)); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: Theme.lastFill; border.width: Theme.line; border.color: Theme.ink
            }
            Rectangle {
                visible: pt.isFrom && pt.p === 0
                width: b.ev(pt.d * 0.42); height: width; x: -width / 2; y: -height / 2
                color: Theme.paper; border.width: Math.max(5, Math.round(8 * b.u)); border.color: Theme.lastMark
            }
            // An empty point on a board of lines, or an empty square: a small dot.
            Rectangle {
                visible: pt.p === 0 && !pt.isFrom && !b.hex
                width: b.ev(b.step * (b.shape === "cross" ? 0.2 : 0.14)); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: Theme.ink
            }
            // A target: a ring with a dot.
            Rectangle {
                visible: pt.p === 0 && b.calm && b.has(b.targets, index)
                width: b.ev(b.step * 0.42); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: Theme.paper; border.width: Math.max(7, Math.round(12 * b.u)); border.color: Theme.target
                Rectangle {
                    anchors.centerIn: parent; width: b.ev(parent.width * 0.3); height: width; radius: width / 2; antialiasing: true
                    color: Theme.target
                }
            }
            // The piece: a disc, the second side's with a heavy rim; or the page's own drawing.
            Rectangle {
                visible: pt.p > 0 && !b.piece
                width: pt.d; height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: pt.p === 1 ? Theme.player1 : Theme.player2
                border.width: pt.p === 2 ? Math.max(6, Math.round(pt.d * 0.14)) : Math.max(2, Math.round(3 * b.u))
                border.color: Theme.ink
                // The piece that moved last: a dot in its middle.
                Rectangle {
                    visible: pt.isLast
                    anchors.centerIn: parent
                    width: b.ev(parent.width * 0.24); height: width; radius: width / 2; antialiasing: true
                    color: pt.p === 1 || Theme.on ? Theme.paper : Theme.ink
                }
                // The winning chain: a square in the stone.
                Rectangle {
                    visible: b.has(b.path, index)
                    anchors.centerIn: parent
                    width: b.ev(parent.width * 0.42); height: width
                    color: Theme.on ? Theme.good : pt.p === 1 ? Theme.paper : Theme.ink
                    border.width: Theme.on ? Math.max(2, Math.round(3 * b.u)) : 0; border.color: Theme.paper
                }
            }
            Loader {
                active: pt.p > 0 && !!b.piece
                sourceComponent: b.piece
                readonly property int who: pt.p
                readonly property int size: pt.d
                width: size; height: size; x: -size / 2; y: -size / 2
            }
            // A stone that may be taken: a square frame.
            Rectangle {
                visible: pt.p > 0 && b.has(b.marked, index)
                width: b.ev(Math.min(b.step * 0.98, pt.d * 1.22)); height: width; x: -width / 2; y: -height / 2
                color: "transparent"; border.width: Math.max(7, Math.round(10 * b.u))
                border.color: b.calm ? Theme.bad : Theme.pressed
            }
            // A stone the last move took: a cross.
            Repeater {
                model: pt.p === 0 && b.has(b.taken, index) ? 2 : 0
                Rectangle {
                    width: b.ev(pt.d * 0.6); height: b.ev(Math.max(6, 10 * b.u)); x: -width / 2; y: -height / 2; antialiasing: true
                    rotation: index === 0 ? 45 : -45; color: Theme.bad
                }
            }
            // The chosen piece: a thick ring round it.
            Rectangle {
                visible: b.sel === index
                width: b.ev(Math.min(b.step, pt.d * 1.3)); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: "transparent"; border.width: Math.max(8, Math.round(14 * b.u))
                border.color: b.calm ? Theme.select : Theme.pressed
            }
            // A hint: a double ring.
            Repeater {
                model: b.has(b.hint, index) ? 2 : 0
                Rectangle {
                    width: b.ev(Math.min(b.step * (index === 0 ? 1 : 0.84), pt.d * (index === 0 ? 1.5 : 1.25))); height: width; radius: width / 2; antialiasing: true
                    x: -width / 2; y: -height / 2
                    color: "transparent"; border.width: Math.max(4, Math.round(6 * b.u)); border.color: Theme.good
                }
            }
            // The point under the finger.
            Rectangle {
                visible: b.pend === index
                width: b.ev(Math.min(b.step * 0.94, pt.d * 1.12)); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                color: "transparent"; border.width: Math.max(6, Math.round(10 * b.u)); border.color: Theme.pressed
            }
        }
    }
    MouseArea {
        anchors.fill: parent
        enabled: b.active
        onPressed: (e) => b.pend = b.pointAt(e.x, e.y)
        onPositionChanged: (e) => { const p = b.pointAt(e.x, e.y); if (p !== b.pend) b.pend = p }
        onCanceled: b.pend = -1
        onReleased: (e) => { const p = b.pointAt(e.x, e.y); b.pend = -1; b.tapped(p) }
    }
}
