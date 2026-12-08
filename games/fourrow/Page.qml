import QtQuick
import "../../shell"

// Four in a row. Tap anywhere in a column to drop a disc there. Black moves first.
// Discs of a won line carry a ring; the last disc carries a small dot. The second player's disc has a heavy rim.
// Colour on: the first player is red, the second blue, the board wood. Colour off: black and white as in 0.1.0.
// While the finger is down, a frame marks the column and a ring the hole where the disc will land.
// On two devices (v.duo, kit/duo) the game room checks each move; this tablet plays one colour only.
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
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk)
        && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human)

    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int cell: Math.min(Math.round(220 * u),
        Math.floor((width - toolsW - 60 * u) / 7),
        Math.floor((height - bar.height - toolsH - 60 * u) / 6))

    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + colourName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, " + Levels.seat(v.level, 5)
        return colourName(p)
    }
    function colourName(p) { return Theme.on ? (p === 1 ? "Red" : "Blue") : (p === 1 ? "Black" : "White") }
    // The helper names the players Black and White; with colour they are Red and Blue.
    function named(s) { return Theme.on ? s.replace("Black", "Red").replace("White", "Blue") : s }
    function discColour(p) { return p === 1 ? Theme.player1 : p === 2 ? Theme.player2 : (Theme.on ? Theme.paper : Theme.grey1) }
    // The hole a disc dropped in column c lands in, or -1 if the column is full.
    function landing(c) {
        if (!v || c < 0 || c > 6) return -1
        for (let r = 5; r >= 0; r--) if (v.cells[r * 7 + c] === 0) return r * 7 + c
        return -1
    }

    Bar {
        id: bar
        app: page.app; title: "Four in a row"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " Tap a column." : ""))
            : page.lk ? card.note : page.v ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: 7 * page.cell + 2 * pad; height: 6 * page.cell + 2 * pad
        readonly property int pad: Math.round(16 * page.u)
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.on ? Theme.board : Theme.grey3
        border.width: Theme.outline; border.color: Theme.ink
        antialiasing: true; radius: Math.round(16 * page.u)

        Repeater {
            model: 42
            Rectangle {
                readonly property int p: page.v ? page.v.cells[index] : 0
                readonly property bool won: !!page.v && page.v.win.indexOf(index) >= 0
                readonly property bool last: !!page.v && page.v.last === index
                x: Math.round(board.pad + (index % 7) * page.cell + (page.cell - width) / 2)
                y: Math.round(board.pad + Math.floor(index / 7) * page.cell + (page.cell - height) / 2)
                width: Math.round(page.cell * 0.84); height: width; antialiasing: true; radius: width / 2
                // An empty hole is light grey (white on wood); the second player's disc has a heavy rim.
                color: page.discColour(p)
                border.width: p === 2 ? Math.max(5, Math.round(10 * page.u)) : Theme.on ? Math.max(2, Math.round(3 * page.u)) : 0
                border.color: Theme.ink
                // A won line: a ring inside the disc in the other colour.
                Rectangle {
                    visible: parent.won
                    anchors.centerIn: parent
                    width: Math.round(parent.width * 0.56); height: width; antialiasing: true; radius: width / 2
                    color: "transparent"
                    border.width: Math.max(5, Math.round(12 * page.u))
                    border.color: parent.p === 1 || Theme.on ? Theme.paper : Theme.ink
                }
                Rectangle {
                    visible: parent.last && !parent.won
                    anchors.centerIn: parent
                    width: Math.round(parent.width * 0.2); height: width; antialiasing: true; radius: width / 2
                    color: parent.p === 1 || Theme.on ? Theme.paper : Theme.ink
                }
                // Where the disc will land while the finger is down.
                Rectangle {
                    visible: drop.pressed && page.landing(drop.col) === index
                    anchors.centerIn: parent
                    width: parent.width + Math.round(8 * page.u); height: width; antialiasing: true; radius: width / 2
                    color: "transparent"; border.width: Math.max(6, Math.round(12 * page.u)); border.color: Theme.pressed
                }
            }
        }
        // The column under the finger.
        Rectangle {
            visible: drop.pressed && drop.col >= 0 && drop.col < 7
            x: board.pad + drop.col * page.cell; y: board.pad - Math.round(8 * page.u)
            width: page.cell; height: 6 * page.cell + Math.round(16 * page.u)
            color: "transparent"; border.width: Math.max(4, Math.round(6 * page.u)); border.color: Theme.pressed
        }
        MouseArea {
            id: drop
            anchors.fill: parent
            enabled: page.myTurn
            readonly property int col: Math.floor((mouseX - board.pad) / page.cell)
            // The disc drops on release, in the column the finger left: a slide picks another column.
            onReleased: (m) => {
                const c = Math.floor((m.x - board.pad) / page.cell)
                if (c >= 0 && c < 7 && m.y >= 0 && m.y <= height && page.landing(c) >= 0) page.app.act({ drop: c })
            }
        }
    }

    // The two players, the one to move underlined; then the buttons.
    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(40 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(40 * page.u)
            Repeater {
                model: [1, 2]
                Row {
                    spacing: Math.round(16 * page.u)
                    Rectangle {
                        width: Math.round(56 * page.u); height: width; antialiasing: true; radius: width / 2
                        color: page.discColour(modelData)
                        border.width: modelData === 2 ? Math.max(5, Math.round(10 * page.u)) : Math.max(3, Math.round(6 * page.u)); border.color: Theme.ink
                    }
                    Column {
                        anchors.verticalCenter: parent.verticalCenter
                        Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: !!page.v && page.v.turn === modelData && !page.v.over; text: page.playerName(modelData) }
                        Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: !!page.v && page.v.turn === modelData && !page.v.over }
                    }
                }
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.winner === 0 ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.colourName(page.v.winner) + " wins" : "You win"
        drawWord: "Draw: the board is full"
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Four in a row"; onNewGame: newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "fourrow"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked" })
        onStart: (way) => page.app.newGame({ mode: way, human: plays.value, level: lv.value })
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, page.colourName(1) + " (first)"], [2, page.colourName(2) + " (second)"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && !page.duo ? page.v.level : 3; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"], [5, "5"]] }
    }
}
