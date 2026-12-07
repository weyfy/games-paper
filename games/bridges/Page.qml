import QtQuick
import "../../shell"

// Bridges. Drag from one island to the next one in a straight line, or tap one island and then the other.
// The same pair again gives a second lane; a third time removes the bridge. A tap on a bridge also counts.
// A full island turns black (with colour: green ring on light green). An island with too many bridges turns grey
// (light red) and shows "!"; with "Show wrong entries" so does an island that can no longer reach its number.
// After a touch on an island, rings (blue) mark the islands it can still reach. Hint draws one lane (green).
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
    readonly property var stuck: v ? (Prefs.markWrong ? v.stuck : v.islands.map((is, i) => is.have > is.n ? i : -1).filter(i => i >= 0)) : []
    readonly property int source: dragFrom >= 0 ? dragFrom : chosen
    readonly property var reach: v && source >= 0 && (app.calm || dragFrom >= 0) ? v.islands[source].to : []
    function isHint(l) { return !!v && v.hint.length === 2 && l.a === v.hint[0] && l.b === v.hint[1] }
    function link(a, b) { page.chosen = -1; page.app.act({ link: { a: a, b: b } }) }

    Bar {
        id: bar
        app: page.app; title: "Bridges"; width: parent.width
        status: !page.v ? "" : page.v.status + (page.v.hint.length ? " Hint: the green lane." : "")
            + (page.v.hints > 0 ? " Hints: " + page.v.hints + "." : "")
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
                width: Math.max(4, Math.round(6 * page.u)); height: width; antialiasing: true; radius: width / 2; color: Theme.grey2
                x: Math.round((index % page.gw + 0.5) * page.cell - width / 2)
                y: Math.round((Math.floor(index / page.gw) + 0.5) * page.cell - height / 2)
            }
        }
        // Bridges: one or two lanes.
        Repeater {
            id: rep1; readonly property var items: page.v ? page.v.links : []
            model: items.length
            Item {
                readonly property var modelData: rep1.items[index]
                id: br
                readonly property bool hinted: page.isHint(modelData) // the last hint: drawn green (inside, modelData is the lane)
                readonly property var a: page.v.islands[modelData.a]
                readonly property var b: page.v.islands[modelData.b]
                readonly property int lanes: modelData.c
                readonly property bool across: a.y === b.y
                readonly property int lw: Math.max(4, Math.round(8 * page.u))
                readonly property int gap: Math.round(page.cell * 0.14)
                x: Math.round((Math.min(a.x, b.x) + 0.5) * page.cell)
                y: Math.round((Math.min(a.y, b.y) + 0.5) * page.cell)
                width: across ? Math.abs(b.x - a.x) * page.cell : 0
                height: across ? 0 : Math.abs(b.y - a.y) * page.cell
                Repeater {
                    model: br.lanes
                    Rectangle {
                        readonly property real off: br.lanes === 2 ? (index ? 1 : -1) * br.gap : 0
                        color: br.hinted ? Theme.good : Theme.ink
                        x: br.across ? 0 : Math.round(off - width / 2)
                        y: br.across ? Math.round(off - height / 2) : 0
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
            id: rep2; readonly property var items: page.v ? page.v.islands : []
            model: items.length
            Rectangle {
                readonly property var modelData: rep2.items[index]
                readonly property bool full: modelData.have === modelData.n
                readonly property bool over: modelData.have > modelData.n
                readonly property bool sel: page.chosen === index || page.dragFrom === index
                readonly property bool stuck: page.stuck.indexOf(index) >= 0
                readonly property bool target: page.reach.indexOf(index) >= 0
                width: Math.round(page.cell * 0.78); height: width; antialiasing: true; radius: width / 2
                x: Math.round((modelData.x + 0.5) * page.cell - width / 2)
                y: Math.round((modelData.y + 0.5) * page.cell - height / 2)
                // Colour off: 0.1.0's black (full) and grey (over). Colour on: light fills, the number stays black.
                color: Theme.on ? (over || stuck ? Theme.badFill : full ? Theme.goodFill : Theme.paper)
                                : (full ? Theme.ink : over ? Theme.grey2 : Theme.paper)
                border.color: sel ? (page.app.calm ? Theme.select : Theme.pressed) : over || stuck ? Theme.bad : full ? Theme.good : Theme.ink
                border.width: sel || (Theme.on && full) ? Math.round(12 * page.u) : Math.max(3, Math.round(5 * page.u))
                Label {
                    anchors.centerIn: parent
                    font.bold: true
                    font.pixelSize: Math.round(page.cell * 0.42)
                    color: parent.full && !Theme.on ? Theme.paper : Theme.ink
                    text: modelData.n
                }
                // A target of the chosen island: a ring round it.
                Rectangle {
                    visible: parent.target
                    anchors.centerIn: parent; width: parent.width + Math.round(page.cell * 0.18); height: width; antialiasing: true; radius: width / 2
                    color: "transparent"; border.width: Math.max(4, Math.round(7 * page.u)); border.color: Theme.target
                }
                // Too many bridges, or no way to its number: "!".
                Rectangle {
                    visible: parent.over || parent.stuck
                    x: parent.width - width * 0.7; y: -height * 0.3
                    width: Math.round(page.cell * 0.34); height: width; antialiasing: true; radius: width / 2
                    color: Theme.bad; border.width: 2; border.color: Theme.ink
                    Label {
                        anchors.centerIn: parent; font.bold: true
                        font.pixelSize: Math.round(parent.height * 0.75); color: Theme.paper; text: "!"
                    }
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
        Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.v.solved; onClicked: { page.chosen = -1; page.app.act({ hint: true }) } }
        Btn { u: page.u; text: "Clear all"; onClicked: page.app.act({ reset: true }) }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.solved ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : page.v.hints > 0 ? "With " + page.v.hints + (page.v.hints === 1 ? " hint." : " hints.") : "Without a hint."
        onAgain: page.app.newGame({ size: page.v.size || "small" })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New bridges"
        onOk: page.app.newGame({ size: sz.value })
        Choice { id: sz; width: parent.width; u: page.u; title: "Size"; value: "small"; options: [["small", "Small"], ["medium", "Medium"], ["large", "Large"]] }
    }
}
