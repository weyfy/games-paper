import QtQuick

// A pen area for the drawing games (games/pen/pen.go). It draws the strokes of `drawing` from the view
// (the helper checked them) and takes new lines from the pen or a finger. A new line goes out in pieces of
// at most 48 points on the grid gridW x gridH; a later piece starts where the last one ended (j: true).
// Two canvases: `base` holds the view's strokes and draws only the new ones; `live` holds the line under the
// pen and the pieces still on their way. A full redraw happens only when strokes go away (undo, clear).
// No timer: nothing runs while nobody draws.
Item {
    id: pad
    property var drawing: null          // {rev, strokes: [{c, w, j, p: [x0, y0, x1, y1, ...]}]}
    property int gridW: 1000
    property int gridH: 1000
    property bool canDraw: false
    property bool held: false           // pieces are still on their way (PenPost not idle)
    property int colour: 0              // 0 ink, 1 red, 2 blue, 3 green
    property int thick: 0               // 0 thin, 1 thick
    property real thinPx: Math.max(3, Math.round(width / 250))
    property real thickPx: Math.max(6, Math.round(width / 80))
    property color frame: Theme.ink
    property int minStep: Math.max(2, Math.round(gridW / 250)) // grid units between two kept points
    readonly property int maxPoints: 48
    readonly property bool down: area.pressed
    signal piece(var stroke)            // send this piece
    signal started                      // the pen touched down

    function inkOf(c) {
        if (!Theme.on) return Theme.ink
        return c === 1 ? Theme.red : c === 2 ? Theme.blue : c === 3 ? Theme.green : Theme.ink
    }
    function sx(x) { return (x + 0.5) * width / gridW }
    function sy(y) { return (y + 0.5) * height / gridH }
    function px(w) { return w === 1 ? thickPx : thinPx }
    function drawPiece(c, s) {
        const p = s.p
        c.strokeStyle = inkOf(s.c); c.fillStyle = inkOf(s.c); c.lineWidth = px(s.w)
        if (p.length < 4) {
            c.beginPath(); c.arc(sx(p[0]), sy(p[1]), px(s.w) / 2, 0, 2 * Math.PI); c.fill()
            return
        }
        c.beginPath(); c.moveTo(sx(p[0]), sy(p[1]))
        for (let i = 2; i + 1 < p.length; i += 2) c.lineTo(sx(p[i]), sy(p[i + 1]))
        c.stroke()
    }

    // The view's strokes.
    // Every view is a new object: paint only when strokes came or went.
    onDrawingChanged: {
        const n = drawing && drawing.strokes ? drawing.strokes.length : 0
        if (!drawing || drawing.rev !== base.rev || n !== base.done) base.requestPaint()
        if (!held && !area.pressed && live.dirty) live.wipeNow()
    }
    onHeldChanged: if (!held && !area.pressed && live.dirty) live.wipeNow()
    onWidthChanged: { base.full = true; base.requestPaint() }
    onHeightChanged: { base.full = true; base.requestPaint() }
    Connections { target: Theme; function onOnChanged() { base.full = true; base.requestPaint() } }
    Canvas {
        id: base
        anchors.fill: parent
        property int done: 0      // pieces drawn
        property int rev: -1
        property bool full: true
        onPaint: {
            const c = getContext("2d")
            const d = pad.drawing
            const strokes = d && d.strokes ? d.strokes : []
            if (full || !d || d.rev !== rev || strokes.length < done) {
                c.reset(); done = 0; full = false
            }
            rev = d ? d.rev : -1
            c.lineCap = "round"; c.lineJoin = "round"
            for (let i = done; i < strokes.length; i++) pad.drawPiece(c, strokes[i])
            done = strokes.length
        }
    }

    // The line under the pen and the pieces on their way.
    Canvas {
        id: live
        anchors.fill: parent
        property var segs: []     // pieces of line to draw: [x1, y1, x2, y2, colour, width]
        property bool wipe: false
        property bool dirty: false
        function wipeNow() { segs = []; wipe = true; dirty = false; requestPaint() }
        onPaint: {
            const c = getContext("2d")
            if (wipe) { c.reset(); wipe = false }
            c.lineCap = "round"
            for (const s of segs) {
                c.strokeStyle = pad.inkOf(s[4]); c.lineWidth = pad.px(s[5])
                c.beginPath(); c.moveTo(pad.sx(s[0]), pad.sy(s[1])); c.lineTo(pad.sx(s[2]), pad.sy(s[3])); c.stroke()
            }
            segs = []
        }
    }

    MouseArea {
        id: area
        anchors.fill: parent
        enabled: pad.canDraw
        preventStealing: true
        property var cur: []      // the piece being drawn: x0, y0, ...
        property bool joined: false
        property int lx: 0
        property int ly: 0
        function gx(x) { return Math.max(0, Math.min(pad.gridW - 1, Math.floor(x * pad.gridW / pad.width))) }
        function gy(y) { return Math.max(0, Math.min(pad.gridH - 1, Math.floor(y * pad.gridH / pad.height))) }
        function flush() {
            if (cur.length < 2) return
            pad.piece({ c: pad.colour, w: pad.thick, j: joined, p: cur })
            joined = true
            cur = [lx, ly]
        }
        onPressed: (m) => {
            lx = gx(m.x); ly = gy(m.y)
            cur = [lx, ly]; joined = false
            live.dirty = true
            live.segs.push([lx, ly, lx, ly, pad.colour, pad.thick]); live.requestPaint()
            pad.started()
        }
        onPositionChanged: (m) => {
            const x = gx(m.x), y = gy(m.y)
            if (Math.abs(x - lx) + Math.abs(y - ly) < pad.minStep) return
            live.segs.push([lx, ly, x, y, pad.colour, pad.thick]); live.requestPaint()
            lx = x; ly = y
            cur.push(x, y)
            if (cur.length >= 2 * pad.maxPoints) flush()
        }
        onReleased: {
            if (!joined || cur.length > 2) flush()
            cur = []
        }
        onCanceled: { flush(); cur = [] }
    }
    Rectangle { anchors.fill: parent; color: "transparent"; border.width: Theme.line; border.color: pad.frame }
}
