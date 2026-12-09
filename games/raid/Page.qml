import QtQuick
import "../../shell"

// Night raid: 16 boats a side with hidden ranks on an 8 x 8 night sea. Against the tablet, on two tablets through
// the lobby (docs/play-together.md: WhoSheet, app.play, the name band, EndCard together), or with a code. The
// helper holds every rule; this page draws. Own rows are at the bottom: the view is turned for each seat.
// Set-up: tap two of your boats to swap them, Quick set-up for a new plan, then Ready.
// Play: tap your boat; rings mark where it may go (a dot: a free cell; a cross: a meeting; a small ring: a light);
// tap a ring to move.
// Signs: your boats are white with the rank number and a drawn sign (the more sails, the higher the rank); the other
// side's boats are black backs with two waves; a rank that showed stays on the back as number and sign, and a
// black corner on your boat says that the other side has seen its rank. Fog cells are hatched. The last move: a
// frame round the cell it went to and a small square where it came from; colour adds yellow. Nothing is told by
// colour alone, and the sides are black and white in colour too.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    // A linked game always holds one request open, so the helper's "thinking" counts only against the tablet.
    readonly property bool canMove: phase === "play" && !!v.myTurn && !(app.thinking && !lk) && linkedUp && !(lk && lk.pending)
    readonly property bool canPlace: phase === "place" && linkedUp && !(lk && lk.pending)
    readonly property bool together: !!lk && !!lk.together
    readonly property string other: together ? lk.with : v && v.mode === "tablet" ? "the tablet" : "the other player"
    readonly property string otherCap: other.charAt(0).toUpperCase() + other.slice(1)
    readonly property bool togetherLive: together && lk.state !== "ended" && phase !== "over"
    // A linked game with a code wakes its link itself after the tablet slept; the shell wakes a together game.
    PointHandler { onActiveChanged: if (active) linkCard.wake() }
    // Three levels: the end card offers the next one (shell/Levels.qml).
    Component.onCompleted: Levels.top = Math.max(Levels.top, 3)

    readonly property var names: ["lighthouse", "fireship", "lantern", "skiff", "cutter", "sloop", "schooner", "galleon"]
    readonly property var counts: [1, 2, 2, 3, 3, 2, 2, 1]

    // The board fills the page beside (on its side) or above (upright) the panel.
    readonly property int toolsW: land ? Math.round(640 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(600 * u)
    readonly property int pad: Math.round(16 * u)
    readonly property int cell: Math.floor(Math.min(1500 * u, width - toolsW - 60 * u - 2 * pad,
        height - bar.height - toolsH - 60 * u - 2 * pad) / 8)
    readonly property int inset: Math.max(4, Math.round(cell * 0.08))
    function ev(x) { return 2 * Math.round(x / 2) }

    property int sel: -1 // the chosen own boat (a view cell)
    property int pend: -1 // the cell under the finger
    property bool showStart: true // after the end: both set-ups, or the last position
    onVChanged: sel = -1
    onPhaseChanged: { sel = -1; showStart = true }

    readonly property bool atStart: phase === "over" && showStart && !!v && !!v.start && v.start.length === 64
    function mineAt(n) {
        if (!v || !v.mine) return -1
        if (atStart) return v.start[n] >= 0 && v.start[n] < 8 ? v.start[n] : -1
        return v.mine[n]
    }
    function theirsAt(n) {
        if (!v || !v.theirs) return -1
        if (atStart) return v.start[n] >= 10 && v.start[n] < 18 ? v.start[n] - 10 : -1
        return v.theirs[n]
    }
    // The targets of the chosen boat: cell -> kind (0 a move, 1 a meeting, 2 a light).
    readonly property var tmap: {
        const m = {}
        if (sel < 0 || !v || !v.targets) return m
        for (let i = 0; i < v.targets.length; i++) if (v.targets[i].f === sel) m[v.targets[i].t] = v.targets[i].k
        return m
    }
    function movable(n) { return !!v && !!v.targets && v.targets.some(t => t.f === n) }
    function tap(n) {
        if (n < 0 || !v) return
        if (canPlace) {
            if (v.mine[n] < 0) { sel = -1; return }
            if (sel < 0) sel = n
            else if (sel === n) sel = -1
            else { const a = sel; sel = -1; app.act({ swap: [a, n] }) }
            return
        }
        if (!canMove) return
        if (sel >= 0 && tmap[n] !== undefined) { const f = sel; sel = -1; app.act({ move: { f: f, t: n } }); return }
        if (v.mine[n] >= 0) {
            if (sel === n) sel = -1
            else if (movable(n)) sel = n
            else { sel = -1; app.notice(v.mine[n] === 0 ? "The lighthouse never moves." : "That boat has no cell to go to.") }
            return
        }
        sel = -1
    }
    function cellAt(x, y) {
        const c = Math.floor((x - pad) / cell), r = Math.floor((y - pad) / cell)
        return c < 0 || c > 7 || r < 0 || r > 7 ? -1 : r * 8 + c
    }
    readonly property string scoreText: v && v.score && (v.score[0] + v.score[1]) > 0 && !together
        ? "Rounds won: you " + v.score[0] + ", " + other + " " + v.score[1] : ""
    function lostOf(list, r) {
        let k = 0
        if (list) for (let i = 0; i < list.length; i++) if (list[i] === r) k++
        return k
    }
    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return together ? "" : "The other player is gone for now."
        if (lk.pending) return "Sending your move …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }
    // The game's lines name nobody ("Their turn.", "the other player"); at a together table they name the other
    // person (no pronouns), and an ended table leaves the line to the end card.
    function named(s) {
        if (!together) return s
        return s.replace(/[Tt]he other player/g, other)
    }
    function gameText() {
        const s = v && v.status ? v.status : ""
        if (!together) return s
        if (lk.state === "ended") return ""
        if (s === "Their turn.") return other + "'s turn."
        return named(s)
    }

    Bar {
        id: bar
        app: page.app; title: "Night raid"; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.gameText()
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.togetherLive; onClicked: newSheet.open() }
        // The name band at a table of two tablets: the turn in play, the set-ups before.
        turn: page.phase === "play" && page.v && page.lk ? (page.v.myTurn ? page.lk.seat : 1 - page.lk.seat) : -1
        bandText: page.phase === "place" || page.phase === "wait"
            ? (page.v && page.v.theyReady ? page.other + " is ready" : page.other + " sets up") : ""
    }

    // A drawn sign: 0 to 7 the ranks, 8 the back of a boat (two waves), 9 the corner of a seen rank.
    component Sign: Canvas {
        property int kind: 0
        property color ink: Theme.ink
        property color bg: Theme.paper
        readonly property string look: kind + " " + ink + " " + bg + " " + width + "x" + height
        onLookChanged: requestPaint()
        onPaint: page.drawSign(getContext("2d"), kind, ink, bg, Math.min(width, height))
    }
    function drawSign(g, k, ink, bg, s) {
        g.reset()
        if (s <= 0) return
        g.fillStyle = ink; g.strokeStyle = ink
        g.lineWidth = Math.max(2, s * 0.08); g.lineJoin = "round"; g.lineCap = "round"
        function poly(p, fill) {
            g.beginPath(); g.moveTo(p[0] * s, p[1] * s)
            for (let i = 2; i < p.length; i += 2) g.lineTo(p[i] * s, p[i + 1] * s)
            g.closePath(); if (fill) g.fill(); else g.stroke()
        }
        function line(x1, y1, x2, y2) { g.beginPath(); g.moveTo(x1 * s, y1 * s); g.lineTo(x2 * s, y2 * s); g.stroke() }
        if (k === 0) { // a tower with its light and rays
            poly([0.36, 0.92, 0.64, 0.92, 0.58, 0.4, 0.42, 0.4], true)
            poly([0.42, 0.25, 0.58, 0.25, 0.58, 0.37, 0.42, 0.37], false)
            poly([0.34, 0.24, 0.66, 0.24, 0.5, 0.08], true)
            line(0.28, 0.28, 0.1, 0.2); line(0.72, 0.28, 0.9, 0.2); line(0.28, 0.36, 0.1, 0.44); line(0.72, 0.36, 0.9, 0.44)
        } else if (k === 1) { // a flame with a hollow heart
            g.beginPath(); g.moveTo(0.5 * s, 0.06 * s)
            g.bezierCurveTo(0.62 * s, 0.3 * s, 0.88 * s, 0.46 * s, 0.8 * s, 0.7 * s)
            g.bezierCurveTo(0.76 * s, 0.88 * s, 0.62 * s, 0.94 * s, 0.5 * s, 0.94 * s)
            g.bezierCurveTo(0.38 * s, 0.94 * s, 0.24 * s, 0.88 * s, 0.2 * s, 0.7 * s)
            g.bezierCurveTo(0.12 * s, 0.46 * s, 0.38 * s, 0.3 * s, 0.5 * s, 0.06 * s)
            g.fill()
            g.fillStyle = bg
            g.beginPath(); g.moveTo(0.5 * s, 0.5 * s)
            g.bezierCurveTo(0.6 * s, 0.62 * s, 0.64 * s, 0.84 * s, 0.5 * s, 0.84 * s)
            g.bezierCurveTo(0.36 * s, 0.84 * s, 0.4 * s, 0.62 * s, 0.5 * s, 0.5 * s)
            g.fill()
        } else if (k === 2) { // a lantern: handle, cap, glass with a light, base
            g.beginPath(); g.arc(0.5 * s, 0.26 * s, 0.11 * s, Math.PI, 0); g.stroke()
            poly([0.34, 0.27, 0.66, 0.27, 0.62, 0.37, 0.38, 0.37], true)
            poly([0.36, 0.37, 0.64, 0.37, 0.64, 0.8, 0.36, 0.8], false)
            g.beginPath(); g.arc(0.5 * s, 0.585 * s, 0.08 * s, 0, 2 * Math.PI); g.fill()
            poly([0.3, 0.8, 0.7, 0.8, 0.7, 0.9, 0.3, 0.9], true)
        } else if (k >= 3 && k <= 7) { // a hull; sails 0 to 4 by rank
            poly([0.06, 0.7, 0.94, 0.7, 0.78, 0.9, 0.22, 0.9], true)
            const n = k - 3
            if (n === 0) { line(0.3, 0.44, 0.42, 0.7); line(0.7, 0.44, 0.58, 0.7) } // oars
            const slot = 0.7 / Math.max(1, n)
            for (let j = 0; j < n; j++) {
                const mx = 0.17 + j * slot
                line(mx, 0.08, mx, 0.7)
                poly([mx + 0.05, 0.12, mx + 0.05, 0.62, mx + slot * 0.86, 0.62], true)
            }
        } else if (k === 8) { // the back: two waves
            for (const y of [0.4, 0.64]) {
                g.beginPath(); g.moveTo(0.14 * s, y * s)
                g.quadraticCurveTo(0.26 * s, (y - 0.12) * s, 0.38 * s, y * s)
                g.quadraticCurveTo(0.5 * s, (y + 0.12) * s, 0.62 * s, y * s)
                g.quadraticCurveTo(0.74 * s, (y - 0.12) * s, 0.86 * s, y * s)
                g.stroke()
            }
        } else if (k === 9) { // a corner
            poly([0, 0, 1, 0, 1, 1], true)
        }
    }

    Rectangle {
        id: board
        visible: page.phase !== ""
        width: 8 * page.cell + 2 * page.pad; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        // Upright the board and the panel under it stand as one block in the middle, so the free paper splits
        // above and below (the link's note does not count: it comes and goes); on its side the board stands in the
        // middle of its own column.
        y: bar.height + (page.land ? Math.round((page.height - bar.height - height) / 2)
            : Math.max(0, Math.round((page.height - bar.height - height - Math.round(30 * page.u) - panel.height
                + (noteLabel.visible ? noteLabel.height + panel.spacing : 0)) / 2)))
        color: Theme.paper
        border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(16 * page.u); antialiasing: true

        // The last move: yellow (grey) where it went.
        Rectangle {
            readonly property int n: page.v && page.v.last && page.v.last.length === 2 && !page.atStart ? page.v.last[1] : -1
            visible: n >= 0
            x: page.pad + (n % 8) * page.cell; y: page.pad + Math.floor(n / 8) * page.cell
            width: page.cell; height: page.cell
            color: Theme.lastFill
        }
        // Fog: a hatch of thin lines in each fog cell, the same for both seats.
        Canvas {
            id: fog
            x: page.pad; y: page.pad; width: 8 * page.cell; height: width
            readonly property var cells: page.v && page.v.fog ? page.v.fog : []
            readonly property string look: cells.join(",") + " " + page.cell + " " + Theme.grey3
            onLookChanged: requestPaint()
            onPaint: {
                const g = getContext("2d"), c = page.cell
                g.reset()
                g.strokeStyle = Theme.grey3; g.lineWidth = Math.max(2, Math.round(3 * page.u))
                const step = c / 7
                for (const n of cells) {
                    const x0 = (n % 8) * c, y0 = Math.floor(n / 8) * c
                    g.save(); g.beginPath(); g.rect(x0, y0, c, c); g.clip()
                    g.beginPath()
                    for (let d = -c; d < c; d += step) { g.moveTo(x0 + d, y0 + c); g.lineTo(x0 + d + c, y0) }
                    g.stroke(); g.restore()
                }
            }
        }
        Rectangle { // the frame of the cells
            x: page.pad - Theme.line; y: x; width: 8 * page.cell + 2 * Theme.line; height: width
            color: "transparent"; border.width: Theme.line; border.color: Theme.ink
        }
        Repeater {
            model: 7
            Rectangle { x: page.pad + (index + 1) * page.cell - 1; y: page.pad; width: Theme.line; height: 8 * page.cell; color: Theme.grey2 }
        }
        Repeater {
            model: 7
            Rectangle { y: page.pad + (index + 1) * page.cell - 1; x: page.pad; height: Theme.line; width: 8 * page.cell; color: Theme.grey2 }
        }
        // The home rows while setting up: a heavy line over them.
        Rectangle {
            visible: page.phase === "place" || page.phase === "wait"
            x: page.pad; y: page.pad + 6 * page.cell - Math.round(4 * page.u)
            width: 8 * page.cell; height: Math.round(8 * page.u); color: Theme.ink
        }

        Repeater {
            model: 64
            Item {
                id: sq
                readonly property int me: page.mineAt(index)
                readonly property int th: page.theirsAt(index)
                readonly property bool seen: me >= 0 && !page.atStart && !!page.v.known && page.v.known[index]
                readonly property bool lastTo: !page.atStart && !!page.v && !!page.v.last && page.v.last.length === 2 && page.v.last[1] === index
                readonly property bool lastFrom: !page.atStart && !!page.v && !!page.v.last && page.v.last.length === 2 && page.v.last[0] === index
                readonly property var tk: page.tmap[index]
                x: page.pad + (index % 8) * page.cell; y: page.pad + Math.floor(index / 8) * page.cell
                width: page.cell; height: page.cell
                // The cell the last move came from, now empty: a small open square.
                Rectangle {
                    visible: sq.lastFrom && sq.me < 0 && sq.th < 0
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.3); height: width
                    color: Theme.paper; border.width: Math.max(4, Math.round(7 * page.u)); border.color: Theme.lastMark
                }
                // A boat: white with number and sign for mine, black for theirs.
                Rectangle {
                    id: hull
                    visible: sq.me >= 0 || sq.th >= 0
                    anchors.fill: parent; anchors.margins: page.inset
                    radius: Math.round(page.cell * 0.14); antialiasing: true
                    color: sq.me >= 0 ? Theme.paper : Theme.ink
                    border.width: Math.max(3, Math.round(5 * page.u)); border.color: Theme.ink
                    readonly property int rank: sq.me >= 0 ? sq.me : sq.th
                    readonly property color fg: sq.me >= 0 ? Theme.ink : Theme.paper
                    Label {
                        visible: hull.rank >= 0 && hull.rank < 8
                        x: Math.round(page.cell * 0.07); y: Math.round(page.cell * 0.02)
                        font.bold: true; font.pixelSize: Math.round(page.cell * 0.34)
                        color: hull.fg
                        text: String(hull.rank)
                    }
                    Sign {
                        visible: hull.visible
                        kind: hull.rank
                        ink: hull.fg; bg: hull.color
                        width: hull.rank === 8 ? page.ev(hull.width * 0.8) : page.ev(hull.width * 0.6); height: width
                        x: hull.rank === 8 ? Math.round((hull.width - width) / 2) : hull.width - width - Math.round(page.cell * 0.03)
                        y: hull.rank === 8 ? Math.round((hull.height - height) / 2) : hull.height - height - Math.round(page.cell * 0.03)
                    }
                    // My boat whose rank the other side has seen: a black corner.
                    Sign {
                        visible: sq.seen
                        kind: 9
                        width: page.ev(hull.width * 0.26); height: width
                        x: hull.width - width; y: 0
                    }
                }
                // The last move went here: a heavy frame round the cell.
                Rectangle {
                    visible: sq.lastTo
                    anchors.fill: parent; anchors.margins: Math.round(page.inset / 4)
                    color: "transparent"; radius: Math.round(page.cell * 0.12); antialiasing: true
                    border.width: Math.max(4, Math.round(page.inset * 0.6)); border.color: Theme.lastMark
                }
                // The chosen boat.
                Rectangle {
                    visible: page.sel === index
                    anchors.fill: parent; anchors.margins: Math.round(page.inset / 4)
                    color: "transparent"; radius: Math.round(page.cell * 0.16); antialiasing: true
                    border.width: Math.max(8, Math.round(12 * page.u)); border.color: page.app.calm ? Theme.select : Theme.pressed
                }
                // A cell the chosen boat may go to: a white disc with a ring and a dot (move), a cross (meeting)
                // or a small ring (light).
                Rectangle {
                    visible: sq.tk !== undefined
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.5); height: width; radius: width / 2; antialiasing: true
                    color: Theme.paper
                    border.width: Math.max(7, Math.round(11 * page.u)); border.color: sq.tk === 1 ? Theme.bad : Theme.target
                    Rectangle {
                        visible: sq.tk === 0
                        anchors.centerIn: parent
                        width: page.ev(parent.width * 0.3); height: width; radius: width / 2; antialiasing: true
                        color: Theme.target
                    }
                    Repeater {
                        model: sq.tk === 1 ? 2 : 0
                        Rectangle {
                            anchors.centerIn: parent
                            width: page.ev(page.cell * 0.3); height: page.ev(Math.max(6, 9 * page.u)); antialiasing: true
                            rotation: index === 0 ? 45 : -45; color: Theme.bad
                        }
                    }
                    Rectangle {
                        visible: sq.tk === 2
                        anchors.centerIn: parent
                        width: page.ev(parent.width * 0.44); height: width; radius: width / 2; antialiasing: true
                        color: "transparent"; border.width: Math.max(4, Math.round(6 * page.u)); border.color: Theme.target
                    }
                }
                // The cell under the finger.
                Rectangle {
                    visible: page.pend === index
                    anchors.fill: parent; anchors.margins: 2
                    color: "transparent"; border.width: Math.max(6, Math.round(10 * page.u)); border.color: Theme.pressed
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: page.canMove || page.canPlace
            onPressed: (e) => page.pend = page.cellAt(e.x, e.y)
            onPositionChanged: (e) => { const s = page.cellAt(e.x, e.y); if (s !== page.pend) page.pend = s }
            onCanceled: page.pend = -1
            onReleased: (e) => { const s = page.cellAt(e.x, e.y); page.pend = -1; page.tap(s) }
        }
    }

    // The panel: beside the board on its side, under it upright.
    Column {
        id: panel
        objectName: "panel"
        visible: page.phase !== ""
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(20 * page.u)

        // Set-up: what the lighthouse is, the boats, the buttons.
        Label {
            visible: page.phase === "place" || page.phase === "wait"
            width: parent.width; wrapMode: Text.Wrap; font.bold: true
            font.pixelSize: Math.round(Theme.body * page.u)
            text: "Your lighthouse (0) never moves: if any boat but a lantern reaches it, you lose. Hide it behind strong boats, with a fireship near."
        }
        Flow {
            visible: page.phase === "place" || page.phase === "wait"
            width: parent.width
            spacing: Math.round(14 * page.u)
            Repeater {
                model: 8
                Row {
                    width: page.land ? Math.floor((panel.width - Math.round(14 * page.u)) / 2) : Math.floor((panel.width - 3 * Math.round(14 * page.u)) / 4)
                    spacing: Math.round(10 * page.u)
                    Sign { kind: index; width: page.ev(52 * page.u); height: width; anchors.verticalCenter: parent.verticalCenter }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.pixelSize: Math.round(Theme.small * page.u)
                        text: index + " " + page.names[index] + " ×" + page.counts[index]
                    }
                }
            }
        }
        Flow {
            visible: page.phase === "place" || page.phase === "wait"
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Quick set-up"; enabled: page.canPlace; onClicked: { page.sel = -1; page.app.act({ quick: true }) } }
            Btn { u: page.u; text: "Ready"; strong: enabled; enabled: page.canPlace; onClicked: { page.sel = -1; page.app.act({ ready: true }) } }
        }

        // In play and after: the lines of the last fights, the lost boats by rank, the boats afloat.
        // Upright the lines keep room for four lines of text, so the board stays in its place from move to move.
        Column {
            id: lineBox
            visible: page.phase === "play"
            width: panel.width
            spacing: panel.spacing
            height: page.land ? implicitHeight : Math.max(implicitHeight, 4 * Math.ceil(lineMetrics.lineSpacing) + spacing)
            FontMetrics { id: lineMetrics; font.pixelSize: Math.round(Theme.body * page.u) }
            // Before the first fight: how a move goes.
            Label {
                visible: lines.items.length === 0 && !!page.v && page.v.moves < 6
                width: panel.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: "Tap one of your boats: rings show where it can go. Tap a ring to move there. A cross means a"
                    + " meeting; a small ring means your lantern lights that boat."
            }
            Repeater {
                id: lines
                readonly property var items: page.phase === "play" && page.v && page.v.lines ? page.v.lines : []
                model: items.length
                Label {
                    width: panel.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u); font.bold: index === lines.items.length - 1
                    text: page.named(lines.items[index])
                }
            }
        }
        Repeater {
            id: ends
            readonly property var items: page.phase === "over" && page.v && page.v.end ? page.v.end : []
            model: items.length
            Label {
                width: panel.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: index === 0
                text: page.named(ends.items[index])
            }
        }
        // What the board shows after the end: it follows the Last position / Both set-ups button.
        Label {
            visible: page.phase === "over" && !!page.v && !!page.v.start
            width: panel.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.atStart ? "The board shows both set-ups as they began." : "The board shows the last position."
        }
        // Lost boats (a column per rank, a row per side; "?" is a boat lost in the fog) and the counts: side by
        // side upright, one under the other on its side.
        Grid {
            id: countsGrid
            visible: page.phase === "play" || page.phase === "over"
            columns: page.land ? 1 : 2
            columnSpacing: Math.round(30 * page.u); rowSpacing: panel.spacing
            readonly property int infoW: page.land ? panel.width : panel.width - lostTable.width - columnSpacing
            Column {
                id: lostTable
                readonly property int lw: Math.round((page.land ? 150 : 180) * page.u)
                readonly property int cw: page.land ? Math.min(Math.round(130 * page.u), Math.floor((panel.width - lw) / 8)) : Math.round(104 * page.u)
                readonly property int rh: Math.round(52 * page.u)
                spacing: Math.round(6 * page.u)
                Row {
                    Label { width: lostTable.lw; height: lostTable.rh; verticalAlignment: Text.AlignVCenter; font.bold: true; font.pixelSize: Math.round(Theme.small * page.u); text: "Lost" }
                    Repeater {
                        model: 8
                        Item {
                            width: lostTable.cw; height: lostTable.rh
                            Sign { visible: index < 7; kind: index + 1; anchors.centerIn: parent; width: page.ev(Math.min(48 * page.u, lostTable.cw * 0.8)); height: width }
                            Label {
                                visible: index === 7; anchors.centerIn: parent
                                font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "?"
                            }
                        }
                    }
                }
                Repeater {
                    model: 2
                    Row {
                        readonly property var list: !page.v ? [] : index === 0 ? page.v.lost : page.v.theirLost
                        Label {
                            width: lostTable.lw; height: lostTable.rh; verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.small * page.u)
                            text: index === 0 ? "You" : page.otherCap
                        }
                        Repeater {
                            model: 8
                            Label {
                                width: lostTable.cw; height: lostTable.rh
                                horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                                font.pixelSize: Math.round(Theme.body * page.u)
                                readonly property int k: page.lostOf(parent.list, index < 7 ? index + 1 : 8)
                                font.bold: k > 0
                                text: k > 0 ? String(k) : "·"
                            }
                        }
                    }
                }
            }
            Column {
                width: countsGrid.infoW
                spacing: panel.spacing
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: !page.v ? "" : "Afloat: you " + page.v.left + ", " + page.other + " " + page.v.theirLeft
                        + ". Move " + page.v.moves + " of " + page.v.cap + "."
                }
                Label {
                    visible: page.phase === "play"
                    width: parent.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: "A black corner on your boat: " + page.other + " has seen its rank."
                }
                Btn { visible: page.phase === "over"; u: page.u; text: page.showStart ? "Last position" : "Both set-ups"; onClicked: page.showStart = !page.showStart }
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    visible: page.scoreText !== ""
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: page.scoreText
                }
            }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            visible: page.scoreText !== "" && !countsGrid.visible
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.scoreText
        }
        Label {
            id: noteLabel
            width: parent.width; wrapMode: Text.Wrap
            visible: !!page.lk && page.lk.note !== ""
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.lk ? page.lk.note : ""
        }
    }

    // A linked game that is not playing yet, or no longer: a card over the board (shell/LinkCard.qml).
    LinkCard {
        id: linkCard
        app: page.app
        game: "Night raid"
        waitButton: page.lk && page.lk.state === "away" ? "Wait" : "Set up my boats"
        joinHint: "On a second tablet: Night raid, New, With a code, Type a code. In a browser: open the address, then type the code."
        showAddress: true
        onNewGame: newSheet.open()
    }

    EndCard {
        app: page.app
        result: !page.v || page.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.result || ""
        together: page.together
        otherName: page.together ? page.other : ""
        winWord: "You win"
        lossWord: page.together ? page.other + " wins" : page.v && page.v.mode === "tablet" ? "The tablet wins" : "The other player wins"
        text: !page.v || !page.v.end || page.v.end.length === 0 ? "" : page.named(page.v.end[0])
        extra: Component {
            Column {
                spacing: Math.round(10 * page.u)
                Repeater {
                    id: endRep
                    readonly property var items: page.v && page.v.end ? page.v.end.slice(1) : []
                    model: items.length
                    Label {
                        width: parent.width; wrapMode: Text.Wrap
                        font.pixelSize: Math.round(Theme.body * page.u)
                        text: page.named(endRep.items[index])
                    }
                }
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    visible: page.atStart
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: "The board shows both set-ups as they began."
                }
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    visible: !page.together && !!page.v && (!!page.v.theyAgain || !!page.v.again)
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: !page.v ? "" : page.v.theyAgain && !page.v.again ? "The other player wants another round."
                        : page.v.again && !page.v.theyAgain ? "Waiting for the other player." : ""
                }
            }
        }
        againWaits: !page.together && !!page.v && !!page.v.again && !page.v.theyAgain
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new round at that level; app.newGame puts the level in.
            if (page.app.nextLevel > 0) page.app.newGame({ mode: "tablet" })
            else page.app.act({ again: true })
        }
    }

    // New: "Who plays?" and the level against the tablet (shell/WhoSheet.qml); two tablets through the lobby,
    // or with a code for a browser or a tablet outside the lobby.
    WhoSheet {
        id: newSheet
        app: page.app; game: "raid"; lk: page.lk
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        onStart: (way) => page.app.play("tablet", { mode: "tablet", level: lv.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.level ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
    }
}
