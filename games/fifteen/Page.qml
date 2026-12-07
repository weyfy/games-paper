import QtQuick
import "../../shell"

// Fifteen. Tap a tile in the gap's row or column: the tiles between slide one step towards the gap.
// A tile already in its right place shows an inner frame (green with colour). Or press a tile and slide it
// towards the gap. While the finger is down, black frames mark every tile that will move.
// Colour on: each tile is tinted by the row it belongs in, so a tile's home row shows at a glance.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 4
    readonly property int toolsW: land ? Math.round(420 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(200 * u)
    readonly property int gap: Math.round(12 * u)
    property int down: -1 // the pressed tile
    readonly property int hole: v ? v.tiles.indexOf(0) : -1
    // Does tile i move when the pressed tile is p? Both in line with the gap, i between p and the gap.
    function moves(i, p) {
        if (p < 0 || hole < 0) return false
        const pr = Math.floor(p / n), pc = p % n, hr = Math.floor(hole / n), hc = hole % n
        const ir = Math.floor(i / n), ic = i % n
        if (pr === hr && pc !== hc) return ir === pr && ic >= Math.min(pc, hc) && ic <= Math.max(pc, hc) && i !== hole
        if (pc === hc && pr !== hr) return ic === pc && ir >= Math.min(pr, hr) && ir <= Math.max(pr, hr) && i !== hole
        return false
    }
    readonly property int tile: Math.min(Math.round(360 * u),
        Math.floor((width - toolsW - 80 * u) / n) - gap,
        Math.floor((height - bar.height - toolsH - 80 * u) / n) - gap)

    Bar {
        id: bar
        app: page.app; title: "Fifteen"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: tray
        readonly property int pad: Math.round(16 * page.u)
        width: page.n * (page.tile + page.gap) - page.gap + 2 * pad; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.grey1
        border.width: Theme.outline; border.color: Theme.ink
        antialiasing: true; radius: Math.round(12 * page.u)

        Repeater {
            id: rep1; readonly property var items: page.v ? page.v.tiles : []
            model: items.length
            Rectangle {
                readonly property var modelData: rep1.items[index]
                readonly property bool home: modelData === index + 1
                readonly property bool moving: page.moves(index, page.down)
                visible: modelData !== 0
                x: tray.pad + (index % page.n) * (page.tile + page.gap)
                y: tray.pad + Math.floor(index / page.n) * (page.tile + page.gap)
                width: page.tile; height: page.tile
                antialiasing: true; radius: Math.round(10 * page.u)
                color: modelData === 0 ? Theme.paper : Theme.rowFill(Math.floor((modelData - 1) / page.n)) // 0: the gap, hidden
                border.width: moving ? Theme.outline * 3 : Theme.outline; border.color: moving ? Theme.pressed : Theme.ink
                Rectangle {
                    visible: parent.home
                    anchors.fill: parent; anchors.margins: Math.round(page.tile * 0.08)
                    antialiasing: true; radius: Math.round(6 * page.u)
                    color: "transparent"; border.width: Theme.on ? Theme.outline * 2 : Theme.line; border.color: Theme.on ? Theme.good : Theme.ink
                }
                Label {
                    anchors.centerIn: parent
                    text: modelData
                    font.pixelSize: Math.round(page.tile * 0.42); font.bold: true
                }
                // A tile that moves in draws from black once (docs/refresh.md).
                Clean { look: String(modelData) }
                // A tap moves; so does a slide towards the gap. A slide of half a tile away from it cancels.
                MouseArea {
                    anchors.fill: parent
                    property point from
                    onPressed: (m) => { from = Qt.point(m.x, m.y); page.down = page.moves(index, index) ? index : -1 }
                    onCanceled: page.down = -1
                    onReleased: (m) => {
                        const ok = page.down === index
                        page.down = -1
                        if (!ok) { page.app.act({ tap: index }); return } // the helper says why it cannot move
                        const hr = Math.floor(page.hole / page.n), hc = page.hole % page.n
                        const dir = hr === Math.floor(index / page.n) ? (hc > index % page.n ? 1 : -1) : 0
                        const dirY = dir === 0 ? (hr > Math.floor(index / page.n) ? 1 : -1) : 0
                        const along = dir !== 0 ? (m.x - from.x) * dir : (m.y - from.y) * dirY
                        if (along > -page.tile / 2) page.app.act({ tap: index })
                    }
                }
            }
        }
    }

    Flow {
        x: page.land ? page.width - page.toolsW + Math.round(20 * page.u) : tray.x
        y: page.land ? bar.height + Math.round(60 * page.u) : tray.y + tray.height + Math.round(50 * page.u)
        width: page.land ? page.toolsW - Math.round(60 * page.u) : tray.width
        spacing: Math.round(20 * page.u)
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
        Btn { u: page.u; text: "New game"; onClicked: newSheet.open() }
        Label {
            visible: Theme.on
            height: Math.round(Theme.touch * page.u); verticalAlignment: Text.AlignVCenter
            width: page.land ? parent.width : implicitWidth
            wrapMode: Text.WordWrap
            font.pixelSize: Math.round(Theme.small * page.u); color: Theme.ink
            text: "A tile's colour names its home row. Green frame: home."
        }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.solved ? "win" : ""
        winWord: "Solved"
        text: page.v ? page.v.status : ""
        onAgain: page.app.newGame({ size: page.n })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New game"
        onOk: page.app.newGame({ size: size.value })
        Choice { id: size; width: parent.width; u: page.u; title: "Size"; value: page.n; options: [[3, "3 × 3"], [4, "4 × 4"], [5, "5 × 5"]] }
    }
}
