import QtQuick
import "../../shell"

// Go for two players. Tap a point to place a stone. After two passes, tap groups to mark them dead,
// then Done. In the count, small squares show who holds each empty point.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 9
    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int cell: Math.min(Math.round(190 * u),
        Math.floor((width - toolsW - 60 * u) / n),
        Math.floor((height - bar.height - toolsH - 60 * u) / n))
    readonly property var stars: n === 9 ? [20, 24, 40, 56, 60] : [42, 48, 84, 120, 126]

    function isDead(p) { return !!v && v.dead.indexOf(p) >= 0 }

    Bar {
        id: bar
        app: page.app; title: "Go"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.n * page.cell; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.grey1
        border.width: Theme.outline; border.color: Theme.ink

        // Lines from the first to the last point.
        Repeater {
            model: page.n
            Rectangle {
                x: page.cell / 2; y: page.cell / 2 + index * page.cell - height / 2
                width: (page.n - 1) * page.cell; height: index === 0 || index === page.n - 1 ? 4 : 2; color: Theme.ink
            }
        }
        Repeater {
            model: page.n
            Rectangle {
                y: page.cell / 2; x: page.cell / 2 + index * page.cell - width / 2
                height: (page.n - 1) * page.cell; width: index === 0 || index === page.n - 1 ? 4 : 2; color: Theme.ink
            }
        }
        Repeater {
            model: page.stars
            Rectangle {
                width: Math.round(page.cell * 0.14); height: width; radius: width / 2; color: Theme.ink
                x: (modelData % page.n + 0.5) * page.cell - width / 2
                y: (Math.floor(modelData / page.n) + 0.5) * page.cell - height / 2
            }
        }
        // Stones, dead marks, area marks and the last move.
        Repeater {
            model: page.v ? page.n * page.n : 0
            Item {
                readonly property int p: page.v.cells[index]
                readonly property bool dead: page.isDead(index)
                readonly property int own: page.v.owner.length ? page.v.owner[index] : 0
                x: (index % page.n) * page.cell; y: Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    visible: parent.p > 0
                    anchors.centerIn: parent
                    width: Math.round(page.cell * (parent.dead ? 0.5 : 0.92)); height: width; radius: width / 2
                    color: parent.p === 1 ? Theme.ink : Theme.paper
                    border.width: parent.p === 2 ? Math.max(3, Math.round(6 * page.u)) : 0
                    border.color: Theme.ink
                }
                // Area: a small square in the holder's colour on an empty or dead point.
                Rectangle {
                    visible: parent.own > 0 && (parent.p === 0 || parent.dead)
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.3); height: width
                    color: parent.own === 1 ? Theme.ink : Theme.paper
                    border.width: Math.max(2, Math.round(4 * page.u)); border.color: Theme.ink
                }
                Rectangle {
                    visible: page.v.last === index && parent.p > 0
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.36); height: width; radius: width / 2
                    color: "transparent"
                    border.width: Math.max(3, Math.round(6 * page.u))
                    border.color: parent.p === 1 ? Theme.paper : Theme.ink
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: !!page.v && page.v.phase !== "over"
            onClicked: (m) => {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                if (c < 0 || c >= page.n || r < 0 || r >= page.n) return
                const p = r * page.n + c
                if (page.v.phase === "count") page.app.act({ mark: p })
                else page.app.act({ play: p })
            }
        }
    }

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
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.round(56 * page.u); height: width; radius: width / 2
                        color: modelData === 1 ? Theme.ink : Theme.paper
                        border.width: Math.max(3, Math.round(6 * page.u)); border.color: Theme.ink
                    }
                    Column {
                        anchors.verticalCenter: parent.verticalCenter
                        readonly property bool toMove: !!page.v && page.v.turn === modelData && page.v.phase === "play"
                        Label {
                            font.pixelSize: Math.round(Theme.body * page.u); font.bold: parent.toMove
                            text: (modelData === 1 ? "Black" : "White") + ", captured " + (page.v ? page.v.caps[modelData] : 0)
                        }
                        Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: parent.toMove }
                    }
                }
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Pass"; visible: !!page.v && page.v.phase === "play"; onClicked: page.app.act({ pass: true }) }
            Btn { u: page.u; text: "Done"; visible: !!page.v && page.v.phase === "count"; onClicked: page.app.act({ done: true }) }
            Btn { u: page.u; text: "Play on"; visible: !!page.v && page.v.phase === "count"; onClicked: page.app.act({ resume: true }) }
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Resign"; visible: !!page.v && page.v.phase === "play"; onClicked: resignSheet.open() }
        }
    }

    Sheet {
        id: resignSheet
        app: page.app; title: "Resign?"; okText: "Resign"
        onOk: page.app.act({ resign: true })
        Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: "The player to move gives up the game." }
    }
    Sheet {
        id: newSheet
        app: page.app; title: "New game"
        onOk: page.app.newGame({ size: sz.value })
        Choice { id: sz; width: parent.width; u: page.u; title: "Board"; value: page.v ? page.v.size : 9; options: [[9, "9 x 9"], [13, "13 x 13"]] }
    }
}
