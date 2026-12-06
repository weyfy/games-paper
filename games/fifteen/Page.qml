import QtQuick
import "../../shell"

// Fifteen. Tap a tile in the gap's row or column: the tiles between slide one step towards the gap.
// A tile already in its right place shows a thin inner frame.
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
        radius: Math.round(12 * page.u)

        Repeater {
            model: page.v ? page.v.tiles : []
            Rectangle {
                readonly property bool home: modelData === index + 1
                visible: modelData !== 0
                x: tray.pad + (index % page.n) * (page.tile + page.gap)
                y: tray.pad + Math.floor(index / page.n) * (page.tile + page.gap)
                width: page.tile; height: page.tile
                radius: Math.round(10 * page.u)
                color: Theme.paper
                border.width: Theme.outline; border.color: Theme.ink
                Rectangle {
                    visible: parent.home
                    anchors.fill: parent; anchors.margins: Math.round(page.tile * 0.08)
                    radius: Math.round(6 * page.u)
                    color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                }
                Label {
                    anchors.centerIn: parent
                    text: modelData
                    font.pixelSize: Math.round(page.tile * 0.42); font.bold: true
                }
                MouseArea { anchors.fill: parent; onClicked: page.app.act({ tap: index }) }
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
    }

    Sheet {
        id: newSheet
        app: page.app; title: "New game"
        onOk: page.app.newGame({ size: size.value })
        Choice { id: size; width: parent.width; u: page.u; title: "Size"; value: page.n; options: [[3, "3 × 3"], [4, "4 × 4"], [5, "5 × 5"]] }
    }
}
