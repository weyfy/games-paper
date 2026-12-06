import QtQuick
import "../../shell"

// Dots and boxes. Tap between two neighbouring dots to draw that line. A closed box shows its owner's mark:
// a black disc for the first player, a ring for the second. The last line drawn is hollow.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool myTurn: !!v && !v.over && !app.thinking && (v.mode === "two" || v.turn === v.human)

    readonly property int n: v ? v.size : 4
    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int s: Math.min(Math.round(320 * u),
        Math.floor((width - toolsW - 140 * u) / n),
        Math.floor((height - bar.height - toolsH - 140 * u) / n))
    readonly property int lw: Math.max(6, Math.round(14 * u))

    function playerName(p) {
        if (!v) return ""
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, level " + v.level
        return "Player " + p
    }
    // Line number of the line nearest to a point, or -1.
    function lineAt(px, py) {
        const fx = px / s, fy = py / s, h = n * (n + 1)
        const r = Math.round(fy), c = Math.floor(fx)
        const dh = Math.abs(fy - r)
        const c2 = Math.round(fx), r2 = Math.floor(fy)
        const dv = Math.abs(fx - c2)
        if (dh <= dv && dh < 0.35 && r >= 0 && r <= n && c >= 0 && c < n) return r * n + c
        if (dv < 0.35 && c2 >= 0 && c2 <= n && r2 >= 0 && r2 < n) return h + r2 * (n + 1) + c2
        return -1
    }

    Bar {
        id: bar
        app: page.app; title: "Dots and boxes"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        id: board
        width: page.n * page.s; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)

        // Boxes and their owners.
        Repeater {
            model: page.v ? page.n * page.n : 0
            Item {
                x: (index % page.n) * page.s; y: Math.floor(index / page.n) * page.s
                width: page.s; height: page.s
                readonly property int owner: page.v.boxes[index]
                Rectangle {
                    visible: parent.owner > 0
                    anchors.centerIn: parent
                    width: page.s * 0.42; height: width; radius: width / 2
                    color: parent.owner === 1 ? Theme.ink : Theme.paper
                    border.width: Math.max(5, Math.round(12 * page.u)); border.color: Theme.ink
                }
            }
        }
        // Lines: thin grey where free, heavy black where drawn, hollow for the last one.
        Repeater {
            model: page.v ? page.v.drawn.length : 0
            Rectangle {
                readonly property int hcount: page.n * (page.n + 1)
                readonly property bool across: index < hcount
                readonly property int r: across ? Math.floor(index / page.n) : Math.floor((index - hcount) / (page.n + 1))
                readonly property int c: across ? index % page.n : (index - hcount) % (page.n + 1)
                readonly property bool on: page.v.drawn[index] > 0
                readonly property bool last: page.v.last === index
                readonly property int t: last ? Math.round(page.lw * 2) : on ? page.lw : Math.max(2, Math.round(3 * page.u))
                x: across ? c * page.s : c * page.s - t / 2
                y: across ? r * page.s - t / 2 : r * page.s
                width: across ? page.s : t
                height: across ? t : page.s
                color: on ? (last ? Theme.paper : Theme.ink) : Theme.grey1
                border.width: last ? Math.max(3, Math.round(4 * page.u)) : 0
                border.color: Theme.ink
            }
        }
        // Dots.
        Repeater {
            model: (page.n + 1) * (page.n + 1)
            Rectangle {
                width: Math.round(page.lw * 2.2); height: width; radius: width / 2; color: Theme.ink
                x: (index % (page.n + 1)) * page.s - width / 2
                y: Math.floor(index / (page.n + 1)) * page.s - height / 2
            }
        }
        MouseArea {
            anchors.fill: parent
            anchors.margins: -Math.round(page.s * 0.3)
            enabled: page.myTurn
            onClicked: (m) => {
                const l = page.lineAt(m.x - Math.round(page.s * 0.3), m.y - Math.round(page.s * 0.3))
                if (l >= 0 && page.v.drawn[l] === 0) page.app.act({ line: l })
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(80 * page.u)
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
                        border.width: Math.max(4, Math.round(8 * page.u)); border.color: Theme.ink
                    }
                    Column {
                        anchors.verticalCenter: parent.verticalCenter
                        Label {
                            font.pixelSize: Math.round(Theme.body * page.u)
                            font.bold: !!page.v && page.v.turn === modelData && !page.v.over
                            text: page.playerName(modelData) + ": " + (page.v ? page.v.score[modelData] : 0)
                        }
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
        onOk: page.app.newGame({ size: sz.value, mode: mode.value, human: who.value, level: lv.value })
        Choice { id: sz; width: parent.width; u: page.u; title: "Boxes per side"; value: page.v ? page.v.size : 4; options: [[3, "3"], [4, "4"], [5, "5"], [6, "6"]] }
        Choice { id: mode; width: parent.width; u: page.u; title: "Opponent"; value: page.v ? page.v.mode : "tablet"; options: [["tablet", "The tablet"], ["two", "Two players"]] }
        Choice { id: who; visible: mode.value === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v ? page.v.human : 1; options: [[1, "First"], [2, "Second"]] }
        Choice { id: lv; visible: mode.value === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
    }
}
