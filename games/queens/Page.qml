import QtQuick
import "../../shell"

// Eight queens. A tap on a free square sets a queen; a tap on a queen takes it away. Every free square a queen
// attacks shows a grey dot; the board keeps its colours, so light red means only a clash. Queens that attack each
// other stand on a light red (grey) square with a thick red (black) frame and a cross in the corner. Hint sets or takes one queen, framed green.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 8
    readonly property int toolsW: land ? Math.round(400 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(170 * u)
    readonly property int cell: Math.min(Math.round(240 * u),
        Math.floor((width - toolsW - 60 * u) / n),
        Math.floor((height - bar.height - toolsH - 60 * u) / n))
    property int down: -1

    Bar {
        id: bar
        app: page.app; title: "Eight queens"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.n * page.cell + 2 * Theme.outline; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.ink
        radius: Math.round(10 * page.u); antialiasing: true
        Repeater {
            model: page.n * page.n
            Item {
                id: sq
                readonly property string c: page.v ? page.v.cells[index] : "."
                readonly property bool dark: (Math.floor(index / page.n) + index % page.n) % 2 === 1
                readonly property bool queen: c === "Q" || c === "X"
                x: Theme.outline + (index % page.n) * page.cell
                y: Theme.outline + Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent; anchors.margins: 1
                    antialiasing: true; radius: Math.round(page.cell * 0.08)
                    color: page.down === index && !page.app.calm ? Theme.pressed
                        : sq.c === "X" ? (Theme.on ? Theme.badFill : Theme.grey2)
                        : sq.dark ? (Theme.on ? Theme.wood : Theme.grey1) : Theme.paper
                    border.width: sq.c === "X" ? Math.max(7, Math.round(page.cell * 0.07))
                        : page.v && page.v.hint === index ? Math.max(7, Math.round(page.cell * 0.07)) : 0
                    border.color: sq.c === "X" ? (Theme.on ? Theme.bad : Theme.ink) : Theme.good
                }
                // Under attack: a dot.
                Sign {
                    visible: sq.c === "a"
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.26); height: width
                    kind: "dot"; colour: Theme.grey3
                }
                Image {
                    visible: sq.queen
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.76); height: width
                    smooth: true; mipmap: true
                    source: "../chess/pieces/wQ.png"
                }
                Sign {
                    visible: sq.c === "X"
                    x: Math.round(page.cell * 0.66); y: Math.round(page.cell * 0.08)
                    width: Math.round(page.cell * 0.26); height: width
                    kind: "cross"; colour: Theme.on ? Theme.bad : Theme.ink
                }
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: Theme.outline
            enabled: !!page.v && !page.v.won
            function at(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < page.n && r >= 0 && r < page.n ? r * page.n + c : -1
            }
            onPressed: (m) => page.down = at(m)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const i = at(m), was = page.down
                page.down = -1
                if (i >= 0 && i === was) page.app.act({ tap: i })
            }
        }
    }

    Flow {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : page.height - page.toolsH + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
        Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.v.won; onClicked: page.app.act({ hint: true }) }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.won ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : page.v.size + " queens, none attacks another. "
            + (page.v.hints > 0 ? "With " + page.v.hints + (page.v.hints === 1 ? " hint" : " hints") : "Without a hint")
            + (page.v.undos > 0 ? " and " + page.v.undos + (page.v.undos === 1 ? " undo." : " undos.") : ".")
        onAgain: page.app.newGame({ size: page.v.size })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New board"
        onOk: page.app.newGame({ size: sz.value })
        onVisibleChanged: if (visible && page.v) sz.value = page.v.size
        Choice {
            id: sz; width: parent.width; u: page.u; title: "Board"; value: 8
            options: [[6, "6 × 6: 6 queens"], [7, "7 × 7: 7 queens"], [8, "8 × 8: 8 queens, the classic"], [9, "9 × 9: 9 queens"], [10, "10 × 10: 10 queens"]]
        }
    }
}
