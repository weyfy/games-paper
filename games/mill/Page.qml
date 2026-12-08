import QtQuick
import "../../shell"

// Mill. Tap a point to place a piece; later tap a piece, then a point to move it. After a mill, tap a piece of the
// other side to take it. The first player's pieces are filled; the second player's have a heavy rim.
// Colour on: red and blue pieces on a wood board; the last move yellow; a new mill a green bar; pieces that may be
// taken a red square frame; the chosen piece a blue ring, its targets blue dots. Each mark has its own shape.
// While the finger is down, a black ring marks the point under it.
// Two players across the table (Prefs.faceToFace, upright only): the far player's line and buttons turn round.
Item {
    id: page
    property var app
    readonly property real u: app.u
    // On two devices (v.duo, kit/duo) the game room checks each move; this tablet plays one side only.
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    // At a table of two tablets the band names the other person; with a code it says "They".
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property bool ftf: !!v && !duo && v.mode === "two" && Prefs.faceToFace && !land
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human)

    readonly property int m: Math.round(30 * u)
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    function handText(who) {
        if (!v) return ""
        return v.hand[who - 1] > 0 ? v.hand[who - 1] + " to place, " + v.on[who - 1] + " on the board" : v.on[who - 1] + " on the board"
    }
    readonly property int sideH: Math.round(300 * u)
    readonly property int toolsH: land ? 0 : ftf ? 2 * sideH : Math.round(400 * u)
    readonly property int boardS: Math.min(Math.round(1500 * u), width - toolsW - 2 * m,
        height - bar.height - toolsH - 2 * m)
    readonly property int step: Math.floor(boardS / 7)
    // Whole pixels: a point's middle, and an even size so a centred shape starts on a whole pixel.
    function c(g) { return Math.round((g + 0.5) * step) }
    function ev(x) { return 2 * Math.round(x / 2) }
    // The points on the 7 x 7 grid, as in mill.go.
    readonly property var grid: [[0, 0], [3, 0], [6, 0], [1, 1], [3, 1], [5, 1], [2, 2], [3, 2], [4, 2],
        [0, 3], [1, 3], [2, 3], [4, 3], [5, 3], [6, 3], [2, 4], [3, 4], [4, 4], [1, 5], [3, 5], [5, 5], [0, 6], [3, 6], [6, 6]]
    // The board's lines as [column, row, column, row].
    readonly property var lines: [[0, 0, 6, 0], [1, 1, 5, 1], [2, 2, 4, 2], [0, 3, 2, 3], [4, 3, 6, 3], [2, 4, 4, 4],
        [1, 5, 5, 5], [0, 6, 6, 6], [0, 0, 0, 6], [1, 1, 1, 5], [2, 2, 2, 4], [3, 0, 3, 2], [3, 4, 3, 6], [4, 2, 4, 4],
        [5, 1, 5, 5], [6, 0, 6, 6]]

    property int sel: -1  // the chosen piece
    property int pend: -1 // the point under the finger
    onVChanged: sel = -1

    function colourName(p) { return Theme.on ? (p === 1 ? "Red" : "Blue") : (p === 1 ? "Black" : "White") }
    function named(s) { return Theme.on ? s.replace("Black", "Red").replace("White", "Blue") : s }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + colourName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, " + Levels.seat(v.level, 4)
        return colourName(p)
    }
    function discColour(p) { return p === 1 ? Theme.player1 : Theme.player2 }
    function hasStep(f, t) {
        if (!v) return false
        for (let i = 0; i < v.steps.length; i++) if (v.steps[i][0] === f && (t === undefined || v.steps[i][1] === t)) return true
        return false
    }
    function pointAt(x, y) {
        for (let i = 0; i < 24; i++) {
            const dx = x - (grid[i][0] + 0.5) * step, dy = y - (grid[i][1] + 0.5) * step
            if (dx * dx + dy * dy < step * step * 0.2) return i
        }
        return -1
    }
    function tap(p) {
        if (p < 0 || !myTurn) return
        if (v.phase === "place") { if (hasStep(-1, p)) app.act({ place: p }); return }
        if (v.phase === "take") {
            if (v.takes.indexOf(p) >= 0) app.act({ take: p })
            else app.notice(v.cells[p] === 3 - v.turn ? "This piece stands in a mill: take another one" : "Tap a piece of the other side")
            return
        }
        if (v.cells[p] === v.turn) {
            if (sel === p) sel = -1
            else if (hasStep(p)) sel = p
            else app.notice("This piece cannot move")
            return
        }
        if (sel >= 0 && hasStep(sel, p)) { const f = sel; sel = -1; app.act({ move: [f, p] }); return }
        sel = -1
    }
    function targetOf(p) {
        if (!v || !myTurn || !app.calm) return false
        if (v.phase === "move" || v.phase === "fly") return sel >= 0 && hasStep(sel, p)
        return false
    }

    Bar {
        id: bar
        app: page.app; title: "Mill"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " " + page.named(page.v.status) : ""))
            : page.lk ? card.note : page.v ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: 7 * page.step; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: page.ftf ? bar.height + page.sideH + Math.round((page.height - bar.height - 2 * page.sideH - height) / 2)
            : bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.on ? Theme.board : Theme.paper
        border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(16 * page.u); antialiasing: true

        Repeater {
            model: page.lines
            Rectangle {
                readonly property var l: modelData
                readonly property int w: 2 * Math.max(2, Math.round(3 * page.u))
                x: page.c(l[0]) - w / 2; y: page.c(l[1]) - w / 2
                width: page.c(l[2]) - page.c(l[0]) + w; height: page.c(l[3]) - page.c(l[1]) + w
                color: Theme.ink
            }
        }
        // The mill the last move closed: a broad bar along its line.
        Rectangle {
            readonly property var ml: page.v ? page.v.mill : []
            visible: ml.length === 3
            readonly property var a: visible ? page.grid[ml[0]] : [0, 0]
            readonly property var b: visible ? page.grid[ml[2]] : [0, 0]
            readonly property int w: page.ev(30 * page.u)
            x: page.c(Math.min(a[0], b[0])) - w / 2; y: page.c(Math.min(a[1], b[1])) - w / 2
            width: Math.abs(page.c(b[0]) - page.c(a[0])) + w; height: Math.abs(page.c(b[1]) - page.c(a[1])) + w
            radius: w / 2; antialiasing: true
            color: Theme.on ? Theme.good : Theme.grey2
        }
        Repeater {
            model: 24
            Item {
                id: pt
                readonly property int p: page.v ? page.v.cells[index] : 0
                readonly property int d: page.ev(page.step * 0.72)
                readonly property bool last: !!page.v && page.v.last.length === 2 && page.v.last[1] === index
                readonly property bool from: !!page.v && page.v.last.length === 2 && page.v.last[0] === index
                readonly property bool hinted: !!page.v && page.v.hint.indexOf(index) >= 0
                x: page.c(page.grid[index][0]); y: page.c(page.grid[index][1])
                // The last move: a yellow disc under the piece; where it came from, a small open square.
                Rectangle {
                    visible: pt.last
                    width: page.ev(pt.d * 1.3); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                    color: Theme.lastFill; border.width: Theme.line; border.color: Theme.ink
                }
                Rectangle {
                    visible: pt.from && pt.p === 0
                    width: page.ev(pt.d * 0.42); height: width; x: -width / 2; y: -height / 2
                    color: Theme.paper; border.width: Math.max(5, Math.round(8 * page.u)); border.color: Theme.lastMark
                }
                // An empty point.
                Rectangle {
                    visible: pt.p === 0 && !pt.from
                    width: page.ev(page.step * 0.2); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                    color: Theme.ink
                }
                // A target of the chosen piece: a ring with a dot.
                Rectangle {
                    visible: pt.p === 0 && page.targetOf(index)
                    width: page.ev(page.step * 0.42); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                    color: Theme.paper; border.width: Math.max(7, Math.round(12 * page.u)); border.color: Theme.target
                }
                Rectangle {
                    visible: pt.p > 0
                    width: pt.d; height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                    color: page.discColour(pt.p)
                    border.width: pt.p === 2 ? Math.max(6, Math.round(12 * page.u)) : Math.max(2, Math.round(3 * page.u))
                    border.color: Theme.ink
                    // The piece that moved last: a dot in its middle.
                    Rectangle {
                        visible: pt.last
                        anchors.centerIn: parent
                        width: page.ev(parent.width * 0.24); height: width; radius: width / 2; antialiasing: true
                        color: pt.p === 1 || Theme.on ? Theme.paper : Theme.ink
                    }
                }
                // A piece that may be taken: a square frame.
                Rectangle {
                    visible: pt.p > 0 && !!page.v && page.v.phase === "take" && page.v.takes.indexOf(index) >= 0 && page.myTurn
                    width: page.ev(pt.d * 1.22); height: width; x: -width / 2; y: -height / 2
                    color: "transparent"; border.width: Math.max(7, Math.round(10 * page.u))
                    border.color: page.app.calm ? Theme.bad : Theme.pressed
                }
                // The piece taken in the last turn: a cross.
                Repeater {
                    model: page.v && page.v.taken === index && pt.p === 0 ? 2 : 0
                    Rectangle {
                        width: page.ev(pt.d * 0.6); height: page.ev(Math.max(6, 10 * page.u)); x: -width / 2; y: -height / 2; antialiasing: true
                        rotation: index === 0 ? 45 : -45; color: Theme.bad
                    }
                }
                // The chosen piece: a thick ring round it.
                Rectangle {
                    visible: page.sel === index
                    width: page.ev(pt.d * 1.34); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                    color: "transparent"; border.width: Math.max(8, Math.round(14 * page.u))
                    border.color: page.app.calm ? Theme.select : Theme.pressed
                }
                // A hint: a double ring.
                Repeater {
                    model: pt.hinted ? 2 : 0
                    Rectangle {
                        width: page.ev(pt.d * (index === 0 ? 1.5 : 1.25)); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                        color: "transparent"; border.width: Math.max(4, Math.round(6 * page.u)); border.color: Theme.good
                    }
                }
                // The point under the finger.
                Rectangle {
                    visible: page.pend === index
                    width: page.ev(pt.d * 1.12); height: width; radius: width / 2; antialiasing: true; x: -width / 2; y: -height / 2
                    color: "transparent"; border.width: Math.max(6, Math.round(10 * page.u)); border.color: Theme.pressed
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: page.myTurn
            onPressed: (e) => page.pend = page.pointAt(e.x, e.y)
            onPositionChanged: (e) => { const p = page.pointAt(e.x, e.y); if (p !== page.pend) page.pend = p }
            onCanceled: page.pend = -1
            onReleased: (e) => { const p = page.pointAt(e.x, e.y); page.pend = -1; page.tap(p) }
        }
    }

    // One player's line: piece, name, pieces in hand, and in face-to-face play their own status and buttons.
    component Side: Item {
        id: side
        property int who: 1
        property bool own: false // the line has its own status and buttons (face to face)
        readonly property bool toMove: !!page.v && !page.v.over && page.v.turn === side.who
        height: col.implicitHeight
        Column {
            id: col
            width: parent.width
            spacing: Math.round(14 * page.u)
            Row {
                spacing: Math.round(16 * page.u)
                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: page.ev(56 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: page.discColour(side.who)
                    border.width: side.who === 2 ? Math.max(5, Math.round(10 * page.u)) : Math.max(3, Math.round(6 * page.u)); border.color: Theme.ink
                }
                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove; text: page.playerName(side.who) }
                    Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: side.toMove }
                }
                // The pieces still to place, as small discs.
                Row {
                    visible: !page.land
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: Math.round(6 * page.u)
                    Repeater {
                        model: page.land || !page.v ? 0 : page.v.hand[side.who - 1]
                        Rectangle {
                            width: page.ev(34 * page.u); height: width; radius: width / 2; antialiasing: true
                            color: page.discColour(side.who); border.width: side.who === 2 ? Math.max(4, Math.round(6 * page.u)) : 2; border.color: Theme.ink
                        }
                    }
                }
                Label {
                    visible: !page.land
                    anchors.verticalCenter: parent.verticalCenter
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: page.handText(side.who)
                }
            }
            // On its side the line is narrow: the pieces to place go under the name.
            Column {
                visible: page.land
                leftPadding: page.ev(56 * page.u) + Math.round(16 * page.u)
                spacing: Math.round(10 * page.u)
                Row {
                    spacing: Math.round(6 * page.u)
                    Repeater {
                        model: page.land && page.v ? page.v.hand[side.who - 1] : 0
                        Rectangle {
                            width: page.ev(34 * page.u); height: width; radius: width / 2; antialiasing: true
                            color: page.discColour(side.who); border.width: side.who === 2 ? Math.max(4, Math.round(6 * page.u)) : 2; border.color: Theme.ink
                        }
                    }
                }
                Label { font.pixelSize: Math.round(Theme.small * page.u); text: page.handText(side.who) }
            }
            Label {
                visible: side.own
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove
                text: !page.v ? "" : page.v.over || side.toMove ? page.named(page.v.status) : "Wait: " + page.colourName(3 - side.who) + " is to move."
            }
            Flow {
                visible: side.own
                width: parent.width; spacing: Math.round(16 * page.u)
                Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
                Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: side.toMove && page.myTurn; onClicked: page.app.act({ hint: true }) }
            }
        }
    }

    // Face to face: the far player's line turned round above the board, the near player's below.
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

    // Otherwise: both players, then the buttons, below the board or at the side.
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
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u)
            text: !page.v ? "" : page.v.flying ? "With three pieces left, a player's pieces may jump to any free point."
                : "Pieces never jump: with three left, they still move along the lines."
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.winner === 0 ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.colourName(page.v.winner) + " wins" : "You win"
        text: page.v ? page.named(page.v.status) : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level, flying: page.v.flying })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Mill"; onNewGame: newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "mill"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", flying: fly.value })
        onStart: (way) => { Prefs.faceToFace = ftfChoice.value; page.app.newGame({ mode: way, human: plays.value, level: lv.value, flying: fly.value }) }
        onOpening: ftfChoice.value = Prefs.faceToFace
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, page.colourName(1) + " (first)"], [2, page.colourName(2) + " (second)"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 4 strong)"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"]] }
        Choice { id: fly; width: parent.width; u: page.u; title: "With three pieces left, may they jump?"; value: page.v ? page.v.flying : true; options: [[true, "Yes, jump"], [false, "No"]] }
        Choice { id: ftfChoice; visible: newSheet.way === "two"; width: parent.width; u: page.u; title: "Two players across the table: the far line turns round"; options: [[false, "No"], [true, "Yes"]] }
    }
}
