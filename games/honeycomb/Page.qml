import QtQuick
import "../../shell"
import "../../shell/points"

// Honeycomb: tap a free cell to place a stone. The first side connects top and bottom (the solid bands), the second
// side left and right (the bands with an ink rim, like its stones). After the first stone the second side may
// swap: take that stone over instead of placing one. Upright the rhombus stands up (each column half a cell
// lower than the one to its left), on its side it lies wide; top, bottom, left and right stay the same.
// Colour on: red and blue stones on wood; the last stone a yellow disc; the winning chain a green square in each
// stone; a hint a green double ring. While the finger is down, a black ring marks the cell under it.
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

    readonly property int n: v ? v.size : 11
    readonly property int m: Math.round(30 * u)
    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int sideH: Math.round(260 * u)
    readonly property int toolsH: land ? 0 : ftf ? 2 * sideH : Math.round(400 * u)
    readonly property real r3: Math.sqrt(3)
    // The free space for the board, and the cell size that fills it (a cell measured across its flats).
    readonly property int freeW: width - toolsW - 2 * m
    readonly property int freeH: height - bar.height - toolsH - 2 * m
    readonly property int cell: Math.floor(Math.min(160 * u, land
        ? Math.min(freeW / (n + (n - 1) / 2), freeH / ((n - 1) * r3 / 2 + 2 / r3))
        : Math.min(freeH / (n + (n - 1) / 2), freeW / ((n - 1) * r3 / 2 + 2 / r3))))

    function colourName(p) { return Theme.on ? (p === 1 ? "Red" : "Blue") : (p === 1 ? "Black" : "White") }
    function named(s) { return s.replace(/\{1\}/g, colourName(1)).replace(/\{2\}/g, colourName(2)) }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + colourName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, " + Levels.seat(v.level)
        return colourName(p)
    }
    function tap(p) {
        if (p < 0 || !myTurn) return
        if (v.cells[p] === 0) app.act({ play: p })
        else app.notice(v.canSwap ? "This cell is taken: tap a free one, or Swap" : "This cell is taken: tap a free one")
    }

    Bar {
        id: bar
        app: page.app; title: "Honeycomb"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " " + page.named(page.v.status) : ""))
            : page.lk ? card.note : page.v ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    PointBoard {
        id: board
        visible: !!page.v
        u: page.u; calm: page.app.calm
        shape: "hex"; tall: !page.land; cols: page.n; rows: page.n
        step: page.cell
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: page.ftf ? bar.height + page.sideH + Math.round((page.height - bar.height - 2 * page.sideH - height) / 2)
            : bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        cells: page.v ? page.v.cells : []
        last: page.v && page.v.last >= 0 ? [page.v.last] : []
        path: page.v ? page.v.path : []
        hint: page.v && page.v.hint >= 0 ? [page.v.hint] : []
        active: page.myTurn
        onTapped: (p) => page.tap(p)
    }

    // One player's line: stone, name, the edges to connect; face to face also the status and buttons.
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
                    text: side.who === 1 ? "connects top and bottom, starts" : "connects left and right"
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
                Btn { u: page.u; visible: side.who === 2; text: "Swap"; strong: !!page.v && page.v.hint === -1; enabled: side.toMove && !!page.v && page.v.canSwap && page.myTurn; onClicked: page.app.act({ swap: true }) }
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

    // The player lines; below them (upright) or at the foot of the right column (on its side) the buttons and help,
    // so no wide band of bare paper stays under the board when it lies wide.
    Column {
        id: sides
        visible: !page.ftf
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(36 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Side { who: 1; width: parent.width }
        Side { who: 2; width: parent.width }
    }
    Column {
        visible: !page.ftf
        x: sides.x; width: sides.width
        y: page.land ? page.height - page.m - height : sides.y + sides.height + Math.round(24 * page.u)
        spacing: Math.round(24 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; visible: !!page.v && page.v.canSwap; text: "Swap"; strong: !!page.v && page.v.hint === -1; enabled: page.myTurn; onClicked: page.app.act({ swap: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u)
            text: !page.v ? "" : page.v.swapped ? "Swapped: the second player took the first stone over."
                : "After the first stone the second player may swap: take that stone over instead of placing one."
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
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Honeycomb"; onNewGame: newSheet.open() }

    WhoSheet {
        id: newSheet
        app: page.app; game: "honeycomb"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", size: sz.value })
        onStart: (way) => { Prefs.faceToFace = ftfChoice.value; page.app.newGame({ mode: way, human: plays.value, level: lv.value, size: sz.value }) }
        onOpening: ftfChoice.value = Prefs.faceToFace
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, page.colourName(1) + " (first, top and bottom)"], [2, page.colourName(2) + " (second, left and right)"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 4 strong)"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"]] }
        Choice { id: sz; width: parent.width; u: page.u; title: "Board"; value: page.v ? page.v.size : 11; options: [[7, "7 by 7"], [9, "9 by 9"], [11, "11 by 11"]] }
        Choice { id: ftfChoice; visible: newSheet.way === "two"; width: parent.width; u: page.u; title: "Two players across the table: the far line turns round"; options: [[false, "No"], [true, "Yes"]] }
    }
}
