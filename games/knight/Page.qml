import QtQuick
import "../../shell"

// Knight's tour. The first tap sets the knight down; then a tap on a ringed square moves it there. Each visited
// square keeps its move number on a light blue (grey) fill; the knight stands on the last one. Rings (blue with
// colour) mark the squares a knight's move away. A cross (red with colour) marks free squares that a tour can no
// longer take in. Hint moves the knight one square on a tour that can still be finished, framed green.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 5
    readonly property int toolsW: land ? Math.round(400 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(170 * u)
    readonly property int cell: Math.min(Math.round(260 * u),
        Math.floor((width - toolsW - 60 * u) / n),
        Math.floor((height - bar.height - toolsH - 60 * u) / n))
    property int down: -1
    readonly property bool done: !!v && (v.won || v.stuck)

    Bar {
        id: bar
        app: page.app; title: "Knight's tour"; width: parent.width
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
                readonly property int num: page.v ? page.v.nums[index] : 0
                readonly property bool here: !!page.v && page.v.at === index
                readonly property bool next: !!page.v && page.v.next.indexOf(index) >= 0
                readonly property bool cut: !!page.v && page.v.cut.indexOf(index) >= 0
                readonly property bool dark: (Math.floor(index / page.n) + index % page.n) % 2 === 1
                x: Theme.outline + (index % page.n) * page.cell
                y: Theme.outline + Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent; anchors.margins: 1
                    antialiasing: true; radius: Math.round(page.cell * 0.08)
                    color: page.down === index && !page.app.calm ? Theme.pressed
                        : sq.num > 0 ? (Theme.on ? Theme.sky : Theme.grey2)
                        : sq.dark ? (Theme.on ? Theme.wood : Theme.grey1) : Theme.paper
                    border.width: page.v && page.v.hint === index ? Math.max(7, Math.round(page.cell * 0.07)) : 0
                    border.color: Theme.good
                }
                // The move number; on the knight's square it sits small in the corner.
                Label {
                    visible: sq.num > 0
                    x: sq.here ? Math.round(page.cell * 0.06) : Math.round((page.cell - width) / 2)
                    y: sq.here ? Math.round(page.cell * 0.02) : Math.round((page.cell - height) / 2)
                    font.bold: true
                    font.pixelSize: sq.here ? Math.max(Math.round(Theme.small * page.u), Math.round(page.cell * 0.22)) : Math.round(page.cell * 0.4)
                    text: sq.num
                }
                Image {
                    visible: sq.here
                    anchors.centerIn: parent; anchors.verticalCenterOffset: Math.round(page.cell * 0.06)
                    width: Math.round(page.cell * 0.72); height: width
                    smooth: true; mipmap: true
                    source: "../chess/pieces/wN.png"
                }
                Sign {
                    visible: sq.next && !page.done
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.5); height: width
                    kind: "ring"; colour: Theme.on ? Theme.blue : Theme.ink
                }
                Sign {
                    visible: sq.cut
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.5); height: width
                    kind: "cross"; colour: Theme.on ? Theme.bad : Theme.ink
                }
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: Theme.outline
            enabled: !!page.v && !page.done
            function at(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < page.n && r >= 0 && r < page.n ? r * page.n + c : -1
            }
            onPressed: (m) => page.down = at(m)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const i = at(m), was = page.down
                page.down = -1
                if (i >= 0 && i === was) page.app.act({ go: i })
            }
        }
    }

    Flow {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : page.height - page.toolsH + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
        Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: page.app.act({ hint: true }) }
    }

    EndCard {
        app: page.app
        result: !page.v ? "" : page.v.won ? "win" : page.v.stuck ? "loss" : ""
        winWord: "Tour done"
        lossWord: "Stuck"
        text: !page.v ? "" : page.v.stuck
            ? "No free square is a knight's move away. Look at the board, then Undo takes moves back."
            : (page.v.closed ? "A closed tour: the last square is a knight's move from the first. " : "Every square once. ")
              + (page.v.hints > 0 ? "With " + page.v.hints + (page.v.hints === 1 ? " hint" : " hints") : "Without a hint")
              + (page.v.undos > 0 ? " and " + page.v.undos + (page.v.undos === 1 ? " undo." : " undos.") : ".")
        onAgain: page.app.newGame({ size: page.v.size })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New tour"
        onOk: page.app.newGame({ size: sz.value })
        onVisibleChanged: if (visible && page.v) sz.value = page.v.size
        Choice {
            id: sz; width: parent.width; u: page.u; title: "Board"; value: 5
            options: [[5, "5 × 5: 25 squares"], [6, "6 × 6: 36 squares"], [8, "8 × 8: the chessboard"]]
        }
    }
}
