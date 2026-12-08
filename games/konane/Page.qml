import QtQuick
import "../../shell"
import "../../shell/points"

// Konane. At the start each side takes one stone off (a marked one: a square frame). Then tap one of your stones,
// then a ring where it lands: it jumps one stone of the other side, or several in one straight line. Who cannot
// jump loses. The first side's stones are filled; the second side's have a heavy rim.
// Colour on: red and blue stones on a wood board; the last move a yellow disc, where it came from a red square,
// the stones it took a red cross; the chosen stone a blue ring, its landings blue rings with a dot; a hint a
// green double ring. Each mark has its own shape. While the finger is down, a black ring marks the point under it.
// Two players across the table (Prefs.faceToFace, upright only): the far player's line and buttons turn round.
Item {
    id: page
    property var app
    readonly property real u: app.u
    // On two devices (v.duo, kit/duo) the game room checks each move; this tablet plays one side only.
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property bool ftf: !!v && !duo && v.mode === "two" && Prefs.faceToFace && !land
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human)

    readonly property int n: v ? v.size : 8
    readonly property int m: Math.round(30 * u)
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int sideH: Math.round(300 * u)
    readonly property int toolsH: land ? 0 : ftf ? 2 * sideH : Math.round(400 * u)
    readonly property int boardS: Math.min(Math.round(1500 * u), width - toolsW - 2 * m, height - bar.height - toolsH - 2 * m)

    property int sel: -1 // the chosen stone
    onVChanged: sel = -1

    function colourName(p) { return Theme.on ? (p === 1 ? "Red" : "Blue") : (p === 1 ? "Black" : "White") }
    function named(s) { return s.replace(/\{1\}/g, colourName(1)).replace(/\{2\}/g, colourName(2)) }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + colourName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, " + Levels.seat(v.level)
        return colourName(p)
    }
    function jumpsFrom(f) {
        const out = []
        if (!v) return out
        for (let i = 0; i < v.jumps.length; i++) if (v.jumps[i][0] === f) out.push(v.jumps[i][1])
        return out
    }
    function tap(p) {
        if (p < 0 || !myTurn) return
        if (v.phase === "remove") {
            if (v.removes.indexOf(p) >= 0) app.act({ remove: p })
            else app.notice("Take off one of the marked stones")
            return
        }
        if (v.cells[p] === v.turn) {
            if (sel === p) sel = -1
            else if (jumpsFrom(p).length > 0) sel = p
            else app.notice("This stone has no jump")
            return
        }
        if (sel >= 0 && jumpsFrom(sel).indexOf(p) >= 0) { const f = sel; sel = -1; app.act({ jump: [f, p] }); return }
        if (sel >= 0) app.notice("A stone jumps in a straight line over a stone of the other side")
        sel = -1
    }

    Bar {
        id: bar
        app: page.app; title: "Konane"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " " + page.named(page.v.status) : ""))
            : page.lk ? card.note : page.v ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    PointBoard {
        id: board
        visible: !!page.v
        u: page.u; calm: page.app.calm
        shape: "square"; cols: page.n; rows: page.n
        step: Math.floor(page.boardS / page.n)
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: page.ftf ? bar.height + page.sideH + Math.round((page.height - bar.height - 2 * page.sideH - height) / 2)
            : bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        cells: page.v ? page.v.cells : []
        readonly property bool removal: !!page.v && page.v.last.length === 2 && page.v.last[0] < 0
        last: page.v && page.v.last.length === 2 && !removal ? [page.v.last[1]] : []
        from: page.v && page.v.last.length === 2 && !removal ? [page.v.last[0]] : []
        taken: !page.v ? [] : removal ? [page.v.last[1]] : page.v.taken
        marked: page.v && page.v.phase === "remove" && page.myTurn ? page.v.removes : []
        targets: page.sel >= 0 && page.myTurn ? page.jumpsFrom(page.sel) : []
        hint: page.v ? page.v.hint : []
        sel: page.sel
        active: page.myTurn
        onTapped: (p) => page.tap(p)
    }

    // One player's line: stone, name, stones left, and in face-to-face play their own status and buttons.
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
                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: board.ev(56 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: side.who === 1 ? Theme.player1 : Theme.player2
                    border.width: side.who === 2 ? Math.max(5, Math.round(10 * page.u)) : Math.max(3, Math.round(6 * page.u)); border.color: Theme.ink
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
                    text: !page.v ? "" : page.v.left[side.who - 1] + " on the board" + (side.who === 1 ? ", moves first" : "")
                }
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
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u)
            text: "A stone jumps over one stone of the other side onto a free point, across or down, never on a slant. "
                + "It may jump again in the same line."
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.colourName(page.v.winner) + " wins" : "You win"
        text: page.v ? page.named(page.v.status) : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level, size: page.v.size })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Konane"; onNewGame: newSheet.open() }

    WhoSheet {
        id: newSheet
        app: page.app; game: "konane"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", size: sz.value })
        onStart: (way) => { Prefs.faceToFace = ftfChoice.value; page.app.newGame({ mode: way, human: plays.value, level: lv.value, size: sz.value }) }
        onOpening: ftfChoice.value = Prefs.faceToFace
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, page.colourName(1) + " (first)"], [2, page.colourName(2) + " (second)"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 4 strong)"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"]] }
        Choice { id: sz; width: parent.width; u: page.u; title: "Board"; value: page.v ? page.v.size : 8; options: [[6, "6 by 6"], [8, "8 by 8"]] }
        Choice { id: ftfChoice; visible: newSheet.way === "two"; width: parent.width; u: page.u; title: "Two players across the table: the far line turns round"; options: [[false, "No"], [true, "Yes"]] }
    }
}
