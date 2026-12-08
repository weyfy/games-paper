import QtQuick
import "../../shell"
import "../../shell/points"

// Fox and geese on the cross of 33 points. The geese: tap a goose, then a ring where it may step (forward or
// sideways). The fox: its rings show at once; tap one to step or to jump a goose. After a jump the fox may jump
// again: tap the next ring, or Stop. The fox is a fox's head and the geese are geese, so the two differ by shape
// with colour off; with colour on the fox is red and the geese blue.
// Marks: the last turn a yellow disc where it ended and a red square where it began, a taken goose a red cross,
// the chosen piece a blue ring, its rings blue with a dot, a hint a green double ring. While the finger is down,
// a black ring marks the point under it.
// Two players across the table (Prefs.faceToFace, upright only): the far player's line and buttons turn round.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property bool ftf: !!v && !duo && v.mode === "two" && Prefs.faceToFace && !land
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human)

    readonly property int m: Math.round(30 * u)
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int sideH: Math.round(300 * u)
    readonly property int toolsH: land ? 0 : ftf ? 2 * sideH : Math.round(400 * u)
    readonly property int boardS: Math.min(Math.round(1500 * u), width - toolsW - 2 * m, height - bar.height - toolsH - 2 * m)

    property int pick: -1 // the goose the player chose
    onVChanged: pick = -1
    // The fox's turn: the fox is chosen at once (there is only one).
    readonly property int sel: !v || !myTurn ? -1 : v.turn === 2 && v.moves.length > 0 ? v.moves[0][0] : pick
    readonly property bool hintStop: !!v && v.hint.length === 1 && v.hint[0] === -1

    function sideName(p) { return p === 1 ? "the geese" : "the fox" }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + sideName(p)
        if (v.mode === "tablet") return p === v.human ? "You, " + sideName(p) : "Tablet, " + Levels.seat(v.level)
        return p === 1 ? "Geese" : "Fox"
    }
    function movesFrom(f) {
        const out = []
        if (!v || f < 0) return out
        for (let i = 0; i < v.moves.length; i++) if (v.moves[i][0] === f) out.push(v.moves[i][1])
        return out
    }
    function tap(p) {
        if (p < 0 || !myTurn) return
        if (v.turn === 1 && v.cells[p] === 1) {
            if (pick === p) pick = -1
            else if (movesFrom(p).length > 0) pick = p
            else app.notice("This goose cannot move: geese go forward or sideways")
            return
        }
        if (sel >= 0 && movesFrom(sel).indexOf(p) >= 0) { const f = sel; pick = -1; app.act({ move: [f, p] }); return }
        if (v.turn === 1 && pick < 0) app.notice("Tap a goose first")
        else if (v.turn === 2) app.notice(v.chain ? "Tap a ring to jump again, or Stop" : "Tap a ring: the fox steps along a line or jumps a goose")
        pick = -1
    }
    function pieceColour(p) { return p === 2 ? Theme.player1 : Theme.player2 }

    // The pieces, drawn once each time one lands on a point.
    Component {
        id: drawn
        Canvas {
            id: cv
            readonly property int who: parent ? parent.who : 0
            readonly property string look: [who, width, Theme.on].join(",")
            antialiasing: true
            onLookChanged: requestPaint()
            onPaint: {
                const g = getContext("2d")
                g.reset()
                const s = width
                const lw = Math.max(3, Math.round(s * 0.05))
                const P = (x, y) => [x * s, y * s]
                const poly = (pts) => { g.beginPath(); pts.forEach((q, i) => { const p = P(q[0], q[1]); if (i === 0) g.moveTo(p[0], p[1]); else g.lineTo(p[0], p[1]) }); g.closePath() }
                g.lineJoin = "round"
                if (who === 2) {
                    // A fox's head: two pointed ears, broad cheeks, a pointed snout.
                    const head = [[0.04, 0.42], [0.12, 0.04], [0.38, 0.27], [0.62, 0.27], [0.88, 0.04], [0.96, 0.42], [0.5, 0.97]]
                    poly(head); g.fillStyle = page.pieceColour(2); g.fill()
                    g.lineWidth = lw; g.strokeStyle = Theme.ink; g.stroke()
                    // The inner ears and the eyes in paper, the pupils and the nose in ink.
                    g.fillStyle = Theme.paper
                    poly([[0.16, 0.16], [0.32, 0.3], [0.2, 0.36]]); g.fill()
                    poly([[0.84, 0.16], [0.68, 0.3], [0.8, 0.36]]); g.fill()
                    for (const x of [0.33, 0.67]) {
                        g.beginPath(); g.ellipse(s * (x - 0.09), s * 0.42, s * 0.18, s * 0.12); g.fill()
                        g.beginPath(); g.fillStyle = Theme.ink; g.ellipse(s * (x - 0.035), s * 0.445, s * 0.07, s * 0.07); g.fill()
                        g.fillStyle = Theme.paper
                    }
                    g.beginPath(); g.ellipse(s * 0.42, s * 0.8, s * 0.16, s * 0.1); g.fillStyle = Theme.on ? Theme.ink : Theme.paper; g.fill()
                } else {
                    // A goose seen from the side: round body, long neck, head and beak to the right.
                    const shape = () => {
                        g.beginPath()
                        g.ellipse(s * 0.04, s * 0.48, s * 0.74, s * 0.46)
                        g.moveTo(s * 0.52, s * 0.6); g.lineTo(s * 0.6, s * 0.26); g.lineTo(s * 0.78, s * 0.26); g.lineTo(s * 0.72, s * 0.62); g.closePath()
                        g.moveTo(s * 0.84, s * 0.2)
                        g.arc(s * 0.69, s * 0.2, s * 0.15, 0, 2 * Math.PI)
                    }
                    // The rim: a wide ink line under the fill, so only its outer half shows.
                    shape(); g.lineWidth = 2 * lw; g.strokeStyle = Theme.ink; g.stroke()
                    poly([[0.8, 0.12], [0.99, 0.22], [0.8, 0.3]]); g.fillStyle = Theme.ink; g.fill()
                    shape(); g.fillStyle = page.pieceColour(1); g.fill()
                    // The wing and the eye.
                    g.beginPath(); g.moveTo(s * 0.16, s * 0.66); g.quadraticCurveTo(s * 0.36, s * 0.84, s * 0.58, s * 0.7)
                    g.lineWidth = lw; g.strokeStyle = Theme.on ? Theme.paper : Theme.ink; g.stroke()
                    g.beginPath(); g.ellipse(s * 0.68, s * 0.14, s * 0.07, s * 0.07); g.fillStyle = Theme.on ? Theme.paper : Theme.ink; g.fill()
                }
            }
        }
    }

    Bar {
        id: bar
        app: page.app; title: "Fox and geese"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " " + page.v.status : ""))
            : page.lk ? card.note : page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    PointBoard {
        id: board
        visible: !!page.v
        u: page.u; calm: page.app.calm
        shape: "cross"; cols: 7; rows: 7
        step: Math.floor(page.boardS / 7)
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: page.ftf ? bar.height + page.sideH + Math.round((page.height - bar.height - 2 * page.sideH - height) / 2)
            : bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        piece: drawn
        cells: page.v ? page.v.cells : []
        last: page.v && page.v.last.length > 1 ? page.v.last.slice(1) : []
        from: page.v && page.v.last.length > 1 ? [page.v.last[0]] : []
        taken: page.v ? page.v.took : []
        targets: page.myTurn ? page.movesFrom(page.sel) : []
        hint: page.v ? page.v.hint.filter(p => p >= 0) : []
        sel: page.sel
        active: page.myTurn
        onTapped: (p) => page.tap(p)
    }

    // One player's line: the piece, the name, what is left; face to face also the status and buttons.
    component Side: Item {
        id: side
        property int who: 1
        property bool own: false
        readonly property bool toMove: !!page.v && !page.v.over && page.v.turn === side.who
        height: col.implicitHeight
        Column {
            id: col
            width: parent.width
            spacing: Math.round(14 * page.u)
            Row {
                spacing: Math.round(16 * page.u)
                Loader {
                    anchors.verticalCenter: parent.verticalCenter
                    readonly property int who: side.who
                    width: board.ev(64 * page.u); height: width
                    sourceComponent: drawn
                }
                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove; text: page.playerName(side.who) }
                    Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: side.toMove }
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.max(0, side.width - x); wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: !page.v ? "" : side.who === 1 ? page.v.geese + " geese, move first" : "wins below " + page.v.need + " geese"
                }
            }
            Label {
                visible: side.own
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove
                text: !page.v ? "" : page.v.over || side.toMove ? page.v.status : "Wait: " + (side.who === 2 ? "the geese move." : "the fox moves.")
            }
            Flow {
                visible: side.own
                width: parent.width; spacing: Math.round(16 * page.u)
                Btn { u: page.u; visible: side.who === 2; text: "Stop"; strong: page.hintStop; enabled: side.toMove && !!page.v && page.v.chain && page.myTurn; onClicked: page.app.act({ stop: true }) }
                Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
                Btn { u: page.u; text: "Hint"; enabled: side.toMove && page.myTurn; onClicked: page.app.act({ hint: true }) }
            }
        }
    }

    Side {
        visible: page.ftf
        who: 2; own: true; rotation: 180
        x: Math.round(40 * page.u); width: page.width - 2 * x
        y: bar.height + Math.round((page.sideH - height) / 2)
    }
    Side {
        visible: page.ftf
        who: 1; own: true
        x: Math.round(40 * page.u); width: page.width - 2 * x
        y: page.height - page.sideH + Math.round((page.sideH - height) / 2)
    }

    Column {
        visible: !page.ftf
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(36 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Side { who: 1; width: parent.width }
        Side { who: 2; width: parent.width }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; visible: !!page.v && page.v.chain; text: "Stop"; strong: page.hintStop; enabled: page.myTurn; onClicked: page.app.act({ stop: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u)
            text: "Geese step forward or sideways along a line, never back. The fox steps along any line, or jumps a goose "
                + "and takes it. The geese win when the fox cannot move."
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.draw ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? (page.v.winner === 1 ? "The geese win" : "The fox wins") : "You win"
        text: page.v ? page.v.status : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Fox and geese"; onNewGame: newSheet.open() }

    WhoSheet {
        id: newSheet
        app: page.app; game: "foxgeese"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked" })
        onStart: (way) => { Prefs.faceToFace = ftfChoice.value; page.app.newGame({ mode: way, human: plays.value, level: lv.value }) }
        onOpening: ftfChoice.value = Prefs.faceToFace
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, "The geese (first)"], [2, "The fox"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 4 strong)"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"]] }
        Choice { id: ftfChoice; visible: newSheet.way === "two"; width: parent.width; u: page.u; title: "Two players across the table: the far line turns round"; options: [[false, "No"], [true, "Yes"]] }
    }
}
