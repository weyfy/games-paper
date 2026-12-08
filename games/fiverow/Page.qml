import QtQuick
import "../../shell"

// Five in a row. Tap a free square to place a stone; five or more in a line across, down or diagonally wins.
// The 3 by 3 board for children needs three in a row. The last stone carries a dot on a yellow square; the
// winning line a green ring round each stone; a hint is a green double ring. The second player's stones have a
// heavy rim, so the sides differ without colour too. Colour on: red against blue. Colour off: black against white,
// black first.
// While the finger is down, a black ring marks the square under it.
// Two players across the table (Prefs.faceToFace, upright only): the far player's line and buttons turn round.
// On two devices (v.duo, kit/duo) the game room checks each stone; this tablet plays one colour only.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    // At a table of two tablets the band names the other person; with a code it says "They".
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property bool ftf: !!v && v.mode === "two" && Prefs.faceToFace && !land
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy
        && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human)

    readonly property int toolsW: land ? Math.round(560 * u) : 0
    readonly property int sideH: Math.round(300 * u)
    readonly property int toolsH: land ? 0 : ftf ? 2 * sideH : Math.round(400 * u)
    readonly property int pad: Math.round(24 * u) // the frame round the squares keeps them off its round corners
    readonly property int n: v ? v.size : 15
    readonly property int cell: Math.floor(Math.min(1500 * u, width - toolsW - 60 * u - 2 * pad,
        height - bar.height - toolsH - 60 * u - 2 * pad, n * 360 * u) / n)
    function ev(x) { return 2 * Math.round(x / 2) }

    property int pend: -1 // the square under the finger

    function colourName(p) { return Theme.on ? (p === 1 ? "Red" : "Blue") : (p === 1 ? "Black" : "White") }
    function named(s) { return s.replace(/\{1\}/g, colourName(1)).replace(/\{2\}/g, colourName(2)) }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + colourName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, " + Levels.seat(v.level, 4)
        return colourName(p)
    }
    function discColour(p) { return p === 1 ? Theme.player1 : Theme.player2 }
    function rim(p, size) { return p === 2 ? Math.max(5, Math.min(Math.round(12 * u), Math.round(size * 0.09))) : Math.max(3, Math.round(5 * u)) }
    function tap(sq) {
        if (sq < 0 || !myTurn) return
        if (v.cells[sq] === 0) { app.act({ play: sq }); return }
        app.notice("This square is taken")
    }
    function squareAt(x, y) {
        const c = Math.floor((x - pad) / cell), r = Math.floor((y - pad) / cell)
        return c < 0 || c >= n || r < 0 || r >= n ? -1 : r * n + c
    }

    Bar {
        id: bar
        app: page.app; title: page.n === 3 ? "Three in a row" : "Five in a row"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " " + page.named(page.v.status) : ""))
            : page.lk ? card.note : page.v ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.n * page.cell + 2 * page.pad; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: page.ftf ? bar.height + page.sideH + Math.round((page.height - bar.height - 2 * page.sideH - height) / 2)
            : bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.board
        border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(16 * page.u); antialiasing: true

        Repeater { // the last stone's square
            model: page.v && page.v.last >= 0 ? 1 : 0
            Rectangle {
                x: page.pad + (page.v.last % page.n) * page.cell; y: page.pad + Math.floor(page.v.last / page.n) * page.cell
                width: page.cell; height: page.cell; color: Theme.lastFill
            }
        }
        Repeater { // the grid
            model: 2 * (page.n + 1)
            Rectangle {
                readonly property bool across: index <= page.n
                readonly property int k: index % (page.n + 1)
                readonly property int w: k === 0 || k === page.n || page.n === 3 ? Theme.outline : Theme.line
                x: across ? page.pad : page.pad + k * page.cell - Math.floor(w / 2)
                y: across ? page.pad + k * page.cell - Math.floor(w / 2) : page.pad
                width: across ? page.n * page.cell : w
                height: across ? w : page.n * page.cell
                color: Theme.ink
            }
        }
        Repeater {
            model: page.n * page.n
            Item {
                id: sqItem
                readonly property int c: page.v && index < page.v.cells.length ? page.v.cells[index] : 0
                readonly property bool last: !!page.v && page.v.last === index
                readonly property bool won: !!page.v && page.v.line.indexOf(index) >= 0
                readonly property bool hinted: !!page.v && page.v.hint === index
                readonly property int d: page.ev(page.cell * (page.n === 3 ? 0.7 : 0.8))
                x: page.pad + (index % page.n) * page.cell; y: page.pad + Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    visible: sqItem.c > 0
                    anchors.centerIn: parent
                    width: sqItem.d; height: width; radius: width / 2; antialiasing: true
                    color: page.discColour(sqItem.c)
                    border.width: page.rim(sqItem.c, width); border.color: Theme.ink
                    readonly property color mark: Qt.colorEqual(color, Theme.paper) ? Theme.ink : Theme.paper
                    // The last stone: a dot.
                    Rectangle {
                        visible: sqItem.last
                        anchors.centerIn: parent
                        width: page.ev(parent.width * 0.26); height: width; radius: width / 2; antialiasing: true
                        color: parent.mark
                    }
                }
                // The winning line: a ring round each stone.
                Rectangle {
                    visible: sqItem.won
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.96); height: width; radius: width / 2; antialiasing: true
                    color: "transparent"; border.width: Math.max(5, Math.round(8 * page.u)); border.color: Theme.good
                }
                // A hint: a double ring.
                Repeater {
                    model: sqItem.hinted ? 2 : 0
                    Rectangle {
                        anchors.centerIn: parent
                        width: page.ev(page.cell * (index === 0 ? 0.94 : 0.78)); height: width; radius: width / 2; antialiasing: true
                        color: "transparent"; border.width: Math.max(4, Math.round(6 * page.u)); border.color: Theme.good
                    }
                }
                // The square under the finger.
                Rectangle {
                    visible: page.pend === index
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.88); height: width; radius: width / 2; antialiasing: true
                    color: "transparent"; border.width: Math.max(6, Math.round(10 * page.u)); border.color: Theme.pressed
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: page.myTurn
            onPressed: (e) => page.pend = page.squareAt(e.x, e.y)
            onPositionChanged: (e) => { const s = page.squareAt(e.x, e.y); if (s !== page.pend) page.pend = s }
            onCanceled: page.pend = -1
            onReleased: (e) => { const s = page.squareAt(e.x, e.y); page.pend = -1; page.tap(s) }
        }
    }

    // One player's line: stone, name, and in face-to-face play their own status and buttons.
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
                spacing: Math.round(24 * page.u)
                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: page.ev(56 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: page.discColour(side.who)
                    border.width: page.rim(side.who, width); border.color: Theme.ink
                }
                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove; text: page.playerName(side.who) }
                    Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: side.toMove }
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
        Side { who: 2; width: parent.width }
        Side { who: 1; width: parent.width }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.winner === 0 ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.colourName(page.v.winner) + " wins" : "You win"
        text: page.v ? page.named(page.v.status) : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level, size: page.v.size })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Five in a row"; onNewGame: newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "fiverow"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", size: size.value })
        onStart: (way) => { Prefs.faceToFace = ftfChoice.value; page.app.newGame({ mode: way, human: plays.value, level: lv.value, size: size.value }) }
        onOpening: ftfChoice.value = Prefs.faceToFace
        Choice { id: size; width: parent.width; u: page.u; title: "Board"; value: page.v ? page.v.size : 15; options: [[15, "15 by 15, five in a row"], [3, "3 by 3, three in a row"]] }
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, "First"], [2, "Second"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 4 strong)"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"]] }
        Choice { id: ftfChoice; visible: newSheet.way === "two"; width: parent.width; u: page.u; title: "Two players across the table: the far line turns round"; options: [[false, "No"], [true, "Yes"]] }
    }
}
