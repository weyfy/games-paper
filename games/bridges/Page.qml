import QtQuick
import "../../shell"

// Bridges. Drag from one island to the next one in a straight line, or tap one island and then the other.
// The same pair again gives a second lane; a third time removes the bridge. A tap on a bridge also counts.
// A full island turns black; an island with too many bridges turns grey.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    property int chosen: -1
    property int dragFrom: -1
    property point dragTo: Qt.point(0, 0)

    readonly property int gw: v ? v.w : 7
    readonly property int gh: v ? v.h : 7
    readonly property int toolsW: land ? Math.round(420 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(170 * u)
    readonly property int cell: Math.min(Math.round(200 * u),
        Math.floor((width - toolsW - 60 * u) / gw),
        Math.floor((height - bar.height - toolsH - 60 * u) / gh))

    function islandAt(px, py) {
        if (!v) return -1
        const c = Math.floor(px / cell), r = Math.floor(py / cell)
        for (let i = 0; i < v.islands.length; i++)
            if (v.islands[i].x === c && v.islands[i].y === r) return i
        return -1
    }
    // The bridge under a point, as [a, b], or null.
    function linkAt(px, py) {
        if (!v) return null
        const c = px / cell - 0.5, r = py / cell - 0.5
        for (const l of v.links) {
            const a = v.islands[l.a], b = v.islands[l.b]
            if (a.y === b.y && Math.abs(r - a.y) < 0.35 && c > Math.min(a.x, b.x) && c < Math.max(a.x, b.x)) return [l.a, l.b]
            if (a.x === b.x && Math.abs(c - a.x) < 0.35 && r > Math.min(a.y, b.y) && r < Math.max(a.y, b.y)) return [l.a, l.b]
        }
        return null
    }
    function link(a, b) { page.chosen = -1; page.app.act({ link: { a: a, b: b } }) }

    Bar {
        id: bar
        app: page.app; title: "Bridges"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        id: board
        width: page.gw * page.cell; height: page.gh * page.cell
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)

        // Faint dots mark the grid, so that straight lines are easy to see.
        Repeater {
            model: page.gw * page.gh
            Rectangle {
                width: Math.max(4, Math.round(6 * page.u)); height: width; radius: width / 2; color: Theme.grey2
                x: (index % page.gw + 0.5) * page.cell - width / 2
                y: (Math.floor(index / page.gw) + 0.5) * page.cell - height / 2
            }
        }
        // Bridges: one or two lanes.
        Repeater {
            model: page.v ? page.v.links : []
            Item {
                id: br
                readonly property var a: page.v.islands[modelData.a]
                readonly property var b: page.v.islands[modelData.b]
                readonly property int lanes: modelData.c
                readonly property bool across: a.y === b.y
                readonly property int lw: Math.max(4, Math.round(8 * page.u))
                readonly property int gap: Math.round(page.cell * 0.14)
                x: (Math.min(a.x, b.x) + 0.5) * page.cell
                y: (Math.min(a.y, b.y) + 0.5) * page.cell
                width: across ? Math.abs(b.x - a.x) * page.cell : 0
                height: across ? 0 : Math.abs(b.y - a.y) * page.cell
                Repeater {
                    model: br.lanes
                    Rectangle {
                        readonly property real off: br.lanes === 2 ? (index ? 1 : -1) * br.gap : 0
                        color: Theme.ink
                        x: br.across ? 0 : off - width / 2
                        y: br.across ? off - height / 2 : 0
                        width: br.across ? br.width : br.lw
                        height: br.across ? br.lw : br.height
                    }
                }
            }
        }
        // The line while dragging.
        Rectangle {
            visible: page.dragFrom >= 0 && !!page.v
            readonly property var a: visible ? page.v.islands[page.dragFrom] : ({ x: 0, y: 0 })
            readonly property real ax: (a.x + 0.5) * page.cell
            readonly property real ay: (a.y + 0.5) * page.cell
            readonly property bool across: Math.abs(page.dragTo.x - ax) >= Math.abs(page.dragTo.y - ay)
            color: Theme.grey2
            x: across ? Math.min(ax, page.dragTo.x) : ax - 3
            y: across ? ay - 3 : Math.min(ay, page.dragTo.y)
            width: across ? Math.abs(page.dragTo.x - ax) : 6
            height: across ? 6 : Math.abs(page.dragTo.y - ay)
        }
        // Islands.
        Repeater {
            model: page.v ? page.v.islands : []
            Rectangle {
                readonly property bool full: modelData.have === modelData.n
                readonly property bool over: modelData.have > modelData.n
                readonly property bool sel: page.chosen === index || page.dragFrom === index
                width: Math.round(page.cell * 0.78); height: width; radius: width / 2
                x: (modelData.x + 0.5) * page.cell - width / 2
                y: (modelData.y + 0.5) * page.cell - height / 2
                color: full ? Theme.ink : over ? Theme.grey2 : Theme.paper
                border.color: Theme.ink
                border.width: sel ? Math.round(12 * page.u) : Math.max(3, Math.round(5 * page.u))
                Text {
                    anchors.centerIn: parent
                    renderType: Text.NativeRendering; font.family: Theme.sans; font.bold: true
                    font.pixelSize: Math.round(page.cell * 0.42)
                    color: parent.full ? Theme.paper : Theme.ink
                    text: modelData.n
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: !!page.v && !page.v.solved
            property bool moved: false
            onPressed: (m) => {
                moved = false
                page.dragFrom = page.islandAt(m.x, m.y)
                page.dragTo = Qt.point(m.x, m.y)
                if (page.dragFrom >= 0) page.app.inkMethod = "Fast"
            }
            onPositionChanged: (m) => {
                if (page.dragFrom < 0) return
                if (Math.abs(m.x - page.dragTo.x) + Math.abs(m.y - page.dragTo.y) > page.cell * 0.4) moved = true
                if (moved) page.dragTo = Qt.point(m.x, m.y)
            }
            onReleased: (m) => {
                const from = page.dragFrom, to = page.islandAt(m.x, m.y)
                page.dragFrom = -1
                page.app.inkMethod = ""
                if (from >= 0 && to >= 0 && to !== from) { page.link(from, to); return }
                if (to >= 0) {
                    if (page.chosen >= 0 && page.chosen !== to) page.link(page.chosen, to)
                    else page.chosen = page.chosen === to ? -1 : to
                    return
                }
                const l = page.linkAt(m.x, m.y)
                if (l) page.link(l[0], l[1])
                else page.chosen = -1
            }
        }
    }

    Flow {
        x: page.land ? page.width - page.toolsW : Math.round(30 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : page.height - page.toolsH + Math.round(20 * page.u)
        width: page.land ? page.toolsW - Math.round(30 * page.u) : page.width - 2 * x
        spacing: Math.round(16 * page.u)
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
        Btn { u: page.u; text: "Clear all"; onClicked: page.app.act({ reset: true }) }
    }

    Sheet {
        id: newSheet
        app: page.app; title: "New bridges"
        onOk: page.app.newGame({ size: sz.value })
        Choice { id: sz; width: parent.width; u: page.u; title: "Size"; value: "small"; options: [["small", "Small"], ["medium", "Medium"], ["large", "Large"]] }
    }
}
