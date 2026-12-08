import QtQuick
import "../../shell"

// Nonogram. Tap a cell to fill it (or cross it out in Cross mode); tap again to clear it.
// Drag along a row or a column to mark many cells at once. Numbers of a finished line turn light (plain, on green
// with colour on). "Show wrong entries" frames a wrong mark (red). Hint sets one cell, framed green; Undo takes it
// back. A solved drawn picture shows its colours and its name (dark colours ink, light ones grey with colour off);
// a solved random pattern turns green.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    property int mode: 1 // 1 fill, 2 cross
    property var preview: ({ cells: [], v: 0 })

    readonly property int n: v ? v.size : 10
    readonly property int maxRow: v ? Math.max.apply(null, v.rows.map(r => Math.max(1, r.length))) : 1
    readonly property int maxCol: v ? Math.max.apply(null, v.cols.map(c => Math.max(1, c.length))) : 1
    readonly property int barH: Math.round((Theme.touch + 40) * u)
    readonly property int toolsW: land ? Math.round(420 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(170 * u)
    readonly property real k: 0.6 // a clue number's share of a cell
    readonly property int cell: Math.min(Math.round(150 * u),
        Math.floor((width - toolsW - 60 * u) / (n + k * maxRow)),
        Math.floor((height - barH - toolsH - 60 * u) / (n + k * maxCol)))
    readonly property int clueW: Math.ceil(k * maxRow * cell) + Math.round(10 * u)
    readonly property int clueH: Math.ceil(k * maxCol * cell) + Math.round(10 * u)

    readonly property var wrongs: v && Prefs.markWrong ? v.wrong : []
    readonly property string paint: v && v.paint ? v.paint : ""
    // The colour of a filled cell: ink while playing; once solved, the picture's colour (pictures.go letters).
    function fillOf(i) {
        if (!v || !v.solved) return Theme.ink
        if (paint.length !== n * n) return Theme.good
        const ch = paint[i]
        if (!Theme.on) return "krbgve".indexOf(ch) >= 0 ? Theme.ink : Theme.grey2
        return ({ k: Theme.ink, r: Theme.red, b: Theme.blue, g: Theme.green, v: Theme.violet, e: Theme.grey3,
                  y: Theme.yellow, m: Theme.mint, s: Theme.sky, p: Theme.rose, l: Theme.lilac, w: Theme.wood })[ch] || Theme.ink
    }
    function again(size, kind) { app.newGame({ size: size, kind: kind, seen: v && v.seen ? v.seen : [] }) }
    function markAt(i) {
        if (preview.cells.indexOf(i) >= 0) return preview.v
        return v ? v.marks[i] : 0
    }

    Bar {
        id: bar
        app: page.app; title: "Nonogram"; width: parent.width
        status: !page.v ? "" : page.v.status + (page.v.hints > 0 ? " Hints: " + page.v.hints + "." : "")
            + (page.wrongs.length > 0 ? " Wrong: " + page.wrongs.length + "." : "")
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        id: puzzle
        width: page.clueW + page.n * page.cell; height: page.clueH + page.n * page.cell
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)

        // Column numbers, bottom-aligned above each column.
        Repeater {
            model: page.v ? page.n : 0
            Column {
                x: page.clueW + index * page.cell; width: page.cell
                y: page.clueH - height - Math.round(6 * page.u)
                readonly property bool ok: page.v.colOk[index]
                Repeater {
                    id: rep1; readonly property var items: page.v.cols[index].length ? page.v.cols[index] : [0]
                    readonly property int n: items.length
                    onNChanged: fit(); Component.onCompleted: fit()
                    function fit() { while (rows.count > n) rows.remove(rows.count - 1); while (rows.count < n) rows.append({ row: rows.count }) }
                    model: ListModel { id: rows }
                    Rectangle {
                        readonly property var modelData: rep1.items[index]
                        width: page.cell; height: Math.round(page.k * page.cell)
                        color: parent.ok ? Theme.goodFill : "transparent"
                        Label {
                            anchors.fill: parent
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                            font.bold: !parent.parent.ok
                            font.pixelSize: Math.round(page.cell * 0.42)
                            text: modelData
                        }
                    }
                }
            }
        }
        // Row numbers, right-aligned left of each row.
        Repeater {
            model: page.v ? page.n : 0
            Row {
                y: page.clueH + index * page.cell; height: page.cell
                x: page.clueW - width - Math.round(6 * page.u)
                readonly property bool ok: page.v.rowOk[index]
                Repeater {
                    id: rep2; readonly property var items: page.v.rows[index].length ? page.v.rows[index] : [0]
                    readonly property int n: items.length
                    onNChanged: fit(); Component.onCompleted: fit()
                    function fit() { while (rows.count > n) rows.remove(rows.count - 1); while (rows.count < n) rows.append({ row: rows.count }) }
                    model: ListModel { id: rows }
                    Rectangle {
                        readonly property var modelData: rep2.items[index]
                        height: page.cell; width: Math.round(page.k * page.cell)
                        color: parent.ok ? Theme.goodFill : "transparent"
                        Label {
                            anchors.fill: parent
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                            font.bold: !parent.parent.ok
                            font.pixelSize: Math.round(page.cell * 0.42)
                            text: modelData
                        }
                    }
                }
            }
        }
        Item {
            id: cells
            x: page.clueW; y: page.clueH
            width: page.n * page.cell; height: width
            Repeater {
                model: page.v ? page.n * page.n : 0
                Item {
                    readonly property int m: page.markAt(index)
                    x: (index % page.n) * page.cell; y: Math.floor(index / page.n) * page.cell
                    width: page.cell; height: page.cell
                    Rectangle { anchors.fill: parent; color: Theme.paper; border.width: 1; border.color: Theme.grey2 }
                    Rectangle { visible: parent.m === 1; anchors.fill: parent; anchors.margins: 3; color: page.fillOf(index) }
                    Rectangle { visible: parent.m === 2; anchors.centerIn: parent; width: Math.round(page.cell * 0.55); height: Math.max(3, Math.round(5 * page.u)); rotation: 45; antialiasing: true; color: Theme.ink }
                    Rectangle { visible: parent.m === 2; anchors.centerIn: parent; width: Math.round(page.cell * 0.55); height: Math.max(3, Math.round(5 * page.u)); rotation: -45; antialiasing: true; color: Theme.ink }
                    // A wrong mark: a heavy frame (red) with a white inner line, so it shows on filled cells too.
                    Rectangle {
                        visible: page.wrongs.indexOf(index) >= 0 && page.preview.cells.indexOf(index) < 0
                        anchors.fill: parent; anchors.margins: Math.round(page.cell * 0.08)
                        color: "transparent"; border.width: Math.max(4, Math.round(page.cell * 0.1)); border.color: Theme.bad
                        Rectangle { anchors.fill: parent; anchors.margins: parent.border.width; color: "transparent"; border.width: 2; border.color: Theme.paper }
                    }
                    // The last hint: a ring (green).
                    Rectangle {
                        visible: page.v.hint === index
                        anchors.centerIn: parent; width: Math.round(page.cell * 0.7); height: width; antialiasing: true; radius: width / 2
                        color: "transparent"; border.width: Math.max(4, Math.round(page.cell * 0.09)); border.color: Theme.good
                        Rectangle { anchors.fill: parent; anchors.margins: -2; antialiasing: true; radius: width / 2; color: "transparent"; border.width: 2; border.color: Theme.paper }
                    }
                }
            }
            // Heavy lines every five cells.
            Repeater {
                model: page.n / 5 + 1
                Rectangle { x: index * 5 * page.cell - 2; y: -2; width: 4; height: cells.height + 4; color: Theme.ink }
            }
            Repeater {
                model: page.n / 5 + 1
                Rectangle { y: index * 5 * page.cell - 2; x: -2; height: 4; width: cells.width + 4; color: Theme.ink }
            }
            MouseArea {
                anchors.fill: parent
                enabled: !!page.v && !page.v.solved
                property int start: -1
                function at(m) {
                    const c = Math.min(page.n - 1, Math.max(0, Math.floor(m.x / page.cell)))
                    const r = Math.min(page.n - 1, Math.max(0, Math.floor(m.y / page.cell)))
                    return r * page.n + c
                }
                onPressed: (m) => {
                    start = at(m)
                    const val = page.v.marks[start] === page.mode ? 0 : page.mode
                    page.preview = { cells: [start], v: val }
                }
                onPositionChanged: (m) => {
                    if (start < 0) return
                    const e = at(m), n = page.n
                    const r0 = Math.floor(start / n), c0 = start % n, r1 = Math.floor(e / n), c1 = e % n
                    const cs = []
                    if (Math.abs(c1 - c0) >= Math.abs(r1 - r0)) {
                        for (let c = Math.min(c0, c1); c <= Math.max(c0, c1); c++) cs.push(r0 * n + c)
                    } else {
                        for (let r = Math.min(r0, r1); r <= Math.max(r0, r1); r++) cs.push(r * n + c0)
                    }
                    if (cs.length !== page.preview.cells.length) page.preview = { cells: cs, v: page.preview.v }
                }
                onReleased: {
                    if (start >= 0 && page.preview.cells.length) page.app.act({ set: { cells: page.preview.cells, v: page.preview.v } })
                    start = -1
                }
            }
        }
    }
    // The preview stays until the helper's answer arrives.
    onVChanged: preview = { cells: [], v: 0 }

    Flow {
        id: tools
        x: page.land ? page.width - page.toolsW : Math.round(30 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : page.height - page.toolsH + Math.round(20 * page.u)
        width: page.land ? page.toolsW - Math.round(30 * page.u) : page.width - 2 * x
        spacing: Math.round(16 * page.u)
        Btn { u: page.u; text: "Fill"; on: page.mode === 1; onClicked: page.mode = 1 }
        Btn { u: page.u; text: "Cross"; on: page.mode === 2; onClicked: page.mode = 2 }
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
        Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.v.solved; onClicked: page.app.act({ hint: true }) }
        Btn { u: page.u; text: "Clear all"; enabled: !!page.v && !page.v.solved; onClicked: page.app.act({ reset: true }) }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.solved ? "win" : ""
        winWord: page.v && page.v.name ? page.v.name : "Solved"
        text: !page.v ? "" : (page.v.name ? "Solved. " : "") + (page.v.hints > 0 ? "With " + page.v.hints + (page.v.hints === 1 ? " hint." : " hints.") : "Without a hint.")
        onAgain: page.again(page.v.size, page.v.kind)
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New nonogram"
        onOk: page.again(sz.value, kind.value)
        Choice { id: sz; width: parent.width; u: page.u; title: "Size"; value: page.v ? page.v.size : 10; options: [[5, "5 x 5"], [10, "10 x 10"], [15, "15 x 15"]] }
        Choice { id: kind; width: parent.width; u: page.u; title: "Puzzle"; value: page.v && page.v.kind ? page.v.kind : "picture"; options: [["picture", "Pictures"], ["random", "Random"]] }
    }
}
