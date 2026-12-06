import QtQuick
import "../../shell"

// Four in a row. Tap anywhere in a column to drop a disc there. Black moves first.
// Discs of a won line carry a ring; the last disc carries a small dot.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool myTurn: !!v && !v.over && !app.thinking && (v.mode === "two" || v.turn === v.human)

    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int cell: Math.min(Math.round(220 * u),
        Math.floor((width - toolsW - 60 * u) / 7),
        Math.floor((height - bar.height - toolsH - 60 * u) / 6))

    function playerName(p) {
        if (!v) return ""
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, level " + v.level
        return p === 1 ? "Black" : "White"
    }

    Bar {
        id: bar
        app: page.app; title: "Four in a row"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: 7 * page.cell + 2 * pad; height: 6 * page.cell + 2 * pad
        readonly property int pad: Math.round(16 * page.u)
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.grey3
        border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(16 * page.u)

        Repeater {
            model: 42
            Rectangle {
                readonly property int p: page.v ? page.v.cells[index] : 0
                readonly property bool won: !!page.v && page.v.win.indexOf(index) >= 0
                readonly property bool last: !!page.v && page.v.last === index
                x: board.pad + (index % 7) * page.cell + (page.cell - width) / 2
                y: board.pad + Math.floor(index / 7) * page.cell + (page.cell - height) / 2
                width: Math.round(page.cell * 0.84); height: width; radius: width / 2
                // An empty hole is light grey; a white disc is white with a heavy rim.
                color: p === 1 ? Theme.ink : p === 2 ? Theme.paper : Theme.grey1
                border.width: p === 2 ? Math.max(5, Math.round(10 * page.u)) : 0
                border.color: Theme.ink
                // A won line: a ring inside the disc in the other colour.
                Rectangle {
                    visible: parent.won
                    anchors.centerIn: parent
                    width: parent.width * 0.56; height: width; radius: width / 2
                    color: "transparent"
                    border.width: Math.max(5, Math.round(12 * page.u))
                    border.color: parent.p === 1 ? Theme.paper : Theme.ink
                }
                Rectangle {
                    visible: parent.last && !parent.won
                    anchors.centerIn: parent
                    width: parent.width * 0.2; height: width; radius: width / 2
                    color: parent.p === 1 ? Theme.paper : Theme.ink
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: page.myTurn
            onClicked: (m) => {
                const c = Math.floor((m.x - board.pad) / page.cell)
                if (c >= 0 && c < 7) page.app.act({ drop: c })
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
                        width: Math.round(56 * page.u); height: width; radius: width / 2
                        color: modelData === 1 ? Theme.ink : Theme.paper
                        border.width: Math.max(3, Math.round(6 * page.u)); border.color: Theme.ink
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
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "New game"; onClicked: newSheet.open() }
        }
    }

    Sheet {
        id: newSheet
        app: page.app; title: "New game"
        onOk: page.app.newGame({ mode: mode.value, human: who.value, level: lv.value })
        Choice { id: mode; width: parent.width; u: page.u; title: "Opponent"; value: page.v ? page.v.mode : "tablet"; options: [["tablet", "The tablet"], ["two", "Two players"]] }
        Choice { id: who; visible: mode.value === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v ? page.v.human : 1; options: [[1, "Black (first)"], [2, "White (second)"]] }
        Choice { id: lv; visible: mode.value === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v ? page.v.level : 3; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"], [5, "5"]] }
    }
}
